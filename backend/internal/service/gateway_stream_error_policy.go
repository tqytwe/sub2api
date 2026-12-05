package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/requestledger"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func isAnthropicStructuredSafetyRejection(body []byte) bool {
	switch strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "error.type").String())) {
	case "cyber_policy", "content_policy_violation", "content_policy_error", "safety_error", "safety_violation":
		return true
	default:
		return false
	}
}

func anthropicStreamErrorStatus(errorType string) int {
	switch errorType {
	case "overloaded_error":
		return 529
	case "rate_limit_error":
		return http.StatusTooManyRequests
	case "authentication_error":
		return http.StatusUnauthorized
	case "permission_error":
		return http.StatusForbidden
	case "api_error":
		return http.StatusInternalServerError
	case "timeout_error":
		return http.StatusGatewayTimeout
	default:
		return 0
	}
}

// sseStreamErrorEventFailover records an error frame with its semantic status.
// Once output has started, only an explicit after_stream rule may cool an account.
func (s *GatewayService) sseStreamErrorEventFailover(ctx context.Context, c *gin.Context, account *Account, resp *http.Response, rawData, model string, outputStarted bool) *UpstreamFailoverError {
	body := []byte(rawData)
	errorType := strings.TrimSpace(gjson.GetBytes(body, "error.type").String())
	status := http.StatusForbidden
	if errorType == "stream_incomplete" {
		status = http.StatusBadGateway
	}
	if !outputStarted && errorType == "overloaded_error" {
		status = 529
		if s.rateLimitService != nil {
			s.handleFailoverSideEffects(ctx, &http.Response{
				Request: resp.Request, StatusCode: status, Header: resp.Header.Clone(),
				Body: io.NopCloser(bytes.NewReader(body)),
			}, account, model)
		}
	} else if outputStarted && s.rateLimitService != nil {
		if semanticStatus := anthropicStreamErrorStatus(errorType); semanticStatus != 0 {
			phase := context.WithValue(ctx, tempUnschedMidstreamOptInKey{}, true)
			s.rateLimitService.HandleTempUnschedulable(phase, account, semanticStatus, body, model)
		}
	}

	detail := ""
	if s.cfg != nil && s.cfg.Gateway.LogUpstreamErrorBody {
		limit := s.cfg.Gateway.LogUpstreamErrorBodyMaxBytes
		if limit <= 0 {
			limit = 2048
		}
		detail = truncateString(rawData, limit)
	}
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		LedgerReceipt:      requestledger.ResponseReceipt(resp),
		ProxyID:            opsUpstreamProxyID(account),
		ProxyName:          opsUpstreamProxyName(account),
		Platform:           account.Platform,
		AccountID:          account.ID,
		AccountName:        account.Name,
		UpstreamStatusCode: status,
		UpstreamRequestID:  resp.Header.Get("x-request-id"),
		Kind:               "stream_error",
		Message:            sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(body))),
		Detail:             detail,
	})
	logger.LegacyPrintf("service.gateway", "[Forward] SSE error event in stream: account_id=%d request_id=%s status=%d output_started=%t",
		account.ID, resp.Header.Get("x-request-id"), status, outputStarted)
	return &UpstreamFailoverError{StatusCode: status, ResponseBody: body}
}
