package user

import (
	"skipper-backend/pkg/normalization"
	"strings"
)

func normalizePatchUserInput(input *PatchUserInput) {
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		input.Name = &name
	}

	if input.LastName != nil {
		lastName := strings.TrimSpace(*input.LastName)
		input.LastName = &lastName
	}

	if input.PhoneNumber != nil {
		input.phoneNumberProvided = true
		phone := normalization.NormalizePhoneNumber(*input.PhoneNumber)
		if phone == "" {
			input.PhoneNumber = nil
		} else {
			input.PhoneNumber = &phone
		}
	} else {
		input.phoneNumberProvided = false
	}
}
