package middleware

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"totp-server/models"
)

func TestGenerateTokenPair(t *testing.T) {
	accessSecret := "access-secret-key-at-least-32-characters!"
	refreshSecret := "refresh-secret-key-at-least-32-characters"

	user := &models.User{
		ID:         1,
		EmployeeID: "123456",
		Role:       "user",
	}

	tokens, err := GenerateTokenPair(user, accessSecret, refreshSecret, 24)
	if err != nil {
		t.Fatalf("GenerateTokenPair failed: %v", err)
	}

	// 验证返回的 Token
	if tokens.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if tokens.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}
	if tokens.TokenType != "Bearer" {
		t.Errorf("TokenType = %v, want Bearer", tokens.TokenType)
	}
	if tokens.ExpiresIn != 24*3600 {
		t.Errorf("ExpiresIn = %v, want %v", tokens.ExpiresIn, 24*3600)
	}
	if tokens.User == nil {
		t.Error("User should not be nil")
	}
	if tokens.User.EmployeeID != user.EmployeeID {
		t.Errorf("User.EmployeeID = %v, want %v", tokens.User.EmployeeID, user.EmployeeID)
	}

	// 验证 Access Token
	t.Run("ValidateAccessToken", func(t *testing.T) {
		token, err := jwt.ParseWithClaims(tokens.AccessToken, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(accessSecret), nil
		})
		if err != nil {
			t.Fatalf("Parse access token failed: %v", err)
		}

		if !token.Valid {
			t.Error("Access token should be valid")
		}

		claims, ok := token.Claims.(*models.JWTClaims)
		if !ok {
			t.Fatal("Claims type mismatch")
		}

		if claims.UserID != user.ID {
			t.Errorf("UserID = %v, want %v", claims.UserID, user.ID)
		}
		if claims.EmployeeID != user.EmployeeID {
			t.Errorf("EmployeeID = %v, want %v", claims.EmployeeID, user.EmployeeID)
		}
		if claims.Role != user.Role {
			t.Errorf("Role = %v, want %v", claims.Role, user.Role)
		}
		if claims.Type != "access" {
			t.Errorf("Type = %v, want access", claims.Type)
		}
	})

	// 验证 Refresh Token
	t.Run("ValidateRefreshToken", func(t *testing.T) {
		token, err := jwt.ParseWithClaims(tokens.RefreshToken, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(refreshSecret), nil
		})
		if err != nil {
			t.Fatalf("Parse refresh token failed: %v", err)
		}

		if !token.Valid {
			t.Error("Refresh token should be valid")
		}

		claims, ok := token.Claims.(*models.JWTClaims)
		if !ok {
			t.Fatal("Claims type mismatch")
		}

		if claims.Type != "refresh" {
			t.Errorf("Type = %v, want refresh", claims.Type)
		}
		if claims.ID == "" {
			t.Error("Refresh token should have jti")
		}
	})
}

func TestGenerateTokenPairExpiration(t *testing.T) {
	accessSecret := "access-secret-key-at-least-32-characters!"
	refreshSecret := "refresh-secret-key-at-least-32-characters"

	user := &models.User{
		ID:         1,
		EmployeeID: "123456",
		Role:       "user",
	}

	// 生成1小时有效期的token
	tokens, err := GenerateTokenPair(user, accessSecret, refreshSecret, 1)
	if err != nil {
		t.Fatalf("GenerateTokenPair failed: %v", err)
	}

	// 验证过期时间
	token, _ := jwt.ParseWithClaims(tokens.AccessToken, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(accessSecret), nil
	})
	claims := token.Claims.(*models.JWTClaims)

	// 验证过期时间大约在1小时后
	expectedExp := time.Now().Add(time.Hour)
	exp := claims.ExpiresAt.Time
		diff := exp.Sub(expectedExp)
	if diff < -time.Minute || diff > time.Minute {
		t.Errorf("Expiration time diff too large: %v", diff)
	}
}

func TestJWTClaims(t *testing.T) {
	claims := &models.JWTClaims{
		UserID:     1,
		EmployeeID: "123456",
		Role:       "admin",
		Type:       "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("test-secret-key-at-least-32-characters"))
	if err != nil {
		t.Fatalf("Sign token failed: %v", err)
	}

	// 解析并验证
	parsedToken, err := jwt.ParseWithClaims(tokenString, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-secret-key-at-least-32-characters"), nil
	})
	if err != nil {
		t.Fatalf("Parse token failed: %v", err)
	}

	parsedClaims, ok := parsedToken.Claims.(*models.JWTClaims)
	if !ok {
		t.Fatal("Claims type mismatch")
	}

	if parsedClaims.UserID != claims.UserID {
		t.Errorf("UserID = %v, want %v", parsedClaims.UserID, claims.UserID)
	}
	if parsedClaims.EmployeeID != claims.EmployeeID {
		t.Errorf("EmployeeID = %v, want %v", parsedClaims.EmployeeID, claims.EmployeeID)
	}
	if parsedClaims.Role != claims.Role {
		t.Errorf("Role = %v, want %v", parsedClaims.Role, claims.Role)
	}
	if parsedClaims.Type != claims.Type {
		t.Errorf("Type = %v, want %v", parsedClaims.Type, claims.Type)
	}
}
