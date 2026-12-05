package service

import "github.com/Wei-Shaw/sub2api/internal/pkg/openai"

const OpenAISIWCEnabledKey = "openai_siwc"

func (a *Account) IsSIWCEnabled() bool {
	return a != nil && a.Platform == PlatformOpenAI && a.Type == AccountTypeOAuth && !a.IsCredentialShadow() && !a.IsOpenAIPersonalAccessToken() && !a.IsOpenAIAgentIdentity() && a.Extra[OpenAISIWCEnabledKey] == true
}

func (a *Account) IsExcelOAuth() bool {
	return a != nil && a.Platform == PlatformOpenAI && a.Type == AccountTypeOAuth && a.GetCredential("client_id") == openai.ExcelClientID
}

// isOpenAICodexTicketAccount is the local compatibility predicate used by
// SIWC routing. The full Codex ticket harvester is intentionally not part of
// this credential-management change, so keep SIWC and Excel/BPS accounts out
// of the legacy ticket path when that package is absent from the fork.
func isOpenAICodexTicketAccount(account *Account, upstreamModels ...string) bool {
	if account == nil || account.IsSIWCEnabled() || !account.IsOpenAIOAuthLike() || account.IsShadow() || account.IsExcelBPSEnabled() {
		return false
	}
	// Use the shared ticket model normalizer at the account eligibility boundary,
	// so whitespace-only model names cannot activate the ticket path.
	if len(upstreamModels) == 0 {
		return true
	}
	return normalizeOpenAICodexTicketModel(upstreamModels[0]) != ""
}
