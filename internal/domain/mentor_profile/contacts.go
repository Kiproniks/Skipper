package profile

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"skipper-backend/internal/domain"
)

func parseContacts(input []map[string]string) ([]domain.ProfileContact, error) {
	if input == nil {
		return nil, nil
	}
	contacts := make([]domain.ProfileContact, len(input))
	fields := make(map[string]string)
	for i, entry := range input {
		if len(entry) != 1 {
			fields[fmt.Sprintf("mentor_profile.contacts[%d]", i)] = "must contain one service and URL"
			continue
		}

		for service, link := range entry {
			service = strings.TrimSpace(service)
			link = strings.TrimSpace(link)
			switch {
			case service == "" || strings.ContainsFunc(service, unicode.IsControl):
				fields[fmt.Sprintf("mentor_profile.contacts[%d]", i)] = "service name must be non-empty and contain no control characters"
			case !isContactURL(link):
				fields[fmt.Sprintf("mentor_profile.contacts[%d]", i)] = "must contain one absolute HTTP or HTTPS URL"
			default:
				contacts[i] = domain.ProfileContact{Service: service, URL: link}
			}
		}
	}
	if len(fields) != 0 {
		return nil, &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: fields,
		}
	}

	return contacts, nil
}

func isContactURL(link string) bool {
	if strings.ContainsFunc(link, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\\'
	}) {
		return false
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Hostname() != "" && parsed.User == nil
}
