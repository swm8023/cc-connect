package core

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func truncateStr(s string, maxLen int) string {
	if maxLen <= 0 || utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	r := []rune(s)
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}

func NeedsConversion(format string) bool {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "mp3", "wav", "m4a", "ogg", "webm":
		return false
	default:
		return true
	}
}

func HasFFmpeg() bool {
	return false
}

func parseSessionKeyParts(sessionKey string) (platform string, chatID string, err error) {
	parts := strings.Split(sessionKey, ":")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid session key: %s", sessionKey)
	}
	return parts[0], parts[1], nil
}
