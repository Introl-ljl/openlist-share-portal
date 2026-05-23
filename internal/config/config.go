package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	OpenListURL        string
	OpenListPublicURL  string
	DBPath             string
	Port               string
	MaxUploadSize      int64
	JWTRefreshInterval time.Duration
	SessionMaxAge      time.Duration
	DevMode            bool
}

func Load() *Config {
	cfg := &Config{
		OpenListURL:        getEnv("OPENLIST_URL", "http://localhost:5244"),
		OpenListPublicURL:  getEnv("OPENLIST_PUBLIC_URL", "http://localhost:5244"),
		DBPath:             getEnv("DB_PATH", "ext-web.db"),
		Port:               getEnv("PORT", "8080"),
		MaxUploadSize:      500 * 1024 * 1024, // 500 MB
		JWTRefreshInterval: 24 * time.Hour,
		SessionMaxAge:      24 * time.Hour,
		DevMode:            os.Getenv("DEV_MODE") == "true",
	}

	if v := os.Getenv("MAX_UPLOAD_SIZE"); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.MaxUploadSize = i
		}
	}

	if v := os.Getenv("JWT_REFRESH_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.JWTRefreshInterval = d
		}
	}

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
