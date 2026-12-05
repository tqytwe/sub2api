package service

import (
	"maps"
	"strings"
)

const openAICodexTicketExtraKeyPrefix = "codex_turn_ticket:"

// IsOpenAICodexTicketPrivateExtraKey identifies ephemeral ticket records and
// the retired account proxy override, which may contain proxy credentials.
func IsOpenAICodexTicketPrivateExtraKey(key string) bool {
	return strings.HasPrefix(key, openAICodexTicketExtraKeyPrefix) || key == "codex_harvest_proxy_url"
}

// RedactOpenAICodexTicketExtra returns a copy suitable for account metadata
// and backup boundaries. It preserves unrelated settings and the input map.
func RedactOpenAICodexTicketExtra(extra map[string]any) map[string]any {
	redacted := maps.Clone(extra)
	for key := range redacted {
		if IsOpenAICodexTicketPrivateExtraKey(key) {
			delete(redacted, key)
		}
	}
	return redacted
}
