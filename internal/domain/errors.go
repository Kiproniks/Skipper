package domain

import "errors"

var ErrUserNotFound error = errors.New("user not found")
var ErrNotFound error = errors.New("not found")
var ErrArticleModerationConflict = errors.New("article is under moderation review")
var ErrConsultationNotFinished = errors.New("planned consultation end has not been reached")
var ErrConsultationNotCompleted = errors.New("consultation is not completed")
var ErrReviewConflict = errors.New("review already exists for consultation")
var ErrCancellationDeadlinePassed = errors.New("consultation cancellation deadline has passed")
var ErrConsultationOfferConflict = errors.New("pending consultation offer already exists")
var ErrOfferUnavailable = errors.New("offer mentor is unavailable")
var ErrChatNotFound = errors.New("chat not found")
var ErrChatMessageConflict = errors.New("client message ID already used for different text")
var ErrServiceNotFound = errors.New("service not found")
var ErrSessionNotFound = errors.New("session not found")
var ErrMentorApplicationConflict = errors.New("mentor application already exists for this industry")
var ErrSpecializationAlreadyApproved = errors.New("specialization already approved")
var ErrInvalidState = errors.New("invalid state")
var ErrQualificationLimitExceeded = errors.New("qualification limit exceeded")
var ErrInvalidRefreshToken error = errors.New("invalid refresh token")
var ErrUserAlreadyExists = errors.New("user already exists")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidCurrentPassword = errors.New("current password is incorrect")

var ErrDisputeConflict = errors.New("dispute conflicts with an existing operation")
var ErrDisputeClosed = errors.New("dispute is closed")

var ErrValidation = errors.New("validation failed")
var ErrUnsupportedImageFormat = errors.New("unsupported image format")
var ErrImageTooBig = errors.New("image too big")
var ErrFileTooLarge = errors.New("file exceeds 5 MiB")
var ErrUnsupportedFileType = errors.New("unsupported file type")
var ErrUploadExpired = errors.New("file upload expired or aborted")
var ErrFileStillExists = errors.New("file still exists after deletion")

var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
var ErrServiceUnavailable = errors.New("service unavailable")

type FieldError struct {
	Err    error
	Fields map[string]string
}

func (e *FieldError) Error() string {
	return e.Err.Error()
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

var (
	ErrReportNotFound       = errors.New("report not found")
	ErrReportConflict       = errors.New("report conflict")
	ErrReportAlreadyOpen    = errors.New("report already open")
	ErrNotificationNotFound = errors.New("notification not found")
)
