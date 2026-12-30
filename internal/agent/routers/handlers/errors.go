package handlers

import (
	"errors"
	"fleetglance/internal/common"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AbortWithError(c *gin.Context, err error) {
	status, message := resolveStatusAndMessage(err)
	c.AbortWithStatusJSON(status, common.Response[any]{
		Data:  nil,
		Error: &common.ResponseError{Message: message},
	})
}

func resolveStatusAndMessage(err error) (int, string) {
	switch {
	case errors.Is(err, common.ErrInvalidArgs):
		return http.StatusBadRequest,
			fmt.Sprintf("Invalid request: %s", err)

	case errors.Is(err, common.ErrTelemetryUnavailable):
		return http.StatusServiceUnavailable,
			fmt.Sprintf("Telemetry unavailable: %s", err)

	case errors.Is(err, common.ErrTelemetryFailed):
		return http.StatusInternalServerError,
			fmt.Sprintf("Telemetry collection failed: %s", err)

	case errors.Is(err, common.ErrUnauthenticated):
		return http.StatusUnauthorized,
			fmt.Sprintf("Unauthorized: %s", err.Error())

	case errors.Is(err, common.ErrUnauthorized):
		return http.StatusForbidden,
			fmt.Sprintf("Forbidden: %s", err.Error())

	default:
		return http.StatusInternalServerError,
			fmt.Sprintf("Internal server error: %s", err.Error())
	}
}
