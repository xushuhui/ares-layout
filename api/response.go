package api

import (
	"net/http"

	"github.com/xushuhui/ares"
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func OK(ctx *ares.Context, data any) error {
	return ctx.JSON(http.StatusOK, data)
}

func Error(ctx *ares.Context, httpCode, code int, message string) error {
	return ctx.JSON(httpCode, &ErrorResponse{
		Code:    code,
		Message: message,
	})
}

func BadRequest(ctx *ares.Context, message string) error {
	return ctx.JSON(http.StatusBadRequest, &ErrorResponse{
		Code:    http.StatusBadRequest,
		Message: message,
	})
}

func NotFound(ctx *ares.Context, message string) error {
	return ctx.JSON(http.StatusNotFound, &ErrorResponse{
		Code:    http.StatusNotFound,
		Message: message,
	})
}

func InternalError(ctx *ares.Context, message string) error {
	return ctx.JSON(http.StatusInternalServerError, &ErrorResponse{
		Code:    http.StatusInternalServerError,
		Message: message,
	})
}

func Forbidden(ctx *ares.Context, message string) error {
	return ctx.JSON(http.StatusForbidden, &ErrorResponse{
		Code:    http.StatusForbidden,
		Message: message,
	})
}

func Unauthorized(ctx *ares.Context, message string) error {
	return ctx.JSON(http.StatusUnauthorized, &ErrorResponse{
		Code:    http.StatusUnauthorized,
		Message: message,
	})
}
