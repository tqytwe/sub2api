package handler

import (
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	ratelimit "github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/google/wire"
)

// ProvideAdminHandlers creates the AdminHandlers struct
func ProvideAdminUserHandler(adminService service.AdminService, concurrency *service.ConcurrencyService, quotas service.UserPlatformQuotaRepository, billing service.BillingCache, totp *service.TotpService, users *service.UserService, settings *service.SettingService, autoCredit service.AutoCreditRepository) *admin.UserHandler {
	h := admin.NewUserHandler(adminService, concurrency, quotas, billing, totp, users, settings)
	h.SetAutoCredit(autoCredit)
	return h
}

func ProvideAdminHandlers(
	dashboardHandler *admin.DashboardHandler,
	userHandler *admin.UserHandler,
	groupHandler *admin.GroupHandler,
	accountHandler *admin.AccountHandler,
	announcementHandler *admin.AnnouncementHandler,
	dataManagementHandler *admin.DataManagementHandler,
	backupHandler *admin.BackupHandler,
	oauthHandler *admin.OAuthHandler,
	openaiOAuthHandler *admin.OpenAIOAuthHandler,
	openaiOAuthReauthHandler *admin.OpenAIOAuthReauthHandler,
	geminiOAuthHandler *admin.GeminiOAuthHandler,
	antigravityOAuthHandler *admin.AntigravityOAuthHandler,
	grokOAuthHandler *admin.GrokOAuthHandler,
	cnProviderHandler *admin.CNProviderHandler,
	proxyHandler *admin.ProxyHandler,
	redeemHandler *admin.RedeemHandler,
	promoHandler *admin.PromoHandler,
	couponHandler *admin.CouponHandler,
	settingHandler *admin.SettingHandler,
	opsHandler *admin.OpsHandler,
	systemHandler *admin.SystemHandler,
	subscriptionHandler *admin.SubscriptionHandler,
	usageHandler *admin.UsageHandler,
	userAttributeHandler *admin.UserAttributeHandler,
	errorPassthroughHandler *admin.ErrorPassthroughHandler,
	tlsFingerprintProfileHandler *admin.TLSFingerprintProfileHandler,
	pluginHandler *admin.PluginHandler,
	apiKeyHandler *admin.AdminAPIKeyHandler,
	scheduledTestHandler *admin.ScheduledTestHandler,
	accountOpsHandler *admin.AccountOpsHandler,
	accountTokenGuardV2Handler *admin.AccountTokenGuardV2Handler,
	channelHandler *admin.ChannelHandler,
	channelMonitorHandler *admin.ChannelMonitorHandler,
	channelMonitorTemplateHandler *admin.ChannelMonitorRequestTemplateHandler,
	contentModerationHandler *admin.ContentModerationHandler,
	promptAuditHandler *securityaudit.PromptAdminHandler,
	paymentHandler *admin.PaymentHandler,
	affiliateHandler *admin.AffiliateHandler,
	complianceHandler *admin.ComplianceHandler,
	adminPlayHandler *admin.AdminPlayHandler,
	withdrawalHandler *admin.WithdrawalHandler,
	fundHandler *admin.FundHandler,
	modelCatalogHandler *admin.ModelCatalogHandler,
	ipRiskHandler *admin.IPRiskHandler,
	auditLogHandler *admin.AuditLogHandler,
	mobileAttributionAdminHandler *MobileAttributionAdminHandler,
	upstreamBillingProbe *service.UpstreamBillingProbeService,
	ollamaCloudUsage *service.OllamaCloudUsageService,
	opencodeGoUsage *service.OpenCodeGoUsageService,
	claudeResetCredits *service.ClaudeResetCreditService,
	openAIGatewayService *service.OpenAIGatewayService,
	pelicanGroupTestHandler *admin.PelicanGroupTestHandler,
	apiKeyService *service.APIKeyService,
	accountPerformance *service.AccountPerformanceService,
	oauthAutomation *service.OAuthAutomationService,
) *AdminHandlers {
	settingHandler.SetKeyRiskAPIKeys(apiKeyService)
	accountHandler.SetUpstreamBillingProbeService(upstreamBillingProbe)
	accountHandler.SetOllamaCloudUsageService(ollamaCloudUsage)
	accountHandler.SetOpenCodeGoUsageService(opencodeGoUsage)
	accountHandler.SetClaudeResetCreditService(claudeResetCredits)
	accountHandler.SetOpenAIGatewayService(openAIGatewayService)
	accountHandler.SetAccountPerformanceService(accountPerformance)
	accountHandler.SetOAuthAutomationService(oauthAutomation)
	accountHandler.SetMatureProviderCatalog(channelHandler)
	return &AdminHandlers{
		Dashboard:              dashboardHandler,
		User:                   userHandler,
		Group:                  groupHandler,
		Account:                accountHandler,
		Announcement:           announcementHandler,
		DataManagement:         dataManagementHandler,
		Backup:                 backupHandler,
		OAuth:                  oauthHandler,
		OpenAIOAuth:            openaiOAuthHandler,
		OpenAIOAuthReauth:      openaiOAuthReauthHandler,
		GeminiOAuth:            geminiOAuthHandler,
		AntigravityOAuth:       antigravityOAuthHandler,
		GrokOAuth:              grokOAuthHandler,
		CNProvider:             cnProviderHandler,
		Proxy:                  proxyHandler,
		Redeem:                 redeemHandler,
		Promo:                  promoHandler,
		Coupon:                 couponHandler,
		Setting:                settingHandler,
		Ops:                    opsHandler,
		System:                 systemHandler,
		Subscription:           subscriptionHandler,
		Usage:                  usageHandler,
		UserAttribute:          userAttributeHandler,
		ErrorPassthrough:       errorPassthroughHandler,
		TLSFingerprintProfile:  tlsFingerprintProfileHandler,
		Plugin:                 pluginHandler,
		APIKey:                 apiKeyHandler,
		AccountOps:             accountOpsHandler,
		AccountTokenGuardV2:    accountTokenGuardV2Handler,
		ScheduledTest:          scheduledTestHandler,
		PelicanGroupTest:       pelicanGroupTestHandler,
		Channel:                channelHandler,
		ChannelMonitor:         channelMonitorHandler,
		ChannelMonitorTemplate: channelMonitorTemplateHandler,
		ContentModeration:      contentModerationHandler,
		PromptAudit:            promptAuditHandler,
		Payment:                paymentHandler,
		Affiliate:              affiliateHandler,
		Compliance:             complianceHandler,
		Play:                   adminPlayHandler,
		Withdrawal:             withdrawalHandler,
		Fund:                   fundHandler,
		ModelCatalog:           modelCatalogHandler,
		IPRisk:                 ipRiskHandler,
		AuditLog:               auditLogHandler,
		MobileAttribution:      mobileAttributionAdminHandler,
	}
}

