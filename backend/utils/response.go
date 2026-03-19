package utils

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithStatus 带状态码的成功响应
func SuccessWithStatus(c echo.Context, status int, data interface{}) error {
	return c.JSON(status, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Error 错误响应
func Error(c echo.Context, status int, code int, message string) error {
	return c.JSON(status, Response{
		Code:    code,
		Message: message,
	})
}

// ErrorWithData 带数据的错误响应
func ErrorWithData(c echo.Context, status int, code int, message string, data interface{}) error {
	return c.JSON(status, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

// ValidationError 参数验证错误响应
func ValidationError(c echo.Context, errors interface{}) error {
	return c.JSON(http.StatusBadRequest, Response{
		Code:    400001,
		Message: "validation failed",
		Data:    errors,
	})
}

// Common error codes
const (
	// 通用错误 1xxxxx
	ErrInternalServer     = 100001
	ErrInvalidRequest     = 100002
	ErrUnauthorized       = 100003
	ErrForbidden          = 100004
	ErrNotFound           = 100005
	ErrMethodNotAllowed   = 100006
	ErrTooManyRequests    = 100007

	// 认证错误 11xxxx
	ErrInvalidCredentials    = 110001
	ErrAccountDisabled       = 110002
	ErrInvalidToken          = 110003
	ErrTokenExpired          = 110004
	ErrInvalidRefreshToken   = 110005
	ErrRefreshTokenExpired   = 110006
	ErrInvalidEmployeeID     = 110007
	ErrEmployeeIDExists      = 110008
	ErrInvalidPasswordFormat = 110009

	// TOTP 错误 12xxxx
	ErrTOTPNotFound      = 120001
	ErrTOTPAccessDenied  = 120002
	ErrInvalidSecret     = 120003
	ErrDecryptionFailed  = 120004
	ErrCodeGeneration    = 120005
)
