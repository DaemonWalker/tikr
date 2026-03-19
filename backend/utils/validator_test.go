package utils

import (
	"testing"
)

func TestPasswordComplexityValidator(t *testing.T) {
	tests := []struct {
		name     string
		password string
		expected bool
	}{
		{
			name:     "有效密码-字母数字混合",
			password: "Password123",
			expected: true,
		},
		{
			name:     "有效密码-特殊字符",
			password: "MyP@ssw0rd",
			expected: true,
		},
		{
			name:     "太短",
			password: "Pass1",
			expected: false,
		},
		{
			name:     "只有字母",
			password: "PasswordOnly",
			expected: false,
		},
		{
			name:     "只有数字",
			password: "12345678",
			expected: false,
		},
		{
			name:     "空密码",
			password: "",
			expected: false,
		},
		{
			name:     "刚好8位",
			password: "Pass1234",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建验证器
			err := Validate.Var(tt.password, "password_complexity")
			result := err == nil

			if result != tt.expected {
				t.Errorf("password complexity validation for %q = %v, want %v", tt.password, result, tt.expected)
			}
		})
	}
}

func TestBase32Validator(t *testing.T) {
	tests := []struct {
		name     string
		secret   string
		expected bool
	}{
		{
			name:     "有效Base32",
			secret:   "JBSWY3DPEHPK3PXP",
			expected: true,
		},
		{
			name:     "小写Base32",
			secret:   "jbswy3dpehpk3pxp",
			expected: true,
		},
		{
			name:     "无效字符",
			secret:   "not-valid!@#",
			expected: false,
		},
		{
			name:     "空字符串",
			secret:   "",
			expected: false, // 空字符串不应该通过验证
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate.Var(tt.secret, "base32")
			result := err == nil

			if result != tt.expected {
				t.Errorf("base32 validation for %q = %v, want %v", tt.secret, result, tt.expected)
			}
		})
	}
}

func TestEmployeeIDValidator(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		expected bool
	}{
		{
			name:     "有效工号",
			id:       "123456",
			expected: true,
		},
		{
			name:     "前导零",
			id:       "000001",
			expected: true,
		},
		{
			name:     "太短",
			id:       "12345",
			expected: false,
		},
		{
			name:     "太长",
			id:       "1234567",
			expected: false,
		},
		{
			name:     "包含字母",
			id:       "12345a",
			expected: false,
		},
		{
			name:     "包含特殊字符",
			id:       "123-56",
			expected: false,
		},
		{
			name:     "空字符串",
			id:       "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate.Var(tt.id, "employee_id")
			result := err == nil

			if result != tt.expected {
				t.Errorf("employee_id validation for %q = %v, want %v", tt.id, result, tt.expected)
			}
		})
	}
}

func TestFormatValidationErrors(t *testing.T) {
	tests := []struct {
		name         string
		input        interface{}
		expectedErr  bool
		expectedKeys []string
	}{
		{
			name: "有效数据",
			input: struct {
				EmployeeID string `validate:"employee_id"`
				Password   string `validate:"password_complexity"`
			}{
				EmployeeID: "123456",
				Password:   "Password123",
			},
			expectedErr:  false,
			expectedKeys: nil,
		},
		{
			name: "多个字段错误",
			input: struct {
				EmployeeID string `validate:"employee_id"`
				Password   string `validate:"password_complexity"`
			}{
				EmployeeID: "123",
				Password:   "123",
			},
			expectedErr:  true,
			expectedKeys: []string{"EmployeeID", "Password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate.Struct(tt.input)
			errors := FormatValidationErrors(err)

			hasErrors := len(errors) > 0
			if hasErrors != tt.expectedErr {
				t.Errorf("expected error = %v, got %v", tt.expectedErr, hasErrors)
			}

			if tt.expectedKeys != nil {
				for _, key := range tt.expectedKeys {
					if _, ok := errors[key]; !ok {
						t.Errorf("expected error key %s not found", key)
					}
				}
			}
		})
	}
}
