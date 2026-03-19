package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// Logger 请求日志中间件
func Logger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// 获取请求信息
			req := c.Request()
			method := req.Method
			path := req.URL.Path
			query := req.URL.RawQuery
			ip := c.RealIP()
			userAgent := req.UserAgent()

			if query != "" {
				path = path + "?" + query
			}

			// 执行请求
			err := next(c)

			// 计算耗时
			latency := time.Since(start)
			status := c.Response().Status

			// 构建日志
			logger := log.Info()
			if status >= 500 {
				logger = log.Error()
			} else if status >= 400 {
				logger = log.Warn()
			}

			logger.
				Str("method", method).
				Str("path", path).
				Int("status", status).
				Dur("latency", latency).
				Str("ip", ip).
				Str("user_agent", userAgent).
				Msg("HTTP request")

			return err
		}
	}
}
