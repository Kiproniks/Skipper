package consultation

import "strings"

func normalizeCancelInput(input *CancelInput) {
	input.Reason = strings.TrimSpace(input.Reason)
}
