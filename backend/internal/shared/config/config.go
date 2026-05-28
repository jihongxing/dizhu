package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Name            string
	Version         string
	Env             string
	Port            string
	LogLevel        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AllowedOrigins  []string
	PostgresDSN     string
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
}

func Load() Config {
	return Config{
		Name:            getEnv("APP_NAME", "dianzhu-api"),
		Version:         getEnv("APP_VERSION", "0.1.0"),
		Env:             getEnv("APP_ENV", "local"),
		Port:            getEnv("APP_PORT", "8080"),
		LogLevel:        strings.ToUpper(getEnv("APP_LOG_LEVEL", "INFO")),
		ReadTimeout:     getDurationEnv("APP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:    getDurationEnv("APP_WRITE_TIMEOUT", 10*time.Second),
		ShutdownTimeout: getDurationEnv("APP_SHUTDOWN_TIMEOUT", 10*time.Second),
		AllowedOrigins: getListEnv("APP_ALLOWED_ORIGINS", []string{
			"http://127.0.0.1:5173",
			"http://localhost:5173",
			"http://127.0.0.1:5174",
			"http://localhost:5174",
			"http://127.0.0.1:4174",
			"http://localhost:4174",
			"null",
		}),
		PostgresDSN:   strings.TrimSpace(os.Getenv("POSTGRES_DSN")),
		RedisAddr:     strings.TrimSpace(os.Getenv("REDIS_ADDR")),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getIntEnv("REDIS_DB", 0),
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getIntEnv(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getListEnv(key string, fallback []string) []string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		return fallback
	}

	return result
}
