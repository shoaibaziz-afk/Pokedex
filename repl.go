package main

import "strings"

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	trimmed := strings.TrimSpace(lower)

	return strings.Fields(trimmed)
}
