package models

import (
	"time"
)

// TOTPSecret TOTP 密钥模型
type TOTPSecret struct {
	ID              int       `db:"id" json:"id"`
	UserID          int       `db:"user_id" json:"-"` // 不序列化
	Name            string    `db:"name" json:"name"`
	Description     *string   `db:"description" json:"description,omitempty"`
	Issuer          *string   `db:"issuer" json:"issuer,omitempty"`
	IconURL         *string   `db:"icon_url" json:"icon_url,omitempty"`
	SecretEncrypted []byte    `db:"secret_encrypted" json:"-"` // 不序列化
	Algorithm       string    `db:"algorithm" json:"algorithm"`
	Digits          int       `db:"digits" json:"digits"`
	Period          int       `db:"period" json:"period"`
	SortOrder       int       `db:"sort_order" json:"sort_order"`
	IsFavorite      bool      `db:"is_favorite" json:"is_favorite"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

// TOTPInfo 返回给客户端的 TOTP 信息（不包含密钥）
type TOTPInfo struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Issuer      *string   `json:"issuer,omitempty"`
	IconURL     *string   `json:"icon_url,omitempty"`
	Algorithm   string    `json:"algorithm"`
	Digits      int       `json:"digits"`
	Period      int       `json:"period"`
	SortOrder   int       `json:"sort_order"`
	IsFavorite  bool      `json:"is_favorite"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToTOTPInfo 转换为公开信息
func (t *TOTPSecret) ToTOTPInfo() *TOTPInfo {
	return &TOTPInfo{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Issuer:      t.Issuer,
		IconURL:     t.IconURL,
		Algorithm:   t.Algorithm,
		Digits:      t.Digits,
		Period:      t.Period,
		SortOrder:   t.SortOrder,
		IsFavorite:  t.IsFavorite,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

// TOTPCodeResponse TOTP 验证码响应
type TOTPCodeResponse struct {
	Code             string `json:"code"`
	RemainingSeconds int    `json:"remaining_seconds"`
	Period           int    `json:"period"`
}

// CreateTOTPRequest 创建 TOTP 请求
type CreateTOTPRequest struct {
	Secret      string  `json:"secret" validate:"required,base32"`
	Name        string  `json:"name" validate:"required,min=1,max=100"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500"`
	Issuer      *string `json:"issuer,omitempty" validate:"omitempty,max=100"`
	Algorithm   string  `json:"algorithm" validate:"omitempty,oneof=SHA1 SHA256 SHA512"`
	Digits      int     `json:"digits" validate:"omitempty,oneof=6 8"`
	Period      int     `json:"period" validate:"omitempty,min=1"`
}

// UpdateTOTPRequest 更新 TOTP 请求
type UpdateTOTPRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500"`
	Issuer      *string `json:"issuer,omitempty" validate:"omitempty,max=100"`
	IconURL     *string `json:"icon_url,omitempty" validate:"omitempty,max=500"`
	IsFavorite  *bool   `json:"is_favorite,omitempty"`
	SortOrder   *int    `json:"sort_order,omitempty"`
}
