package main

import (
	"strings"
	"time"
)

func truncateText(text string, maxLength int) string {
	runes := []rune(text)
	if len(runes) <= maxLength {
		return text
	}
	return strings.TrimSpace(string(runes[:maxLength])) + "..."
}

func formatPersianFriendlyDate(t time.Time) string {
	return t.Format("2006/01/02 - 15:04")
}
