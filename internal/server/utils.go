package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type responseStatus string

const (
	responseStatusSuccess responseStatus = "success"
	responseStatusError   responseStatus = "error"
)

type errorCode string

const (
	errorCodeBadRequest       errorCode = "BAD_REQUEST"
	errorCodeValidationFailed errorCode = "VALIDATION_FAILED"
	errorCodeUserNotFound     errorCode = "USER_NOT_FOUND"
	errorCodeConflict         errorCode = "CONFLICT"
	errorCodeInternal         errorCode = "INTERNAL_ERROR"
)

type responseError struct {
	Code    errorCode `json:"code"`
	Message string    `json:"message"`
}

type apiResponse[T any] struct {
	Status responseStatus `json:"status"`
	Data   *T             `json:"data,omitempty"`
	Error  *responseError `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode json", "err", err)
	}
}

func writeJSONSuccess[T any](w http.ResponseWriter, status int, data T) {
	writeJSON(w, status, apiResponse[T]{
		Status: responseStatusSuccess,
		Data:   &data,
	})
}

func writeJSONError(w http.ResponseWriter, status int, code errorCode, msg string) {
	writeJSON(w, status, apiResponse[struct{}]{
		Status: responseStatusError,
		Error: &responseError{
			Code:    code,
			Message: msg,
		},
	})
}
