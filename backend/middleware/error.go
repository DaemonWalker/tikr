package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"

	"totp-server/utils"
)

// ErrorHandler 统一错误处理中间件
func ErrorHandler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)
			if err == nil {
				return nil
			}

			// 处理 Echo 的 HTTPError
			if he, ok := err.(*echo.HTTPError); ok {
				code := he.Code
				message := "error"

				if msg, ok := he.Message.(string); ok {
					message = msg
				}

				// 记录错误日志
				if code >= 500 {
					log.Error().Err(err).Int("status", code).Str("path", c.Request().URL.Path).Msg("Server error")
				}

				return utils.Error(c, code, utils.ErrInternalServer, message)
			}

			// 其他错误
			log.Error().Err(err).Str("path", c.Request().URL.Path).Msg("Unexpected error")
			return utils.Error(c, http.StatusInternalServerError, utils.ErrInternalServer, "internal server error")
		}
	}
}
