package config

import (
	"os"
	"strings"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
)

// Config 应用配置
type Config struct {
	// 服务器配置
	ServerAddr string `envconfig:"SERVER_ADDR" default:":8080"`
	LogLevel   string `envconfig:"LOG_LEVEL" default:"info"`

	// 数据库配置
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`

	// JWT 配置
	JWTSecret        string `envconfig:"JWT_SECRET" required:"true"`
	JWTRefreshSecret string `envconfig:"JWT_REFRESH_SECRET" required:"true"`
	JWTExpireHours   int    `envconfig:"JWT_EXPIRE_HOURS" default:"24"`

	// 加密配置
	EncryptionKey string `envconfig:"TOTP_ENCRYPTION_KEY" required:"true"`

	// CORS 配置
	CORSOrigins []string `envconfig:"CORS_ORIGINS" default:"*"`
}

// Load 从环境变量加载配置
func Load() *Config {
	var cfg Config

	// 尝试从 .env 文件加载（如果存在）
	loadEnvFile()

	// 从环境变量解析
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatal().Err(err).Msg("Failed to load config from environment")
	}

	// 验证加密密钥长度
	if len(cfg.EncryptionKey) != 32 {
		log.Fatal().Msg("TOTP_ENCRYPTION_KEY must be exactly 32 bytes (256 bits)")
	}

	// 解析 CORS origins
	if len(cfg.CORSOrigins) == 1 && cfg.CORSOrigins[0] == "*" {
		cfg.CORSOrigins = []string{"*"}
	}

	return &cfg
}

// loadEnvFile 从 .env 文件加载环境变量（如果存在）
func loadEnvFile() {
	data, err := os.ReadFile(".env")
	if err != nil {
		// .env 文件不存在，忽略
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 去除可能的引号
		value = strings.Trim(value, `"'`)

		// 只设置未存在的环境变量
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	log.Info().Msg("Loaded config from .env file")
}
