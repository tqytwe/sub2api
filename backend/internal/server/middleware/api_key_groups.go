package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const gatewayUsageRecordsPath = "/v1/usage/records"

// IsGatewayUsagePath identifies the two read-only gateway usage endpoints.
func IsGatewayUsagePath(path string) bool {
	return path == "/v1/usage" || path == gatewayUsageRecordsPath
}

func isMultiGroupBillingInfoRequest(c *gin.Context, key *service.APIKey) bool {
	return c.Request.URL.Path == "/v1/sub2api/billing" && len(key.ConfiguredGroupIDs()) > 1
}

const deferredAPIKeyRequestGroup = "deferred_api_key_request_group"

// SetDeferredAPIKeyRequestGroup delays model-dependent selection until the first
// WebSocket response.create frame, while identity authentication stays in auth.
func SetDeferredAPIKeyRequestGroup(c *gin.Context, resolve func([]string) (*service.APIKey, error)) {
	c.Set(deferredAPIKeyRequestGroup, resolve)
}

func ResolveDeferredAPIKeyRequestGroup(c *gin.Context, models []string) (*service.APIKey, error) {
	if value, ok := c.Get(deferredAPIKeyRequestGroup); ok {
		resolve, _ := value.(func([]string) (*service.APIKey, error))
		selected, err := resolve(models)
		if err != nil {
			return nil, err
		}
		delete(c.Keys, deferredAPIKeyRequestGroup)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), apiKeyQueueSelectedGroupKey{}, captureAPIKeyQueueIdentity(selected)))
		return selected, nil
	}
	key, _ := GetAPIKeyFromContext(c)
	return key, nil
}

const deferredAPIKeyRequestGroupByID = "deferred_api_key_request_group_by_id"

func ResolveDeferredAPIKeyRequestGroupByID(c *gin.Context, id int64) (*service.APIKey, error) {
	resolve, ok := c.Get(deferredAPIKeyRequestGroupByID)
	if !ok {
		return nil, infraerrors.Forbidden("API_KEY_GROUP_CHANGED", "Live call group is no longer available")
	}
	resolver, _ := resolve.(func(int64) (*service.APIKey, error))
	key, err := resolver(id)
	if err == nil {
		delete(c.Keys, deferredAPIKeyRequestGroupByID)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), apiKeyQueueSelectedGroupKey{}, captureAPIKeyQueueIdentity(key)))
	}
	return key, err
}

func hasDeferredAPIKeyRequestGroup(c *gin.Context) bool {
	_, ok := c.Get(deferredAPIKeyRequestGroup)
	_, pinned := c.Get(deferredAPIKeyRequestGroupByID)
	return ok || pinned
}

func isAPIKeyResponsesWebSocket(c *gin.Context) bool {
	return c.Request.Method == http.MethodGet && strings.EqualFold(c.GetHeader("Upgrade"), "websocket") && strings.HasSuffix(c.Request.URL.Path, "/responses")
}

