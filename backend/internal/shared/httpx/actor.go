package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"dianzhu/backend/internal/runtime/state"
)

func CurrentUserID(r *http.Request) int64 {
	header := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if header == "" {
		return state.DefaultUserID
	}
	value, err := strconv.ParseInt(header, 10, 64)
	if err != nil || value <= 0 {
		return state.DefaultUserID
	}
	return value
}
