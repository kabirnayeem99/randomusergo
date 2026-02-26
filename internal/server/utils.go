package server

import (
	"github.com/gin-gonic/gin"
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

func writeJSONSuccess[T any](c *gin.Context, status int, data T) {
	c.JSON(status, apiResponse[T]{
		Status: responseStatusSuccess,
		Data:   &data,
	})
}

func writeJSONError(c *gin.Context, status int, code errorCode, msg string) {
	c.JSON(status, apiResponse[struct{}]{
		Status: responseStatusError,
		Error: &responseError{
			Code:    code,
			Message: msg,
		},
	})
}
