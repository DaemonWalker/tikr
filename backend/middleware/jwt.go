package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"

	"totp-server/models"
	"totp-server/utils"
)

// JWT 创建 JWT 中间件
func JWT(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorized, "authorization header required")
			}

			// 解析 Bearer Token
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorized, "invalid authorization header format")
			}

			tokenString := parts[1]

			// 解析 Token
			token, err := jwt.ParseWithClaims(tokenString, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
				// 验证签名算法
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})

			if err != nil {
				if err == jwt.ErrTokenExpired {
					return utils.Error(c, http.StatusUnauthorized, utils.ErrTokenExpired, "token has expired")
				}
				return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidToken, "invalid token")
			}

			if !token.Valid {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidToken, "invalid token")
			}

			claims, ok := token.Claims.(*models.JWTClaims)
			if !ok {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidToken, "invalid token claims")
			}

			// 验证 Token 类型
			if claims.Type != "access" {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrInvalidToken, "invalid token type")
			}

			// 将用户信息存入上下文
			c.Set("user_id", claims.UserID)
			c.Set("employee_id", claims.EmployeeID)
			c.Set("claims", claims)

			return next(c)
		}
	}
}

// GetUserID 从上下文中获取用户 ID
func GetUserID(c echo.Context) int {
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return 0
	}
	return userID
}

// GetEmployeeID 从上下文中获取工号
func GetEmployeeID(c echo.Context) string {
	employeeID, ok := c.Get("employee_id").(string)
	if !ok {
		return ""
	}
	return employeeID
}

// AdminOnly 管理员权限中间件
func AdminOnly() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, ok := c.Get("claims").(*models.JWTClaims)
			if !ok {
				return utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorized, "unauthorized")
			}

			// 从 JWT claims 中检查角色
			if claims.Role != "admin" {
				return utils.Error(c, http.StatusForbidden, 3001, "admin access required")
			}

			return next(c)
		}
	}
}

// GenerateTokenPair 生成 Token 对
func GenerateTokenPair(user *models.User, accessSecret, refreshSecret string, accessExpireHours int) (*models.TokenResponse, error) {
	now := time.Now()

	// Access Token
	accessClaims := &models.JWTClaims{
		UserID:     user.ID,
		EmployeeID: user.EmployeeID,
		Role:       user.Role,
		Type:       "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(accessExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(accessSecret))
	if err != nil {
		return nil, err
	}

	// Refresh Token（7天有效期）
	refreshClaims := &models.JWTClaims{
		UserID:     user.ID,
		EmployeeID: user.EmployeeID,
		Role:       user.Role,
		Type:       "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        generateTokenID(),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(refreshSecret))
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    accessExpireHours * 3600,
		TokenType:    "Bearer",
		User:         user.ToUserInfo(),
	}, nil
}

// generateTokenID 生成唯一 Token ID
func generateTokenID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
