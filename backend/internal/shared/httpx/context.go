package httpx

import "context"

type contextKey string

const requestIDKey contextKey = "request_id"
const currentUserIDKey contextKey = "current_user_id"

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey).(string)
	return requestID
}

func WithCurrentUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, currentUserIDKey, userID)
}

func CurrentUserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(currentUserIDKey).(int64)
	return userID, ok && userID > 0
}
