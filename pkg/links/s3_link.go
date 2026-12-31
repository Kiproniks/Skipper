package links

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func GetObjectLink(baseURL string, key string) (*string, error) {
	if baseURL == "" {
		return nil, errors.New("base URL is required for link generation")
	}
	if key == "" {
		return nil, errors.New("key is required for link generation")
	}

	objectURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse public base URL: %w", err)
	}
	if (objectURL.Scheme != "https" && objectURL.Scheme != "http") || objectURL.Hostname() == "" {
		return nil, errors.New("public base URL must be an absolute HTTP or HTTPS URL")
	}
	if objectURL.User != nil || objectURL.RawQuery != "" || objectURL.ForceQuery || objectURL.Fragment != "" {
		return nil, errors.New("public base URL must not contain credentials, query parameters, or a fragment")
	}

	objectURL.Path = strings.TrimRight(objectURL.Path, "/") + "/" + key
	objectURL.RawPath = ""
	objectLink := objectURL.String()

	return &objectLink, nil
}
