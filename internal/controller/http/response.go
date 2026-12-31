package http

import "skipper-backend/internal/controller/apierror"

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails = apierror.Details