func selectAPIKeyRequestGroup(c *gin.Context, keys *service.APIKeyService, subscriptions *service.SubscriptionService, cfg *config.Config, key *service.APIKey, google bool) (*service.APIKey, error) {
	penaltyKey, err := applySecurityPenalty(c, keys, key)
	if err != nil {
		if google {
			abortWithGoogleError(c, infraerrors.Code(err), infraerrors.Message(err))
		} else {
			AbortWithError(c, infraerrors.Code(err), infraerrors.Reason(err), infraerrors.Message(err))
		}
		return nil, err
	}
	if penaltyKey == nil || c.IsAborted() {
		return nil, nil
	}
	key = penaltyKey
	if _, ok := c.Get("security_penalty.original_group_id"); ok {
		return key, nil
	}
	if len(key.ConfiguredGroupIDs()) < 2 || isMultiGroupBillingInfoRequest(c, key) || IsGatewayUsagePath(c.Request.URL.Path) || isAsyncImageTaskRead(c.Request.Method, c.Request.URL.Path) {
		return key, nil
	}
	if isMultiGroupModelListing(c, key) {
		groups, err := keys.ModelListingGroups(c.Request.Context(), key)
		if err != nil {
			AbortWithError(c, infraerrors.Code(err), infraerrors.Reason(err), infraerrors.Message(err))
			return nil, err
		}
		c.Set(modelListingGroupsKey, groups)
		SetOpsFallbackAPIKey(c, groups[0])
		return groups[0], nil
	}
	if c.Request.Method == http.MethodGet && c.Param("call_id") != "" && (strings.Contains(c.FullPath(), "/live/") || strings.Contains(c.FullPath(), "/realtime/calls/") || c.FullPath() == "/backend-api/codex/:call_id") {
		c.Set(deferredAPIKeyRequestGroupByID, func(id int64) (*service.APIKey, error) {
			selected, err := keys.PinAPIKeyGroup(c.Request.Context(), key, id)
			if err != nil {
				return nil, err
			}
			var subscription *service.UserSubscription
			if cfg.RunMode != config.RunModeSimple {
				subscription, err = validateSelectedGroupBilling(c.Request.Context(), selected, subscriptions, nil, cfg)
				if err != nil {
					return nil, err
				}
			}
			c.Set(string(ContextKeyAPIKey), selected)
			if subscription != nil {
				c.Set(string(ContextKeySubscription), subscription)
			} else {
				delete(c.Keys, string(ContextKeySubscription))
			}
			setGroupContext(c, selected.Group)
			SetOpsFallbackAPIKey(c, selected)
			return selected, nil
		})
		return key, nil
	}
	var models []string
	var body []byte
	if model := groupModelAllowlistModelFromParams(c); model != "" {
		models = []string{model}
	}
	if c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPatch {
		var ok bool
		body, ok = readAdmissionRequestBody(c)
		if !ok {
			return nil, nil
		}
		if len(models) == 0 {
			models = requestmodel.FromBodyCandidates(c.FullPath(), c.GetHeader("Content-Type"), body)
		}
		for _, model := range models {
			if service.IsExplicitImageGenerationIntent(c.Request.URL.Path, model, body) {
				c.Request = c.Request.WithContext(service.WithOpenAIImageGenerationIntent(c.Request.Context()))
				break
			}
		}
	}
	if isAPIKeyResponsesWebSocket(c) {
		SetDeferredAPIKeyRequestGroup(c, func(models []string) (*service.APIKey, error) {
			selected, err := resolveAPIKeyRequestGroup(c, keys, subscriptions, cfg, key, google, service.APIKeyModelCandidates(key, models), cfg.RunMode != config.RunModeSimple)
			if err != nil {
				return nil, err
			}
			var subscription *service.UserSubscription
			if cfg.RunMode != config.RunModeSimple {
				subscription, err = validateSelectedGroupBilling(c.Request.Context(), selected, subscriptions, keys, cfg)
				if err != nil {
					return nil, err
				}
			}
			c.Set(string(ContextKeyAPIKey), selected)
			if subscription != nil {
				c.Set(string(ContextKeySubscription), subscription)
			} else {
				delete(c.Keys, string(ContextKeySubscription))
			}
			setGroupContext(c, selected.Group)
			SetOpsFallbackAPIKey(c, selected)
			return selected, nil
		})
		return key, nil
	}
	if len(models) == 0 && c.Query("model") != "" {
		models = []string{c.Query("model")}
	}
	if service.IsAPIKeyModelPolicyPath(c.Request.URL.Path) {
		models = service.APIKeyModelCandidates(key, models)
	}
	checkBilling := cfg.RunMode != config.RunModeSimple && c.Request.Method != http.MethodGet && !strings.HasSuffix(c.Request.URL.Path, "/count_tokens")
	selected, err := resolveAPIKeyRequestGroup(c, keys, subscriptions, cfg, key, google, models, checkBilling)
	if err != nil {
		status := infraerrors.Code(err)
		message, reason := infraerrors.Message(err), infraerrors.Reason(err)
		if status >= 500 {
			message = "No selected group is currently available for this request"
		}
		if google {
			abortWithGoogleError(c, status, message)
		} else {
			AbortWithError(c, status, reason, message)
		}
		return nil, err
	}
	SetOpsFallbackAPIKey(c, selected)
	return selected, nil
}

