package utils

import (
	"encoding/base32"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validate 全局验证器实例
var Validate *validator.Validate

func init() {
	Validate = validator.New()

	// 注册自定义验证器
	Validate.RegisterValidation("password_complexity", passwordComplexityValidator)
	Validate.RegisterValidation("base32", base32Validator)
	Validate.RegisterValidation("employee_id", employeeIDValidator)
}

// passwordComplexityValidator 密码复杂度验证
// 要求：至少8位，包含字母和数字
func passwordComplexityValidator(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	hasLetter := regexp.MustCompile(`[a-zA-Z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)

	return hasLetter && hasNumber
}

// base32Validator Base32 编码验证
func base32Validator(fl validator.FieldLevel) bool {
	str := fl.Field().String()
	
	// 空字符串不通过
	if str == "" {
		return false
	}
	
	str = strings.ToUpper(str)

	// 尝试解码
	_, err := base32.StdEncoding.DecodeString(str)
	return err == nil
}

// employeeIDValidator 工号验证（6位数字）
func employeeIDValidator(fl validator.FieldLevel) bool {
	id := fl.Field().String()
	matched, _ := regexp.MatchString(`^\d{6}$`, id)
	return matched
}

// FormatValidationErrors 格式化验证错误
func FormatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := e.Field()
			tag := e.Tag()

			switch tag {
			case "required":
				errors[field] = field + " is required"
			case "min":
				errors[field] = field + " is too short"
			case "max":
				errors[field] = field + " is too long"
			case "len":
				errors[field] = field + " must be exactly " + e.Param() + " characters"
			case "numeric":
				errors[field] = field + " must be numeric"
			case "password_complexity":
				errors[field] = field + " must be at least 8 characters and contain both letters and numbers"
			case "base32":
				errors[field] = field + " must be a valid base32 string"
			case "oneof":
				errors[field] = field + " must be one of: " + e.Param()
			case "nefield":
				errors[field] = field + " cannot be the same as " + e.Param()
			default:
				errors[field] = field + " is invalid"
			}
		}
	}

	return errors
}
