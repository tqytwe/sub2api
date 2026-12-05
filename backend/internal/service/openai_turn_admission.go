package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// OpenAITurnAdmissionReader reads an account, its routing/group state and, for
// a shadow, its credential parent from one primary-database snapshot. Admission
// must not fall back to the scheduler's eventually consistent cache.
// The reader supplies state only; callers are responsible for eligibility checks.
type OpenAITurnAdmissionReader interface {
	GetOpenAITurnAdmission(context.Context, int64) (*Account, *Account, error)
}

// OpenAITurnAdmissionError is a local pre-send rejection, never an upstream
// failure. It must not cause account/proxy health penalties or replay a turn.
type OpenAITurnAdmissionError struct {
	Reason             string
	cause              error
	initialHTTPForward bool
}

func (e *OpenAITurnAdmissionError) Error() string { return "request admission denied: " + e.Reason }
func (e *OpenAITurnAdmissionError) Unwrap() error { return e.cause }
func IsOpenAITurnAdmissionError(err error) bool {
	var denied *OpenAITurnAdmissionError
	return errors.As(err, &denied)
}

// markOpenAIInitialAdmissionError is used only before the first upstream send.
func markOpenAIInitialAdmissionError(err error) error {
	var denied *OpenAITurnAdmissionError
	if !errors.As(err, &denied) || denied.Reason != "account_binding_changed" {
		return err
	}
	copy := *denied
	copy.initialHTTPForward = true
	return &copy
}

func IsOpenAIInitialAdmissionRejection(err error) bool {
	var denied *OpenAITurnAdmissionError
	return errors.As(err, &denied) && denied.initialHTTPForward
}

func IsOpenAIModelCapabilityRejection(err error) bool {
	var denied *OpenAITurnAdmissionError
	return errors.As(err, &denied) && (denied.Reason == "model_not_supported" || denied.Reason == "image_model_not_supported")
}

func denyOpenAITurn(reason string) error { return &OpenAITurnAdmissionError{Reason: reason} }

// AdmitOpenAITurn always requires authoritative OpenAI state, including on zero-value services.
// HTTP forwarding uses the same predicate with the production constructor's
// invariant; only legacy direct-struct unit fixtures retain supplied-state mode.
func (s *OpenAIGatewayService) AdmitOpenAITurn(ctx context.Context, c *gin.Context, selected *Account, model string) (*Account, error) {
	return s.admitOpenAITurnModels(ctx, c, selected, openAITurnRequestModel(ctx, model), model, model, true)
}

// Channel/composite routing can replace the body model before forwarding.
// Read the immutable original model for this fork's public group allowlist;
// model-specific account limits still use the actual outbound model separately.
type openAIImageRequestModelContextKey struct{}

// WithOpenAIImageGenerationRequest refreshes image intent for each turn while
// keeping an explicit image model separate from the outer Responses model.
func WithOpenAIImageGenerationRequest(ctx context.Context, requestedModel string, body []byte) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	intent := IsExplicitImageGenerationIntent(openAIResponsesEndpoint, requestedModel, body)
	ctx = context.WithValue(ctx, ctxkey.OpenAIImageGenerationIntent, intent)
	model := ""
	if intent {
		model = "gpt-image-2"
		if isOpenAIImageGenerationModel(requestedModel) {
			model = strings.TrimSpace(requestedModel)
		} else if bodyModel := gjson.GetBytes(body, "model").String(); isOpenAIImageGenerationModel(bodyModel) {
			model = strings.TrimSpace(bodyModel)
		} else {
			gjson.GetBytes(body, "tools").ForEach(func(_, tool gjson.Result) bool {
				if openAIJSONString(tool.Get("type")) != "image_generation" {
					return true
				}
				if explicit := openAIJSONString(tool.Get("model")); explicit != "" {
					model = explicit
				}
				return false
			})
		}
	}
	return context.WithValue(ctx, openAIImageRequestModelContextKey{}, model)
}

func openAIImageRequestModel(ctx context.Context, requestedModel string) string {
	if ctx != nil {
		if model, _ := ctx.Value(openAIImageRequestModelContextKey{}).(string); model != "" {
			return model
		}
	}
	if isOpenAIImageGenerationModel(requestedModel) {
		return strings.TrimSpace(requestedModel)
	}
	if OpenAIImagesEndpointFromContext(ctx) {
		return strings.TrimSpace(requestedModel)
	}
	if OpenAIImageGenerationIntentFromContext(ctx) {
		return "gpt-image-2"
	}
	return ""
}