func ProvidePelicanShowcaseHandler(showcase *service.PelicanShowcaseService, access *service.APIKeyService) *PelicanShowcaseHandler {
	h := NewPelicanShowcaseHandler(showcase)
	h.access = access
	return h
}

func ProvideAnnouncementHandler(
	announcementService *service.AnnouncementService,
	assetService *service.AnnouncementAssetService,
) *AnnouncementHandler {
	return NewAnnouncementHandler(announcementService, assetService)
}

func ProvideAdminAnnouncementHandler(
	announcementService *service.AnnouncementService,
	assetService *service.AnnouncementAssetService,
) *admin.AnnouncementHandler {
	return admin.NewAnnouncementHandler(announcementService, assetService)
}

func ProvideGatewayHandler(
	gatewayService *service.GatewayService,
	openAIGatewayService *service.OpenAIGatewayService,
	geminiCompatService *service.GeminiMessagesCompatService,
	antigravityGatewayService *service.AntigravityGatewayService,
	userService *service.UserService,
	concurrencyService *service.ConcurrencyService,
	billingCacheService *service.BillingCacheService,
	usageService *service.UsageService,
	apiKeyService *service.APIKeyService,
	usageRecordWorkerPool *service.UsageRecordWorkerPool,
	errorPassthroughService *service.ErrorPassthroughService,
	contentModerationService *service.ContentModerationService,
	userMsgQueueService *service.UserMessageQueueService,
	cfg *config.Config,
	settingService *service.SettingService,
	modelCatalogService *service.ModelCatalogService,
	coordinator *securityaudit.Coordinator,
	geminiCachedContentService *service.GeminiCachedContentService,
) *GatewayHandler {
	h := NewGatewayHandler(gatewayService, openAIGatewayService, geminiCompatService, antigravityGatewayService,
		userService, concurrencyService, billingCacheService, usageService, apiKeyService, usageRecordWorkerPool,
		errorPassthroughService, contentModerationService, userMsgQueueService, cfg, settingService, modelCatalogService)
	h.securityAuditCoordinator = coordinator
	h.geminiCachedContentService = geminiCachedContentService
	return h
}

