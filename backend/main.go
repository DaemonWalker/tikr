package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"totp-server/config"
	"totp-server/db"
	"totp-server/handlers"
	appmiddleware "totp-server/middleware"
	"totp-server/services"
)

func main() {
	// 初始化配置
	cfg := config.Load()

	// 初始化日志
	initLogger(cfg.LogLevel)

	// 初始化数据库
	database, err := db.Init(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	defer database.Close()

	// 运行数据库迁移
	if err := db.RunMigrations(database); err != nil {
		log.Fatal().Err(err).Msg("Failed to run migrations")
	}

	// 创建 Echo 实例
	e := echo.New()

	// 隐藏 Echo 的默认横幅
	e.HideBanner = true
	e.HidePort = true

	// 注册中间件
	registerMiddleware(e, cfg)

	// 注册路由
	registerRoutes(e, database, cfg)

	// 启动服务器（非阻塞）
	go func() {
		log.Info().Str("addr", cfg.ServerAddr).Msg("Server starting")
		if err := e.Start(cfg.ServerAddr); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Server shutting down...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited")
}

func initLogger(level string) {
	// 设置日志级别
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)

	// 使用 ConsoleWriter 输出格式化日志
	log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}).
		With().
		Timestamp().
		Logger()
}

func registerMiddleware(e *echo.Echo, cfg *config.Config) {
	// 请求日志
	e.Use(appmiddleware.Logger())

	// 错误处理
	e.Use(appmiddleware.ErrorHandler())

	// CORS
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))

	// 请求体大小限制
	e.Use(middleware.BodyLimit("2M"))

	// 限流（可选，生产环境建议开启）
	// e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(20)))
}

func registerRoutes(e *echo.Echo, database *db.DB, cfg *config.Config) {
	// 初始化服务层
	cryptoService := services.NewCryptoService(cfg.EncryptionKey)
	totpService := services.NewTOTPService(cryptoService)
	authService := services.NewAuthService(database, cfg.JWTSecret, cfg.JWTRefreshSecret)
	exportLogService := services.NewExportLogService(database)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(authService)
	// authHandler.SetDB(database.DB) // TODO: 如需额外查询可设置
	totpHandler := handlers.NewTOTPHandler(totpService, exportLogService, database)
	healthHandler := handlers.NewHealthHandler(database)
	adminHandler := handlers.NewAdminHandler(authService, database.DB)

	// 健康检查
	e.GET("/healthz", healthHandler.HealthCheck)

	// API 路由组
	api := e.Group("/api")

	// 认证路由（无需 JWT）
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)

	// 需要认证的路由
	authRequired := api.Group("")
	authRequired.Use(appmiddleware.JWT(cfg.JWTSecret))

	// 认证相关（需要登录）
	authRequired.POST("/auth/logout", authHandler.Logout)
	authRequired.GET("/auth/me", authHandler.Me)
	authRequired.PUT("/auth/password", authHandler.ChangePassword)

	// TOTP 管理
	authRequired.GET("/totp", totpHandler.List)
	authRequired.POST("/totp", totpHandler.Create)
	authRequired.GET("/totp/:id", totpHandler.Get)
	authRequired.PUT("/totp/:id", totpHandler.Update)
	authRequired.DELETE("/totp/:id", totpHandler.Delete)
	authRequired.POST("/totp/:id/code", totpHandler.GetCode)
	authRequired.GET("/totp/:id/export", totpHandler.GetExportData)

	// 管理后台路由（需要管理员权限）
	admin := authRequired.Group("/admin")
	admin.Use(appmiddleware.AdminOnly())
	admin.GET("/users", adminHandler.ListUsers)
	admin.PUT("/users/:id", adminHandler.UpdateUser)
	admin.POST("/users/:id/reset-password", adminHandler.ResetPassword)

	// 静态文件（前端构建产物）
	// e.Static("/", "dist")
	// e.GET("/*", func(c echo.Context) error {
	//     return c.File("dist/index.html")
	// })
}
