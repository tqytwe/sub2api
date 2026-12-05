package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type regionalAPIKeyAuthenticator interface {
	GetRegionalByKey(context.Context, string) (*service.APIKey, error)
}

// RegionalAPIKeyAuth checks identity and ACL using only the local replica.
// Mount a separate serving gate before any primary-backed gateway handlers.
func RegionalAPIKeyAuth(svc regionalAPIKeyAuthenticator, cfg *config.Config) gin.HandlerFunc {
	return regionalAPIKeyAuth(svc.GetRegionalByKey, cfg, false, func(c *gin.Context, auth *service.APIKey) {
		c.Set(string(ContextKeyAPIKey), auth)
		c.Set(string(ContextKeyUser), AuthSubject{UserID: auth.User.ID, Concurrency: auth.User.Concurrency})
		c.Set(string(ContextKeyUserRole), auth.User.Role)
		ctx := context.WithValue(c.Request.Context(), ctxkey.UserID, auth.User.ID)
		c.Request = c.Request.WithContext(service.WithAPIKeyGroupConstraint(ctx, auth))
		setGroupContext(c, auth.Group)
		c.Next()
	})
}

// regionalAPIKeyPreview stops before scheduling or charging, which require
// regional account ownership and quota authority.
func regionalAPIKeyPreview(lookup func(context.Context, string) (*service.APIKey, error), cfg *config.Config, googleStyle bool) gin.HandlerFunc {
	return regionalAPIKeyAuth(lookup, cfg, googleStyle, func(c *gin.Context, _ *service.APIKey) {
		if googleStyle {
			abortWithGoogleError(c, http.StatusServiceUnavailable, "Regional gateway admission is not enabled")
			return
		}
		AbortWithError(c, http.StatusServiceUnavailable, "REGIONAL_ADMISSION_UNAVAILABLE", "Regional gateway admission is not enabled")
	})
}

func regionalAPIKeyAuth(lookup func(context.Context, string) (*service.APIKey, error), cfg *config.Config, googleStyle bool, authenticated func(*gin.Context, *service.APIKey)) gin.HandlerFunc {
	return func(c *gin.Context) {
		reject := func(status int, code, message string) {
			if googleStyle {
				abortWithGoogleError(c, status, message)
				return
			}
			AbortWithError(c, status, code, message)
		}
		if apiKeyHeadersTooLarge(c) {
			reject(http.StatusUnauthorized, "INVALID_API_KEY", "Invalid API key")
			return
		}
		if c.Query("key") != "" || c.Query("api_key") != "" {
			reject(http.StatusBadRequest, "api_key_in_query_deprecated", "Use an API key header")
			return
		}
		var key string
		if parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			key = strings.TrimSpace(parts[1])
		}
		if key == "" {
			key = c.GetHeader("x-api-key")
		}
		if key == "" {
			key = c.GetHeader("x-goog-api-key")
		}
		if key == "" || len(key) > service.MaxAPIKeyCredentialBytes {
			reject(http.StatusUnauthorized, "INVALID_API_KEY", "Invalid API key")
			return
		}
		auth, err := lookup(c.Request.Context(), key)
		if errors.Is(err, service.ErrAPIKeyNotFound) {
			reject(http.StatusUnauthorized, "INVALID_API_KEY", "Invalid API key")
			return
		}
		if err != nil || auth == nil || auth.User == nil {
			reject(http.StatusServiceUnavailable, "REGIONAL_AUTH_UNAVAILABLE", "Regional authorization unavailable")
			return
		}
		if len(auth.ConfiguredGroupIDs()) > 1 {
			reject(http.StatusServiceUnavailable, "MULTI_GROUP_ROUTING_UNAVAILABLE", "Multi-group routing is unavailable on this regional gateway")
			return
		}
		if len(auth.IPWhitelist) > 0 || len(auth.IPBlacklist) > 0 {
			allowed, _ := ip.CheckIPRestrictionWithCompiledRules(ip.GetSecurityClientIP(c, cfg.TrustForwardedIPForAPIKeyACL()), auth.CompiledIPWhitelist, auth.CompiledIPBlacklist)
			if !allowed {
				reject(http.StatusForbidden, "ACCESS_DENIED", "Access denied")
				return
			}
		}
		authenticated(c, auth)
	}
}
