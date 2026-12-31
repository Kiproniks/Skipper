package normalization

import (
	"strings"
	"unicode"
)

func NormalizePhoneNumber(phone string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return -1
		case r == '-', r == '(', r == ')':
			return -1
		default:
			return r
		}
	}, phone)
}
