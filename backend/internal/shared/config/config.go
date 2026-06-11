package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Name             string
	Version          string
	Env              string
	Port             string
	LogLevel         string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	ShutdownTimeout  time.Duration
	AllowedOrigins   []string
	// AllowedOriginsExplicit is true when APP_ALLOWED_ORIGINS was set, as
	// opposed to falling back to the localhost defaults. Strict environments
	// must set it explicitly so production never silently runs on localhost CORS.
	AllowedOriginsExplicit bool
	MaxBodyBytes           int64
	PostgresDSN            string
	RedisAddr              string
	RedisPassword          string
	RedisDB                int
	UserTokens             map[string]int64
	AdminToken             string
	ExposeSystemInfo       bool
}

func Load() Config {
	env := getEnv("APP_ENV", "local")
	return Config{
		Name:            getEnv("APP_NAME", "dianzhu-api"),
		Version:         getEnv("APP_VERSION", "0.1.0"),
		Env:             env,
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
		AllowedOriginsExplicit: strings.TrimSpace(os.Getenv("APP_ALLOWED_ORIGINS")) != "",
		MaxBodyBytes:           getInt64Env("APP_MAX_BODY_BYTES", 1<<20),
		PostgresDSN:            strings.TrimSpace(os.Getenv("POSTGRES_DSN")),
		RedisAddr:              strings.TrimSpace(os.Getenv("REDIS_ADDR")),
		RedisPassword:          os.Getenv("REDIS_PASSWORD"),
		RedisDB:                getIntEnv("REDIS_DB", 0),
		UserTokens:             getUserTokenEnv("APP_USER_TOKENS"),
		AdminToken:             strings.TrimSpace(os.Getenv("APP_ADMIN_TOKEN")),
		ExposeSystemInfo:       getBoolEnv("APP_EXPOSE_SYSTEM_INFO", !IsStrictEnv(env)),
	}
}

func IsStrictEnv(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "", "local", "dev", "development", "test":
		return false
	default:
		return true
	}
}

func (cfg Config) ValidateRuntime() error {
	if !IsStrictEnv(cfg.Env) {
		return nil
	}

	missing := make([]string, 0, 4)
	if strings.TrimSpace(cfg.PostgresDSN) == "" {
		missing = append(missing, "POSTGRES_DSN")
	}
	if len(cfg.UserTokens) == 0 {
		missing = append(missing, "APP_USER_TOKENS")
	}
	if strings.TrimSpace(cfg.AdminToken) == "" {
		missing = append(missing, "APP_ADMIN_TOKEN")
	}
	if !cfg.AllowedOriginsExplicit {
		missing = append(missing, "APP_ALLOWED_ORIGINS")
	}
	if cfg.ExposeSystemInfo {
		missing = append(missing, "APP_EXPOSE_SYSTEM_INFO=false")
	}
	if len(missing) > 0 {
		return fmt.Errorf("strict environment %q is missing required runtime settings: %s", cfg.Env, strings.Join(missing, ", "))
	}

	return nil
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

func getInt64Env(key string, fallback int64) int64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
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

func getBoolEnv(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func getUserTokenEnv(key string) map[string]int64 {
	value := strings.TrimSpace(os.Getenv(key))
	result := map[string]int64{}
	if value == "" {
		return result
	}
	for _, part := range strings.Split(value, ",") {
		pair := strings.SplitN(strings.TrimSpace(part), ":", 2)
		if len(pair) != 2 {
			continue
		}
		token := strings.TrimSpace(pair[0])
		userID, err := strconv.ParseInt(strings.TrimSpace(pair[1]), 10, 64)
		if token == "" || err != nil || userID <= 0 {
			continue
		}
		result[token] = userID
	}
	return result
}
