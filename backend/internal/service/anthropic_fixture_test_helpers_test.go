//go:build unit

package service

import "strings"

func withAnthropicFixtureContent(wire string) string {
	return strings.Replace(wire, "\n\n", "\n\n"+anthropicFixtureTextSSE, 1)
}