func openAITurnRequestModel(ctx context.Context, fallback string) string {
	if model, ok := RequestedPublicModelFromContext(ctx); ok {
		return model
	}
	if ctx != nil {
		if model, ok := ctx.Value(ctxkey.Model).(string); ok && strings.TrimSpace(model) != "" {
			return strings.TrimSpace(model)
		}
	}
	return fallback
}

func priorityGroupIDFromContext(c *gin.Context) *int64 {
	if c == nil {
		return nil
	}
	id := getOpenAIGroupIDFromContext(c)
	if id <= 0 {
		return nil
	}
	return &id
}

func priorityInboundEndpoint(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	if endpoint, ok := c.Request.Context().Value(ctxkey.InboundEndpoint).(string); ok {
		return strings.TrimSpace(endpoint)
	}
	return ""
}

// latestOpenAITurnAccountForGroup rechecks account eligibility at the send
// boundary. Regional scheduler snapshots remain authoritative; outside that
// mode, use the combined account/credential-parent repository snapshot.
func (s *OpenAIGatewayService) latestOpenAITurnAccountForGroup(ctx context.Context, selected *Account, groupID int64, enforceGroup bool) (*Account, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if selected == nil {
		return nil, denyOpenAITurn("account_unavailable")
	}
	if !accountAllowedByAPIKeyGroup(ctx, selected) {
		return nil, denyOpenAITurn("group_membership_changed")
	}

	latest := selected
	var parent *Account
	authoritative := false
	regional := s != nil && s.schedulerSnapshot != nil && s.schedulerSnapshot.localSnapshotReader != nil
	if regional {
		var err error
		latest, err = s.schedulerSnapshot.GetAccount(ctx, selected.ID)
		if err != nil || latest == nil || latest.ID != selected.ID || latest.IsShadow() {
			return nil, denyOpenAITurn("latest_state_unavailable")
		}
		authoritative = true
	} else if s != nil && s.accountRepo != nil {
		reader, ok := s.accountRepo.(OpenAITurnAdmissionReader)
		if !ok {
			if s.requireLatestTurnAdmission {
				return nil, denyOpenAITurn("latest_state_unavailable")
			}
		} else {
			readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			var err error
			latest, parent, err = reader.GetOpenAITurnAdmission(readCtx, selected.ID)
			readErr := readCtx.Err()
			cancel()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if readErr != nil || err != nil || latest == nil || latest.ID != selected.ID {
				return nil, denyOpenAITurn("latest_state_unavailable")
			}
			authoritative = true
		}
	} else if s != nil && s.requireLatestTurnAdmission {
		return nil, denyOpenAITurn("latest_state_unavailable")
	}

	if latest.Platform != selected.Platform || (latest.Type != selected.Type && selected.AuthConnectionID == "") {
		return nil, denyOpenAITurn("account_binding_changed")
	}
	// The regional scheduler snapshot owns regional pause state. In full mode,
	// independently re-read AI Ops controls so a cached account cannot bypass
	// a newly applied pause; missing/error state fails closed.
	if !regional && s != nil && s.accountRepo != nil {
		if guard, ok := s.accountRepo.(interface {
			AIOpsRuntime(context.Context, []int64) (map[int64]AIOpsRuntime, error)
		}); ok {
			checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			controls, err := guard.AIOpsRuntime(checkCtx, []int64{latest.ID})
			checkErr := checkCtx.Err()
			cancel()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if checkErr != nil || err != nil {
				return nil, denyOpenAITurn("latest_state_unavailable")
			}
			control, found := controls[latest.ID]
			if !found || control.Paused {
				return nil, denyOpenAITurn("account_ineligible")
			}
		}
	}
	if authoritative {
		if !latest.IsSchedulable() {
			return nil, denyOpenAITurn("account_ineligible")
		}
		if latest.ProxyID != nil && latest.Proxy == nil {
			return nil, denyOpenAITurn("proxy_unavailable")
		}
		if latest.IsShadow() && (parent == nil || latest.ParentAccountID == nil || parent.ID != *latest.ParentAccountID || parent.IsShadow() || !parent.IsOpenAIOAuth() || !parent.IsCredentialUsableForShadow() || (parent.ProxyID != nil && parent.Proxy == nil)) {
			return nil, denyOpenAITurn("credential_parent_ineligible")
		}
		if err := validateOpenAITurnCredentialParentBinding(selected, parent); err != nil {
			return nil, err
		}
	}
	if enforceGroup && ((groupID != 0 && !slices.Contains(latest.GroupIDs, groupID)) || (groupID == 0 && len(latest.GroupIDs) != 0)) {
		return nil, denyOpenAITurn("group_membership_changed")
	}
	if openAITurnRouteFingerprint(latest) != openAITurnRouteFingerprint(selected) && (!latest.HasManagedOpenAIConnections() || selected.AuthConnectionID == "") {
		return nil, denyOpenAITurn("account_binding_changed")
	}
	if s != nil {
		if raw, ok := s.openaiAccountRuntimeBlockUntil.Load(latest.ID); ok {
			if until, valid := raw.(time.Time); valid && time.Now().Before(until) {
				return nil, denyOpenAITurn("account_runtime_blocked")
			}
		}
	}
	if authoritative {
		latest = bindOpenAITurnCredentialParent(latest, parent)
		if latest == nil {
			return nil, denyOpenAITurn("credential_snapshot_unavailable")
		}
	}
	return latest, nil
}

