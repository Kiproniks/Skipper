package chat

import "strings"

func normalizeSendMessageInput(input *SendMessageInput) {
	input.Text = strings.TrimSpace(input.Text)
	input.ClientMessageID = strings.ToLower(input.ClientMessageID)
}