func ProvideOpenAIGatewayHandler(
	gatewayService *service.OpenAIGatewayService,
	pluginManager *service.PluginManager,
	concurrencyService *service.ConcurrencyService,
	billingCacheService *service.BillingCacheService,
	apiKeyService *service.APIKeyService,
	usageRecordWorkerPool *service.UsageRecordWorkerPool,
	errorPassthroughService *service.ErrorPassthroughService,
	contentModerationService *service.ContentModerationService,
	opsService *service.OpsService,
	grokQuotaService *service.GrokQuotaService,
	cfg *config.Config,
	coordinator *securityaudit.Coordinator,
	compositeResolver *service.CompositeRouteResolver,
) *OpenAIGatewayHandler {
	gatewayService.SetPluginManager(pluginManager)
	h := NewOpenAIGatewayHandler(gatewayService, concurrencyService, billingCacheService, apiKeyService,
		usageRecordWorkerPool, errorPassthroughService, contentModerationService, opsService, cfg)
	h.compositeResolver = compositeResolver
	h.securityAuditCoordinator = coordinator
	h.grokMediaEligibilityProber = grokQuotaService
	return h
}

func ProvideBatchImageHandler(
	batchService *service.BatchImagePublicService,
	download *service.BatchImageDownloadService,
	cleanup *service.BatchImageCleanupService,
	openAI *OpenAIGatewayHandler,
) *BatchImageHandler {
	h := NewBatchImageHandler(batchService, download, cleanup)
	h.openAI = openAI
	return h
}

// ProvideSystemHandler creates admin.SystemHandler with UpdateService
func ProvideSystemHandler(updateService *service.UpdateService, lockService *service.SystemOperationLockService) *admin.SystemHandler {
	return admin.NewSystemHandler(updateService, lockService)
}

// ProvideSettingHandler creates SettingHandler with version from BuildInfo
func ProvideSettingHandler(settingService *service.SettingService, buildInfo BuildInfo, notificationEmailService *service.NotificationEmailService) *SettingHandler {
	h := NewSettingHandler(settingService, buildInfo.Version)
	h.SetNotificationEmailService(notificationEmailService)
	return h
}

// ProvideAdminSettingHandler creates admin.SettingHandler with notification template APIs.
func ProvideAdminSettingHandler(settingService *service.SettingService, emailService *service.EmailService, turnstileService *service.TurnstileService, aliyunCaptchaService *service.AliyunCaptchaService, opsService *service.OpsService, paymentConfigService *service.PaymentConfigService, paymentService *service.PaymentService, userAttributeService *service.UserAttributeService, notificationEmailService *service.NotificationEmailService, totpService *service.TotpService, userService *service.UserService, openAIGatewayService *service.OpenAIGatewayService) *admin.SettingHandler {
	h := admin.NewSettingHandler(settingService, emailService, turnstileService, opsService, paymentConfigService, paymentService, userAttributeService)
	h.SetNotificationEmailService(notificationEmailService)
	h.SetAliyunCaptchaService(aliyunCaptchaService)
	h.SetStepUpDeps(totpService, userService)
	h.SetOpenAIGatewayService(openAIGatewayService)
	return h
}

func ProvideIPRiskHandler(
	core *service.IPRiskService,
	adminService service.AdminService,
	apiKeys service.APIKeyRepository,
	invalidator service.APIKeyAuthCacheInvalidator,
	hasher *service.IPRiskHasher,
	totpService *service.TotpService,
	userService *service.UserService,
	repo service.IPRiskRepository,
) *admin.IPRiskHandler {
	return admin.NewIPRiskManagementHandler(
		core,
		adminService,
		apiKeys,
		invalidator,
		hasher,
		totpService,
		userService,
		repo,
	)
}

func ProvideOpsHandler(
	opsService *service.OpsService,
	accountTests *service.AccountTestService,
	health *service.ImageRuntimesHealthService,
	imageStudioWorker *ImageStudioWorkerRuntime,
	imageStudioService *service.ImageStudioService,
) *admin.OpsHandler {
	health.SetImageStudioRuntime(imageStudioWorker)
	health.SetImageStudioFeature(imageStudioService)
	opsService.SetAIOpsProbeRunner(accountTests)
	return admin.NewOpsHandler(opsService, health)
}

