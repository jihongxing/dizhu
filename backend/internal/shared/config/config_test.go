package config

import (
	"strings"
	"testing"
)

func TestValidateRuntimeAllowsLocalWithoutProductionSettings(t *testing.T) {
	cfg := Config{Env: "local", ExposeSystemInfo: true}

	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("expected local config to pass, got %v", err)
	}
}

func TestValidateRuntimeRequiresStrictEnvironmentSettings(t *testing.T) {
	cfg := Config{Env: "staging"}

	err := cfg.ValidateRuntime()
	if err == nil {
		t.Fatal("expected staging config to fail without runtime settings")
	}

	message := err.Error()
	for _, expected := range []string{"POSTGRES_DSN", "APP_USER_TOKENS", "APP_ADMIN_TOKEN"} {
		if !strings.Contains(message, expected) {
			t.Fatalf("expected error to mention %s, got %q", expected, message)
		}
	}
}

func TestValidateRuntimeRejectsProductionSystemInfoExposure(t *testing.T) {
	cfg := Config{
		Env:              "production",
		PostgresDSN:      "postgres://user:password@db:5432/dianzhu?sslmode=require",
		UserTokens:       map[string]int64{"user-token": 101},
		AdminToken:       "admin-token",
		ExposeSystemInfo: true,
	}

	err := cfg.ValidateRuntime()
	if err == nil {
		t.Fatal("expected production config with exposed system info to fail")
	}
	if !strings.Contains(err.Error(), "APP_EXPOSE_SYSTEM_INFO=false") {
		t.Fatalf("expected system info setting in error, got %q", err.Error())
	}
}

func TestValidateRuntimeRequiresExplicitAllowedOrigins(t *testing.T) {
	cfg := Config{
		Env:              "production",
		PostgresDSN:      "postgres://user:password@db:5432/dianzhu?sslmode=require",
		UserTokens:       map[string]int64{"user-token": 101},
		AdminToken:       "admin-token",
		ExposeSystemInfo: false,
		// AllowedOriginsExplicit left false: production must not fall back to localhost CORS.
	}

	err := cfg.ValidateRuntime()
	if err == nil {
		t.Fatal("expected production config without explicit allowed origins to fail")
	}
	if !strings.Contains(err.Error(), "APP_ALLOWED_ORIGINS") {
		t.Fatalf("expected error to mention APP_ALLOWED_ORIGINS, got %q", err.Error())
	}
}

func TestValidateRuntimeAllowsCompleteProductionConfig(t *testing.T) {
	cfg := Config{
		Env:                    "production",
		PostgresDSN:            "postgres://user:password@db:5432/dianzhu?sslmode=require",
		UserTokens:             map[string]int64{"user-token": 101},
		AdminToken:             "admin-token",
		ExposeSystemInfo:       false,
		AllowedOriginsExplicit: true,
	}

	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("expected complete production config to pass, got %v", err)
	}
}
