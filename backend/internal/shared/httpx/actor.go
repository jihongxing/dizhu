package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"dianzhu/backend/internal/user"
)

func CurrentUserID(r *http.Request) int64 {
	if userID, ok := CurrentUserIDFromContext(r.Context()); ok {
		return userID
	}

	header := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if header == "" {
		return user.DefaultUserID
	}
	value, err := strconv.ParseInt(header, 10, 64)
	if err != nil || value <= 0 {
		return user.DefaultUserID
	}
	return value
}
