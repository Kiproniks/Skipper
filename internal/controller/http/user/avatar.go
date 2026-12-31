package user

import (
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainuser "skipper-backend/internal/domain/user"

	"github.com/labstack/echo/v5"
)

func (h *Handler) SetAvatar(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	request := c.Request()
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		return echo.NewHTTPError(http.StatusUnsupportedMediaType, "multipart/form-data is required")
	}

	const maxRequestBytes = 6 * 1024 * 1024
	if request.ContentLength > maxRequestBytes {
		return domain.ErrImageTooBig
	}
	request.Body = http.MaxBytesReader(c.Response(), request.Body, maxRequestBytes)
	defer func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	}()

	err = request.ParseMultipartForm(1024 * 1024)
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return domain.ErrImageTooBig
		}
		return fmt.Errorf("parse avatar multipart: %w: %w", domain.ErrValidation, err)
	}

	files := request.MultipartForm.File["file"]
	if len(files) != 1 {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"file": "exactly one file is required"},
		}
	}

	file, err := files[0].Open()
	if err != nil {
		return fmt.Errorf("open avatar file: %w", err)
	}
	defer file.Close()

	avatarURL, err := h.service.SetAvatar(request.Context(), &domainuser.AvatarInput{
		UserID:        actor.UserID,
		Body:          file,
		ContentLength: uint64(files[0].Size),
		ContentType:   files[0].Header.Get("Content-Type"),
	},
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, AvatarResponse{AvatarURL: avatarURL})
}

func (h *Handler) DeleteAvatar(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	err := h.service.DeleteAvatar(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
