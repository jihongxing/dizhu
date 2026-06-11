package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/httpx"
)

func Auth(cfg config.Config) Middleware {
	strict := config.IsStrictEnv(cfg.Env)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strict {
				r.Header.Del("X-User-ID")
			}

			token := bearerToken(r)
			if token != "" {
				if userID, ok := cfg.UserTokens[token]; ok {
					next.ServeHTTP(w, r.WithContext(httpx.WithCurrentUserID(r.Context(), userID)))
					return
				}
				if strict && requiresUserAuth(r) {
					httpx.WriteError(w, r, apperror.Unauthorized("USER_AUTH_INVALID", "user authorization is invalid"))
					return
				}
			}

			if strict && requiresUserAuth(r) {
				httpx.WriteError(w, r, apperror.Unauthorized("USER_AUTH_REQUIRED", "user authorization is required"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func requiresUserAuth(r *http.Request) bool {
	path := r.URL.Path
	method := r.Method

	if strings.HasPrefix(path, "/api/v1/profile/me") {
		return true
	}

	if path == "/api/v1/evidence" && method == http.MethodPost {
		return true
	}

	if strings.HasPrefix(path, "/api/v1/food-shops/") && strings.HasSuffix(path, "/status-logs") && method == http.MethodPost {
		return true
	}

	return false
}

func hasBearerToken(r *http.Request, expected string) bool {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return false
	}
	actual := bearerToken(r)
	if actual == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
}

func bearerToken(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if value == "" {
		return ""
	}
	prefix := "Bearer "
	if len(value) < len(prefix) || !strings.EqualFold(value[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(value[len(prefix):])
}
