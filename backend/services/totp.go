package services

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"fmt"
	"hash"
	"net/url"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"totp-server/models"
)

// TOTPService TOTP 服务
type TOTPService struct {
	crypto *CryptoService
}

// NewTOTPService 创建 TOTP 服务
func NewTOTPService(crypto *CryptoService) *TOTPService {
	return &TOTPService{
		crypto: crypto,
	}
}

// EncryptSecret 加密 TOTP 密钥
func (s *TOTPService) EncryptSecret(secret string) (string, error) {
	return s.crypto.Encrypt([]byte(secret))
}

// DecryptSecret 解密 TOTP 密钥
func (s *TOTPService) DecryptSecret(encrypted string) (string, error) {
	plaintext, err := s.crypto.Decrypt(encrypted)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// GenerateCode 生成 TOTP 验证码
func (s *TOTPService) GenerateCode(secret string, algorithm string, digits, period int) (string, error) {
	// 获取算法
	var algo otp.Algorithm
	switch algorithm {
	case "SHA256":
		algo = otp.AlgorithmSHA256
	case "SHA512":
		algo = otp.AlgorithmSHA512
	default:
		algo = otp.AlgorithmSHA1
	}

	// 获取位数
	var d otp.Digits
	if digits == 8 {
		d = otp.DigitsEight
	} else {
		d = otp.DigitsSix
	}

	// 生成验证码
	code, err := totp.GenerateCodeCustom(
		secret,
		time.Now().UTC(),
		totp.ValidateOpts{
			Period:    uint(period),
			Skew:      1,
			Digits:    d,
			Algorithm: algo,
		},
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate code: %w", err)
	}

	return code, nil
}

// GenerateCodeResponse 生成验证码响应（包含剩余时间）
func (s *TOTPService) GenerateCodeResponse(secret string, algorithm string, digits, period int) (*models.TOTPCodeResponse, error) {
	code, err := s.GenerateCode(secret, algorithm, digits, period)
	if err != nil {
		return nil, err
	}

	// 计算剩余时间
	now := time.Now().Unix()
	elapsed := int(now) % period
	remaining := period - elapsed

	return &models.TOTPCodeResponse{
		Code:             code,
		RemainingSeconds: remaining,
		Period:           period,
	}, nil
}

// ValidateBase32Secret 验证 Base32 密钥格式
func (s *TOTPService) ValidateBase32Secret(secret string) bool {
	if secret == "" {
		return false
	}
	// 转大写（Base32 不区分大小写）
	secret = strings.ToUpper(secret)
	// 尝试解码
	_, err := base32.StdEncoding.DecodeString(secret)
	return err == nil
}

// GetHashFunction 获取哈希函数
func (s *TOTPService) GetHashFunction(algorithm string) (hash.Hash, error) {
	switch algorithm {
	case "SHA256":
		return sha256.New(), nil
	case "SHA512":
		return sha512.New(), nil
	case "SHA1":
		return sha1.New(), nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}
}

// GenerateTOTPUri 生成TOTP URI (otpauth://)
func (s *TOTPService) GenerateTOTPUri(secret, account, issuer, algorithm string, digits, period int) string {
	// 构建标签：issuer:account
	label := url.QueryEscape(account)
	if issuer != "" {
		label = url.QueryEscape(issuer) + ":" + url.QueryEscape(account)
	}

	// 构建URI
	uri := fmt.Sprintf("otpauth://totp/%s?secret=%s&algorithm=%s&digits=%d&period=%d",
		label,
		secret,
		algorithm,
		digits,
		period,
	)

	if issuer != "" {
		uri += "&issuer=" + url.QueryEscape(issuer)
	}

	return uri
}
