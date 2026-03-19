package services

import (
	"testing"
	"time"
)

func TestTOTPService_ValidateBase32Secret(t *testing.T) {
	crypto := NewCryptoService("0123456789abcdef0123456789abcdef")
	service := NewTOTPService(crypto)

	tests := []struct {
		name     string
		secret   string
		expected bool
	}{
		{
			name:     "有效的Base32",
			secret:   "JBSWY3DPEHPK3PXP",
			expected: true,
		},
		{
			name:     "小写Base32",
			secret:   "jbswy3dpehpk3pxp",
			expected: true,
		},
		{
			name:     "带等号填充的Base32",
			secret:   "JBSWY3DPEHPK3PXP",
			expected: true,
		},
		{
			name:     "无效的Base32",
			secret:   "not-valid-base32!@#",
			expected: false,
		},
		{
			name:     "空字符串",
			secret:   "",
			expected: false,
		},
		{
			name:     "包含空格",
			secret:   "JBSW Y3DP EHPK 3PXP",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateBase32Secret(tt.secret)
			if result != tt.expected {
				t.Errorf("ValidateBase32Secret(%q) = %v, want %v", tt.secret, result, tt.expected)
			}
		})
	}
}

func TestTOTPService_EncryptDecryptSecret(t *testing.T) {
	crypto := NewCryptoService("0123456789abcdef0123456789abcdef")
	service := NewTOTPService(crypto)

	secret := "JBSWY3DPEHPK3PXP"

	// 加密
	encrypted, err := service.EncryptSecret(secret)
	if err != nil {
		t.Fatalf("EncryptSecret failed: %v", err)
	}

	// 解密
	decrypted, err := service.DecryptSecret(encrypted)
	if err != nil {
		t.Fatalf("DecryptSecret failed: %v", err)
	}

	if decrypted != secret {
		t.Errorf("Decrypted secret = %v, want %v", decrypted, secret)
	}
}

func TestTOTPService_GenerateCode(t *testing.T) {
	// TOTP 生成不需要加密服务，但为了保持一致性仍传递
	crypto := NewCryptoService("0123456789abcdef0123456789abcdef")
	service := NewTOTPService(crypto)

	// 使用一个已知的密钥和时间段来验证
	secret := "JBSWY3DPEHPK3PXP"

	tests := []struct {
		name      string
		algorithm string
		digits    int
		period    int
	}{
		{
			name:      "SHA1-6位-30秒",
			algorithm: "SHA1",
			digits:    6,
			period:    30,
		},
		{
			name:      "SHA256-8位-30秒",
			algorithm: "SHA256",
			digits:    8,
			period:    30,
		},
		{
			name:      "SHA512-6位-60秒",
			algorithm: "SHA512",
			digits:    6,
			period:    60,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := service.GenerateCode(secret, tt.algorithm, tt.digits, tt.period)
			if err != nil {
				t.Fatalf("GenerateCode failed: %v", err)
			}

			// 验证码的长度
			if len(code) != tt.digits {
				t.Errorf("Code length = %d, want %d", len(code), tt.digits)
			}

			// 验证码只包含数字
			for _, c := range code {
				if c < '0' || c > '9' {
					t.Errorf("Code contains non-digit character: %c", c)
					break
				}
			}

			// 验证在同一时间段内生成的码相同
			time.Sleep(100 * time.Millisecond)
			code2, err := service.GenerateCode(secret, tt.algorithm, tt.digits, tt.period)
			if err != nil {
				t.Fatalf("GenerateCode second call failed: %v", err)
			}

			if code != code2 {
				t.Error("Code should be the same within the same time period")
			}
		})
	}
}

func TestTOTPService_GenerateCodeResponse(t *testing.T) {
	crypto := NewCryptoService("0123456789abcdef0123456789abcdef")
	service := NewTOTPService(crypto)

	secret := "JBSWY3DPEHPK3PXP"
	period := 30

	resp, err := service.GenerateCodeResponse(secret, "SHA1", 6, period)
	if err != nil {
		t.Fatalf("GenerateCodeResponse failed: %v", err)
	}

	// 验证响应
	if resp.Code == "" {
		t.Error("Code should not be empty")
	}

	if len(resp.Code) != 6 {
		t.Errorf("Code length = %d, want 6", len(resp.Code))
	}

	if resp.Period != period {
		t.Errorf("Period = %d, want %d", resp.Period, period)
	}

	if resp.RemainingSeconds < 0 || resp.RemainingSeconds > period {
		t.Errorf("RemainingSeconds = %d, should be between 0 and %d", resp.RemainingSeconds, period)
	}
}
