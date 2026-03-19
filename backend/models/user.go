package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID           int       `db:"id" json:"id"`
	EmployeeID   string    `db:"employee_id" json:"employee_id"`
	PasswordHash string    `db:"password_hash" json:"-"` // 不序列化到 JSON
	Role         string    `db:"role" json:"role"`
	SSOProvider  string    `db:"sso_provider" json:"sso_provider"`
	SSOID        *string   `db:"sso_id" json:"sso_id,omitempty"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	LastLoginAt  *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// UserInfo 返回给客户端的用户信息（不包含敏感字段）
type UserInfo struct {
	ID          int       `json:"id"`
	EmployeeID  string    `json:"employee_id"`
	SSOProvider string    `json:"sso_provider"`
	IsActive    bool      `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// ToUserInfo 转换为公开信息
func (u *User) ToUserInfo() *UserInfo {
	return &UserInfo{
		ID:          u.ID,
		EmployeeID:  u.EmployeeID,
		SSOProvider: u.SSOProvider,
		IsActive:    u.IsActive,
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
	}
}

// IsAdmin 检查是否为管理员
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

// IsLocalUser 检查是否为本地用户（非 SSO）
func (u *User) IsLocalUser() bool {
	return u.SSOProvider == "local"
}
