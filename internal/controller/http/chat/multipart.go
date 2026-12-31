package chat

import (
	"errors"
	"mime"
	"mime/multipart"
	"net/http"

	"skipper-backend/internal/domain/files"

	"github.com/labstack/echo/v5"
)

func bindMessage(c *echo.Context, input *SendMessageInput) (func(), error) {
	request := c.Request()
	cleanup := func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	}
	mediaType, _, _ := mime.ParseMediaType(request.Header.Get(echo.HeaderContentType))
	if mediaType != "multipart/form-data" {
		request.Body = http.MaxBytesReader(c.Response(), request.Body, 1<<20)
		err := c.Bind(input)
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return cleanup, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body is too large")
		}
		return cleanup, err
	}
	request.Body = http.MaxBytesReader(c.Response(), request.Body, 6<<20)
	err := request.ParseMultipartForm(1 << 20)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return cleanup, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body is too large")
		}
		return cleanup, echo.NewHTTPError(http.StatusBadRequest, "invalid multipart request").Wrap(err)
	}
	form := request.MultipartForm
	if len(form.Value["text"]) != 1 || len(form.Value["client_message_id"]) != 1 || len(form.File["file"]) != 1 || len(form.Value) != 2 || len(form.File) != 1 {
		return cleanup, echo.NewHTTPError(http.StatusBadRequest, "text, client_message_id and exactly one file are required")
	}
	body, err := form.File["file"][0].Open()
	if err != nil {
		return cleanup, err
	}
	input.Text = form.Value["text"][0]
	input.ClientMessageID = form.Value["client_message_id"][0]
	input.File = &files.Input{
		Filename: form.File["file"][0].Filename,
		Body:     body,
	}
	return func() {
		_ = body.Close()
		cleanup()
	}, nil
}