// ProvideHandlers creates the Handlers struct
func ProvideHandlers(
	requestLedgerHandler *RequestLedgerHandler,
	authHandler *AuthHandler,
	userHandler *UserHandler,
	mcpOAuthHandler *MCPOAuthHandler,
	apiKeyHandler *APIKeyHandler,
	usageHandler *UsageHandler,
	usageRecordsHandler *UsageRecordsHandler,
	redeemHandler *RedeemHandler,
	subscriptionHandler *SubscriptionHandler,
	announcementHandler *AnnouncementHandler,
	channelMonitorUserHandler *ChannelMonitorUserHandler,
	channelMonitorV2Handler *ChannelMonitorV2Handler,
	channelMonitorV3Handler *ChannelMonitorV3Handler,
	pelicanShowcaseHandler *PelicanShowcaseHandler,
	adminHandlers *AdminHandlers,
	gatewayHandler *GatewayHandler,
	openaiGatewayHandler *OpenAIGatewayHandler,
	settingHandler *SettingHandler,
	totpHandler *TotpHandler,
	passkeyHandler *PasskeyHandler,
	paymentHandler *PaymentHandler,
	paymentWebhookHandler *PaymentWebhookHandler,
	couponWalletHandler *CouponWalletHandler,
	availableChannelHandler *AvailableChannelHandler,
	supportTicketHandler *SupportTicketHandler,
	modelPlazaHandler *ModelPlazaHandler,
	asyncImageHandler *AsyncImageHandler,
	batchImageHandler *BatchImageHandler,
	playHandler *PlayHandler,
	walletHandler *WalletHandler,
	fundHandler *FundHandler,
	imageStudioHandler *ImageStudioHandler,
	promptLibraryHandler *PromptLibraryHandler,
	mobileAssetHandler *MobileAssetHandler,
	mobileTaskHandler *MobileTaskHandler,
	mobileVideoHandler *MobileVideoHandler,
	mobileSupportHandler *MobileSupportHandler,
	mobileDiagnosticHandler *MobileDiagnosticHandler,
	mobileDeviceHandler *MobileDeviceHandler,
	mobileAttributionHandler *MobileAttributionHandler,
	mobileWebSearchHandler *MobileWebSearchHandler,
	mobilePlayBillingHandler *MobilePlayBillingHandler,
	mobileReleaseHandler *MobileAppReleaseHandler,
	forumSSOHandler *ForumSSOHandler,
	_ *service.IdempotencyCoordinator,
	_ *service.IdempotencyCleanupService,
	_ *service.OpenAIQuotaAutoResetService,
) *Handlers {
	return &Handlers{
		RequestLedger:     requestLedgerHandler,
		Auth:              authHandler,
		User:              userHandler,
		MCPOAuth:          mcpOAuthHandler,
		APIKey:            apiKeyHandler,
		Usage:             usageHandler,
		UsageRecords:      usageRecordsHandler,
		Redeem:            redeemHandler,
		Subscription:      subscriptionHandler,
		Announcement:      announcementHandler,
		ChannelMonitor:    channelMonitorUserHandler,
		ChannelMonitorV2:  channelMonitorV2Handler,
		ChannelMonitorV3:  channelMonitorV3Handler,
		PelicanShowcase:   pelicanShowcaseHandler,
		Admin:             adminHandlers,
		Gateway:           gatewayHandler,
		OpenAIGateway:     openaiGatewayHandler,
		Setting:           settingHandler,
		Totp:              totpHandler,
		Passkey:           passkeyHandler,
		Payment:           paymentHandler,
		PaymentWebhook:    paymentWebhookHandler,
		Coupon:            couponWalletHandler,
		AvailableChannel:  availableChannelHandler,
		ModelPlaza:        modelPlazaHandler,
		AsyncImage:        asyncImageHandler,
		BatchImage:        batchImageHandler,
		Play:              playHandler,
		Wallet:            walletHandler,
		Fund:              fundHandler,
		ImageStudio:       imageStudioHandler,
		PromptLibrary:     promptLibraryHandler,
		MobileAsset:       mobileAssetHandler,
		MobileTask:        mobileTaskHandler,
		MobileVideo:       mobileVideoHandler,
		MobileSupport:     mobileSupportHandler,
		MobileDiagnostic:  mobileDiagnosticHandler,
		MobileDevice:      mobileDeviceHandler,
		MobileAttribution: mobileAttributionHandler,
		MobileWebSearch:   mobileWebSearchHandler,
		MobilePlayBilling: mobilePlayBillingHandler,
		MobileRelease:     mobileReleaseHandler,
		ForumSSO:          forumSSOHandler,
		SupportTicket:     supportTicketHandler,
	}
}

