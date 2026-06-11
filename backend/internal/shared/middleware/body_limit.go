package middleware

import "net/http"

// MaxBodyBytes caps the size of request bodies for methods that carry one.
// Oversized bodies surface as a read error during decoding, which handlers
// translate into a 400 response.
func MaxBodyBytes(limit int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limit > 0 && r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}
