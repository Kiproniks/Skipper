package websocket

import (
	"encoding/base64"
	"net/http"
	"strings"

	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) checkOrigin(request *http.Request) error {
	origins := request.Header.Values("Origin")
	if len(origins) != 1 {
		return domain.ErrForbidden
	}
	_, allowed := h.allowedOrigins[origins[0]]
	if !allowed || origins[0] == "" {
		return domain.ErrForbidden
	}
	return nil
}

func checkUpgrade(request *http.Request) error {
	if request.Method != http.MethodGet || !request.ProtoAtLeast(1, 1) ||
		!headerContainsToken(request.Header, "Connection", "Upgrade") ||
		!headerContainsToken(request.Header, "Upgrade", "websocket") {
		return echo.ErrBadRequest
	}
	versions := request.Header.Values("Sec-WebSocket-Version")
	keys := request.Header.Values("Sec-WebSocket-Key")
	if len(versions) != 1 || versions[0] != "13" || len(keys) != 1 {
		return echo.ErrBadRequest
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(keys[0]))
	if err != nil || len(key) != 16 {
		return echo.ErrBadRequest
	}
	return nil
}

func headerContainsToken(header http.Header, name, token string) bool {
	for _, value := range header.Values(name) {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}
