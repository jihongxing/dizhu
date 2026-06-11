package apperror

import "net/http"

type Error struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *Error) Error() string {
	return e.Code
}

func New(statusCode int, code, message string) *Error {
	return &Error{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
	}
}

func MethodNotAllowed(expectedMethod string) *Error {
	return New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "expected method "+expectedMethod)
}

func Internal() *Error {
	return New(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
}

func InvalidArgument(message string) *Error {
	return New(http.StatusBadRequest, "INVALID_ARGUMENT", message)
}

func NotFound(code string, message string) *Error {
	return New(http.StatusNotFound, code, message)
}

func Unauthorized(code string, message string) *Error {
	return New(http.StatusUnauthorized, code, message)
}

func Forbidden(code string, message string) *Error {
	return New(http.StatusForbidden, code, message)
}
