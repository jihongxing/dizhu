package middleware

import (
	"log/slog"
	"net/http"

	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.Error("panic_recovered",
						"request_id", httpx.RequestIDFromContext(r.Context()),
						"panic", recovered,
						"path", r.URL.Path,
						"method", r.Method,
					)
					httpx.WriteError(w, r, apperror.Internal())
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
