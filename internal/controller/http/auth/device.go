package auth

import (
	"fmt"
	"strings"

	"github.com/mileusna/useragent"
)

func parseDevice(userAgent string) string {
	userAgent = strings.TrimSpace(userAgent)
	if userAgent == "" {
		return "Unknown device"
	}

	parsedUserAgent := useragent.Parse(userAgent)

	if parsedUserAgent.IsUnknown() {
		return "Unknown device"
	}
	if parsedUserAgent.Name == "" || parsedUserAgent.OS == "" {
		return "Unknown device"
	}

	return fmt.Sprintf("%s · %s", parsedUserAgent.Name, parsedUserAgent.OS)
}