func ProvideWalletHandler(walletService *service.WalletService, withdrawalService *service.WithdrawalService) *WalletHandler {
	return NewWalletHandler(walletService, withdrawalService)
}

func ProvidePlayHandler(
	playService *service.PlayService,
	billingService *service.BillingService,
	feedbackAssetService *service.AnnouncementAssetService,
) *PlayHandler {
	return NewPlayHandler(playService, billingService, feedbackAssetService)
}

func ProvideAdminPlayHandler(
	playService *service.PlayService,
	totpService *service.TotpService,
	userService *service.UserService,
	releaseService *service.MobileAppReleaseService,
) *admin.AdminPlayHandler {
	h := admin.NewAdminPlayHandler(playService, totpService, userService)
	h.SetMobileAppReleaseService(releaseService)
	return h
}

func ProvideMobileAssetHandler(db *sql.DB, storage service.MobileAssetStorage) *MobileAssetHandler {
	return NewMobileAssetHandlerWithStorage(db, storage)
}

func ProvideMobileTaskHandler(db *sql.DB, push *service.MobilePushService) *MobileTaskHandler {
	return NewMobileTaskHandlerWithPush(service.NewMobileTaskService(db), push)
}

// ProvideMobileVideoHandler wires the private video-job executor separately
// from generic mobile tasks. The resolver and task store are database-backed;
// no user-owned chat/image session is accepted as an execution identity.
func ProvideMobileVideoHandler(
	db *sql.DB,
	apiKeys *service.APIKeyService,
	catalog *service.ModelCatalogService,
	models *service.GatewayService,
	storage service.MobileAssetStorage,
	billing service.UsageBillingRepository,
) *MobileVideoHandler {
	return NewMobileVideoHandler(
		service.NewMobileTaskService(db),
		service.NewCatalogMobileVideoAvailabilityResolver(apiKeys, catalog, models),
		apiKeys,
		service.NewMobileVideoJobService(db),
		storage,
		billing,
	)
}

// ProvideMobileVideoWorker starts the durable video worker only after the
// gateway provider, private task store, and private asset storage are all
// available. Its Stop method is registered in the server cleanup lifecycle.
func ProvideMobileVideoWorker(
	db *sql.DB,
	provider *MobileVideoGatewayProvider,
	storage service.MobileAssetStorage,
	billing service.UsageBillingRepository,
) *service.MobileVideoWorker {
	worker := service.NewMobileVideoWorker(
		service.NewMobileVideoJobService(db),
		service.NewMobileTaskService(db),
		provider,
		storage,
		service.MobileVideoWorkerOptions{Billing: billing},
	)
	worker.Start()
	return worker
}

func ProvideMobileSupportHandler(playService *service.PlayService, feedbackAssetService *service.AnnouncementAssetService) *MobileSupportHandler {
	return NewMobileSupportHandler(playService, feedbackAssetService)
}

func ProvideMobileDeviceHandler(pushService *service.MobilePushService) *MobileDeviceHandler {
	return NewMobileDeviceHandler(pushService)
}

func ProvideMobilePlayBillingHandler(playBillingService *service.MobilePlayBillingService) *MobilePlayBillingHandler {
	return NewMobilePlayBillingHandler(playBillingService)
}

func ProvideMobileReleaseHandler(releaseService *service.MobileAppReleaseService) *MobileAppReleaseHandler {
	return NewMobileAppReleaseHandler(releaseService)
}

func ProvideMobileAttributionEventService(svc *service.MobileAttributionService) mobileAttributionEventService {
	return svc
}

func ProvideMobileAttributionAdminService(svc *service.MobileAttributionService) mobileAttributionAdminService {
	return svc
}

// ProvideOpenAIOAuthHandler wires the account-scoped Excel OAuth service into
// the shared OpenAI admin handler. Keeping this adapter here lets the existing
// constructor remain compatible with focused handler tests while production
// receives the capability through the normal provider graph.
func ProvideOpenAIOAuthHandler(
	openaiOAuthService *service.OpenAIOAuthService,
	adminService service.AdminService,
	quotaService *service.OpenAIQuotaService,
	rateLimitService *service.RateLimitService,
	excelOAuthService *service.OpenAIExcelOAuthService,
) *admin.OpenAIOAuthHandler {
	return admin.NewOpenAIOAuthHandler(openaiOAuthService, adminService, quotaService, rateLimitService).
		WithExcelOAuthService(excelOAuthService)
}