// admitOpenAITurn is the shared HTTP admission entry used by OpenAI request
// handlers. Keep payload-derived controls on the same final admission path.
func (s *OpenAIGatewayService) admitOpenAITurn(ctx context.Context, c *gin.Context, selected *Account, outboundModel string, payload ...[]byte) (*Account, error) {
	if len(payload) > 0 {
		if err := s.checkAPIKeyLongContextBeforeSend(ctx, c, payload[0], outboundModel); err != nil {
			return nil, err
		}
		ctx = WithOpenAIImageGenerationRequest(ctx, outboundModel, payload[0])
	}
	requestModel := openAITurnRequestModel(ctx, outboundModel)
	return s.admitOpenAITurnModels(ctx, c, selected, requestModel, outboundModel, outboundModel, s == nil || s.requireLatestTurnAdmission)
}

func (s *OpenAIGatewayService) admitOpenAITurnForRequest(ctx context.Context, c *gin.Context, selected *Account, requestModel, outboundModel string) (*Account, error) {
	return s.admitOpenAITurnModels(ctx, c, selected, requestModel, outboundModel, outboundModel, s == nil || s.requireLatestTurnAdmission)
}

// admitOpenAITurnForGroup serves WebSocket callbacks after the request context
// has been reduced to a plain context. Preserve the routed group for the final
// authoritative membership and model checks.
func (s *OpenAIGatewayService) admitOpenAITurnForGroup(ctx context.Context, groupID int64, enforceGroup bool, selected *Account, outboundModel string) (*Account, error) {
	groupIDCopy := groupID
	requestContext := &gin.Context{}
	if enforceGroup {
		requestContext.Set("api_key", &APIKey{GroupID: &groupIDCopy})
	}
	return s.admitOpenAITurnModels(ctx, requestContext, selected, outboundModel, outboundModel, outboundModel, true)
}

