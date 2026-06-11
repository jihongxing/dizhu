package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"dianzhu/backend/internal/shared/apperror"
)

func WriteJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, r *http.Request, err *apperror.Error) {
	WriteJSON(w, err.StatusCode, map[string]string{
		"code":       err.Code,
		"message":    err.Message,
		"request_id": RequestIDFromContext(r.Context()),
	})
}

func ReadJSON(r *http.Request, target any) *apperror.Error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return apperror.New(http.StatusBadRequest, "INVALID_ARGUMENT", "request body is required")
		}
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return apperror.New(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "request body is too large")
		}
		return apperror.New(http.StatusBadRequest, "INVALID_ARGUMENT", "request body is not valid JSON")
	}

	return nil
}
