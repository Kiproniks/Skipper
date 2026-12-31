package apierror

import (
	"errors"
	nethttp "net/http"

	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func FromError(err error) (int, Details) {
	status, details := errorDetails(err)
	var fieldError *domain.FieldError
	if status < 500 && errors.As(err, &fieldError) {
		details.Fields = fieldError.Fields
		if errors.Is(err, domain.ErrUserAlreadyExists) && fieldError.Fields["email"] != "" && fieldError.Fields["phone_number"] == "" {
			details.Message = "email already registered"
		}
	}
	if status == nethttp.StatusBadRequest && details.Fields == nil {
		details.Fields = jsonTypeFields(err)
	}
	return status, details
}

func errorDetails(err error) (int, Details) {
	switch {
	case errors.Is(err, domain.ErrReportNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "report_not_found",
			Message: "Report not found.",
		}
	case errors.Is(err, domain.ErrNotificationNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "notification_not_found",
			Message: "Notification not found.",
		}
	case errors.Is(err, domain.ErrReportAlreadyOpen):
		return nethttp.StatusConflict, Details{
			Code:    "report_already_open",
			Message: "An open report already exists for this target.",
		}
	case errors.Is(err, domain.ErrReportConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "Action is not available in the current report state.",
		}
	case errors.Is(err, domain.ErrDisputeConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "Dispute conflicts with an existing operation",
		}
	case errors.Is(err, domain.ErrDisputeClosed):
		return nethttp.StatusConflict, Details{
			Code:    "dispute_closed",
			Message: "Dispute is closed",
		}
	case errors.Is(err, domain.ErrFileTooLarge):
		return nethttp.StatusRequestEntityTooLarge, Details{
			Code:    "payload_too_large",
			Message: "File exceeds 5 MiB.",
		}
	case errors.Is(err, domain.ErrUnsupportedFileType):
		return nethttp.StatusUnsupportedMediaType, Details{
			Code:    "unsupported_media_type",
			Message: "Only JPEG, PNG, GIF, WebP, AVIF, HEIC, HEIF and PDF files are supported.",
		}
	case errors.Is(err, domain.ErrUploadExpired):
		return nethttp.StatusConflict, Details{
			Code:    "upload_expired",
			Message: "Upload expired or was aborted. Upload the files again.",
		}
	case errors.Is(err, domain.ErrArticleModerationConflict):
		return nethttp.StatusConflict, Details{
			Code:    "article_moderation_conflict",
			Message: "Action is not available in the current article state.",
		}
	case errors.Is(err, domain.ErrConsultationNotCompleted):
		return nethttp.StatusConflict, Details{
			Code:    "consultation_not_completed",
			Message: "Consultation has not been completed yet.",
		}
	case errors.Is(err, domain.ErrReviewConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "A review already exists for this consultation.",
		}
	case errors.Is(err, domain.ErrCancellationDeadlinePassed):
		return nethttp.StatusConflict, Details{
			Code:    "cancellation_deadline_passed",
			Message: "Consultation starts in 24 hours or less.",
		}
	case errors.Is(err, domain.ErrConsultationNotFinished):
		return nethttp.StatusConflict, Details{
			Code:    "consultation_not_finished",
			Message: "The scheduled consultation end time has not been reached.",
		}
	case errors.Is(err, domain.ErrConsultationOfferConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "A pending consultation offer already exists in this chat.",
		}
	case errors.Is(err, domain.ErrOfferUnavailable):
		return nethttp.StatusConflict, Details{
			Code:    "offer_unavailable",
			Message: "Mentor is unavailable.",
		}
	case errors.Is(err, domain.ErrServiceUnavailable):
		return nethttp.StatusServiceUnavailable, Details{
			Code:    "service_unavailable",
			Message: "Service unavailable",
		}

	case errors.Is(err, domain.ErrValidation):
		return nethttp.StatusBadRequest, Details{
			Code:    "validation_error",
			Message: "Request validation failed",
		}

	case errors.Is(err, domain.ErrUserAlreadyExists):
		return nethttp.StatusConflict, Details{
			Code:    "account_already_exists",
			Message: "email or phone_number already registered",
		}

	case errors.Is(err, domain.ErrMentorApplicationConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "A new application or an application under review already exists for this industry.",
		}

	case errors.Is(err, domain.ErrSpecializationAlreadyApproved):
		return nethttp.StatusConflict, Details{
			Code:    "specialization_already_approved",
			Message: "Specialization is already approved.",
		}

	case errors.Is(err, domain.ErrInvalidState):
		return nethttp.StatusConflict, Details{
			Code:    "invalid_state",
			Message: "Operation is not allowed in the current state",
		}

	case errors.Is(err, domain.ErrQualificationLimitExceeded):
		return nethttp.StatusConflict, Details{
			Code:    "qualification_limit_exceeded",
			Message: "Industry or skill limit exceeded.",
		}

	case errors.Is(err, domain.ErrInvalidCredentials):
		return nethttp.StatusUnauthorized, Details{
			Code:    "invalid_credentials",
			Message: "invalid credentials",
		}

	case errors.Is(err, domain.ErrInvalidCurrentPassword):
		return nethttp.StatusForbidden, Details{
			Code:    "invalid_current_password",
			Message: "Current password is incorrect",
		}

	case errors.Is(err, domain.ErrInvalidRefreshToken):
		return nethttp.StatusUnauthorized, Details{
			Code:    "invalid_refresh_token",
			Message: "invalid refresh token",
		}

	case errors.Is(err, domain.ErrUnauthorized):
		return nethttp.StatusUnauthorized, Details{
			Code:    "unauthorized",
			Message: "Authentication required",
		}

	case errors.Is(err, domain.ErrForbidden):
		return nethttp.StatusForbidden, Details{
			Code:    "forbidden",
			Message: "Access denied",
		}

	case errors.Is(err, domain.ErrImageTooBig):
		return nethttp.StatusRequestEntityTooLarge, Details{
			Code:    "image_is_too_big",
			Message: "image is too big",
		}

	case errors.Is(err, domain.ErrUnsupportedImageFormat):
		return nethttp.StatusUnsupportedMediaType, Details{
			Code:    "unsupported_image_format",
			Message: "image format is not supported",
		}

	case errors.Is(err, domain.ErrUserNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "user_not_found",
			Message: "user does not exist",
		}

	case errors.Is(err, domain.ErrServiceNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "service_not_found",
			Message: "Service not found",
		}

	case errors.Is(err, domain.ErrSessionNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "session_not_found",
			Message: "Session not found",
		}

	case errors.Is(err, domain.ErrChatNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "chat_not_found",
			Message: "Chat not found.",
		}

	case errors.Is(err, domain.ErrChatMessageConflict):
		return nethttp.StatusConflict, Details{
			Code:    "conflict",
			Message: "client_message_id has already been used for a different message.",
		}

	case errors.Is(err, domain.ErrNotFound):
		return nethttp.StatusNotFound, Details{
			Code:    "not_found",
			Message: "Resource not found",
		}
	}

	var httpError echo.HTTPStatusCoder
	if errors.As(err, &httpError) {
		status := httpError.StatusCode()

		if status >= 400 && status < 500 {
			code := "invalid_request"

			switch status {
			case nethttp.StatusUnauthorized:
				code = "unauthorized"

			case nethttp.StatusForbidden:
				code = "forbidden"

			case nethttp.StatusNotFound:
				code = "not_found"

			case nethttp.StatusMethodNotAllowed:
				code = "method_not_allowed"

			case nethttp.StatusRequestEntityTooLarge:
				code = "payload_too_large"

			case nethttp.StatusUnsupportedMediaType:
				code = "unsupported_media_type"

			case nethttp.StatusTooManyRequests:
				code = "too_many_requests"
			}

			return status, Details{
				Code:    code,
				Message: nethttp.StatusText(status),
			}
		}
	}

	return nethttp.StatusInternalServerError, Details{
		Code:    "internal_server_error",
		Message: "internal server error",
	}
}
