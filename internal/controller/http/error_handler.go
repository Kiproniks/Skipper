package http

import (
	nethttp "net/http"

	"skipper-backend/internal/controller/apierror"

	"github.com/labstack/echo/v5"
)

func errorHandler(c *echo.Context, err error) {
	response, _ := echo.UnwrapResponse(c.Response())
	if response != nil && response.Committed {
		return
	}

	status, details := apierror.FromError(err)

	if status >= 500 {
		c.Logger().Error("HTTP request failed", "error", err)
	}

	var writeErr error
	if c.Request().Method == nethttp.MethodHead {
		writeErr = c.NoContent(status)
	} else {
		writeErr = c.JSON(status, ErrorResponse{Error: details})
	}

	if writeErr != nil {
		c.Logger().Error("write error response failed", "error", writeErr)
	}
}
