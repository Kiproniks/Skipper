package article

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

func validateCreateInput(input CreateInput, title *string) error {
	fields, err := articleWriteFields(input, title, input.Content, input.CoverURL)
	if err != nil {
		return err
	}
	return articleFieldError(fields)
}

func validatePatchInput(input PatchInput, title *string) error {
	fields, err := articleWriteFields(input, title, input.Content, input.CoverURL)
	if err != nil {
		return err
	}
	if input.Title == nil && input.Content == nil && !input.CoverProvided && !input.TitleProvided && !input.ContentProvided {
		fields["request"] = "at least one field must be provided"
	}
	return articleFieldError(fields)
}

func articleWriteFields(input any, title *string, content []BlockInput, coverURL *string) (map[string]string, error) {
	fields := make(map[string]string)
	err := articleValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return nil, err
		}
		for _, field := range validationErrors {
			name := field.StructNamespace()
			name = name[strings.IndexByte(name, '.')+1:]
			name = strings.NewReplacer("UserID", "user_id", "Title", "title", "Content", "content", "CoverURL", "cover_url", "Type", "type", "Value", "value").Replace(name)
			switch field.Tag() {
			case "required", "required_if":
				fields[name] = "field is required and must not be null"
			case "min":
				fields[name] = "must not be empty"
			case "max":
				fields[name] = "must contain at most 200 characters"
			case "oneof":
				fields[name] = "must be one of: heading, paragraph, list, image, code"
			case "http_url":
				fields[name] = "must be an absolute HTTP or HTTPS URL"
			default:
				fields[name] = "must be positive"
			}
		}
	}
	if title != nil && fields["title"] == "" {
		if *title == "" {
			fields["title"] = "must not be blank"
		} else if !validArticleText(*title) || strings.ContainsAny(*title, "\r\n\u0085\u2028\u2029") {
			fields["title"] = "must contain valid text without null characters or internal line breaks"
		}
	}
	if coverURL != nil && !validArticleURL(*coverURL) {
		fields["cover_url"] = "must be an absolute HTTP or HTTPS URL"
	}
	for i, block := range content {
		field := fmt.Sprintf("content[%d].value", i)
		if fields[field] != "" {
			continue
		}
		if block.Type == domain.ArticleList {
			validateArticleList(block.Value, field, fields)
			continue
		}
		value, ok := block.Value.(string)
		if !ok || value == "" || !validArticleText(value) {
			fields[field] = "must be a non-empty string without null characters"
		} else if block.Type == domain.ArticleImage && !validArticleURL(value) {
			fields[field] = "must be an absolute HTTP or HTTPS URL"
		}
	}
	return fields, nil
}

func validateArticleList(value any, field string, fields map[string]string) {
	var items []any
	switch value := value.(type) {
	case []any:
		items = value
	case []string:
		items = make([]any, len(value))
		for i, item := range value {
			items[i] = item
		}
	default:
		fields[field] = "must be a non-empty array of strings"
		return
	}
	if len(items) == 0 {
		fields[field] = "must be a non-empty array of strings"
	}
	for i, item := range items {
		text, ok := item.(string)
		if !ok || text == "" || !validArticleText(text) {
			fields[fmt.Sprintf("%s[%d]", field, i)] = "must be a non-empty string without null characters"
		}
	}
}

func validArticleText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func validArticleURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	return err == nil && parsed.Hostname() != "" && (strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")) && validArticleText(value)
}

func articleFieldError(fields map[string]string) error {
	if len(fields) == 0 {
		return nil
	}
	return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
}
