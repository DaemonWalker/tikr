package services

import (
	"testing"
)

func TestCryptoService_EncryptDecrypt(t *testing.T) {
	// 32字节的测试密钥（必须精确32字节）
	key := "0123456789abcdef0123456789abcdef"
	service := NewCryptoService(key)

	tests := []struct {
		name      string
		plaintext string
	}{
		{
			name:      "普通字符串",
			plaintext: "JBSWY3DPEHPK3PXP",
		},
		{
			name:      "空字符串",
			plaintext: "",
		},
		{
			name:      "长字符串",
			plaintext: "this-is-a-very-long-secret-key-that-needs-to-be-encrypted-properly",
		},
		{
			name:      "特殊字符",
			plaintext: "!@#$%^&*()_+-=[]{}|;':\",./<>?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 加密
			encrypted, err := service.Encrypt([]byte(tt.plaintext))
			if err != nil {
				t.Fatalf("Encrypt failed: %v", err)
			}

			// 验证加密结果不为空且不同于原文
			if encrypted == "" {
				t.Error("Encrypted text should not be empty")
			}
			if encrypted == tt.plaintext {
				t.Error("Encrypted text should be different from plaintext")
			}

			// 解密
			decrypted, err := service.Decrypt(encrypted)
			if err != nil {
				t.Fatalf("Decrypt failed: %v", err)
			}

			// 验证解密结果与原文相同
			if string(decrypted) != tt.plaintext {
				t.Errorf("Decrypted text = %v, want %v", string(decrypted), tt.plaintext)
			}
		})
	}
}

func TestCryptoService_DecryptWithWrongKey(t *testing.T) {
	key1 := "0123456789abcdef0123456789abcdef"
	key2 := "fedcba9876543210fedcba9876543210"
	service1 := NewCryptoService(key1)
	service2 := NewCryptoService(key2)

	plaintext := "JBSWY3DPEHPK3PXP"
	
	// 使用 key1 加密
	encrypted, err := service1.Encrypt([]byte(plaintext))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	// 使用 key2 解密应该失败
	_, err = service2.Decrypt(encrypted)
	if err == nil {
		t.Error("Decrypt with wrong key should fail")
	}
}

func TestCryptoService_DecryptInvalidData(t *testing.T) {
	key := "0123456789abcdef0123456789abcdef"
	service := NewCryptoService(key)

	tests := []struct {
		name string
		data string
	}{
		{
			name: "无效base64",
			data: "!!!invalid-base64!!!",
		},
		{
			name: "太短的数据",
			data: "c2hvcnQ=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Decrypt(tt.data)
			if err == nil {
				t.Error("Decrypt should fail with invalid data")
			}
		})
	}
}
