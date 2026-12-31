package files

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/gabriel-vasile/mimetype"
	"github.com/go-playground/validator/v10"
)

var fileValidator = validator.New(validator.WithRequiredStructEnabled())

func validateUpload(purpose string, inputs []Input) error {
	err := fileValidator.Var(inputs, "min=1,max=5")
	if err != nil {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"files": "must contain between 1 and 5 files"}}
	}
	err = fileValidator.Var(purpose, "oneof=application_attachment chat_attachment article_attachment avatar")
	if err != nil {
		return domain.ErrValidation
	}
	if purpose == domain.FileAvatar && len(inputs) != 1 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"file": "exactly one file is required"}}
	}
	return nil
}

func prepareInput(input Input, index int, purpose string) (preparedFile, error) {
	field := fmt.Sprintf("files[%d]", index)
	if purpose == domain.FileAvatar {
		field = "file"
	}
	invalid := func(message string) (preparedFile, error) {
		return preparedFile{}, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{field: message}}
	}
	filename := path.Base(strings.ReplaceAll(input.Filename, "\\", "/"))
	if filename == "." || filename == ".." || strings.TrimSpace(filename) == "" || !utf8.ValidString(filename) || utf8.RuneCountInString(filename) > 255 || strings.ContainsFunc(filename, unicode.IsControl) {
		return invalid("filename must contain between 1 and 255 valid characters")
	}
	if input.Body == nil {
		return invalid("file is required")
	}
	data, err := io.ReadAll(io.LimitReader(input.Body, MaxFileSize+1))
	if err != nil {
		return preparedFile{}, fmt.Errorf("read upload file: %w", err)
	}
	if len(data) == 0 {
		return invalid("file must not be empty")
	}
	if int64(len(data)) > MaxFileSize {
		if purpose == domain.FileAvatar {
			return preparedFile{}, domain.ErrImageTooBig
		}
		return preparedFile{}, domain.ErrFileTooLarge
	}
	contentType := mimetype.Detect(data).String()
	if purpose == domain.FileAvatar && contentType != "image/jpeg" && contentType != "image/png" {
		return preparedFile{}, domain.ErrUnsupportedImageFormat
	}
	allowed := map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true, "image/avif": true, "image/heic": true, "image/heif": true, "image/heic-sequence": true, "image/heif-sequence": true, "application/pdf": true}
	if !allowed[contentType] {
		return preparedFile{}, domain.ErrUnsupportedFileType
	}
	if contentType == "image/jpeg" || contentType == "image/png" || contentType == "image/gif" {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			return invalid("image is invalid")
		}
		pixels := int64(cfg.Width) * int64(cfg.Height)
		if purpose == domain.FileAvatar {
			if cfg.Width > 4096 || cfg.Height > 4096 {
				return invalid("image dimensions must not exceed 4096 pixels per side")
			}
			if pixels > 4_000_000 {
				return preparedFile{}, domain.ErrImageTooBig
			}
		} else if pixels > 40_000_000 {
			return invalid("image exceeds 40000000 pixels")
		}
		_, _, err = image.Decode(bytes.NewReader(data))
		if err != nil {
			return invalid("image is invalid")
		}
	}
	checksum := sha256.Sum256(data)
	return preparedFile{file: domain.StoredFile{Filename: filename, ContentType: contentType, SizeBytes: int64(len(data)), Checksum: checksum[:], UploadOrder: index}, data: data}, nil
}
