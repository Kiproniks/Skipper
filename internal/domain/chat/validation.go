package chat

import (
	"errors"
	"strings"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var chatValidator = validator.New(validator.WithRequiredStructEnabled())

func validateOpenChatInput(input OpenChatInput) error {
	err := chatValidator.Struct(input)
	if err != nil {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"recipient_id": "must be positive"},
		}
	}
	if uint64(input.RecipientID) == uint64(input.UserID) {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"recipient_id": "cannot open a chat with yourself"},
		}
	}

	return nil
}

func validateSendMessageInput(input SendMessageInput) error {
	fields := make(map[string]string)
	err := chatValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		for _, field := range validationErrors {
			switch field.Field() {
			case "UserID":
				fields["user_id"] = "must be positive"
			case "Text":
				fields["text"] = "must contain 1 to 3000 characters"
			case "ClientMessageID":
				fields["client_message_id"] = "must be a UUID"
			}
		}
	}
	if !utf8.ValidString(input.Text) || strings.ContainsRune(input.Text, 0) {
		fields["text"] = "must contain valid text without null characters"
	}
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}
	return nil
}

func validateMarkReadInput(input MarkReadInput) error {
	err := chatValidator.Struct(input)
	if err == nil {
		return nil
	}
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}
	fields := make(map[string]string)
	for _, field := range validationErrors {
		switch field.Field() {
		case "UserID":
			fields["user_id"] = "must be positive"
		case "LastReadMessageID":
			if field.Tag() == "required" {
				fields["last_read_message_id"] = "field is required"
			} else {
				fields["last_read_message_id"] = "must be positive"
			}
		}
	}
	return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
}
