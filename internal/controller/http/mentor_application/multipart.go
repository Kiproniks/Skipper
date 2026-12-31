package mentorapplication

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"skipper-backend/internal/domain/files"

	"github.com/labstack/echo/v5"
)

type multipartFileReader struct {
	header *multipart.FileHeader
	file   multipart.File
}

func (r *multipartFileReader) Read(buffer []byte) (int, error) {
	if r.file == nil {
		file, err := r.header.Open()
		if err != nil {
			return 0, err
		}
		r.file = file
	}
	return r.file.Read(buffer)
}

func applicationMediaType(c *echo.Context) (string, error) {
	value, _, err := mime.ParseMediaType(c.Request().Header.Get(echo.HeaderContentType))
	if err != nil || (value != echo.MIMEApplicationJSON && value != "multipart/form-data") {
		return "", echo.ErrUnsupportedMediaType
	}
	return value, nil
}

func bindApplicationJSON(c *echo.Context, target any) error {
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, 1<<20)
	err := c.Bind(target)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body is too large")
	}
	return err
}

func applicationMultipart(c *echo.Context, create bool) (CreateApplicationRequest, []files.Input, func(), error) {
	var request CreateApplicationRequest
	readers := make([]*multipartFileReader, 0)
	cleanup := func() {
		for _, reader := range readers {
			if reader.file != nil {
				reader.file.Close()
			}
		}
		if c.Request().MultipartForm != nil {
			c.Request().MultipartForm.RemoveAll()
		}
	}
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, 26<<20)
	err := c.Request().ParseMultipartForm(1 << 20)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body is too large")
		}
		return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "invalid multipart request").Wrap(err)
	}
	form := c.Request().MultipartForm
	for key := range form.Value {
		if key != "application" || !create {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "unexpected multipart field")
		}
	}
	for key := range form.File {
		if key != "files" && (key != "application" || !create) {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "unexpected multipart file field")
		}
	}
	if create {
		values, parts := form.Value["application"], form.File["application"]
		if len(values)+len(parts) != 1 {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "exactly one application part is required")
		}
		var data []byte
		if len(values) == 1 {
			data = []byte(values[0])
		} else {
			part, err := parts[0].Open()
			if err != nil {
				return request, nil, cleanup, err
			}
			data, err = io.ReadAll(io.LimitReader(part, (1<<20)+1))
			part.Close()
			if err != nil {
				return request, nil, cleanup, err
			}
		}
		if len(data) > 1<<20 {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body is too large")
		}
		err = json.Unmarshal(data, &request)
		if err != nil {
			return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "invalid application JSON part").Wrap(err)
		}
	}
	inputs := make([]files.Input, 0, len(form.File["files"]))
	for _, header := range form.File["files"] {
		reader := &multipartFileReader{header: header}
		readers = append(readers, reader)
		inputs = append(inputs, files.Input{Filename: header.Filename, Body: reader})
	}
	if len(inputs) == 0 {
		return request, nil, cleanup, echo.NewHTTPError(http.StatusBadRequest, "files part is required")
	}
	return request, inputs, cleanup, nil
}