// ProviderSet is the Wire provider set for all handlers
var ProviderSet = wire.NewSet(
	// Top-level handlers
	NewAuthHandler,
	NewUserHandler,
	NewMCPOAuthHandler,
	NewAPIKeyHandler,
	NewUsageHandler,
	ratelimit.NewRateLimiter,
	NewUsageRecordsHandler,
	NewRequestLedgerHandler,
	NewRedeemHandler,
	NewSubscriptionHandler,
	ProvideAnnouncementHandler,
	NewChannelMonitorUserHandler,
	NewChannelMonitorV2Handler,
	NewChannelMonitorV3Handler,
	ProvidePelicanShowcaseHandler,
	ProvideGatewayHandler,
	ProvideOpenAIGatewayHandler,
	NewTotpHandler,
	NewPasskeyHandler,
	ProvideSettingHandler,
	NewPaymentHandler,
	NewPaymentWebhookHandler,
	NewCouponWalletHandler,
	NewAvailableChannelHandler,
	ProvideAsyncImageHandler,
	NewSupportTicketHandler,
	NewModelPlazaHandler,
	ProvideBatchImageHandler,
	ProvidePlayHandler,
	ProvideWalletHandler,
	NewFundHandler,
	NewImageStudioHandler,
	ProvideImageStudioWorkerRuntime,
	NewPromptLibraryHandler,
	ProvideMobileAssetHandler,
	ProvideMobileTaskHandler,
	ProvideMobileVideoHandler,
	NewMobileVideoGatewayProvider,
	ProvideMobileVideoWorker,
	ProvideMobileSupportHandler,
	NewMobileDiagnosticHandler,
	ProvideMobileDeviceHandler,
	NewMobileAttributionHandler,
	NewMobileWebSearchHandlerFromEnvironment,
	ProvideMobilePlayBillingHandler,
	ProvideMobileReleaseHandler,
	NewForumSSOHandler,
	ProvideMobileAttributionEventService,
	ProvideMobileAttributionAdminService,

	// Admin handlers
	admin.NewDashboardHandler,
	ProvideAdminUserHandler,
	admin.ProvideGroupHandlerWithProtection,
	admin.ProvideAccountHandler,
	ProvideAdminAnnouncementHandler,
	admin.NewDataManagementHandler,
	admin.NewBackupHandler,
	admin.NewOAuthHandler,
	ProvideOpenAIOAuthHandler,
	admin.NewOpenAIOAuthReauthHandler,
	admin.NewGeminiOAuthHandler,
	admin.NewAntigravityOAuthHandler,
	admin.NewGrokOAuthHandler,
	admin.NewCNProviderHandler,
	admin.NewProxyHandler,
	admin.NewRedeemHandler,
	admin.NewPromoHandler,
	admin.NewCouponHandler,
	ProvideAdminSettingHandler,
	ProvideOpsHandler,
	ProvideSystemHandler,
	admin.NewSubscriptionHandler,
	admin.NewUsageHandler,
	admin.NewUserAttributeHandler,
	admin.NewErrorPassthroughHandler,
	admin.NewTLSFingerprintProfileHandler,
	admin.NewPluginHandler,
	admin.NewAdminAPIKeyHandler,
	admin.NewScheduledTestHandler,
	admin.NewAccountOpsHandler,
	admin.NewPelicanGroupTestHandler,
	admin.NewAccountTokenGuardV2Handler,
	admin.ProvideMatureChannelHandler,
	admin.NewChannelMonitorHandler,
	admin.NewChannelMonitorRequestTemplateHandler,
	admin.NewContentModerationHandler,
	admin.NewPaymentHandler,
	admin.NewAffiliateHandler,
	admin.NewComplianceHandler,
	ProvideAdminPlayHandler,
	admin.NewWithdrawalHandler,
	admin.NewFundHandler,
	admin.NewModelCatalogHandler,
	ProvideIPRiskHandler,
	admin.NewAuditLogHandler,
	NewMobileAttributionAdminHandler,

	// AdminHandlers and Handlers constructors
	ProvideAdminHandlers,
	ProvideHandlers,
)
