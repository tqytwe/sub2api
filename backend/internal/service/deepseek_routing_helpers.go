package service

import (
	"context"
	"strings"

	"github.com/tidwall/gjson"
)

// upstreamRoutingModel returns the mapped upstream model only for providers
// whose protocol selection is model-routed. Other providers route by ingress
// protocol and must not be affected by model aliases.
func upstreamRoutingModel(account *Account, body []byte, defaultMappedModel string) string {
	if account == nil || !(account.IsOpenCodeGo() || account.IsCommandCode()) {
		return ""
	}
	requested := strings.TrimSpace(gjson.GetBytes(body, "model").String())
	mapped := resolveOpenAIForwardModel(account, requested, defaultMappedModel)
	return normalizeOpenAIModelForUpstream(account, mapped)
}

// resolveUpstreamProtocolFor is the gateway's shared protocol decision point.
// Model-routed aggregators use their model routing policy; provider-routed
// accounts use their configured/adaptive protocol and ingress shape.
func (s *OpenAIGatewayService) resolveUpstreamProtocolFor(ctx context.Context, account *Account, inbound, model string) string {
	if account == nil {
		return APIProtocolChatCompletions
	}
	if account.IsOpenCodeGo() || account.IsCommandCode() {
		return s.modelRoutedUpstreamProtocol(ctx, account, inbound, model)
	}
	return resolveProviderUpstreamProtocol(account, inbound)
}

func resolveProviderUpstreamProtocol(account *Account, inbound string) string {
	if account.IsAdaptiveAPIProtocol() {
		if account.SupportsNativeCNResponses() && (inbound == APIProtocolResponses || inbound == APIProtocolChatCompletions) {
			return inbound
		}
		if inbound == APIProtocolAnthropic && account.GetAnthropicProtocolBaseURL() != "" {
			return APIProtocolAnthropic
		}
		return APIProtocolChatCompletions
	}
	if account.IsAnthropicProtocol() {
		return APIProtocolAnthropic
	}
	if shouldForwardOpenAIResponsesViaRawChatCompletions(account) {
		return APIProtocolChatCompletions
	}
	return APIProtocolResponses
}

func isDeepSeekResponsesUpstream(account *Account, requestedModel string) bool {
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if account.Platform == PlatformDeepseek {
		return account.UsesNativeCNResponses()
	}
	if !account.IsOpenAICompatible() {
		return false
	}
	if isDeepseekOfficialHost(account.GetOpenAIBaseURL()) {
		return true
	}
	model := strings.TrimSpace(requestedModel)
	if model == "" {
		return false
	}
	mapped := account.GetMappedModel(model)
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(mapped)), "deepseek-")
}

func shouldForwardDeepSeekResponsesLiteViaChatCompletions(account *Account, body []byte) bool {
	if !isDeepSeekResponsesUpstream(account, gjson.GetBytes(body, "model").String()) {
		return false
	}
	for _, item := range gjson.GetBytes(body, "input").Array() {
		if strings.TrimSpace(item.Get("type").String()) == "additional_tools" && len(item.Get("tools").Array()) > 0 {
			return true
		}
	}
	return false
}

func shouldForwardDeepSeekResponsesCompactViaChatCompletions(account *Account, body []byte) bool {
	if !isDeepSeekResponsesUpstream(account, gjson.GetBytes(body, "model").String()) {
		return false
	}
	return HasCompactionTriggerInInput(body)
}
