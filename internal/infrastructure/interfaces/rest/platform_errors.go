package rest

import (
	"GList/internal/domain/platform"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func writePlatformError(c *gin.Context, e error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	message := "internal platform error"
	switch {
	case errors.Is(e, platform.ErrInvalidInput):
		status = http.StatusBadRequest
		code = "invalid_input"
		message = "invalid platform input"
	case errors.Is(e, platform.ErrNotFound):
		status = http.StatusNotFound
		code = "not_found"
		message = "platform resource not found"
	case errors.Is(e, platform.ErrConflict):
		status = http.StatusConflict
		code = "conflict"
		message = "platform state conflict"
	case errors.Is(e, platform.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "unauthorized"
		message = "unauthorized"
	case errors.Is(e, platform.ErrLiveDisabled):
		status = http.StatusForbidden
		code = "live_disabled"
		message = "live requests disabled"
	case errors.Is(e, platform.ErrNotConfigured):
		status = http.StatusBadGateway
		code = "not_configured"
		message = "provider not configured"
	case errors.Is(e, platform.ErrTimeout):
		status = http.StatusGatewayTimeout
		code = "timeout"
		message = "provider request timed out"
	case errors.Is(e, platform.ErrUpstream):
		status = http.StatusBadGateway
		code = "upstream_error"
		message = "provider request failed"
	case errors.Is(e, context.Canceled):
		status = 499
		code = "request_canceled"
		message = "request canceled"
	}
	if status == http.StatusInternalServerError {
		slog.ErrorContext(c.Request.Context(), "platform request failed", "error", e)
	}
	c.AbortWithStatusJSON(status, gin.H{platformErrorCodeKey: code, platformErrorMessageKey: message})
}
