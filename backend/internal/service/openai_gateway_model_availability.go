package service

import (
	"context"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// DiagnoseModelAvailabilityForPlatform reports whether the requested model
// is configured to be served by any persistently eligible OpenAI-compatible
// account in the group for the given platform (e.g. PlatformOpenAI,
// PlatformGrok). The platform scopes the candidate pool so distinct
// OpenAI-compatible platforms do not cross-contaminate diagnosis results.
// The query bypasses scheduler snapshots and ignores ordinary transient state.
// Explicit model capability rejections remain unsupported until their observation expires.
//
// Safe to call on the error path: returns {true,true} on any internal
// failure or when the inputs preclude meaningful diagnosis (empty model,
// nil service), so callers stay on the 503 fallback branch.
func (s *OpenAIGatewayService) DiagnoseModelAvailabilityForPlatform(
	ctx context.Context,
	groupID *int64,
	requestedModel string,
	platform string,
) (diagnosis ModelAvailabilityDiagnosis) {
	fallback := ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	diagnosis = fallback
	// This method is only a best-effort classifier on an already-failed request
	// path. Some test doubles and legacy repository adapters embed an optional
	// AccountRepository interface; invoking a promoted method on a typed-nil
	// adapter panics. Never let diagnostics turn a routable 503 into a 502.
	defer func() {
		if recover() != nil {
			diagnosis = fallback
		}
	}()
	if s == nil {
		return fallback
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return fallback
	}
	if s.accountRepo == nil {
		return fallback
	}

	platform = NormalizeOpenAICompatiblePlatform(platform)
	queryGroupID := groupID
	includeGrouped := false
	if s.cfg != nil && s.cfg.RunMode == config.RunModeSimple {
		queryGroupID = nil
		includeGrouped = true
	}
	accounts, err := s.accountRepo.ListModelAvailabilityCandidates(
		ctx,
		queryGroupID,
		[]string{platform},
		includeGrouped,
	)
	if err != nil {
		// Conservative fallback so the caller keeps returning 503; we do not
		// want a transient lookup failure to flip into 404 model_not_found.
		return fallback
	}

	diag := ModelAvailabilityDiagnosis{Complete: true}
	for i := range accounts {
		if !accountAllowedByAPIKeyGroup(ctx, &accounts[i]) {
			continue
		}
		diag.HasAccountsInPool = true
		diag.ConfiguredAccounts++
		// Mirrors the per-candidate filter used during account selection
		// (openai_account_scheduler.isAccountRequestCompatible): empty
		// model_mapping accepts everything; otherwise the explicit / wildcard
		// mapping must match.
		if accounts[i].IsModelSupportedInGroup(groupID, requestedModel) &&
			!accounts[i].modelCapabilityRejectedForRequest(ctx, requestedModel, s.cfg) {
			diag.HasModelSupport = true
			return diag
		}
	}
	return diag
}
