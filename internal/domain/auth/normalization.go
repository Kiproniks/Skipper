package auth

import "strings"

func normalizeRegisterInput(request *RegisterInput) {
	request.Name = strings.TrimSpace(request.Name)

	request.LastName = strings.TrimSpace(request.LastName)

	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
}

func normalizeLoginInput(input *LoginInput) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
}