func resolveAPIKeyRequestGroup(c *gin.Context, keys *service.APIKeyService, subscriptions *service.SubscriptionService, cfg *config.Config, key *service.APIKey, google bool, models []string, checkBilling bool) (*service.APIKey, error) {
	kind := "token"
	path := c.Request.URL.Path
	endpoint := apiKeyGroupRequestEndpoint(path)
	if strings.Contains(path, "/images/") {
		kind = "image"
	}
	if strings.Contains(path, "/videos") {
		kind = "video"
	}
	canRecoverBalance := false
	if checkBilling && key.User != nil && groupBalanceNeedsRecovery(key.User.Balance, cfg) {
		var err error
		canRecoverBalance, err = keys.CanRecoverAutoCreditAdmission(c.Request.Context(), key)
		if err != nil {
			return nil, infraerrors.ServiceUnavailable("AUTO_CREDIT_UNAVAILABLE", "Credit authorization unavailable")
		}
	}
	accepts := func(candidate *service.APIKey) bool {
		group := candidate.Group
		switch endpoint {
		case "audio", "audio_realtime":
			if group.Platform != service.PlatformOpenAI && group.Platform != service.PlatformGrok {
				return false
			}
		case "audio_openai":
			if group.Platform != service.PlatformOpenAI {
				return false
			}
		case "voice_grok":
			if group.Platform != service.PlatformGrok {
				return false
			}
		}
		if strings.HasSuffix(path, "/live") && (!group.AllowLive || (group.Platform != service.PlatformOpenAI && group.Platform != service.PlatformComposite)) {
			return false
		}
		// Match the existing endpoint handlers before ranking by multiplier.
		// Composite targets are checked by the endpoint-aware scheduler probe.
		if group.Platform != service.PlatformComposite {
			if isAPIKeyResponsesWebSocket(c) && group.Platform != service.PlatformOpenAI && group.Platform != service.PlatformGrok {
				return false
			}
			if kind == "image" && group.Platform != service.PlatformOpenAI && group.Platform != service.PlatformGrok {
				return false
			}
			if strings.HasSuffix(path, "/embeddings") && group.Platform != service.PlatformOpenAI {
				return false
			}
			if kind == "video" && group.Platform != service.PlatformGrok && (!strings.HasSuffix(path, "/videos") || group.Platform != service.PlatformOpenAI) {
				return false
			}
		}
		if group.Platform == service.PlatformOpenAI && (strings.HasSuffix(path, "/messages") || strings.HasSuffix(path, "/messages/count_tokens")) && !group.AllowMessagesDispatch {
			return false
		}
		if checkBilling && !group.IsSubscriptionType() && groupBalanceNeedsRecovery(candidate.User.Balance, cfg) && !canRecoverBalance {
			return false
		}
		if google && !groupAllowsGooglePlatform(path, group) {
			return false
		}
		if strings.HasPrefix(path, "/antigravity/") && group.Platform != service.PlatformAntigravity {
			return false
		}
		if (kind == "image" || service.OpenAIImageGenerationIntentFromContext(c.Request.Context())) && !service.GroupAllowsImageGeneration(group) {
			return false
		}
		return true
	}
	ctx := context.WithValue(c.Request.Context(), ctxkey.UserID, key.UserID)
	ctx = service.WithAPIKeyGroupEndpoint(ctx, endpoint)
	if isAPIKeyResponsesWebSocket(c) {
		ctx = service.WithAPIKeyGroupWebSocket(ctx)
	}
	return keys.SelectRequestGroup(ctx, key, models, kind, subscriptions, accepts, checkBilling)
}

const autoCreditAdmissionAttempted = "auto_credit.attempted"

// A group that cannot meet the billing reserve should not outrank a usable subscription.
func groupBalanceNeedsRecovery(balance float64, cfg *config.Config) bool {
	return balance <= 0 || cfg != nil && cfg.Billing.MinimumBalanceReserve > 0 && balance < cfg.Billing.MinimumBalanceReserve
}

func apiKeyGroupRequestEndpoint(path string) string {
	switch {
	case strings.HasSuffix(path, "/audio/translations"):
		return "audio_openai"
	case strings.HasSuffix(path, "/realtime"):
		return "audio_realtime"
	case strings.Contains(path, "/audio/"):
		return "audio"
	case strings.HasSuffix(path, "/tts") || strings.HasSuffix(path, "/stt") || strings.Contains(path, "/custom-voices"):
		return "voice_grok"
	case strings.HasSuffix(path, "/messages/count_tokens"):
		return service.CompositeRouteEndpointCountTokens
	case strings.HasSuffix(path, "/messages"):
		return service.CompositeRouteEndpointMessages
	case strings.Contains(path, "/responses"):
		return service.CompositeRouteEndpointResponses
	case strings.HasSuffix(path, "/chat/completions"):
		return service.CompositeRouteEndpointChatCompletions
	case strings.HasSuffix(path, "/embeddings"):
		return service.CompositeRouteEndpointEmbeddings
	case strings.Contains(path, "/images/"):
		return service.CompositeRouteEndpointImages
	case strings.HasSuffix(path, "/live"):
		return "live"
	case strings.HasSuffix(path, "/videos"):
		return "videos"
	case strings.Contains(path, "/videos/"):
		return "videos_grok"
	case strings.Contains(path, "/models/") && strings.Contains(path, ":"):
		return service.CompositeRouteEndpointGemini
	default:
		return service.CompositeRouteEndpointAny
	}
}

