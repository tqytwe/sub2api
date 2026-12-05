// Package routes provides HTTP route registration and handlers.
package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterAdminRoutes 注册管理员路由
func RegisterAdminRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	adminAuth middleware.AdminAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	stepUpAuth middleware.StepUpAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	// 插件 UI 使用短时能力 URL，仅提供经过安装校验的静态资源。
	v1.GET("/plugin-ui/:token/*path", h.Admin.Plugin.ServeUIAsset)
	if h != nil && h.Admin != nil && h.Admin.OpenAIOAuthReauth != nil {
		registerOpenAIOAuthReauthWorkerRoutes(v1, h)
	}

	admin := v1.Group("/admin")
	admin.Use(gin.HandlerFunc(adminAuth))
	// 面板全局按用户限流（默认管理员豁免，可在系统设置中关闭豁免）
	admin.Use(panelRateLimiter.Global())
	// 审计中间件挂在认证之后：所有管理面变更类操作 + 敏感读取入审计日志
	admin.Use(gin.HandlerFunc(auditLog))
	admin.Use(middleware.AdminComplianceGuard(settingService))
	if h != nil && h.Admin != nil && h.Admin.AccountOps != nil {
		registerAccountOpsRoutes(admin, h.Admin.AccountOps)
	}
	if h.RequestLedger != nil {
		admin.GET("/requests", h.RequestLedger.ListAdmin)
		admin.GET("/requests/:id", h.RequestLedger.GetAdmin)
		admin.GET("/requests/:id/routing", h.RequestLedger.RoutingAdmin)
		admin.GET("/requests/:id/identifiers", h.RequestLedger.IdentifierAdmin)
		admin.GET("/requests/:id/usage/:usage_id", h.RequestLedger.UsageAdmin)
	}
	// 受限密钥的账户操作走独立资源校验，普通管理员保持原处理器。
	admin.Use(h.Admin.Account.ScopedAdminKeyAccounts)
	{
		if h.PelicanShowcase != nil && h.Admin != nil && h.Admin.PelicanGroupTest != nil {
			registerPelicanShowcaseRoutes(admin, h)
		}
		// 部署与运营合规确认
		registerAdminComplianceRoutes(admin, h)

		// 仪表盘
		registerDashboardRoutes(admin, h)

		// 用户管理
		registerUserManagementRoutes(admin, h)

		// 分组管理
		registerGroupRoutes(admin, h)

		// 账号管理
		registerAccountRoutes(admin, h, stepUpAuth)

		// 公告管理
		registerAnnouncementRoutes(admin, h)
		registerSupportTicketRoutes(admin, h)

		// OpenAI OAuth
		registerOpenAIOAuthRoutes(admin, h)

		// Gemini OAuth
		registerGeminiOAuthRoutes(admin, h)

		// Antigravity OAuth
		registerAntigravityOAuthRoutes(admin, h)

		// Grok OAuth
		registerGrokOAuthRoutes(admin, h)

		// 国产供应商（kimi/zhipu/deepseek）额度与余额
		registerCNProviderRoutes(admin, h)

		// 代理管理
		registerProxyRoutes(admin, h, stepUpAuth)

		// IP 风险检测、策略和可回滚处置
		registerIPRiskRoutes(admin, h)

		// 卡密管理
		registerRedeemCodeRoutes(admin, h)

		// 优惠码管理
		registerPromoCodeRoutes(admin, h)

		// 系统设置
		registerSettingsRoutes(admin, h, stepUpAuth)
		registerKeyRiskRoutes(admin, h)

		// 数据管理
		registerDataManagementRoutes(admin, h, stepUpAuth)

		// 数据库备份恢复
		registerBackupRoutes(admin, h, stepUpAuth)

		// 运维监控（Ops）
		registerOpsRoutes(admin, h)

		// 系统管理
		registerSystemRoutes(admin, h)

		// 订阅管理
		registerSubscriptionRoutes(admin, h)

		// 使用记录管理
		registerUsageRoutes(admin, h)

		// 用户属性管理
		registerUserAttributeRoutes(admin, h)

		// 错误透传规则管理
		registerErrorPassthroughRoutes(admin, h)

		// TLS 指纹模板管理
		registerTLSFingerprintProfileRoutes(admin, h)

		// 本地进程插件管理
		registerPluginRoutes(admin, h, stepUpAuth)

		// API Key 管理
		registerAdminAPIKeyRoutes(admin, h)

		// 定时测试计划
		registerScheduledTestRoutes(admin, h)

		// 渠道管理
		registerChannelRoutes(admin, h)

		// 渠道监控
		registerChannelMonitorRoutes(admin, h, settingService)
		registerChannelMonitorV2Routes(admin, h, settingService)
		registerChannelMonitorV3Routes(admin, h, settingService)

		// 风控中心
		registerContentModerationRoutes(admin, h)

		// 独立提示词输入审计
		registerPromptAuditRoutes(admin, h)

		// 邀请返利（专属用户管理）
		registerAffiliateRoutes(admin, h, stepUpAuth)
		registerMobileAttributionRoutes(admin, h)

		registerAdminPlayRoutes(admin, h, stepUpAuth)

		registerWithdrawalRoutes(admin, h, stepUpAuth)

		registerFundRoutes(admin, h, stepUpAuth)

		registerModelPlazaAdminRoutes(admin, h)

		// 操作审计日志
		registerAuditLogRoutes(admin, h, stepUpAuth)
	}
}

func registerKeyRiskRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	if h == nil || h.Admin == nil || h.Admin.Setting == nil {
		return
	}
	settings := admin.Group("/settings")
	settings.GET("/key-risk", h.Admin.Setting.GetKeyRisk)
	settings.PUT("/key-risk", h.Admin.Setting.SaveKeyRisk)
	settings.POST("/key-risk/:id", h.Admin.Setting.ActOnKeyRisk)
}

func registerMobileAttributionRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	attribution := admin.Group("/mobile-attribution")
	{
		attribution.GET("/installations", h.Admin.MobileAttribution.Installations)
		attribution.GET("/funnel", h.Admin.MobileAttribution.Funnel)
	}
}

func registerPelicanShowcaseRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	admin.GET("/pelican-showcase/settings", h.PelicanShowcase.GetSettings)
	admin.PUT("/pelican-showcase/settings", h.PelicanShowcase.UpdateSettings)
	admin.DELETE("/pelican-showcase/items/:id", h.PelicanShowcase.DeleteItem)
	admin.GET("/pelican-group-tests", h.Admin.PelicanGroupTest.ListPlans)
	admin.POST("/pelican-group-tests", h.Admin.PelicanGroupTest.CreatePlan)
	admin.PUT("/pelican-group-tests/:id", h.Admin.PelicanGroupTest.UpdatePlan)
	admin.DELETE("/pelican-group-tests/:id", h.Admin.PelicanGroupTest.DeletePlan)
	admin.POST("/pelican-group-tests/:id/run", h.Admin.PelicanGroupTest.RunPlan)
	admin.GET("/pelican-group-test-results", h.Admin.PelicanGroupTest.ListResults)
	admin.GET("/pelican-group-test-results/:id", h.Admin.PelicanGroupTest.GetResult)
}

func registerIPRiskRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	ipRisk := admin.Group("/ip-risk")
	{
		ipRisk.GET("/overview", h.Admin.IPRisk.GetOverview)
		ipRisk.GET("/runtime", h.Admin.IPRisk.GetRuntime)
		ipRisk.GET("/cases", h.Admin.IPRisk.ListCases)
		ipRisk.GET("/cases/:id", h.Admin.IPRisk.GetCase)
		ipRisk.POST("/cases/:id/actions/preview", h.Admin.IPRisk.PreviewAction)
		ipRisk.POST("/cases/:id/actions", h.Admin.IPRisk.ExecuteAction)
		ipRisk.POST("/scans", h.Admin.IPRisk.StartScan)
		ipRisk.GET("/scans/:id", h.Admin.IPRisk.GetScan)
		ipRisk.GET("/config", h.Admin.IPRisk.GetConfig)
		ipRisk.PUT("/config", h.Admin.IPRisk.UpdateConfig)
		ipRisk.GET("/policies", h.Admin.IPRisk.ListPolicies)
		ipRisk.POST("/policies", h.Admin.IPRisk.CreatePolicy)
		ipRisk.PUT("/policies/:id", h.Admin.IPRisk.UpdatePolicy)
		ipRisk.DELETE("/policies/:id", h.Admin.IPRisk.DeletePolicy)
		ipRisk.GET("/actions", h.Admin.IPRisk.ListActions)
		ipRisk.POST("/actions/:id/rollback", h.Admin.IPRisk.RollbackAction)
	}
}

func registerFundRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	funds := admin.Group("/funds")
	{
		funds.GET("/refund-requests", h.Admin.Fund.ListRefunds)
		funds.GET("/refund-requests/:request_no", h.Admin.Fund.GetRefund)
		funds.POST("/refund-requests/:request_no/approve", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.ApproveRefund)
		funds.POST("/refund-requests/:request_no/reject", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.RejectRefund)
		funds.GET("/refund-requests/:request_no/payout-sensitive", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.GetRefundPayoutSensitive)
		funds.POST("/refund-requests/:request_no/mark-paid", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.MarkRefundPaid)
		funds.POST("/gifts", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.GrantGift)
		funds.POST("/compensations", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.GrantCompensation)
		funds.POST("/offline-recharges", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.GrantOfflineRecharge)
		funds.GET("/accounts/search", h.Admin.Fund.SearchAccounts)
		funds.GET("/operations", h.Admin.Fund.ListOperations)
		funds.GET("/operations/:operation_no", h.Admin.Fund.GetOperation)
		funds.GET("/operations/:operation_no/sensitive", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.GetOperationSensitive)
		funds.POST("/operations/:operation_no/corrections", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.CorrectOperation)
		funds.POST("/operations/:operation_no/corrections/retry", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.RetryOperationCorrection)
		funds.POST("/operations/:operation_no/corrections/cancel", gin.HandlerFunc(stepUpAuth), h.Admin.Fund.CancelOperationCorrection)
	}
}

func registerWithdrawalRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	withdrawals := admin.Group("/withdrawals")
	{
		withdrawals.GET("", h.Admin.Withdrawal.List)
		withdrawals.GET("/settings", h.Admin.Withdrawal.GetSettings)
		withdrawals.PUT("/settings", h.Admin.Withdrawal.UpdateSettings)
		withdrawals.POST("/user-settings/batch", h.Admin.Withdrawal.BatchUpdateUserSettings)
		withdrawals.GET("/users/:id/settings", h.Admin.Withdrawal.GetUserSettings)
		withdrawals.PUT("/users/:id/settings", h.Admin.Withdrawal.UpdateUserSettings)
		withdrawals.POST("/users/:id/recompute", h.Admin.Withdrawal.DryRunUserRecompute)
		withdrawals.POST("/users/:id/recompute/execute", gin.HandlerFunc(stepUpAuth), h.Admin.Withdrawal.ExecuteUserRecompute)
		withdrawals.GET("/:id", h.Admin.Withdrawal.Get)
		withdrawals.POST("/:id/approve", gin.HandlerFunc(stepUpAuth), h.Admin.Withdrawal.Approve)
		withdrawals.POST("/:id/reject", gin.HandlerFunc(stepUpAuth), h.Admin.Withdrawal.Reject)
		withdrawals.GET("/:id/payout-sensitive", gin.HandlerFunc(stepUpAuth), h.Admin.Withdrawal.GetSensitivePayout)
		withdrawals.POST("/:id/mark-paid", gin.HandlerFunc(stepUpAuth), h.Admin.Withdrawal.MarkPaid)
	}
}

func registerModelPlazaAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	catalog := admin.Group("/model-plaza")
	{
		catalog.GET("", h.Admin.ModelCatalog.List)
		catalog.PUT("", h.Admin.ModelCatalog.Upsert)
		catalog.DELETE("/:id", h.Admin.ModelCatalog.Delete)
		catalog.POST("/batch-visibility", h.Admin.ModelCatalog.BatchVisibility)
		catalog.POST("/batch-groups", h.Admin.ModelCatalog.BatchGroups)
		catalog.POST("/sync-jobs", h.Admin.ModelCatalog.CreateSyncJob)
		catalog.GET("/sync-jobs/:id", h.Admin.ModelCatalog.GetSyncJob)
		catalog.GET("/discoveries", h.Admin.ModelCatalog.ListDiscoveries)
		catalog.POST("/discoveries/import", h.Admin.ModelCatalog.ImportDiscoveries)
	}
}

func registerAdminPlayRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	play := admin.Group("/play")
	{
		play.GET("/blindbox/pool", h.Admin.Play.GetBlindboxPool)
		play.PUT("/blindbox/pool", h.Admin.Play.UpdateBlindboxPool)
		play.GET("/campaigns", h.Admin.Play.ListCampaigns)
		play.POST("/campaigns", gin.HandlerFunc(stepUpAuth), h.Admin.Play.CreateCampaign)
		play.PUT("/campaigns/:id", gin.HandlerFunc(stepUpAuth), h.Admin.Play.UpdateCampaign)
		play.DELETE("/campaigns/:id", gin.HandlerFunc(stepUpAuth), h.Admin.Play.DeleteCampaign)
		play.GET("/quiz/questions", h.Admin.Play.ListQuizQuestions)
		play.POST("/quiz/questions", h.Admin.Play.CreateQuizQuestion)
		play.PUT("/quiz/questions/:id", h.Admin.Play.UpdateQuizQuestion)
		play.DELETE("/quiz/questions/:id", h.Admin.Play.DeleteQuizQuestion)
		play.GET("/summary", h.Admin.Play.Summary)
		play.GET("/growth/cohort", h.Admin.Play.GrowthCohort)
		play.GET("/growth/governance", h.Admin.Play.GrowthGovernance)
		play.GET("/growth/reward-readiness", h.Admin.Play.RewardReadiness)
		play.POST("/growth/governance/approve", gin.HandlerFunc(stepUpAuth), h.Admin.Play.ApproveGrowthGovernance)
		play.POST("/growth/governance/revoke", gin.HandlerFunc(stepUpAuth), h.Admin.Play.RevokeGrowthGovernance)
		play.GET("/membership/overview", h.Admin.Play.MembershipOverview)
		play.GET("/membership/users", h.Admin.Play.MembershipUsers)
		play.GET("/membership/users/:id", h.Admin.Play.MembershipUser)
		play.GET("/membership/vip-config", h.Admin.Play.VIPConfig)
		play.POST("/membership/vip-config/preview", h.Admin.Play.PreviewVIPConfig)
		play.PUT("/membership/vip-config", gin.HandlerFunc(stepUpAuth), h.Admin.Play.PublishVIPConfig)
		play.GET("/app-analytics", h.Admin.Play.AppAnalytics)
		play.GET("/arena/users/:id/report", h.Admin.Play.ArenaUserReport)
		play.GET("/arena/periods/:id/accounting-preview", h.Admin.Play.ArenaAccountingPreview)
		play.POST("/arena/periods/:id/accounting-activate", gin.HandlerFunc(stepUpAuth), h.Admin.Play.ActivateArenaAccounting)
		play.GET("/arena/periods", h.Admin.Play.ListArenaPeriods)
		play.GET("/arena/leaderboard", h.Admin.Play.ArenaLeaderboard)
		play.GET("/arena/rewards", h.Admin.Play.GetArenaRewardSettings)
		play.PUT("/arena/rewards", gin.HandlerFunc(stepUpAuth), h.Admin.Play.UpdateArenaRewardSettings)
		play.POST("/arena/settle", gin.HandlerFunc(stepUpAuth), h.Admin.Play.ArenaSettle)
		play.GET("/checkin/records", h.Admin.Play.ListCheckinRecords)
		play.POST("/checkin/repair-preview", h.Admin.Play.PreviewCheckinRepair)
		play.POST("/checkin/repair", gin.HandlerFunc(stepUpAuth), h.Admin.Play.RepairCheckins)
		play.GET("/checkin/milestones", h.Admin.Play.GetCheckinMilestoneSettings)
		play.PUT("/checkin/milestones", gin.HandlerFunc(stepUpAuth), h.Admin.Play.UpdateCheckinMilestoneSettings)
		play.GET("/mobile-feedback", h.Admin.Play.ListMobileFeedback)
		play.GET("/mobile-feedback/:id", h.Admin.Play.GetMobileFeedback)
		play.PATCH("/mobile-feedback/:id", h.Admin.Play.UpdateMobileFeedback)
		play.GET("/mobile-releases", h.Admin.Play.ListMobileReleases)
		play.POST("/mobile-releases/upload", h.Admin.Play.UploadMobileRelease)
		play.POST("/mobile-releases/:id/publish", h.Admin.Play.PublishMobileRelease)
		play.POST("/mobile-releases/:id/pause", h.Admin.Play.PauseMobileRelease)
		play.POST("/mobile-releases/:id/retire", h.Admin.Play.RetireMobileRelease)
		play.GET("/teams", h.Admin.Play.ListTeams)
		play.GET("/teams/:id", h.Admin.Play.GetTeam)
		play.GET("/teams/:id/member-candidates", h.Admin.Play.ListTeamMemberCandidates)
		play.POST("/teams/:id/members", h.Admin.Play.AddOrMoveTeamMember)
		play.GET("/teams/:id/events", h.Admin.Play.ListTeamEvents)
		play.GET("/teams/:id/settlements", h.Admin.Play.GetTeamSettlements)
		play.GET("/team-rewards/settings", h.Admin.Play.GetTeamRewardSettings)
		play.PUT("/team-rewards/settings", h.Admin.Play.UpdateTeamRewardSettings)
		play.GET("/team-rewards/settlements", h.Admin.Play.ListTeamRewardSettlements)
		play.POST("/team-rewards/settlements/:id/retry", h.Admin.Play.RetryTeamRewardSettlement)
	}
}

func registerPromptAuditRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	penalties := admin.Group("/security-penalties")
	penalties.GET("/config", h.Admin.PromptAudit.GetPenaltyConfig)
	penalties.PUT("/config", h.Admin.PromptAudit.SavePenaltyConfig)
	penalties.GET("/events", h.Admin.PromptAudit.AdminPenaltyEvents)
	penalties.GET("/events/:id", h.Admin.PromptAudit.AdminPenaltyEvent)
	penalties.POST("/users/:user_id/release", h.Admin.PromptAudit.ReleasePenalty)
	promptAudit := admin.Group("/prompt-audit")
	{
		promptAudit.GET("/config", h.Admin.PromptAudit.GetConfig)
		promptAudit.PUT("/config", h.Admin.PromptAudit.UpdateConfig)
		promptAudit.POST("/endpoints/probe", h.Admin.PromptAudit.ProbeEndpoint)
		promptAudit.GET("/runtime", h.Admin.PromptAudit.GetRuntime)
		promptAudit.GET("/events", h.Admin.PromptAudit.ListEvents)
		promptAudit.GET("/events/:id", h.Admin.PromptAudit.GetEvent)
		promptAudit.DELETE("/events/:id", h.Admin.PromptAudit.DeleteEvent)
		promptAudit.POST("/events/batch-delete", h.Admin.PromptAudit.BatchDelete)
		promptAudit.POST("/events/delete-preview", h.Admin.PromptAudit.DeletePreview)
		promptAudit.POST("/events/delete-by-filter", h.Admin.PromptAudit.DeleteByFilter)
	}
}

func registerAuditLogRoutes(admin *gin.RouterGroup, h *handler.Handlers, _ middleware.StepUpAuthMiddleware) {
	auditLogs := admin.Group("/audit-logs")
	{
		auditLogs.GET("", h.Admin.AuditLog.List)
		auditLogs.GET("/:id", h.Admin.AuditLog.Get)
		// 清空需现场 TOTP 校验（在 handler 内强制），不复用 step-up sudo 窗口
		auditLogs.POST("/clear", h.Admin.AuditLog.Clear)
	}
}

func registerAdminComplianceRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	compliance := admin.Group("/compliance")
	{
		compliance.GET("", h.Admin.Compliance.GetStatus)
		compliance.POST("/accept", h.Admin.Compliance.Accept)
	}
}

func registerContentModerationRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	risk := admin.Group("/risk-control")
	{
		risk.GET("/config", h.Admin.ContentModeration.GetConfig)
		risk.GET("/accounts/search", h.Admin.ContentModeration.SearchAccounts)
		risk.PUT("/config", h.Admin.ContentModeration.UpdateConfig)
		risk.POST("/api-keys/test", h.Admin.ContentModeration.TestAPIKeys)
		risk.GET("/status", h.Admin.ContentModeration.GetStatus)
		risk.GET("/logs", h.Admin.ContentModeration.ListLogs)
		risk.GET("/users", h.Admin.ContentModeration.ListModerationUsers)
		risk.GET("/users/:user_id", h.Admin.ContentModeration.GetModerationUser)
		risk.POST("/users/:user_id/unban", h.Admin.ContentModeration.UnbanUser)
		risk.POST("/users/:user_id/actions", h.Admin.ContentModeration.ManageUser)
		risk.DELETE("/hashes", h.Admin.ContentModeration.DeleteFlaggedHash)
		risk.DELETE("/hashes/all", h.Admin.ContentModeration.ClearFlaggedHashes)
	}
}

func registerAdminAPIKeyRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	apiKeys := admin.Group("/api-keys")
	{
		apiKeys.PUT("/:id", h.Admin.APIKey.UpdateGroup)
	}
}

func registerOpsRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	ops := admin.Group("/ops")
	{
		ops.GET("/ai/foundation", h.Admin.Ops.GetAIOpsFoundation)
		ops.GET("/ai/fallback-policy", h.Admin.Ops.GetAIOpsFallback)
		ops.PUT("/ai/fallback-policy", h.Admin.Ops.SaveAIOpsFallback)
		ops.GET("/ai/incidents", h.Admin.Ops.GetAIOpsIncidents)
		ops.POST("/ai/investigations", h.Admin.Ops.InvestigateAIOpsIncident)
		ops.GET("/ai/status", h.Admin.Ops.GetAIOpsStatus)
		ops.GET("/ai/runs", h.Admin.Ops.ListAIOpsRuns)
		ops.GET("/ai/runs/:id", h.Admin.Ops.GetAIOpsRun)
		ops.POST("/ai/runs", h.Admin.Ops.CreateAIOpsRun)
		ops.GET("/ai/policy", h.Admin.Ops.GetAIOpsPolicy)
		ops.PUT("/ai/policy", h.Admin.Ops.SaveAIOpsPolicy)
		ops.POST("/ai/halt", h.Admin.Ops.HaltAIOps)
		ops.POST("/ai/proposals/preview", h.Admin.Ops.PreviewAIOpsProposal)
		ops.POST("/ai/proposals/:id/apply", h.Admin.Ops.ApplyAIOpsProposal)
		ops.POST("/ai/proposals/:id/cancel", h.Admin.Ops.CancelAIOpsProposal)
		ops.GET("/ai/actions", h.Admin.Ops.ListAIOpsActions)
		ops.POST("/ai/actions/:id/rollback", h.Admin.Ops.RollbackAIOpsAction)
		ops.GET("/ai/probes", h.Admin.Ops.ListAIOpsProbes)
		ops.POST("/ai/probes", h.Admin.Ops.CreateAIOpsProbe)

		// Realtime ops signals
		ops.GET("/concurrency", h.Admin.Ops.GetConcurrencyStats)
		ops.GET("/user-concurrency", h.Admin.Ops.GetUserConcurrencyStats)
		ops.GET("/account-availability", h.Admin.Ops.GetAccountAvailability)
		ops.GET("/realtime-traffic", h.Admin.Ops.GetRealtimeTrafficSummary)

		// Alerts (rules + events)
		ops.GET("/alert-rules", h.Admin.Ops.ListAlertRules)
		ops.POST("/alert-rules", h.Admin.Ops.CreateAlertRule)
		ops.PUT("/alert-rules/:id", h.Admin.Ops.UpdateAlertRule)
		ops.DELETE("/alert-rules/:id", h.Admin.Ops.DeleteAlertRule)
		ops.GET("/alert-events", h.Admin.Ops.ListAlertEvents)
		ops.GET("/alert-events/:id", h.Admin.Ops.GetAlertEvent)
		ops.PUT("/alert-events/:id/status", h.Admin.Ops.UpdateAlertEventStatus)
		ops.POST("/alert-silences", h.Admin.Ops.CreateAlertSilence)

		// Email notification config (DB-backed)
		ops.GET("/email-notification/config", h.Admin.Ops.GetEmailNotificationConfig)
		ops.PUT("/email-notification/config", h.Admin.Ops.UpdateEmailNotificationConfig)

		// Runtime settings (DB-backed)
		runtime := ops.Group("/runtime")
		{
			runtime.GET("/alert", h.Admin.Ops.GetAlertRuntimeSettings)
			runtime.PUT("/alert", h.Admin.Ops.UpdateAlertRuntimeSettings)
			runtime.GET("/logging", h.Admin.Ops.GetRuntimeLogConfig)
			runtime.PUT("/logging", h.Admin.Ops.UpdateRuntimeLogConfig)
			runtime.POST("/logging/reset", h.Admin.Ops.ResetRuntimeLogConfig)
		}

		// Advanced settings (DB-backed)
		ops.GET("/advanced-settings", h.Admin.Ops.GetAdvancedSettings)
		ops.PUT("/advanced-settings", h.Admin.Ops.UpdateAdvancedSettings)

		// Settings group (DB-backed)
		settings := ops.Group("/settings")
		{
			settings.GET("/metric-thresholds", h.Admin.Ops.GetMetricThresholds)
			settings.PUT("/metric-thresholds", h.Admin.Ops.UpdateMetricThresholds)
		}

		// WebSocket realtime (QPS/TPS)
		ws := ops.Group("/ws")
		{
			ws.GET("/qps", h.Admin.Ops.QPSWSHandler)
		}

		// Error logs (legacy)
		ops.GET("/errors", h.Admin.Ops.GetErrorLogs)
		ops.GET("/errors/:id", h.Admin.Ops.GetErrorLogByID)
		ops.PUT("/errors/:id/resolve", h.Admin.Ops.UpdateErrorResolution)

		// Request errors (client-visible failures)
		ops.GET("/request-errors", h.Admin.Ops.ListRequestErrors)
		ops.GET("/request-errors/:id", h.Admin.Ops.GetRequestError)
		ops.GET("/request-errors/:id/upstream-errors", h.Admin.Ops.ListRequestErrorUpstreamErrors)
		ops.PUT("/request-errors/:id/resolve", h.Admin.Ops.ResolveRequestError)

		// Bounded ingress-admission rejection aggregates.
		ops.GET("/ingress-rejections", h.Admin.Ops.ListIngressRejects)
		ops.GET("/ingress-rejections/health", h.Admin.Ops.GetIngressRejectHealth)
		ops.GET("/auth-cache-invalidation/health", h.Admin.Ops.GetAuthCacheInvalidationHealth)
		ops.GET("/image-runtimes/health", h.Admin.Ops.GetImageRuntimesHealth)

		// Upstream errors (independent upstream failures)
		ops.GET("/upstream-errors", h.Admin.Ops.ListUpstreamErrors)
		ops.GET("/upstream-errors/:id", h.Admin.Ops.GetUpstreamError)
		ops.PUT("/upstream-errors/:id/resolve", h.Admin.Ops.ResolveUpstreamError)

		// Request drilldown (success + error)
		ops.GET("/requests", h.Admin.Ops.ListRequestDetails)

		// Indexed system logs
		ops.GET("/system-logs", h.Admin.Ops.ListSystemLogs)
		ops.POST("/system-logs/cleanup", h.Admin.Ops.CleanupSystemLogs)
		ops.GET("/system-logs/health", h.Admin.Ops.GetSystemLogIngestionHealth)

		// Dashboard (vNext - raw path for MVP)
		ops.GET("/dashboard/snapshot-v2", h.Admin.Ops.GetDashboardSnapshotV2)
		ops.GET("/dashboard/overview", h.Admin.Ops.GetDashboardOverview)
		ops.GET("/dashboard/throughput-trend", h.Admin.Ops.GetDashboardThroughputTrend)
		ops.GET("/dashboard/latency-histogram", h.Admin.Ops.GetDashboardLatencyHistogram)
		ops.GET("/dashboard/latency-report", h.Admin.Ops.LatencyReport)
		ops.GET("/dashboard/network-series", h.Admin.Ops.NetworkSeries)
		ops.GET("/dashboard/error-trend", h.Admin.Ops.GetDashboardErrorTrend)
		ops.GET("/dashboard/error-distribution", h.Admin.Ops.GetDashboardErrorDistribution)
		ops.GET("/dashboard/openai-token-stats", h.Admin.Ops.GetDashboardOpenAITokenStats)
	}
}

func registerAccountOpsRoutes(admin *gin.RouterGroup, h *adminhandler.AccountOpsHandler) {
	admin.GET("/account-ops/config", h.GetConfig)
	admin.PUT("/account-ops/config", h.SaveConfig)
	admin.PUT("/account-ops/accounts/:id/balance-notification", h.SetBalanceLowNotification)
	admin.PUT("/account-ops/notification-settings", h.SaveNotificationSettings)
	admin.PUT("/account-ops/webhooks/:id", h.SaveWebhook)
	admin.DELETE("/account-ops/webhooks/:id", h.DeleteWebhook)
	admin.PUT("/account-ops/rules/batch", h.SaveRulesBatch)
	admin.PUT("/account-ops/rules/:id", h.SaveRule)
	admin.DELETE("/account-ops/rules/:id", h.DeleteRule)
	admin.GET("/account-ops/alerts", h.List)
	admin.GET("/account-ops/balance-accounts", h.BalanceAccounts)
	admin.GET("/account-ops/threshold-accounts", h.ThresholdAccounts)
	admin.GET("/account-ops/groups", h.Groups)
	admin.PUT("/account-ops/groups", h.SaveGroups)
	admin.POST("/account-ops/webhooks/:id/test", h.TestWebhook)
}

func registerDashboardRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	dashboard := admin.Group("/dashboard")
	{
		dashboard.GET("/snapshot-v2", h.Admin.Dashboard.GetSnapshotV2)
		dashboard.GET("/stats", h.Admin.Dashboard.GetStats)
		dashboard.GET("/realtime", h.Admin.Dashboard.GetRealtimeMetrics)
		dashboard.GET("/trend", h.Admin.Dashboard.GetUsageTrend)
		dashboard.GET("/models", h.Admin.Dashboard.GetModelStats)
		dashboard.GET("/groups", h.Admin.Dashboard.GetGroupStats)
		dashboard.GET("/api-keys-trend", h.Admin.Dashboard.GetAPIKeyUsageTrend)
		dashboard.GET("/users-trend", h.Admin.Dashboard.GetUserUsageTrend)
		dashboard.GET("/users-ranking", h.Admin.Dashboard.GetUserSpendingRanking)
		dashboard.GET("/billing-surcharge", h.Admin.Dashboard.GetBillingSurchargeReport)
		dashboard.POST("/users-usage", h.Admin.Dashboard.GetBatchUsersUsage)
		dashboard.POST("/api-keys-usage", h.Admin.Dashboard.GetBatchAPIKeysUsage)
		dashboard.GET("/user-breakdown", h.Admin.Dashboard.GetUserBreakdown)
		dashboard.POST("/aggregation/backfill", h.Admin.Dashboard.BackfillAggregation)
	}
}

func registerUserManagementRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	users := admin.Group("/users")
	{
		users.GET("", h.Admin.User.List)
		users.GET("/:id", h.Admin.User.GetByID)
		users.POST("/:id/auth-identities", h.Admin.User.BindAuthIdentity)
		users.POST("", h.Admin.User.Create)
		users.POST("/batch-actions/preview", h.Admin.User.PreviewBatchAction)
		users.POST("/batch-actions", h.Admin.User.ExecuteBatchAction)
		users.POST("/exclusive-groups/preview", h.Admin.User.PreviewExclusiveGroup)
		users.POST("/exclusive-groups", h.Admin.User.ExecuteExclusiveGroup)
		users.POST("/exclusive-groups/csv/preview", h.Admin.User.PreviewExclusiveGroupCSV)
		users.POST("/exclusive-groups/csv", h.Admin.User.ExecuteExclusiveGroupCSV)
		users.PUT("/:id", h.Admin.User.Update)
		users.DELETE("/:id", h.Admin.User.Delete)
		users.POST("/:id/balance", h.Admin.User.UpdateBalance)
		users.GET("/:id/api-keys", h.Admin.User.GetUserAPIKeys)
		users.GET("/:id/usage", h.Admin.User.GetUserUsage)
		users.GET("/:id/balance-history", h.Admin.User.GetBalanceHistory)
		users.GET("/:id/auto-credit", h.Admin.User.GetAutoCredit)
		users.PUT("/:id/auto-credit", h.Admin.User.SaveAutoCredit)
		users.POST("/:id/auto-credit/:entry_id/settle", h.Admin.User.SettleAutoCredit)
		users.GET("/:id/balance-reconciliation", h.Admin.User.GetBalanceReconciliation)
		users.POST("/:id/replace-group", h.Admin.User.ReplaceGroup)
		users.GET("/:id/rpm-status", h.Admin.User.GetUserRPMStatus)
		users.POST("/batch-concurrency", h.Admin.User.BatchUpdateConcurrency)
		users.POST("/batch-limits", h.Admin.User.BatchUpdateLimits)
		users.GET("/:id/platform-quotas", h.Admin.User.GetUserPlatformQuotas)
		users.PUT("/:id/platform-quotas", h.Admin.User.UpdateUserPlatformQuotas)
		users.POST("/:id/platform-quotas/reset", h.Admin.User.ResetUserPlatformQuotaWindow)

		// User attribute values
		users.GET("/:id/attributes", h.Admin.UserAttribute.GetUserAttributes)
		users.PUT("/:id/attributes", h.Admin.UserAttribute.UpdateUserAttributes)
	}
}

func registerGroupRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	groups := admin.Group("/groups")
	groups.Use(h.Admin.Group.ScopedAdminKeyGroupModels)
	{
		groups.GET("", h.Admin.Group.List)
		groups.GET("/all", h.Admin.Group.GetAll)
		groups.GET("/usage-summary", h.Admin.Group.GetUsageSummary)
		groups.GET("/capacity-summary", h.Admin.Group.GetCapacitySummary)
		groups.GET("/live-capability", h.Admin.Group.GetLiveCapability)
		groups.PUT("/sort-order", h.Admin.Group.UpdateSortOrder)
		groups.GET("/:id/model-allowlist-candidates", h.Admin.Group.GetGroupModelAllowlistCandidates)
		groups.GET("/:id/composite-routes", h.Admin.Group.ListCompositeRoutes)
		groups.POST("/:id/composite-routes", h.Admin.Group.CreateCompositeRoute)
		groups.POST("/:id/composite-routes/preview", h.Admin.Group.PreviewCompositeRoute)
		groups.PUT("/:id/composite-routes/:route_id", h.Admin.Group.UpdateCompositeRoute)
		groups.DELETE("/:id/composite-routes/:route_id", h.Admin.Group.DeleteCompositeRoute)
		groups.GET("/:id/anti-distillation", h.Admin.Group.GetAntiDistillation)
		groups.PUT("/:id/anti-distillation", h.Admin.Group.SaveAntiDistillation)
		groups.GET("/:id", h.Admin.Group.GetByID)
		groups.POST("", h.Admin.Group.Create)
		groups.POST("/:id/duplicate", h.Admin.Group.Duplicate)
		groups.PUT("/:id", h.Admin.Group.Update)
		groups.DELETE("/:id", h.Admin.Group.Delete)
		groups.GET("/:id/stats", h.Admin.Group.GetStats)
		groups.GET("/:id/rate-multipliers", h.Admin.Group.GetGroupRateMultipliers)
		groups.PUT("/:id/rate-multipliers", h.Admin.Group.BatchSetGroupRateMultipliers)
		groups.DELETE("/:id/rate-multipliers", h.Admin.Group.ClearGroupRateMultipliers)
		groups.PUT("/:id/rpm-overrides", h.Admin.Group.BatchSetGroupRPMOverrides)
		groups.DELETE("/:id/rpm-overrides", h.Admin.Group.ClearGroupRPMOverrides)
		groups.PUT("/:id/user-denied-models", h.Admin.Group.BatchSetGroupUserDeniedModels)
		groups.DELETE("/:id/user-denied-models", h.Admin.Group.ClearGroupUserDeniedModels)
		groups.GET("/:id/api-keys", h.Admin.Group.GetGroupAPIKeys)
	}
}

func registerAccountRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	admin.GET("/oauth-auto-config", h.Admin.Account.GetAutoConfig)
	admin.PUT("/oauth-auto-config", h.Admin.Account.SaveAutoConfig)
	admin.GET("/oauth-auto-config/events", h.Admin.Account.ListAutoConfigEvents)
	accounts := admin.Group("/accounts")
	{
		accounts.POST("/performance", h.Admin.Account.AccountPerformanceBatch)
		accounts.PUT("/:id/performance", h.Admin.Account.SaveAccountPerformance)
		accounts.POST("/:id/performance/release", h.Admin.Account.ReleaseAccountPerformance)
		accounts.GET("/:id/performance/events", h.Admin.Account.AccountPerformanceEvents)
		accounts.GET("/openai-request-timezones", h.Admin.Account.GetOpenAIRequestTimezones)
		accounts.GET("", h.Admin.Account.List)
		accounts.GET("/concurrency-summary", h.Admin.Account.GetConcurrencySummary)
		accounts.GET("/upstream-billing-rates", h.Admin.Account.GetUpstreamBillingRates)
		accounts.GET("/upstream-billing-probe/settings", h.Admin.Account.GetUpstreamBillingProbeSettings)
		accounts.PUT("/upstream-billing-probe/settings", h.Admin.Account.UpdateUpstreamBillingProbeSettings)
		accounts.POST("/upstream-billing-probe/batch", h.Admin.Account.ProbeUpstreamBillingBatch)
		accounts.GET("/ollama-cloud-usage/settings", h.Admin.Account.GetOllamaCloudUsageSettings)
		accounts.PUT("/ollama-cloud-usage/settings", h.Admin.Account.UpdateOllamaCloudUsageSettings)
		accounts.GET("/opencode-go-usage/settings", h.Admin.Account.GetOpenCodeGoUsageSettings)
		accounts.PUT("/opencode-go-usage/settings", h.Admin.Account.UpdateOpenCodeGoUsageSettings)
		accounts.GET("/:id", h.Admin.Account.GetByID)
		if h.Admin.OpenAIOAuthReauth != nil {
			accounts.GET("/:id/auth-connections", h.Admin.OpenAIOAuthReauth.ListAuthConnections)
			accounts.POST("/:id/auth-connections", h.Admin.OpenAIOAuthReauth.CreateAuthConnection)
			accounts.POST("/:id/auth-connections/use-legacy", h.Admin.OpenAIOAuthReauth.SelectLegacyAuthConnection)
			accounts.PATCH("/:id/auth-connections/:connection_id", h.Admin.OpenAIOAuthReauth.UpdateAuthConnection)
			accounts.PUT("/:id/auth-connections/:connection_id/api-key", h.Admin.OpenAIOAuthReauth.RotateConnectionAPIKey)
			accounts.POST("/:id/auth-connections/:connection_id/authorize", h.Admin.OpenAIOAuthReauth.BeginConnectionAuthorization)
			accounts.POST("/:id/auth-connections/:connection_id/callback", h.Admin.OpenAIOAuthReauth.CompleteConnectionAuthorization)
			accounts.POST("/:id/auth-connections/:connection_id/revoke", h.Admin.OpenAIOAuthReauth.RevokeAuthConnection)
			accounts.GET("/:id/openai-reauth", h.Admin.OpenAIOAuthReauth.GetStatus)
			accounts.DELETE("/:id/siwc", h.Admin.OpenAIOAuthReauth.RevokeSIWC)
			accounts.GET("/:id/siwc", h.Admin.OpenAIOAuthReauth.SIWCStatus)
			accounts.POST("/:id/siwc/authorize", h.Admin.OpenAIOAuthReauth.BeginSIWC)
			accounts.POST("/:id/siwc/callback", h.Admin.OpenAIOAuthReauth.CompleteSIWC)
			accounts.GET("/:id/totp-rotation", h.Admin.OpenAIOAuthReauth.RotationStatus)
			accounts.POST("/:id/totp-rotation", h.Admin.OpenAIOAuthReauth.RotateTOTP)
			accounts.POST("/:id/totp-rotation/verify", h.Admin.OpenAIOAuthReauth.RetryTOTP)
			accounts.POST("/:id/totp-export", gin.HandlerFunc(stepUpAuth), h.Admin.OpenAIOAuthReauth.ExportTOTP)
			accounts.POST("/:id/export-session", gin.HandlerFunc(stepUpAuth), h.Admin.OpenAIOAuthReauth.ExportOpenAISession)
			accounts.GET("/:id/export-session/:task_id", h.Admin.OpenAIOAuthReauth.GetOpenAISessionExportTask)
			accounts.GET("/:id/export-session/:task_id/download", gin.HandlerFunc(stepUpAuth), h.Admin.OpenAIOAuthReauth.DownloadOpenAISessionExport)
			accounts.PUT("/:id/openai-reauth/email", h.Admin.OpenAIOAuthReauth.SaveConfig)
			accounts.POST("/:id/openai-reauth", h.Admin.OpenAIOAuthReauth.CreateTask)
		}
		accounts.GET("/:id/claude/reset-credits", h.Admin.Account.ClaudeResetCredits)
		// Same protection as the Codex reset-quota route (admin auth, audit, compliance guard).
		accounts.POST("/:id/claude/reset-credits/redeem", h.Admin.Account.RedeemClaudeResetCredit)
		accounts.POST("", h.Admin.Account.Create)
		accounts.POST("/:id/duplicate", h.Admin.Account.Duplicate)
		accounts.POST("/check-mixed-channel", h.Admin.Account.CheckMixedChannel)
		accounts.POST("/import/codex-session", h.Admin.Account.ImportCodexSession)
		accounts.POST("/sync/crs", h.Admin.Account.SyncFromCRS)
		accounts.POST("/sync/crs/preview", h.Admin.Account.PreviewFromCRS)
		accounts.PUT("/:id", h.Admin.Account.Update)
		accounts.GET("/:id/grok-media-eligibility", h.Admin.Account.GetGrokMediaEligibility)
		accounts.PUT("/:id/grok-media-eligibility", h.Admin.Account.UpdateGrokMediaEligibility)
		accounts.PUT("/:id/upstream-billing-probe", h.Admin.Account.SetUpstreamBillingProbeEnabled)
		accounts.POST("/:id/upstream-billing-probe", h.Admin.Account.ProbeUpstreamBilling)
		accounts.GET("/:id/upstream-billing-probe/config", h.Admin.Account.GetNewAPIConfig)
		accounts.POST("/:id/upstream-billing-probe/config/preview", h.Admin.Account.PreviewNewAPIConfig)
		accounts.PUT("/:id/upstream-billing-probe/config", h.Admin.Account.SaveNewAPIConfig)
		accounts.DELETE("/:id/upstream-billing-probe/config", h.Admin.Account.DeleteNewAPIConfig)
		accounts.GET("/:id/ollama-cloud-usage", h.Admin.Account.GetOllamaCloudUsage)
		accounts.PUT("/:id/ollama-cloud-usage/session", h.Admin.Account.SaveOllamaCloudUsageSession)
		accounts.DELETE("/:id/ollama-cloud-usage/session", h.Admin.Account.DeleteOllamaCloudUsageSession)
		accounts.PUT("/:id/ollama-cloud-usage/auto-refresh", h.Admin.Account.SetOllamaCloudUsageAutoRefresh)
		accounts.POST("/:id/ollama-cloud-usage/refresh", h.Admin.Account.RefreshOllamaCloudUsage)
		accounts.GET("/:id/opencode-go-usage", h.Admin.Account.GetOpenCodeGoUsage)
		accounts.PUT("/:id/opencode-go-usage/auto-refresh", h.Admin.Account.SetOpenCodeGoUsageAutoRefresh)
		accounts.POST("/:id/opencode-go-usage/refresh", h.Admin.Account.RefreshOpenCodeGoUsage)
		accounts.DELETE("/:id", h.Admin.Account.Delete)
		accounts.POST("/:id/test", h.Admin.Account.Test)
		accounts.GET("/pelican-question", h.Admin.Account.PreparePelicanQuestion)
		accounts.POST("/:id/pelican-test", h.Admin.Account.PelicanTest)
		accounts.POST("/:id/modeltrace-test", h.Admin.Account.ModelTraceTest)
		accounts.POST("/:id/state-probe", h.Admin.Account.StateProbe)
		accounts.POST("/:id/recover-state", h.Admin.Account.RecoverState)
		accounts.POST("/:id/refresh", h.Admin.Account.Refresh)
		accounts.POST("/:id/apply-oauth-credentials", h.Admin.Account.ApplyOAuthCredentials)
		accounts.POST("/:id/set-privacy", h.Admin.Account.SetPrivacy)
		accounts.POST("/:id/refresh-tier", h.Admin.Account.RefreshTier)
		accounts.GET("/:id/stats", h.Admin.Account.GetStats)
		accounts.POST("/:id/clear-error", h.Admin.Account.ClearError)
		accounts.POST("/:id/revert-proxy-fallback", h.Admin.Account.RevertProxyFallback)
		accounts.GET("/:id/usage", h.Admin.Account.GetUsage)
		accounts.GET("/:id/today-stats", h.Admin.Account.GetTodayStats)
		accounts.POST("/usage/batch", h.Admin.Account.GetBatchUsage)
		accounts.POST("/today-stats/batch", h.Admin.Account.GetBatchTodayStats)
		accounts.POST("/:id/clear-rate-limit", h.Admin.Account.ClearRateLimit)
		accounts.POST("/:id/reset-quota", h.Admin.Account.ResetQuota)
		accounts.GET("/:id/temp-unschedulable", h.Admin.Account.GetTempUnschedulable)
		accounts.DELETE("/:id/temp-unschedulable", h.Admin.Account.ClearTempUnschedulable)
		accounts.POST("/:id/schedulable", h.Admin.Account.SetSchedulable)
		accounts.GET("/:id/schedulable-timers", h.Admin.Account.ListSchedulableTimers)
		accounts.POST("/:id/schedulable-timers/preview", h.Admin.Account.PreviewSchedulableTimer)
		accounts.POST("/:id/schedulable-timers", h.Admin.Account.SaveSchedulableTimer)
		accounts.POST("/:id/schedulable-timers/daily-window", h.Admin.Account.SaveDailySchedulableWindow)
		accounts.DELETE("/:id/schedulable-timers/:action", h.Admin.Account.CancelSchedulableTimer)
		accounts.POST("/models/sync-upstream-preview", h.Admin.Account.SyncUpstreamModelsPreview)
		accounts.GET("/:id/models", h.Admin.Account.GetAvailableModels)
		accounts.POST("/:id/models/sync-upstream", h.Admin.Account.SyncUpstreamModels)
		accounts.POST("/batch", h.Admin.Account.BatchCreate)
		// 账号导出泄露上游凭证原文——要求 step-up 2FA
		accounts.GET("/data", gin.HandlerFunc(stepUpAuth), h.Admin.Account.ExportData)
		accounts.POST("/data", h.Admin.Account.ImportData)
		accounts.POST("/batch-update-credentials", h.Admin.Account.BatchUpdateCredentials)
		accounts.POST("/batch-refresh-tier", h.Admin.Account.BatchRefreshTier)
		accounts.POST("/bulk-update", h.Admin.Account.BulkUpdate)
		accounts.POST("/batch-delete", h.Admin.Account.BatchDelete)
		accounts.POST("/batch-clear-error", h.Admin.Account.BatchClearError)
		accounts.POST("/batch-refresh", h.Admin.Account.BatchRefresh)

		// Antigravity 默认模型映射
		accounts.GET("/antigravity/default-model-mapping", h.Admin.Account.GetAntigravityDefaultModelMapping)

		// Spark 影子账号
		accounts.POST("/:id/shadow", h.Admin.OpenAIOAuth.CreateShadow)

		// Claude OAuth routes
		accounts.POST("/generate-auth-url", h.Admin.OAuth.GenerateAuthURL)
		accounts.POST("/generate-setup-token-url", h.Admin.OAuth.GenerateSetupTokenURL)
		accounts.POST("/exchange-code", h.Admin.OAuth.ExchangeCode)
		accounts.POST("/exchange-setup-token-code", h.Admin.OAuth.ExchangeSetupTokenCode)
		accounts.POST("/cookie-auth", h.Admin.OAuth.CookieAuth)
		accounts.POST("/setup-token-cookie-auth", h.Admin.OAuth.SetupTokenCookieAuth)
	}
}

