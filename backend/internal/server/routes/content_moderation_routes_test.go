package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestContentModerationRoutesRequireAdminAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handlers := &handler.Handlers{Admin: &handler.AdminHandlers{
		ContentModeration: adminhandler.NewContentModerationHandler(nil),
	}}
	adminAuth := servermiddleware.AdminAuthMiddleware(func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			servermiddleware.AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization required")
			return
		}
		servermiddleware.AbortWithError(c, http.StatusForbidden, "FORBIDDEN", "Admin access required")
	})
	auditLog := servermiddleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUp := servermiddleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
	RegisterAdminRoutes(router.Group("/api/v1"), handlers, adminAuth, auditLog, stepUp, nil, nil)

	for _, route := range []struct{ method, path string }{
		{method: http.MethodGet, path: "/api/v1/admin/risk-control/accounts/search"},
		{method: http.MethodGet, path: "/api/v1/admin/risk-control/users"},
		{method: http.MethodGet, path: "/api/v1/admin/risk-control/users/27"},
		{method: http.MethodPost, path: "/api/v1/admin/risk-control/users/27/unban"},
		{method: http.MethodPost, path: "/api/v1/admin/risk-control/users/27/actions"},
	} {
		for _, tc := range []struct {
			name, auth string
			wantStatus int
		}{
			{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
			{name: "non-admin", auth: "Bearer user-token", wantStatus: http.StatusForbidden},
		} {
			t.Run(route.path+"/"+tc.name, func(t *testing.T) {
				recorder := httptest.NewRecorder()
				request := httptest.NewRequest(route.method, route.path, nil)
				if tc.auth != "" {
					request.Header.Set("Authorization", tc.auth)
				}
				router.ServeHTTP(recorder, request)
				require.Equal(t, tc.wantStatus, recorder.Code)
			})
		}
	}
}

func TestContentModerationAccountSearchRoute(t *testing.T) {
	router := gin.New()
	admin := router.Group("/api/v1/admin", func(c *gin.Context) {
		if c.GetHeader("X-Test-Admin") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
	})
	registerContentModerationRoutes(admin, &handler.Handlers{Admin: &handler.AdminHandlers{
		ContentModeration: adminhandler.NewContentModerationHandler(nil),
	}})
	const path = "/api/v1/admin/risk-control/accounts/search"
	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, path, nil))
	require.Equal(t, http.StatusUnauthorized, unauthenticated.Code)
	request := httptest.NewRequest(http.MethodGet, path+"?group_ids=invalid", nil)
	request.Header.Set("X-Test-Admin", "1")
	invalid := httptest.NewRecorder()
	router.ServeHTTP(invalid, request)
	require.Equal(t, http.StatusBadRequest, invalid.Code)
	require.Contains(t, invalid.Body.String(), "Invalid group_ids")
}