func validateSelectedGroupBilling(ctx context.Context, key *service.APIKey, subscriptions *service.SubscriptionService, credit *service.APIKeyService, cfg *config.Config) (*service.UserSubscription, error) {
	if key.Group.IsSubscriptionType() && subscriptions != nil {
		sub, err := subscriptions.GetActiveSubscription(ctx, key.UserID, key.Group.ID)
		if err != nil {
			return nil, err
		}
		maintenance, err := subscriptions.ValidateAndCheckLimits(sub, key.Group)
		if maintenance {
			sub, err = subscriptions.EnsureWindowMaintenance(ctx, sub)
			if err != nil {
				return nil, err
			}
			_, err = subscriptions.ValidateAndCheckLimits(sub, key.Group)
		}
		return sub, err
	}
	if apiKeyBalanceBelowAuthThreshold(key.User.Balance, cfg) {
		// A Responses WebSocket performs billing after first-frame group and
		// model policy checks. Do not issue credit during group resolution.
		if credit != nil {
			eligible, err := credit.CanRecoverAutoCreditAdmission(ctx, key)
			if err != nil {
				return nil, infraerrors.ServiceUnavailable("AUTO_CREDIT_UNAVAILABLE", "Credit authorization unavailable")
			}
			if eligible {
				return nil, nil
			}
		}
		return nil, infraerrors.Forbidden("INSUFFICIENT_BALANCE", "Insufficient account balance")
	}
	return nil, nil
}

func readAdmissionRequestBody(c *gin.Context) ([]byte, bool) {
	if c == nil || c.Request == nil || c.Request.Body == nil {
		return nil, true
	}
	body, err := httputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		status := http.StatusBadRequest
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			status = http.StatusRequestEntityTooLarge
		}
		c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"type": "invalid_request_error", "message": "Failed to read request body"}})
		return nil, false
	}
	requestmodel.ResetRequestBody(c.Request, body)
	return body, true
}

// pinGoogleCachedContentGroup prevents ordinary multi-group ranking from
// changing the group of an existing resource between requests.
func pinGoogleCachedContentGroup(c *gin.Context, keys *service.APIKeyService, key *service.APIKey, lookup GoogleCacheGroupLookup) (*service.APIKey, bool, error) {
	path := c.Request.URL.Path
	var name string
	switch {
	case strings.HasPrefix(path, "/v1beta/cachedContents/"):
		name = c.Param("cacheID")
		if name == "" {
			return key, false, nil
		}
	case c.Request.Method == http.MethodPost && strings.HasPrefix(path, "/v1beta/models/"):
		body, ok := readAdmissionRequestBody(c)
		if !ok {
			return key, false, nil
		}
		ref, err := service.FindGeminiCachedContentReference(body)
		if err != nil {
			abortWithGoogleError(c, http.StatusBadRequest, err.Error())
			return nil, true, err
		}
		if ref == nil {
			return key, false, nil
		}
		name = ref.Name
	default:
		return key, false, nil
	}
	id, err := lookup(c.Request.Context(), key.ID, name)
	if err != nil {
		if errors.Is(err, service.ErrGeminiCachedContentNotFound) {
			abortWithGoogleError(c, http.StatusForbidden, service.GeminiCachedContentNotFoundMessage)
		} else {
			abortWithGoogleError(c, http.StatusServiceUnavailable, "Unable to load cached content")
		}
		return nil, true, err
	}
	selected, err := keys.PinAPIKeyGroup(c.Request.Context(), key, id)
	if err != nil {
		if infraerrors.Code(err) < http.StatusInternalServerError {
			abortWithGoogleError(c, http.StatusForbidden, service.GeminiCachedContentNotFoundMessage)
		} else {
			abortWithGoogleError(c, http.StatusServiceUnavailable, "Unable to load cached content group")
		}
		return nil, true, err
	}
	if !groupAllowsGooglePlatform("/v1beta/cachedContents", selected.Group) {
		abortWithGoogleError(c, http.StatusForbidden, service.GeminiCachedContentNotFoundMessage)
		return nil, true, service.ErrGeminiCachedContentNotFound
	}
	return selected, true, nil
}

// groupAllowsGooglePlatform 决定 Google 入站（/v1beta）能否使用这个分组。
// Gemini、Antigravity、Composite 维持原语义。其他分组只在 /v1beta/models 上放行，
// 后续把请求转成该分组上游实际支持的协议，而不是一律打上游 /v1beta/models。
func groupAllowsGooglePlatform(path string, group *service.Group) bool {
	if group == nil {
		return false
	}
	if path == "/v1beta/cachedContents" || strings.HasPrefix(path, "/v1beta/cachedContents/") {
		return group.Platform == service.PlatformGemini
	}
	switch group.Platform {
	case service.PlatformGemini, service.PlatformAntigravity, service.PlatformComposite:
		return true
	}
	if strings.HasPrefix(path, "/antigravity/") {
		return false
	}
	if path != "/v1beta/models" && !strings.HasPrefix(path, "/v1beta/models/") {
		return false
	}
	return service.PlatformAcceptsGeminiInboundBridge(group.Platform)
}
