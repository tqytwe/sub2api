package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const openAIOAuthWSSSEAccelerationReason = "oauth_http_sse_acceleration"

type codexWSAnchorTurn struct {
	previousID, connID, cookie string
	proxyURL                   string
	scope                      string
	expires                    time.Time
	qualified                  bool
}
type codexWSAnchorContextKey struct{}

func codexWSAnchorFromContext(ctx context.Context) *codexWSAnchorTurn {
	v, _ := ctx.Value(codexWSAnchorContextKey{}).(*codexWSAnchorTurn)
	return v
}

func openAICapacityShedRuleBody(payload []byte) []byte {
	if !gjson.ValidBytes(payload) {
		return payload
	}
	errorFields := gjson.GetBytes(payload, "response.error")
	if !errorFields.IsObject() {
		errorFields = gjson.GetBytes(payload, "error")
	}
	var errorValue any
	if errorFields.IsObject() {
		errorValue = json.RawMessage(errorFields.Raw)
	} else {
		// Some compatible providers send flat errors instead of an error object.
		flat := make(map[string]json.RawMessage)
		for _, key := range []string{"code", "type", "message", "param", "headers"} {
			if value := gjson.GetBytes(payload, key); value.Exists() {
				flat[key] = json.RawMessage(value.Raw)
			}
		}
		errorValue = flat
	}
	body, err := marshalOpenAIUpstreamJSON(gin.H{"error": errorValue})
	if err != nil {
		return nil
	}
	return body
}
