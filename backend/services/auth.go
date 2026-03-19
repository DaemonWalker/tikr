package services

import (
	"database/sql"
	"errors"
	"fmt"
	"net"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"totp-server/db"
	"totp-server/middleware"
	"totp-server/models"
)

// AuthService 认证服务
type AuthService struct {
	db               *db.DB
	jwtSecret        string
	jwtRefreshSecret string
}

// NewAuthService 创建认证服务
func NewAuthService(database *db.DB, jwtSecret, jwtRefreshSecret string) *AuthService {
	return &AuthService{
		db:               database,
		jwtSecret:        jwtSecret,
		jwtRefreshSecret: jwtRefreshSecret,
	}
}

// Register 用户注册
func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, error) {
	// 检查工号是否已存在
	var exists bool
	err := s.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM users WHERE employee_id = $1)",
		req.EmployeeID,
	).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if exists {
		return nil, errors.New("employee_id already exists")
	}

	// 密码哈希
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建用户
	var user models.User
	err = s.db.QueryRowx(
		`INSERT INTO users (employee_id, password_hash, sso_provider, is_active) 
		 VALUES ($1, $2, 'local', true) 
		 RETURNING id, employee_id, sso_provider, is_active, created_at`,
		req.EmployeeID, string(hash),
	).StructScan(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

// Login 用户登录
func (s *AuthService) Login(req *models.LoginRequest, ip, userAgent string) (*models.TokenResponse, error) {
	// 查询用户
	var user models.User
	err := s.db.QueryRowx(
		"SELECT id, employee_id, password_hash, is_active, sso_provider FROM users WHERE employee_id = $1",
		req.EmployeeID,
	).StructScan(&user)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.logLogin(nil, req.EmployeeID, ip, userAgent, false, "user not found")
			return nil, errors.New("invalid employee_id or password")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 检查账户状态
	if !user.IsActive {
		s.logLogin(&user.ID, req.EmployeeID, ip, userAgent, false, "account disabled")
		return nil, errors.New("account is disabled")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		s.logLogin(&user.ID, req.EmployeeID, ip, userAgent, false, "invalid password")
		return nil, errors.New("invalid employee_id or password")
	}

	// 更新最后登录时间
	s.db.Exec("UPDATE users SET last_login_at = NOW() WHERE id = $1", user.ID)

	// 记录成功登录
	s.logLogin(&user.ID, req.EmployeeID, ip, userAgent, true, "")

	// 生成 Token
	tokens, err := middleware.GenerateTokenPair(&user, s.jwtSecret, s.jwtRefreshSecret, 24)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return tokens, nil
}

// Refresh 刷新 Token
func (s *AuthService) Refresh(refreshToken string) (*models.TokenResponse, error) {
	// 解析 Refresh Token
	token, err := jwt.ParseWithClaims(refreshToken, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.jwtRefreshSecret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("refresh token has expired")
		}
		return nil, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(*models.JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	if claims.Type != "refresh" {
		return nil, errors.New("invalid token type")
	}

	// 查询用户
	var user models.User
	err = s.db.QueryRowx(
		"SELECT id, employee_id, is_active FROM users WHERE id = $1",
		claims.UserID,
	).StructScan(&user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	if !user.IsActive {
		return nil, errors.New("account is disabled")
	}

	// 生成新的 Token 对
	tokens, err := middleware.GenerateTokenPair(&user, s.jwtSecret, s.jwtRefreshSecret, 24)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return tokens, nil
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(userID int, oldPassword, newPassword string) error {
	// 查询用户当前密码
	var passwordHash string
	err := s.db.QueryRow(
		"SELECT password_hash FROM users WHERE id = $1",
		userID,
	).Scan(&passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(oldPassword)); err != nil {
		return errors.New("old password is incorrect")
	}

	// 生成新密码哈希
	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), 12)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 更新密码
	_, err = s.db.Exec(
		"UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2",
		string(newHash), userID,
	)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// ResetPassword 管理员重置密码（重置为工号）
func (s *AuthService) ResetPassword(adminID, targetUserID int) error {
	// 检查是否操作自己
	if adminID == targetUserID {
		return errors.New("cannot reset your own password")
	}

	// 查询目标用户
	var user models.User
	err := s.db.QueryRowx(
		"SELECT id, employee_id, sso_provider, is_active FROM users WHERE id = $1",
		targetUserID,
	).StructScan(&user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 检查是否为本地用户
	if !user.IsLocalUser() {
		return errors.New("cannot reset password for SSO user")
	}

	// 生成新密码哈希（密码为工号）
	newHash, err := bcrypt.GenerateFromPassword([]byte(user.EmployeeID), 12)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 更新密码
	_, err = s.db.Exec(
		"UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2",
		string(newHash), targetUserID,
	)
	if err != nil {
		return fmt.Errorf("failed to reset password: %w", err)
	}

	// 撤销该用户的所有 Refresh Token
	s.db.Exec("DELETE FROM refresh_tokens WHERE user_id = $1", targetUserID)

	return nil
}

// GetUserByID 根据 ID 获取用户
func (s *AuthService) GetUserByID(userID int) (*models.User, error) {
	var user models.User
	err := s.db.QueryRowx(
		`SELECT id, employee_id, sso_provider, role, is_active, 
		        last_login_at, created_at, updated_at 
		 FROM users WHERE id = $1`,
		userID,
	).StructScan(&user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// logLogin 记录登录日志
func (s *AuthService) logLogin(userID *int, employeeID, ip, userAgent string, success bool, failReason string) {
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	var uaPtr *string
	if userAgent != "" {
		uaPtr = &userAgent
	}
	var reasonPtr *string
	if failReason != "" {
		reasonPtr = &failReason
	}

	_, _ = s.db.Exec(
		`INSERT INTO login_logs (user_id, employee_id, ip_address, user_agent, success, fail_reason) 
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		userID, employeeID, ipPtr, uaPtr, success, reasonPtr,
	)
}

// parseIP 解析 IP 地址
func parseIP(ip string) net.IP {
	return net.ParseIP(ip)
}
