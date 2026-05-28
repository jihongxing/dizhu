package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"dianzhu/backend/internal/shared/httpx"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func RequestLog(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			recorder := &responseRecorder{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}
			startedAt := time.Now()

			next.ServeHTTP(recorder, r)

			logger.Info("http_request",
				"request_id", httpx.RequestIDFromContext(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status_code", recorder.statusCode,
				"duration_ms", time.Since(startedAt).Milliseconds(),
			)
		})
	}
}
