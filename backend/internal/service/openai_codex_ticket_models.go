package service

import "strings"

const (
	openAICodexTicketDefaultModel    = "gpt-6-astra"
	openAICodexTicketDefaultSolModel = "gpt-5.6-sol"
)

// normalizeOpenAICodexTicketModel canonicalizes only surrounding whitespace;
// model identifiers remain case-sensitive, matching upstream model routing.
func normalizeOpenAICodexTicketModel(model string) string {
	return strings.TrimSpace(model)
}

// NormalizeOpenAICodexTicketModels removes empty and duplicate identifiers,
// preserving the configured order. An empty result intentionally stays empty.
func NormalizeOpenAICodexTicketModels(models []string) []string {
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, model := range models {
		model = normalizeOpenAICodexTicketModel(model)
		if model == "" {
			continue
		}
		if _, ok := seen[model]; ok {
			continue
		}
		seen[model] = struct{}{}
		out = append(out, model)
	}
	return out
}

// defaultOpenAICodexTicketModels is used whenever no explicit model list is
// configured. Callers must preserve an explicitly configured empty list.
func defaultOpenAICodexTicketModels() []string {
	return []string{openAICodexTicketDefaultModel, openAICodexTicketDefaultSolModel}
}
