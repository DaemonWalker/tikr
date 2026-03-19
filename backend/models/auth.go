package models

import (
	"github.com/golang-jwt/jwt/v5"
)

// RegisterRequest 注册请求
type RegisterRequest struct {
	EmployeeID string `json:"employee_id" validate:"required,numeric,len=6"`
	Password   string `json:"password" validate:"required,min=8,max=128,password_complexity"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	EmployeeID string `json:"employee_id" validate:"required,numeric,len=6"`
	Password   string `json:"password" validate:"required"`
}

// RefreshRequest 刷新 Token 请求
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=128,password_complexity,nefield=OldPassword"`
}

// TokenResponse Token 响应
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"`
	TokenType    string    `json:"token_type"`
	User         *UserInfo `json:"user"`
}

// JWTClaims JWT 自定义声明
type JWTClaims struct {
	UserID     int    `json:"sub"`
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"` // "user" 或 "admin"
	Type       string `json:"type"` // "access" 或 "refresh"
	jwt.RegisteredClaims
}

// LoginLog 登录日志
type LoginLog struct {
	ID         int     `db:"id" json:"id"`
	UserID     *int    `db:"user_id" json:"user_id,omitempty"`
	EmployeeID string  `db:"employee_id" json:"employee_id"`
	IPAddress  *string `db:"ip_address" json:"ip_address,omitempty"`
	UserAgent  *string `db:"user_agent" json:"user_agent,omitempty"`
	Success    bool    `db:"success" json:"success"`
	FailReason *string `db:"fail_reason" json:"fail_reason,omitempty"`
	CreatedAt  string  `db:"created_at" json:"created_at"`
}