func registerOpenAIOAuthReauthWorkerRoutes(v1 *gin.RouterGroup, h *handler.Handlers) {
	worker := v1.Group("/internal/openai-reauth")
	worker.POST("/runtime-settings", h.Admin.OpenAIOAuthReauth.WorkerRuntimeSettings)
	worker.POST("/claim", h.Admin.OpenAIOAuthReauth.Claim)
	worker.POST("/session-export/claim", h.Admin.OpenAIOAuthReauth.ClaimSessionExport)
	worker.POST("/:task_id/session-export/progress", h.Admin.OpenAIOAuthReauth.SessionExportProgress)
	worker.POST("/:task_id/session-export/result", h.Admin.OpenAIOAuthReauth.SessionExportResult)
	worker.POST("/:task_id/session-export/fail", h.Admin.OpenAIOAuthReauth.SessionExportFail)
	worker.POST("/totp-claim", h.Admin.OpenAIOAuthReauth.ClaimTOTP)
	worker.POST("/:task_id/totp-phase", h.Admin.OpenAIOAuthReauth.TOTPPhase)
	worker.POST("/:task_id/totp-finish", h.Admin.OpenAIOAuthReauth.TOTPFinish)
	worker.POST("/:task_id/totp-recover", h.Admin.OpenAIOAuthReauth.TOTPRecover)
	worker.POST("/:task_id/progress", h.Admin.OpenAIOAuthReauth.Progress)
	worker.POST("/:task_id/callback", h.Admin.OpenAIOAuthReauth.Callback)
	worker.POST("/:task_id/credentials", h.Admin.OpenAIOAuthReauth.Credentials)
	worker.POST("/:task_id/fail", h.Admin.OpenAIOAuthReauth.Fail)
}

func registerAnnouncementRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	announcements := admin.Group("/announcements")
	{
		announcements.GET("", h.Admin.Announcement.List)
		announcements.POST("", h.Admin.Announcement.Create)
		announcements.POST("/assets", h.Admin.Announcement.UploadAsset)
		announcements.GET("/:id", h.Admin.Announcement.GetByID)
		announcements.PUT("/:id", h.Admin.Announcement.Update)
		announcements.DELETE("/:id", h.Admin.Announcement.Delete)
		announcements.GET("/:id/read-status", h.Admin.Announcement.ListReadStatus)
	}
}

// registerSupportTicketRoutes serves the admin side of support tickets. The
// service answers SUPPORT_TICKET_DISABLED while the feature switch is off.
func registerSupportTicketRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	tickets := admin.Group("/support-tickets")
	{
		tickets.GET("", h.SupportTicket.AdminList)
		tickets.GET("/summary", h.SupportTicket.AdminSummary)
		tickets.GET("/:id", h.SupportTicket.AdminGet)
		tickets.POST("/:id/messages", h.SupportTicket.AdminReply)
		tickets.POST("/:id/status", h.SupportTicket.AdminSetStatus)
		tickets.DELETE("/:id", h.SupportTicket.AdminDelete)
	}
}

func registerOpenAIOAuthRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	openai := admin.Group("/openai")
	{
		openai.POST("/generate-auth-url", h.Admin.OpenAIOAuth.GenerateAuthURL)
		openai.POST("/exchange-code", h.Admin.OpenAIOAuth.ExchangeCode)
		openai.POST("/accounts/:id/excel-oauth/auth-url", h.Admin.OpenAIOAuth.GenerateExcelOAuthAuthURL)
		openai.GET("/accounts/:id/excel-oauth", h.Admin.OpenAIOAuth.GetExcelOAuthStatus)
		openai.POST("/accounts/:id/excel-oauth/bind", h.Admin.OpenAIOAuth.BindExcelOAuth)
		openai.GET("/accounts/:id/excel-oauth/capabilities", h.Admin.OpenAIOAuth.DiscoverExcelOAuthCapabilities)
		openai.POST("/refresh-token", h.Admin.OpenAIOAuth.RefreshToken)
		openai.POST("/accounts/:id/refresh", h.Admin.OpenAIOAuth.RefreshAccountToken)
		openai.POST("/create-from-oauth", h.Admin.OpenAIOAuth.CreateAccountFromOAuth)
		openai.POST("/create-from-codex-pat", h.Admin.OpenAIOAuth.CreateAccountFromCodexPAT)
		openai.GET("/accounts/:id/quota", h.Admin.OpenAIOAuth.QueryQuota)
		openai.POST("/accounts/:id/quota/refresh", h.Admin.OpenAIOAuth.RefreshQuota)
		openai.POST("/accounts/:id/reset-quota", h.Admin.OpenAIOAuth.ResetQuota)
		openai.POST("/accounts/:id/referrals/refresh", h.Admin.OpenAIOAuth.RefreshReferrals)
		openai.POST("/accounts/:id/referrals/invite", h.Admin.OpenAIOAuth.SendReferralInvite)
	}
}

func registerGeminiOAuthRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	gemini := admin.Group("/gemini")
	{
		gemini.POST("/oauth/auth-url", h.Admin.GeminiOAuth.GenerateAuthURL)
		gemini.POST("/oauth/exchange-code", h.Admin.GeminiOAuth.ExchangeCode)
		gemini.GET("/oauth/capabilities", h.Admin.GeminiOAuth.GetCapabilities)
	}
}

func registerAntigravityOAuthRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	antigravity := admin.Group("/antigravity")
	{
		antigravity.POST("/oauth/auth-url", h.Admin.AntigravityOAuth.GenerateAuthURL)
		antigravity.POST("/oauth/exchange-code", h.Admin.AntigravityOAuth.ExchangeCode)
		antigravity.POST("/oauth/refresh-token", h.Admin.AntigravityOAuth.RefreshToken)
	}
}

func registerGrokOAuthRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	grok := admin.Group("/grok")
	{
		grok.GET("/oauth/capabilities", h.Admin.GrokOAuth.GetCapabilities)
		grok.POST("/oauth/auth-url", h.Admin.GrokOAuth.GenerateAuthURL)
		grok.POST("/oauth/exchange-code", h.Admin.GrokOAuth.ExchangeCode)
		grok.POST("/oauth/refresh-token", h.Admin.GrokOAuth.RefreshToken)
		grok.POST("/oauth/sso-token", h.Admin.GrokOAuth.ValidateSSOToken)
		grok.POST("/oauth/password", h.Admin.GrokOAuth.AuthorizePassword)
		grok.POST("/oauth/create-from-oauth", h.Admin.GrokOAuth.CreateAccountFromOAuth)
		grok.POST("/sso-to-oauth", h.Admin.GrokOAuth.CreateAccountsFromSSO)
		grok.POST("/oauth/reconcile", h.Admin.GrokOAuth.ReconcileOAuthAccounts)
		grok.POST("/accounts/:id/refresh", h.Admin.GrokOAuth.RefreshAccountToken)
		grok.GET("/accounts/:id/quota", h.Admin.GrokOAuth.QueryQuota)
		grok.POST("/accounts/:id/reset-quota", h.Admin.GrokOAuth.ResetQuota)
		grok.GET("/runtime-sanity", h.Admin.GrokOAuth.RuntimeSanity)
	}
}

// registerCNProviderRoutes 注册国产供应商（kimi/zhipu/deepseek）的额度与余额查询端点。
func registerCNProviderRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	cn := admin.Group("/cn-providers")
	{
		// Coding Plan 滚动窗口用量（kimi/zhipu coding 账号）。
		cn.GET("/accounts/:id/quota", h.Admin.CNProvider.QueryQuota)
		// payg 账号余额（kimi/deepseek；zhipu 无余额端点）。
		cn.GET("/accounts/:id/balance", h.Admin.CNProvider.QueryBalance)
	}
}

func registerProxyRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	proxies := admin.Group("/proxies")
	{
		proxies.GET("", h.Admin.Proxy.List)
		proxies.GET("/all", h.Admin.Proxy.GetAll)
		// 代理导出泄露账号密码原文——要求 step-up 2FA
		proxies.GET("/data", gin.HandlerFunc(stepUpAuth), h.Admin.Proxy.ExportData)
		proxies.POST("/data", h.Admin.Proxy.ImportData)
		proxies.GET("/:id", h.Admin.Proxy.GetByID)
		proxies.POST("", h.Admin.Proxy.Create)
		proxies.PUT("/:id", h.Admin.Proxy.Update)
		proxies.DELETE("/:id", h.Admin.Proxy.Delete)
		proxies.POST("/:id/test", h.Admin.Proxy.Test)
		proxies.POST("/:id/quality-check", h.Admin.Proxy.CheckQuality)
		proxies.GET("/:id/stats", h.Admin.Proxy.GetStats)
		proxies.GET("/:id/accounts", h.Admin.Proxy.GetProxyAccounts)
		proxies.POST("/batch-delete", h.Admin.Proxy.BatchDelete)
		proxies.POST("/batch", h.Admin.Proxy.BatchCreate)
	}
}

func registerRedeemCodeRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	codes := admin.Group("/redeem-codes")
	{
		codes.GET("", h.Admin.Redeem.List)
		codes.GET("/stats", h.Admin.Redeem.GetStats)
		codes.GET("/export", h.Admin.Redeem.Export)
		codes.GET("/:id", h.Admin.Redeem.GetByID)
		codes.POST("/create-and-redeem", h.Admin.Redeem.CreateAndRedeem)
		codes.POST("/generate", h.Admin.Redeem.Generate)
		codes.DELETE("/:id", h.Admin.Redeem.Delete)
		codes.POST("/batch-delete", h.Admin.Redeem.BatchDelete)
		codes.POST("/batch-update", h.Admin.Redeem.BatchUpdate)
		codes.POST("/:id/expire", h.Admin.Redeem.Expire)
	}
}

func registerPromoCodeRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	promoCodes := admin.Group("/promo-codes")
	{
		// Payment coupons share the existing promo-code administration entry,
		// while keeping their order-discount data model independent from the
		// legacy registration bonus codes below.
		coupons := promoCodes.Group("/coupons")
		{
			templates := coupons.Group("/templates")
			{
				templates.GET("", h.Admin.Coupon.ListTemplates)
				templates.POST("", h.Admin.Coupon.CreateTemplate)
				templates.GET("/:id", h.Admin.Coupon.GetTemplate)
				templates.GET("/:id/claim-policy", h.Admin.Coupon.ClaimPolicy)
				templates.PUT("/:id/claim-policy", h.Admin.Coupon.ClaimPolicy)
				templates.PUT("/:id", h.Admin.Coupon.UpdateTemplate)
				templates.DELETE("/:id", h.Admin.Coupon.DeleteTemplate)
			}

			userCoupons := coupons.Group("/user-coupons")
			{
				userCoupons.GET("", h.Admin.Coupon.ListUserCoupons)
				userCoupons.POST("/issue", h.Admin.Coupon.IssueUserCoupon)
				userCoupons.POST("/batches", h.Admin.Coupon.IssueUserCouponBatch)
				userCoupons.POST("/:id/void", h.Admin.Coupon.VoidUserCoupon)
			}
			coupons.GET("/batches", h.Admin.Coupon.ListIssueBatches)
			coupons.POST("/campaigns/preview", h.Admin.Coupon.PreviewCampaign)
			coupons.POST("/campaigns/execute", h.Admin.Coupon.ExecuteCampaign)
			coupons.GET("/summary", h.Admin.Coupon.Summary)
			coupons.GET("/claim-policies", h.Admin.Coupon.ClaimPolicies)
			userCoupons.GET("/:id/events", h.Admin.Coupon.Events)

			pools := coupons.Group("/pools")
			{
				pools.GET("", h.Admin.Coupon.ListRewardPools)
				pools.POST("", h.Admin.Coupon.CreateRewardPool)
				pools.GET("/published", h.Admin.Coupon.GetPublishedRewardPool)
				pools.GET("/:id", h.Admin.Coupon.GetRewardPool)
				pools.PUT("/:id", h.Admin.Coupon.UpdateRewardPool)
				pools.DELETE("/:id", h.Admin.Coupon.DeleteRewardPool)
				pools.POST("/:id/publish", h.Admin.Coupon.PublishRewardPool)
			}
		}

		promoCodes.GET("", h.Admin.Promo.List)
		promoCodes.GET("/:id", h.Admin.Promo.GetByID)
		promoCodes.POST("", h.Admin.Promo.Create)
		promoCodes.PUT("/:id", h.Admin.Promo.Update)
		promoCodes.DELETE("/:id", h.Admin.Promo.Delete)
		promoCodes.GET("/:id/usages", h.Admin.Promo.GetUsages)
	}
}

func registerSettingsRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	modelBilling := admin.Group("/model-billing")
	modelBilling.GET("/config", h.Admin.Setting.GetModelBillingConfig)
	modelBilling.PUT("/config", h.Admin.Setting.SaveModelBillingConfig)

	priorityScheduling := admin.Group("/priority-scheduling")
	priorityScheduling.GET("/config", h.Admin.Setting.GetPriorityScheduling)
	priorityScheduling.PUT("/config", h.Admin.Setting.SavePriorityScheduling)
	priorityScheduling.GET("/snapshot", h.Admin.Setting.PrioritySchedulingSnapshot)
	priorityScheduling.GET("/analysis", h.Admin.Account.PrioritySchedulingAnalysis)
	priorityScheduling.GET("/latency", h.Admin.Account.PrioritySchedulingLatency)
	priorityScheduling.GET("/models", h.Admin.Account.PrioritySchedulingModels)
	priorityScheduling.POST("/recompute", h.Admin.Account.RecomputePriorityScheduling)
	priorityScheduling.GET("/sticky-bindings", h.Admin.Account.PrioritySchedulingStickyBindings)
	priorityScheduling.POST("/sticky-bindings/clear", h.Admin.Account.ClearPrioritySchedulingStickyBindings)
	adminSettings := admin.Group("/settings")
	registerScopedAdminKeyRoutes(adminSettings, h, stepUpAuth)
	{
		adminSettings.GET("/account-performance", h.Admin.Setting.GetAccountPerformanceSettings)
		adminSettings.PUT("/account-performance", h.Admin.Setting.UpdateAccountPerformanceSettings)
		adminSettings.GET("", h.Admin.Setting.GetSettings)
		adminSettings.PUT("", h.Admin.Setting.UpdateSettings)
		adminSettings.POST("/test-smtp", h.Admin.Setting.TestSMTPConnection)
		adminSettings.POST("/send-test-email", h.Admin.Setting.SendTestEmail)
		adminSettings.GET("/email-templates", h.Admin.Setting.ListEmailTemplates)
		adminSettings.POST("/email-template-preview", h.Admin.Setting.PreviewEmailTemplate)
		adminSettings.GET("/email-templates/:event/:locale", h.Admin.Setting.GetEmailTemplate)
		adminSettings.PUT("/email-templates/:event/:locale", h.Admin.Setting.UpdateEmailTemplate)
		adminSettings.POST("/email-templates/:event/:locale/restore-official", h.Admin.Setting.RestoreOfficialEmailTemplate)
		// Admin API Key 管理
		adminSettings.GET("/admin-api-key", h.Admin.Setting.GetAdminAPIKey)
		adminSettings.POST("/admin-api-key/regenerate", gin.HandlerFunc(stepUpAuth), h.Admin.Setting.RegenerateAdminAPIKey)
		adminSettings.DELETE("/admin-api-key", gin.HandlerFunc(stepUpAuth), h.Admin.Setting.DeleteAdminAPIKey)
		// 529过载冷却配置
		adminSettings.GET("/overload-cooldown", h.Admin.Setting.GetOverloadCooldownSettings)
		adminSettings.PUT("/overload-cooldown", h.Admin.Setting.UpdateOverloadCooldownSettings)
		// 429默认回避配置
		adminSettings.GET("/rate-limit-429-cooldown", h.Admin.Setting.GetRateLimit429CooldownSettings)
		adminSettings.PUT("/rate-limit-429-cooldown", h.Admin.Setting.UpdateRateLimit429CooldownSettings)
		// OpenAI OAuth image-tool unavailable cooldown configuration
		adminSettings.GET("/openai-images-oauth-unavailable-cooldown", h.Admin.Setting.GetOpenAIImagesOAuthUnavailableCooldownSettings)
		adminSettings.PUT("/openai-images-oauth-unavailable-cooldown", h.Admin.Setting.UpdateOpenAIImagesOAuthUnavailableCooldownSettings)
		// 面板 API 限流配置
		adminSettings.GET("/panel-rate-limit", h.Admin.Setting.GetPanelRateLimitSettings)
		adminSettings.PUT("/panel-rate-limit", h.Admin.Setting.UpdatePanelRateLimitSettings)
		// 流超时处理配置
		adminSettings.GET("/stream-timeout", h.Admin.Setting.GetStreamTimeoutSettings)
		adminSettings.PUT("/stream-timeout", h.Admin.Setting.UpdateStreamTimeoutSettings)
		// 请求整流器配置
		adminSettings.GET("/rectifier", h.Admin.Setting.GetRectifierSettings)
		adminSettings.PUT("/rectifier", h.Admin.Setting.UpdateRectifierSettings)
		// Beta 策略配置
		adminSettings.GET("/beta-policy", h.Admin.Setting.GetBetaPolicySettings)
		adminSettings.PUT("/beta-policy", h.Admin.Setting.UpdateBetaPolicySettings)
		// Web Search 模拟配置
		adminSettings.GET("/web-search-emulation", h.Admin.Setting.GetWebSearchEmulationConfig)
		adminSettings.PUT("/web-search-emulation", h.Admin.Setting.UpdateWebSearchEmulationConfig)
		adminSettings.POST("/web-search-emulation/test", h.Admin.Setting.TestWebSearchEmulation)
		adminSettings.POST("/web-search-emulation/reset-usage", h.Admin.Setting.ResetWebSearchUsage)
	}
}

func registerDataManagementRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	dataManagement := admin.Group("/data-management")
	{
		dataManagement.GET("/agent/health", h.Admin.DataManagement.GetAgentHealth)
		dataManagement.GET("/config", h.Admin.DataManagement.GetConfig)
		dataManagement.PUT("/config", h.Admin.DataManagement.UpdateConfig)
		dataManagement.GET("/sources/:source_type/profiles", h.Admin.DataManagement.ListSourceProfiles)
		dataManagement.POST("/sources/:source_type/profiles", h.Admin.DataManagement.CreateSourceProfile)
		dataManagement.PUT("/sources/:source_type/profiles/:profile_id", h.Admin.DataManagement.UpdateSourceProfile)
		dataManagement.DELETE("/sources/:source_type/profiles/:profile_id", h.Admin.DataManagement.DeleteSourceProfile)
		dataManagement.POST("/sources/:source_type/profiles/:profile_id/activate", h.Admin.DataManagement.SetActiveSourceProfile)
		dataManagement.POST("/s3/test", h.Admin.DataManagement.TestS3)
		dataManagement.GET("/s3/profiles", h.Admin.DataManagement.ListS3Profiles)
		// 修改 S3 目标可将数据备份外泄——要求 step-up 2FA
		dataManagement.POST("/s3/profiles", gin.HandlerFunc(stepUpAuth), h.Admin.DataManagement.CreateS3Profile)
		dataManagement.PUT("/s3/profiles/:profile_id", gin.HandlerFunc(stepUpAuth), h.Admin.DataManagement.UpdateS3Profile)
		dataManagement.DELETE("/s3/profiles/:profile_id", h.Admin.DataManagement.DeleteS3Profile)
		dataManagement.POST("/s3/profiles/:profile_id/activate", gin.HandlerFunc(stepUpAuth), h.Admin.DataManagement.SetActiveS3Profile)
		dataManagement.POST("/backups", gin.HandlerFunc(stepUpAuth), h.Admin.DataManagement.CreateBackupJob)
		dataManagement.GET("/backups", h.Admin.DataManagement.ListBackupJobs)
		dataManagement.GET("/backups/:job_id", h.Admin.DataManagement.GetBackupJob)
	}
}

func registerBackupRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	backup := admin.Group("/backups")
	{
		// S3 存储配置
		backup.GET("/s3-config", h.Admin.Backup.GetS3Config)
		// 修改 S3 目标可将数据库备份外泄——要求 step-up 2FA
		backup.PUT("/s3-config", gin.HandlerFunc(stepUpAuth), h.Admin.Backup.UpdateS3Config)
		backup.POST("/s3-config/test", h.Admin.Backup.TestS3Connection)

		// 异步生图对象存储配置（与备份共用 S3 客户端，可直接复用备份凭证）
		backup.GET("/image-storage", h.Admin.Backup.GetImageStorageConfig)
		// 同 S3 配置：改写对象存储目标可将生成内容导向外部账号——要求 step-up 2FA
		backup.PUT("/image-storage", gin.HandlerFunc(stepUpAuth), h.Admin.Backup.UpdateImageStorageConfig)
		backup.POST("/image-storage/test", h.Admin.Backup.TestImageStorageConnection)

		// 定时备份配置
		backup.GET("/schedule", h.Admin.Backup.GetSchedule)
		backup.PUT("/schedule", h.Admin.Backup.UpdateSchedule)

		// 备份操作
		backup.POST("", gin.HandlerFunc(stepUpAuth), h.Admin.Backup.CreateBackup)
		backup.GET("", h.Admin.Backup.ListBackups)
		backup.GET("/:id", h.Admin.Backup.GetBackup)
		backup.DELETE("/:id", h.Admin.Backup.DeleteBackup)
		// 备份下载链接可直接取走整库数据——要求 step-up 2FA
		backup.GET("/:id/download-url", gin.HandlerFunc(stepUpAuth), h.Admin.Backup.GetDownloadURL)

		// 恢复操作：整库覆盖可回滚安全设置（含 step-up 开关本身）——要求 step-up 2FA
		backup.POST("/:id/restore", gin.HandlerFunc(stepUpAuth), h.Admin.Backup.RestoreBackup)
	}
}

func registerSystemRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	system := admin.Group("/system")
	{
		system.GET("/version", h.Admin.System.GetVersion)
		system.GET("/check-updates", h.Admin.System.CheckUpdates)
		system.GET("/rollback-versions", h.Admin.System.GetRollbackVersions)
		system.POST("/update", h.Admin.System.PerformUpdate)
		system.POST("/rollback", h.Admin.System.Rollback)
		system.POST("/restart", h.Admin.System.RestartService)
	}
}

func registerSubscriptionRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	subscriptions := admin.Group("/subscriptions")
	{
		subscriptions.GET("", h.Admin.Subscription.List)
		subscriptions.GET("/:id", h.Admin.Subscription.GetByID)
		subscriptions.GET("/:id/progress", h.Admin.Subscription.GetProgress)
		subscriptions.POST("/assign", h.Admin.Subscription.Assign)
		subscriptions.POST("/bulk-assign", h.Admin.Subscription.BulkAssign)
		subscriptions.POST("/package-grant", h.Admin.Subscription.GrantPackagePlan)
		subscriptions.POST("/package-grant/bulk", h.Admin.Subscription.BulkGrantPackagePlan)
		subscriptions.POST("/bulk-action", h.Admin.Subscription.BulkAction)
		subscriptions.POST("/:id/extend", h.Admin.Subscription.Extend)
		subscriptions.POST("/:id/reset-quota", h.Admin.Subscription.ResetQuota)
		subscriptions.POST("/:id/revoke", h.Admin.Subscription.Revoke)
		subscriptions.POST("/:id/restore", h.Admin.Subscription.Restore)
		subscriptions.DELETE("/:id", h.Admin.Subscription.Revoke)
	}

	// 分组下的订阅列表
	admin.GET("/groups/:id/subscriptions", h.Admin.Subscription.ListByGroup)

	// 用户下的订阅列表
	admin.GET("/users/:id/subscriptions", h.Admin.Subscription.ListByUser)
}

func registerUsageRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	usage := admin.Group("/usage")
	{
		usage.GET("", h.Admin.Usage.List)
		usage.GET("/traffic", h.Admin.Usage.Traffic)
		usage.GET("/traffic/keys", h.Admin.Usage.TrafficKeys)
		usage.GET("/traffic/health", h.Admin.Usage.TrafficHealth)
		usage.GET("/stats", h.Admin.Usage.Stats)
		usage.GET("/latency-report", h.Admin.Usage.LatencyReport)
		usage.GET("/connections", h.Admin.Usage.Connections)
		usage.POST("/connections/edge", h.Admin.Usage.ImportEdgeConnections)
		usage.GET("/:id/timing", h.Admin.Usage.Timing)
		usage.GET("/search-users", h.Admin.Usage.SearchUsers)
		usage.GET("/search-api-keys", h.Admin.Usage.SearchAPIKeys)
		usage.GET("/cleanup-tasks", h.Admin.Usage.ListCleanupTasks)
		usage.POST("/cleanup-tasks", h.Admin.Usage.CreateCleanupTask)
		usage.POST("/cleanup-tasks/:id/cancel", h.Admin.Usage.CancelCleanupTask)
	}
}

func registerUserAttributeRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	attrs := admin.Group("/user-attributes")
	{
		attrs.GET("", h.Admin.UserAttribute.ListDefinitions)
		attrs.POST("", h.Admin.UserAttribute.CreateDefinition)
		attrs.POST("/batch", h.Admin.UserAttribute.GetBatchUserAttributes)
		attrs.PUT("/reorder", h.Admin.UserAttribute.ReorderDefinitions)
		attrs.PUT("/:id", h.Admin.UserAttribute.UpdateDefinition)
		attrs.DELETE("/:id", h.Admin.UserAttribute.DeleteDefinition)
	}
}

func registerScheduledTestRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	if h.Admin.OpenAIOAuthReauth != nil {
		admin.GET("/account-ops/token-guard-v2/encryption", h.Admin.OpenAIOAuthReauth.CredentialEncryption)
		admin.POST("/account-ops/token-guard-v2/encryption/initialize", h.Admin.OpenAIOAuthReauth.InitializeCredentialEncryption)
	}
	admin.GET("/account-ops/token-guard-v2/accounts", h.Admin.AccountTokenGuardV2.List)
	admin.PUT("/account-ops/token-guard-v2/runtime", h.Admin.AccountTokenGuardV2.SaveRuntime)
	admin.PATCH("/account-ops/token-guard-v2/accounts/:id/switches", h.Admin.AccountTokenGuardV2.UpdateSwitches)
	admin.PUT("/account-ops/token-guard-v2/rules", h.Admin.AccountTokenGuardV2.SaveRules)
	admin.POST("/account-ops/token-guard-v2/accounts", h.Admin.AccountTokenGuardV2.Create)
	admin.PUT("/account-ops/token-guard-v2/accounts/:id", h.Admin.AccountTokenGuardV2.Update)
	admin.DELETE("/account-ops/token-guard-v2/accounts/:id", h.Admin.AccountTokenGuardV2.Delete)
	admin.POST("/account-ops/token-guard-v2/accounts/:id/probe", h.Admin.AccountTokenGuardV2.Probe)
	admin.POST("/account-ops/token-guard-v2/accounts/:id/relogin", h.Admin.AccountTokenGuardV2.Relogin)
	admin.POST("/account-ops/token-guard-v2/accounts/:id/resume-relogin-budget", h.Admin.AccountTokenGuardV2.ResumeReloginBudget)
	admin.GET("/account-quality-plans", h.Admin.ScheduledTest.ListQualityPlans)
	admin.GET("/account-quality-results", h.Admin.ScheduledTest.ListQualityHistory)
	admin.POST("/account-quality-plans/:id/run", h.Admin.ScheduledTest.TriggerQuality)
	admin.GET("/account-quality-templates", h.Admin.ScheduledTest.ListQualityTemplates)
	admin.POST("/account-quality-templates", h.Admin.ScheduledTest.CreateQualityTemplate)
	admin.PUT("/account-quality-templates/:id", h.Admin.ScheduledTest.UpdateQualityTemplate)
	admin.DELETE("/account-quality-templates/:id", h.Admin.ScheduledTest.DeleteQualityTemplate)
	admin.GET("/account-quality-presets", h.Admin.ScheduledTest.ListQualityPresets)
	admin.POST("/account-quality-presets", h.Admin.ScheduledTest.CreateQualityPreset)
	admin.PUT("/account-quality-presets/:id", h.Admin.ScheduledTest.UpdateQualityPreset)
	plans := admin.Group("/scheduled-test-plans")
	{
		plans.POST("", h.Admin.ScheduledTest.Create)
		plans.PUT("/:id", h.Admin.ScheduledTest.Update)
		plans.DELETE("/:id", h.Admin.ScheduledTest.Delete)
		plans.GET("/:id/results", h.Admin.ScheduledTest.ListResults)
		plans.GET("/:id/ownership", h.Admin.ScheduledTest.QualityOwnershipPreview)
		plans.POST("/:id/ownership/reconcile", h.Admin.ScheduledTest.QualityOwnershipReconcile)
		plans.POST("/:id/ownership/restore", h.Admin.ScheduledTest.QualityOwnershipRestore)
		plans.POST("/:id/ownership/remove-model", h.Admin.ScheduledTest.QualityOwnershipRemoveModel)
		plans.DELETE("/:id/ownership", h.Admin.ScheduledTest.QualityOwnershipDelete)
	}
	// Nested under accounts
	admin.GET("/accounts/:id/scheduled-test-plans", h.Admin.ScheduledTest.ListByAccount)
}

func registerErrorPassthroughRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	rules := admin.Group("/error-passthrough-rules")
	{
		rules.GET("", h.Admin.ErrorPassthrough.List)
		rules.GET("/:id", h.Admin.ErrorPassthrough.GetByID)
		rules.POST("", h.Admin.ErrorPassthrough.Create)
		rules.PUT("/:id", h.Admin.ErrorPassthrough.Update)
		rules.DELETE("/:id", h.Admin.ErrorPassthrough.Delete)
	}
}

func registerTLSFingerprintProfileRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	profiles := admin.Group("/tls-fingerprint-profiles")
	{
		profiles.GET("", h.Admin.TLSFingerprintProfile.List)
		profiles.GET("/:id", h.Admin.TLSFingerprintProfile.GetByID)
		profiles.POST("", h.Admin.TLSFingerprintProfile.Create)
		profiles.PUT("/:id", h.Admin.TLSFingerprintProfile.Update)
		profiles.DELETE("/:id", h.Admin.TLSFingerprintProfile.Delete)
	}
}

func registerPluginRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	plugins := admin.Group("/plugins")
	{
		plugins.GET("", h.Admin.Plugin.List)
		plugins.GET("/:id", h.Admin.Plugin.Get)
		plugins.POST("/upload", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.Upload)
		plugins.POST("/:id/enable", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.Enable)
		plugins.POST("/:id/disable", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.Disable)
		plugins.DELETE("/:id", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.Delete)
		plugins.GET("/:id/config", h.Admin.Plugin.GetConfig)
		plugins.GET("/:id/status", h.Admin.Plugin.Status)
		plugins.PUT("/:id/config", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.SaveConfig)
		plugins.POST("/:id/test", gin.HandlerFunc(stepUpAuth), h.Admin.Plugin.Test)
		plugins.POST("/:id/ui-session", h.Admin.Plugin.CreateUISession)
	}
}

func registerChannelRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	admin.GET("/providers", h.Admin.Channel.ListMatureProviders)
	admin.GET("/providers/options", h.Admin.Channel.MatureProviderOptions)
	admin.POST("/providers", h.Admin.Channel.MutateMatureProvider)
	admin.GET("/providers/:id", h.Admin.Channel.GetMatureProvider)
	admin.PUT("/providers/:id", h.Admin.Channel.MutateMatureProvider)
	admin.DELETE("/providers/:id", h.Admin.Channel.MutateMatureProvider)
	admin.POST("/providers/:id/refresh", h.Admin.Channel.RefreshMatureProvider)
	admin.GET("/providers/:id/keys", h.Admin.Channel.MatureProviderKeys)
	admin.GET("/providers/:id/groups", h.Admin.Channel.MatureProviderGroups)
	admin.POST("/providers/:id/keys", h.Admin.Channel.CreateMatureProviderKey)
	admin.GET("/profit-operations/providers", h.Admin.Channel.ListProviderProfitLinks)
	admin.PUT("/providers/:id/profit-channel", h.Admin.Channel.SetProviderProfitLink)
	admin.POST("/providers/:id/profit-charges/sync", h.Admin.Channel.SyncProviderProfitCharges)
	admin.GET("/providers/:id/profit-charges/sync/:job", h.Admin.Channel.ProviderProfitSyncStatus)
	admin.GET("/upstream-channels", h.Admin.Channel.ListUpstreamChannels)
	admin.POST("/upstream-channels", h.Admin.Channel.MutateUpstreamChannel)
	admin.GET("/upstream-channels/:id", h.Admin.Channel.GetUpstreamChannel)
	admin.PUT("/upstream-channels/:id", h.Admin.Channel.MutateUpstreamChannel)
	admin.DELETE("/upstream-channels/:id", h.Admin.Channel.MutateUpstreamChannel)
	admin.GET("/upstream-channels/:id/members", h.Admin.Channel.UpstreamChannelMembers)
	admin.GET("/upstream-channel-bindings", h.Admin.Channel.ReadUpstreamChannelBindings)
	admin.PUT("/upstream-channel-bindings", h.Admin.Channel.BindUpstreamChannelAccounts)
	admin.GET("/profit-operations/snapshot", h.Admin.Channel.ProfitOperations)
	channels := admin.Group("/channels")
	{
		channels.GET("", h.Admin.Channel.List)
		channels.GET("/operations/snapshot", h.Admin.Channel.OperationsSnapshot)
		channels.GET("/:id/operations", h.Admin.Channel.OperationsCatalog)
		channels.POST("/:id/operations", h.Admin.Channel.MutateOperations)
		channels.GET("/model-pricing", h.Admin.Channel.GetModelDefaultPricing)
		channels.GET("/pricing/sync-models", h.Admin.Channel.SyncPricingModels)
		channels.POST("/pricing/batch", h.Admin.Channel.BatchUpdatePricing)
		channels.GET("/:id", h.Admin.Channel.GetByID)
		channels.POST("", h.Admin.Channel.Create)
		channels.PUT("/:id", h.Admin.Channel.Update)
		channels.DELETE("/:id", h.Admin.Channel.Delete)
	}
}

func registerChannelMonitorRoutes(admin *gin.RouterGroup, h *handler.Handlers, settingService *service.SettingService) {
	guard := channelMonitorAdminFeatureGuard(settingService)
	monitors := admin.Group("/channel-monitors")
	monitors.Use(guard)
	{
		monitors.GET("", h.Admin.ChannelMonitor.List)
		monitors.POST("", h.Admin.ChannelMonitor.Create)
		monitors.GET("/:id", h.Admin.ChannelMonitor.Get)
		monitors.POST("/:id/duplicate", h.Admin.ChannelMonitor.Duplicate)
		monitors.PUT("/:id", h.Admin.ChannelMonitor.Update)
		monitors.DELETE("/:id", h.Admin.ChannelMonitor.Delete)
		monitors.POST("/:id/run", h.Admin.ChannelMonitor.Run)
		monitors.GET("/:id/history", h.Admin.ChannelMonitor.History)
	}

	templates := admin.Group("/channel-monitor-templates")
	templates.Use(guard)
	{
		templates.GET("", h.Admin.ChannelMonitorTemplate.List)
		templates.POST("", h.Admin.ChannelMonitorTemplate.Create)
		templates.GET("/:id", h.Admin.ChannelMonitorTemplate.Get)
		templates.PUT("/:id", h.Admin.ChannelMonitorTemplate.Update)
		templates.DELETE("/:id", h.Admin.ChannelMonitorTemplate.Delete)
		templates.GET("/:id/monitors", h.Admin.ChannelMonitorTemplate.AssociatedMonitors)
		templates.POST("/:id/apply", h.Admin.ChannelMonitorTemplate.Apply)
	}
}

// registerAffiliateRoutes 注册邀请返利的管理端路由（专属用户配置）
func registerAffiliateRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	affiliates := admin.Group("/affiliates")
	{
		adminhandler.RegisterAffiliateRecordOperationsRoutes(affiliates, h.Admin.Affiliate)
		for _, operation := range []string{"overview", "promoters", "invitees", "earnings", "leaderboard", "audits", "exceptions"} {
			affiliates.GET("/operations/"+operation, h.Admin.Affiliate.OperationsRead)
		}
		affiliates.GET("/invites", h.Admin.Affiliate.ListInviteRecords)
		affiliates.GET("/rebates", h.Admin.Affiliate.ListRebateRecords)
		affiliates.GET("/transfers", h.Admin.Affiliate.ListTransferRecords)
		affiliates.GET("/campaigns", h.Admin.Affiliate.ListReferralCampaigns)
		affiliates.POST("/campaigns", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.CreateReferralCampaign)
		affiliates.GET("/campaigns/:campaign_id", h.Admin.Affiliate.GetReferralCampaign)
		affiliates.GET("/campaigns/:campaign_id/early-close-preview", h.Admin.Affiliate.ReferralCampaignEarlyClosePreview)
		affiliates.POST("/campaigns/:campaign_id/early-close", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.EarlyCloseReferralCampaign)
		affiliates.PUT("/campaigns/:campaign_id", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.UpdateReferralCampaign)
		affiliates.POST("/campaigns/:campaign_id/status", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.SetReferralCampaignStatus)
		affiliates.POST("/campaigns/:campaign_id/reviews", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.ReviewReferralCampaign)
		affiliates.GET("/campaigns/:campaign_id/stats", h.Admin.Affiliate.ReferralCampaignStats)
		affiliates.GET("/campaigns/:campaign_id/participants", h.Admin.Affiliate.ReferralCampaignParticipants)
		affiliates.GET("/campaigns/:campaign_id/invites", h.Admin.Affiliate.ReferralCampaignInvites)
		affiliates.GET("/campaigns/:campaign_id/rewards", h.Admin.Affiliate.ReferralCampaignRewards)
		affiliates.POST("/campaigns/:campaign_id/rewards/:reward_id/resolve", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.ResolveReferralRewardDebt)
		affiliates.GET("/invite-growth/overview", h.Admin.Affiliate.InviteGrowthOverview)

		users := affiliates.Group("/users")
		{
			users.GET("", h.Admin.Affiliate.ListUsers)
			users.GET("/lookup", h.Admin.Affiliate.LookupUsers)
			users.POST("/batch-rate", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.BatchSetRate)
			users.GET("/:user_id/overview", h.Admin.Affiliate.GetUserOverview)
			users.POST("/:user_id/withdraw", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.WithdrawQuota)
			users.PUT("/:user_id", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.UpdateUserSettings)
			users.DELETE("/:user_id", gin.HandlerFunc(stepUpAuth), h.Admin.Affiliate.ClearUserSettings)
		}
	}
}

func registerChannelMonitorV2Routes(admin *gin.RouterGroup, h *handler.Handlers, settingService *service.SettingService) {
	// Config GET/PUT: feature enabled only (operators can prepare V2 before flipping mode).
	// Read/matrix endpoints: require mode=v2 so V1 deployments do not serve passive data.
	featureGuard := channelMonitorAdminFeatureGuard(settingService)
	modeV2Guard := channelMonitorModeV2Guard(settingService)

	monitor := admin.Group("/channel-monitor-v2")
	{
		config := monitor.Group("")
		config.Use(featureGuard)
		{
			config.GET("/config", h.ChannelMonitorV2.GetConfig)
			config.PUT("/config", h.ChannelMonitorV2.UpdateConfig)
		}
		reads := monitor.Group("")
		reads.Use(modeV2Guard)
		{
			reads.GET("/dimensions", h.ChannelMonitorV2.Dimensions)
			reads.GET("/snapshot", h.ChannelMonitorV2.AdminSnapshot)
			reads.GET("/models", h.ChannelMonitorV2.AdminModels)
			reads.GET("/matrix", h.ChannelMonitorV2.AdminMatrix)
			reads.GET("/errors", h.ChannelMonitorV2.Errors)
			reads.GET("/users", h.ChannelMonitorV2.AdminUsers)
		}
	}
}

func registerChannelMonitorV3Routes(admin *gin.RouterGroup, h *handler.Handlers, settingService *service.SettingService) {
	admin.PUT("/channel-monitor-mode", h.ChannelMonitorV3.SetMode)
	monitor := admin.Group("/channel-monitor-v3")
	monitor.Use(channelMonitorAdminFeatureGuard(settingService))
	{
		monitor.GET("/settings", h.ChannelMonitorV3.GetSettings)
		monitor.PUT("/mode", h.ChannelMonitorV3.SetMode)
		monitor.PUT("/config", h.ChannelMonitorV3.UpdateConfig)
		monitor.PUT("/idle-probe", h.ChannelMonitorV3.UpdateIdleProbe)
		monitor.POST("/categories", h.ChannelMonitorV3.CreateCategory)
		monitor.PUT("/categories/:id", h.ChannelMonitorV3.UpdateCategory)
		monitor.DELETE("/categories/:id", h.ChannelMonitorV3.DeleteCategory)
		monitor.POST("/components", h.ChannelMonitorV3.CreateComponent)
		monitor.PUT("/components/:id", h.ChannelMonitorV3.UpdateComponent)
		monitor.DELETE("/components/:id", h.ChannelMonitorV3.DeleteComponent)
		monitor.POST("/reorder", h.ChannelMonitorV3.Reorder)
		monitor.GET("/status", h.ChannelMonitorV3.Status)
		monitor.GET("/incidents", h.ChannelMonitorV3.Incidents)
	}
}

func channelMonitorAdminFeatureGuard(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if settingService != nil && settingService.GetChannelMonitorRuntime(c.Request.Context()).Enabled {
			c.Next()
			return
		}
		response.ErrorFrom(c, service.ErrChannelMonitorDisabled)
		c.Abort()
	}
}

// channelMonitorModeV2Guard requires feature enabled and channel_monitor_mode=v2.
func channelMonitorModeV2Guard(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if settingService == nil {
			response.ErrorFrom(c, service.ErrChannelMonitorDisabled)
			c.Abort()
			return
		}
		rt := settingService.GetChannelMonitorRuntime(c.Request.Context())
		if !rt.Enabled {
			response.ErrorFrom(c, service.ErrChannelMonitorDisabled)
			c.Abort()
			return
		}
		if !rt.V2Active() {
			response.ErrorFrom(c, service.ErrChannelMonitorModeMismatch)
			c.Abort()
			return
		}
		c.Next()
	}
}

func channelMonitorModeV3Guard(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if settingService == nil {
			response.ErrorFrom(c, service.ErrChannelMonitorDisabled)
			c.Abort()
			return
		}
		runtime := settingService.GetChannelMonitorRuntime(c.Request.Context())
		if !runtime.Enabled {
			response.ErrorFrom(c, service.ErrChannelMonitorDisabled)
			c.Abort()
			return
		}
		if !runtime.V3Active() {
			response.ErrorFrom(c, service.ErrChannelMonitorModeMismatch)
			c.Abort()
			return
		}
		c.Next()
	}
}