func (s *OpenAIGatewayService) admitOpenAITurnModels(ctx context.Context, c *gin.Context, selected *Account, requestModel, routedModel, outboundModel string, requireLatest bool) (admittedAccount *Account, admissionErr error) {
	defer func() {
		if atForward, _ := ctx.Value(openAITurnAdmissionLogAtForwardBoundaryKey{}).(bool); !atForward {
			logOpenAITurnAdmissionDenial(ctx, selected, admissionErr)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if selected == nil {
		return nil, denyOpenAITurn("account_unavailable")
	}
	// Reused connections already own a slot. Recheck the independent pause
	// authority at each new turn rather than relying on the initial acquisition.
	if s != nil {
		if reader, ok := s.accountRepo.(PerformancePauseReader); ok {
			paused, err := reader.PerformancePaused(ctx, []int64{selected.ID})
			if err != nil {
				return nil, denyOpenAITurn("performance_state_unavailable")
			}
			if paused[selected.ID] {
				return nil, denyOpenAITurn("performance_paused")
			}
		}
	}
	if !selected.IsOpenAI() {
		// Source parity: compatible providers share the membership guard, but
		// retain their supplied snapshot rather than using the OpenAI DB reader.
		if c != nil && getAPIKeyFromContext(c) != nil {
			groupID := getOpenAIGroupIDFromContext(c)
			if !selected.IsModelAllowedInGroup(&groupID, outboundModel) {
				return nil, denyOpenAITurn("model_not_allowed_in_group")
			}
		}
		return selected, nil
	}
	latest := selected
	var parent *Account
	authoritative := false
	if s != nil && s.accountRepo != nil {
		if reader, ok := s.accountRepo.(OpenAITurnAdmissionReader); ok {
			readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			var err error
			latest, parent, err = reader.GetOpenAITurnAdmission(readCtx, selected.ID)
			readContextErr := readCtx.Err()
			cancel()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if readContextErr != nil || err != nil || latest == nil || latest.ID != selected.ID {
				return nil, denyOpenAITurn("latest_state_unavailable")
			}
			authoritative = true
		} else if requireLatest {
			return nil, denyOpenAITurn("latest_state_unavailable")
		}
	} else if requireLatest {
		return nil, denyOpenAITurn("latest_state_unavailable")
	}
	if latest.Platform != selected.Platform || (latest.Type != selected.Type && selected.AuthConnectionID == "") {
		return nil, denyOpenAITurn("account_binding_changed")
	}
	// The latest account cache is independent of the AI pause authority.
	if s != nil && s.accountRepo != nil && (s.schedulerSnapshot == nil || s.schedulerSnapshot.localSnapshotReader == nil) {
		if guard, ok := s.accountRepo.(interface {
			AIOpsRuntime(context.Context, []int64) (map[int64]AIOpsRuntime, error)
		}); ok {
			checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			controls, err := guard.AIOpsRuntime(checkCtx, []int64{latest.ID})
			cancel()
			if err != nil {
				return nil, denyOpenAITurn("latest_state_unavailable")
			}
			if control, found := controls[latest.ID]; !found || control.Paused {
				return nil, denyOpenAITurn("account_ineligible")
			}
		}
	}
	if authoritative {
		if !latest.IsSchedulable() {
			return nil, denyOpenAITurn("account_ineligible")
		}
		if latest.ProxyID != nil && latest.Proxy == nil {
			return nil, denyOpenAITurn("proxy_unavailable")
		}
		if latest.IsShadow() && (parent == nil || parent.ID != *latest.ParentAccountID || parent.IsShadow() || !parent.IsOpenAIOAuth() || !parent.IsCredentialUsableForShadow() || (parent.ProxyID != nil && parent.Proxy == nil)) {
			return nil, denyOpenAITurn("credential_parent_ineligible")
		}
	}
	if authoritative {
		if err := validateOpenAITurnCredentialParentBinding(selected, parent); err != nil {
			return nil, err
		}
	}
	// The key's current routed group is the scheduling scope. Never replace its
	// auth-time parent billing group or the frozen request pricing timestamp.
	hasGroupContext := c != nil && getAPIKeyFromContext(c) != nil
	enforceGroup := hasGroupContext && (s == nil || s.cfg == nil || s.cfg.RunMode != config.RunModeSimple)
	if enforceGroup {
		groupID := getOpenAIGroupIDFromContext(c)
		if (groupID != 0 && !slices.Contains(latest.GroupIDs, groupID)) || (groupID == 0 && len(latest.GroupIDs) != 0) {
			return nil, denyOpenAITurn("group_membership_changed")
		}
		if authoritative && groupID != 0 {
			var group *Group
			for _, candidate := range latest.Groups {
				if candidate != nil && candidate.ID == groupID {
					group = candidate
					break
				}
			}
			if group == nil || !group.IsActive() {
				return nil, denyOpenAITurn("group_unavailable")
			}
			// This fork's group-wide allowlist is expressed in client/public model IDs,
			// unlike the upstream-mapped per-membership policy introduced separately.
			if !group.ModelAllowlist.Allows(requestModel) {
				return nil, denyOpenAITurn("model_not_allowed_in_group")
			}
			if target := APIKeyMappedModelFromContext(ctx); target != "" && !group.ModelAllowlist.Allows(target) {
				return nil, denyOpenAITurn("model_not_allowed_in_group")
			}
		}
	}
	// Simple mode skips group binding, but the source still applies a present
	// membership model restriction. This uses the outbound name, independently
	// of the immutable public name used by the group's allowlist above.
	if hasGroupContext {
		// Even in simple mode, keys restricted to their original primary group
		// must not keep using an account after that membership was removed.
		if !accountAllowedByAPIKeyGroup(ctx, latest) {
			return nil, denyOpenAITurn("group_membership_changed")
		}
		groupID := getOpenAIGroupIDFromContext(c)
		// The initial HTTP check still protects the routed alias independently
		// of the mapped target. Only model cooldowns use the outbound name alone.
		if !latest.IsModelAllowedInGroup(&groupID, routedModel) ||
			(routedModel != outboundModel && !latest.IsModelAllowedInGroup(&groupID, outboundModel)) {
			return nil, denyOpenAITurn("model_not_allowed_in_group")
		}
	}
	if openAITurnRouteFingerprint(latest) != openAITurnRouteFingerprint(selected) && (!latest.HasManagedOpenAIConnections() || selected.AuthConnectionID == "") {
		return nil, denyOpenAITurn("account_binding_changed")
	}
	priorityReq, hasPriorityReq := prioritySelectionRequestFromContext(ctx)
	if !hasPriorityReq {
		priorityReq = OpenAIAccountScheduleRequest{
			GroupID:              priorityGroupIDFromContext(c),
			Platform:             latest.Platform,
			RequestedModel:       routedModel,
			HistoryModel:         requestModel,
			InboundEndpoint:      priorityInboundEndpoint(c),
			UseUpstreamTokenCost: !strings.HasPrefix(priorityInboundEndpoint(c), "/v1/images") && !IsGPTImageGenerationModel(routedModel),
		}
	}
	if err := s.priorityLatencyAdmission(priorityReq, latest); err != nil {
		return nil, err
	}
	if !s.openAIResponsesToolsProtocolCompatible(ctx, latest, routedModel, false) {
		return nil, denyOpenAITurn(openAIResponsesToolsProtocolMismatch)
	}
	if s != nil {
		if raw, ok := s.openaiAccountRuntimeBlockUntil.Load(latest.ID); ok {
			if until, valid := raw.(time.Time); valid && time.Now().Before(until) {
				return nil, denyOpenAITurn("account_runtime_blocked")
			}
		}
		if s.getOpenAIAccountModelTransientState().isBlocked(latest.ID, openAIAccountModelTransientModel(outboundModel), time.Now()) {
			return nil, denyOpenAITurn("model_runtime_blocked")
		}
	}
	if openAIAccountOutboundModelRateLimited(ctx, latest, requestModel, outboundModel) {
		return nil, denyOpenAITurn("model_rate_limited")
	}
	if authoritative {
		admitted := bindOpenAITurnCredentialParent(latest, parent)
		if admitted == nil {
			return nil, denyOpenAITurn("credential_snapshot_unavailable")
		}
		return s.prepareAuthConnection(ctx, c, admitted, selected, outboundModel)
	}
	return s.prepareAuthConnection(ctx, c, latest, selected, outboundModel)
}

// Routing identity deliberately excludes refreshable authentication secrets.
// The digest is only compared in memory and is never logged.
func openAITurnRouteFingerprint(a *Account) [32]byte {
	if a == nil {
		return [32]byte{}
	}
	routeExtra := make(map[string]any)
	for _, key := range []string{
		codexFingerprintSeedExtraKey, codexFingerprintModeExtraKey,
		OpenAISIWCEnabledKey, "openai_passthrough", "openai_oauth_passthrough", "openai_excel_bps", "openai_excel_bps_models", "openai_excel_bps_mihomo",
		"openai_prism_browser", "openai_prism_browser_models",
		"openai_oauth_responses_websockets_v2_mode", "openai_apikey_responses_websockets_v2_mode",
		"openai_oauth_responses_websockets_v2_enabled", "openai_apikey_responses_websockets_v2_enabled",
		"responses_websockets_v2_enabled", "openai_ws_enabled", "openai_ws_force_http",
		"openai_compact_mode", "openai_compact_supported",
		"openai_responses_mode", "openai_responses_supported",
		"openai_responses_flatten_namespaces", "enable_tls_fingerprint", "tls_fingerprint_profile_id",
		"codex_cli_only", "codex_cli_only_allow_app_server",
	} {
		if value, ok := a.Extra[key]; ok {
			routeExtra[key] = value
		}
	}
	proxyURL := ""
	if a.Proxy != nil {
		proxyURL = a.Proxy.URL()
	}
	routeCredentials := make(map[string]any)
	for key, value := range a.Credentials {
		switch key {
		case "access_token", "refresh_token", "id_token", "_token_version",
			"expires_at", "expires_in", "token_type", "scope":
			continue
		}
		if IsSensitiveCredentialKey(key) || strings.HasPrefix(key, "_token_") {
			continue
		}
		routeCredentials[key] = value
	}
	b, _ := json.Marshal(struct {
		Platform, Type string
		Parent, Proxy  *int64
		Credentials    map[string]any
		RouteExtra     map[string]any
		ProxyURL       string
	}{a.Platform, a.Type, a.ParentAccountID, a.ProxyID, routeCredentials, routeExtra, proxyURL})
	return sha256.Sum256(b)
}
