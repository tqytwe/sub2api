package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"github.com/Wei-Shaw/sub2api/internal/requestledger"
	"os"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qualityqueue"
	"github.com/Wei-Shaw/sub2api/internal/pkg/redissession"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func ProvideGrokOAuthService(proxyRepo ProxyRepository, oauthClient GrokOAuthClient, cfg *config.Config, redisClient *redis.Client) *GrokOAuthService {
	svc := NewGrokOAuthService(proxyRepo, oauthClient, cfg)
	// wire.go is depguard-exempt for redis; use Redis for cross-instance OAuth sessions.
	if redisClient != nil {
		svc = svc.WithSessionStore(xai.NewRedisSessionStore(redisClient))
	}
	return svc
}

// BuildInfo contains build information
type BuildInfo struct {
	Version   string
	BuildType string
}

// ProvidePricingService creates and initializes PricingService
func ProvidePricingService(cfg *config.Config, remoteClient PricingRemoteClient) (*PricingService, error) {
	svc := NewPricingService(cfg, remoteClient)
	if err := svc.Initialize(); err != nil {
		// Pricing service initialization failure should not block startup, use fallback prices
		println("[Service] Warning: Pricing service initialization failed:", err.Error())
	}
	return svc, nil
}

// ProvideUpdateService creates UpdateService with BuildInfo
func ProvideUpdateService(cache UpdateCache, githubClient GitHubReleaseClient, buildInfo BuildInfo) *UpdateService {
	return NewUpdateService(cache, githubClient, buildInfo.Version, buildInfo.BuildType)
}

// ProvideEmailQueueService creates EmailQueueService with default worker count
func ProvideEmailQueueService(emailService *EmailService) *EmailQueueService {
	return NewEmailQueueService(emailService, 3)
}

// ProvideOAuthRefreshAPI creates OAuthRefreshAPI with the default lock TTL.
func ProvideOAuthRefreshAPI(accountRepo AccountRepository, tokenCache GeminiTokenCache) *OAuthRefreshAPI {
	return NewOAuthRefreshAPI(accountRepo, tokenCache)
}

func ProvideBatchImageModelPricingResolver(resolver *ModelPricingResolver) *BatchImageModelPricingResolver {
	return &BatchImageModelPricingResolver{Resolver: resolver}
}

func ProvideContentModerationService(
	settings SettingRepository,
	repo ContentModerationRepository,
	hashes ContentModerationHashCache,
	groups GroupRepository,
	users UserRepository,
	proxies ProxyRepository,
	invalidator APIKeyAuthCacheInvalidator,
	email *EmailService,
	accounts AccountRepository,
) *ContentModerationService {
	return NewContentModerationService(settings, repo, hashes, groups, users, proxies, invalidator, email, accounts)
}

// ProvideMobileAttributionService derives a domain-separated signing key from
// the server JWT secret. The raw attribution token is never persisted.
func ProvideMobileAttributionService(repo MobileAttributionRepository, cfg *config.Config) *MobileAttributionService {
	mac := hmac.New(sha256.New, []byte(cfg.JWT.Secret))
	_, _ = mac.Write([]byte("sub2api:mobile-attribution:signing-key:v1"))
	return NewMobileAttributionService(repo, mac.Sum(nil))
}

func ProvideBatchImageCleanupService(repo BatchImageRepository, accountRepo AccountRepository, cfg *config.Config) *BatchImageCleanupService {
	svc := NewBatchImageCleanupService(repo, accountRepo, cfg)
	svc.Start()
	return svc
}

// ProvideOpenAIOAuthService creates OpenAIOAuthService with privacy/account enrichment support.
func ProvideOpenAIOAuthService(
	proxyRepo ProxyRepository,
	oauthClient OpenAIOAuthClient,
	privacyClientFactory PrivacyClientFactory,
	refreshFailures AccountTokenGuardV2Repository,
) *OpenAIOAuthService {
	svc := NewOpenAIOAuthService(proxyRepo, oauthClient)
	svc.SetPrivacyClientFactory(privacyClientFactory)
	svc.SetRefreshFailureRecorder(refreshFailures)
	return svc
}

func ProvideOpenAIExcelOAuthService(
	repo OpenAIExcelOAuthCredentialRepository,
	accounts AdminService,
	oauth *OpenAIOAuthService,
	encryptor SecretEncryptor,
	access OpenAIExcelOAuthAccessClient,
	gateway *OpenAIGatewayService,
) *OpenAIExcelOAuthService {
	svc := NewOpenAIExcelOAuthService(repo, accounts, oauth, encryptor, access)
	gateway.SetOpenAIExcelOAuthService(svc)
	return svc
}

// ProvideOpenAIOAuthReauthService wires the durable credential re-login task
// flow. The executable worker remains a separate process.
func ProvideOpenAIOAuthReauthService(
	repo OpenAIOAuthReauthRepository,
	sessionExportRepo OpenAISessionExportRepository,
	adminService AdminService,
	accountRepo AccountRepository,
	openaiOAuthService *OpenAIOAuthService,
	secretEncryptor OpenAICredentialEncryptor,
	cfg *config.Config,
	tokenCacheInvalidator TokenCacheInvalidator,
	runtimeBlocker AccountRuntimeBlocker,
	redisClient *redis.Client,
	settings SettingRepository,
) *OpenAIOAuthReauthService {
	credentialUpdater, _ := accountRepo.(OpenAIOAuthReauthCredentialUpdater)
	svc := NewOpenAIOAuthReauthService(
		repo,
		adminService,
		credentialUpdater,
		openaiOAuthService,
		secretEncryptor,
		cfg != nil && cfg.Totp.EncryptionKeyConfigured,
		tokenCacheInvalidator,
		runtimeBlocker,
	)
	if redisClient != nil {
		svc.siwcSessionStore = redissession.New(redisClient, siwcSessionPrefix, openai.SessionTTL)
	}
	svc.SetSessionExportRepository(sessionExportRepo)
	svc.settings = settings
	if gateway, ok := runtimeBlocker.(*OpenAIGatewayService); ok {
		gateway.SetOpenAIAuthConnectionService(svc)
		if gateway.rateLimitService != nil {
			gateway.rateLimitService.SetOpenAITOTP429Rotator(svc)
		}
	}
	return svc
}

// ProvideTokenRefreshService creates and starts TokenRefreshService
func ProvideTokenRefreshService(
	accountRepo AccountRepository,
	oauthService *OAuthService,
	openaiOAuthService *OpenAIOAuthService,
	geminiOAuthService *GeminiOAuthService,
	antigravityOAuthService *AntigravityOAuthService,
	grokOAuthService *GrokOAuthService,
	cacheInvalidator TokenCacheInvalidator,
	schedulerCache SchedulerCache,
	cfg *config.Config,
	tempUnschedCache TempUnschedCache,
	privacyClientFactory PrivacyClientFactory,
	proxyRepo ProxyRepository,
	refreshAPI *OAuthRefreshAPI,
	runtimeBlocker AccountRuntimeBlocker,
) *TokenRefreshService {
	svc := NewTokenRefreshService(accountRepo, oauthService, openaiOAuthService, geminiOAuthService, antigravityOAuthService, cacheInvalidator, schedulerCache, cfg, tempUnschedCache, grokOAuthService)
	// 注入 OpenAI privacy opt-out 依赖
	svc.SetPrivacyDeps(privacyClientFactory, proxyRepo)
	// 注入统一 OAuth 刷新 API（消除 TokenRefreshService 与 TokenProvider 之间的竞争条件）
	svc.SetRefreshAPI(refreshAPI)
	// 调用侧显式注入后台刷新策略，避免策略漂移
	svc.SetRefreshPolicy(DefaultBackgroundRefreshPolicy())
	svc.SetAccountRuntimeBlocker(runtimeBlocker)
	svc.Start()
	return svc
}

// ProvideClaudeTokenProvider creates ClaudeTokenProvider with OAuthRefreshAPI injection
func ProvideClaudeTokenProvider(
	accountRepo AccountRepository,
	tokenCache GeminiTokenCache,
	oauthService *OAuthService,
	refreshAPI *OAuthRefreshAPI,
) *ClaudeTokenProvider {
	p := NewClaudeTokenProvider(accountRepo, tokenCache, oauthService)
	executor := NewClaudeTokenRefresher(oauthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(ClaudeProviderRefreshPolicy())
	return p
}

// ProvideOpenAITokenProvider creates OpenAITokenProvider with OAuthRefreshAPI injection
func ProvideOpenAITokenProvider(
	accountRepo AccountRepository,
	tokenCache GeminiTokenCache,
	openaiOAuthService *OpenAIOAuthService,
	refreshAPI *OAuthRefreshAPI,
) *OpenAITokenProvider {
	p := NewOpenAITokenProvider(accountRepo, tokenCache, openaiOAuthService)
	executor := NewOpenAITokenRefresher(openaiOAuthService, accountRepo)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(OpenAIProviderRefreshPolicy())
	return p
}

// ProvidePluginManager preserves account-directory wiring when regenerating Wire.
// The Fork resource directory wraps the gateway so State Kit plugins can also
// list proxies within the same capability-derived scope.
func ProvidePluginManager(repo PluginRepository, encryptor SecretEncryptor, cfg *config.Config, hostInfo PluginHostInfo, kvStore PluginKVStore, gateway *OpenAIGatewayService, accountRepo AccountRepository, proxyRepo ProxyRepository) *PluginManager {
	manager := NewPluginManager(repo, encryptor, cfg, hostInfo, kvStore)
	manager.SetAccountDirectory(NewPluginResourceDirectory(gateway, accountRepo, proxyRepo))
	return manager
}

// ProvideOpenAIQuotaService wires the OpenAI quota query/reset service.
// It depends on the OpenAI token provider for refreshed access tokens and the
// privacy client factory for the impersonated upstream HTTP client.
func ProvideOpenAIQuotaService(
	accountRepo AccountRepository,
	proxyRepo ProxyRepository,
	tokenProvider *OpenAITokenProvider,
	privacyClientFactory PrivacyClientFactory,
	referralClient OpenAIReferralClient,
	openAIGatewayService *OpenAIGatewayService,
) *OpenAIQuotaService {
	service := NewOpenAIQuotaService(accountRepo, proxyRepo, tokenProvider, privacyClientFactory, referralClient)
	service.agentIdentityWS = openAIGatewayService
	return service
}

func ProvideAnnouncementAssetService(settings *ImageStorageSettingService) *AnnouncementAssetService {
	return NewAnnouncementAssetService(settings)
}

// ProvideOpenAIQuotaAutoResetService 启动账号级自动用卡队列与补偿扫描。
func ProvideOpenAIQuotaAutoResetService(
	accountRepo AccountRepository,
	quotaService *OpenAIQuotaService,
	rateLimitService *RateLimitService,
	idempotency *IdempotencyCoordinator,
	audit *AuditLogService,
	settingService *SettingService,
	leaderLock LeaderLockCache,
) *OpenAIQuotaAutoResetService {
	service := NewOpenAIQuotaAutoResetService(
		accountRepo,
		quotaService,
		rateLimitService,
		idempotency,
		audit,
		settingService,
		leaderLock,
	)
	service.Start()
	return service
}

func ProvideAccountUsageService(
	accountRepo AccountRepository,
	usageLogRepo UsageLogRepository,
	usageFetcher ClaudeUsageFetcher,
	geminiQuotaService *GeminiQuotaService,
	antigravityQuotaFetcher *AntigravityQuotaFetcher,
	grokQuotaFetcher *GrokQuotaFetcher,
	grokQuotaService *GrokQuotaService,
	openAIQuotaService *OpenAIQuotaService,
	cache *UsageCache,
	identityCache IdentityCache,
	tlsFPProfileService *TLSFingerprintProfileService,
	openAIGatewayService *OpenAIGatewayService,
) *AccountUsageService {
	service := NewAccountUsageService(
		accountRepo,
		usageLogRepo,
		usageFetcher,
		geminiQuotaService,
		antigravityQuotaFetcher,
		grokQuotaFetcher,
		grokQuotaService,
		openAIQuotaService,
		cache,
		identityCache,
		tlsFPProfileService,
	)
	service.agentIdentityWS = openAIGatewayService
	return service
}

func ProvideAccountTestService(
	accountRepo AccountRepository,
	geminiTokenProvider *GeminiTokenProvider,
	claudeTokenProvider *ClaudeTokenProvider,
	grokTokenProvider *GrokTokenProvider,
	antigravityGatewayService *AntigravityGatewayService,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
	tlsFPProfileService *TLSFingerprintProfileService,
	openAIGatewayService *OpenAIGatewayService,
	settingService *SettingService,
	pluginManager *PluginManager,
	billingService *BillingService,
) *AccountTestService {
	service := NewAccountTestService(
		accountRepo,
		geminiTokenProvider,
		claudeTokenProvider,
		grokTokenProvider,
		antigravityGatewayService,
		httpUpstream,
		cfg,
		tlsFPProfileService,
	)
	service.agentIdentityWS = openAIGatewayService
	service.SetOpenAIGatewayService(openAIGatewayService)
	service.SetSettingService(settingService)
	service.SetBillingService(billingService)
	service.SetPluginManager(pluginManager)
	return service
}

func ProvideGrokQuotaService(
	accountRepo AccountRepository,
	proxyRepo ProxyRepository,
	tokenProvider *GrokTokenProvider,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
	usageLogRepo UsageLogRepository,
) *GrokQuotaService {
	return NewGrokQuotaService(accountRepo, proxyRepo, tokenProvider, httpUpstream, cfg, usageLogRepo)
}

// ProvideCNProviderQuotaService 构造国产供应商 Coding Plan 额度探测服务。
func ProvideCNProviderQuotaService(
	accountRepo AccountRepository,
	proxyRepo ProxyRepository,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
) *CNProviderQuotaService {
	return NewCNProviderQuotaService(accountRepo, proxyRepo, httpUpstream, cfg)
}

// ProvideCNProviderBalanceService 构造国产供应商余额探测服务。
func ProvideCNProviderBalanceService(
	accountRepo AccountRepository,
	proxyRepo ProxyRepository,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
) *CNProviderBalanceService {
	return NewCNProviderBalanceService(accountRepo, proxyRepo, httpUpstream, cfg)
}

// ProvideUpstreamBillingProbeService starts the process-wide periodic runner.
func ProvideUpstreamBillingProbeService(
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
	settingService *SettingService,
	lockCache LeaderLockCache,
	db *sql.DB,
	cfg *config.Config,
	newAPIRepo NewAPIAuthorizationRepository,
	encryptor SecretEncryptor,
	cnBalance *CNProviderBalanceService,
) *UpstreamBillingProbeService {
	svc := NewUpstreamBillingProbeService(accountRepo, accountTestService, settingService)
	svc.SetLeaderLock(lockCache, db)
	svc.SetNewAPIAuthorization(newAPIRepo, encryptor, cfg != nil && cfg.Totp.EncryptionKeyConfigured)
	svc.SetCNBalanceService(cnBalance)
	svc.Start()
	return svc
}

// ProvideCNProviderBalanceCheckService 构造并启动周期余额/额度检测任务。
// payg 账号探余额（低余额停调）；coding plan 账号探 5h/weekly 滚动窗口
// （落 extra 快照供调度阈值评估自动停调）。
// 间隔取自 gateway.cn_providers.balance_check_interval_minutes；<=0 或关闭时不启动。
func ProvideCNProviderBalanceCheckService(
	accountRepo AccountRepository,
	balanceService *CNProviderBalanceService,
	quotaService *CNProviderQuotaService,
	cfg *config.Config,
) *CNProviderBalanceCheckService {
	minutes := 10
	if cfg != nil && cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes > 0 {
		minutes = cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes
	}
	svc := NewCNProviderBalanceCheckService(accountRepo, balanceService, quotaService, cfg, time.Duration(minutes)*time.Minute)
	svc.Start()
	return svc
}

// ProvideGeminiTokenProvider creates GeminiTokenProvider with OAuthRefreshAPI injection
func ProvideGeminiTokenProvider(
	accountRepo AccountRepository,
	tokenCache GeminiTokenCache,
	geminiOAuthService *GeminiOAuthService,
	refreshAPI *OAuthRefreshAPI,
) *GeminiTokenProvider {
	p := NewGeminiTokenProvider(accountRepo, tokenCache, geminiOAuthService)
	executor := NewGeminiTokenRefresher(geminiOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(GeminiProviderRefreshPolicy())
	return p
}

// ProvideAntigravityTokenProvider creates AntigravityTokenProvider with OAuthRefreshAPI injection
func ProvideAntigravityTokenProvider(
	accountRepo AccountRepository,
	tokenCache GeminiTokenCache,
	antigravityOAuthService *AntigravityOAuthService,
	refreshAPI *OAuthRefreshAPI,
	tempUnschedCache TempUnschedCache,
) *AntigravityTokenProvider {
	p := NewAntigravityTokenProvider(accountRepo, tokenCache, antigravityOAuthService)
	executor := NewAntigravityTokenRefresher(antigravityOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(AntigravityProviderRefreshPolicy())
	p.SetTempUnschedCache(tempUnschedCache)
	return p
}

// ProvideGrokTokenProvider creates GrokTokenProvider with OAuthRefreshAPI injection.
func ProvideGrokTokenProvider(
	accountRepo AccountRepository,
	tokenCache GeminiTokenCache,
	grokOAuthService *GrokOAuthService,
	refreshAPI *OAuthRefreshAPI,
	tempUnschedCache TempUnschedCache,
) *GrokTokenProvider {
	p := NewGrokTokenProvider(accountRepo, tokenCache)
	executor := NewGrokTokenRefresher(grokOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(GrokProviderRefreshPolicy())
	p.SetTempUnschedCache(tempUnschedCache)
	return p
}

// ProvideDashboardAggregationService 创建并启动仪表盘聚合服务
func ProvideDashboardAggregationService(repo DashboardAggregationRepository, timingWheel *TimingWheelService, lockCache LeaderLockCache, db *sql.DB, cfg *config.Config, settingRepo SettingRepository) *DashboardAggregationService {
	svc := NewDashboardAggregationService(repo, timingWheel, cfg)
	svc.settingRepo = settingRepo
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideUsageCleanupService 创建并启动使用记录清理任务服务
func ProvideUsageCleanupService(repo UsageCleanupRepository, timingWheel *TimingWheelService, dashboardAgg *DashboardAggregationService, cfg *config.Config) *UsageCleanupService {
	svc := NewUsageCleanupService(repo, timingWheel, dashboardAgg, cfg)
	svc.Start()
	return svc
}

// ProvideAccountExpiryService creates and starts AccountExpiryService.
func ProvideAccountExpiryService(accountRepo AccountRepository) *AccountExpiryService {
	svc := NewAccountExpiryService(accountRepo, time.Minute)
	svc.Start()
	return svc
}

// ProvideOpenAICodexVersionSyncService keeps the configured Codex client identity current.
func ProvideOpenAICodexVersionSyncService(
	settingRepo SettingRepository,
	settingService *SettingService,
	githubClient GitHubReleaseClient,
) *OpenAICodexVersionSyncService {
	svc := NewOpenAICodexVersionSyncService(settingRepo, settingService, githubClient, openAICodexVersionSyncInterval)
	svc.Start()
	return svc
}

// ProvideClaudeCodeVersionSyncService creates and starts ClaudeCodeVersionSyncService.
// 出站 Claude Code 身份的版本号靠它跟随官方发布，无需为了跟版本而发新版本；面板可关闭。
func ProvideClaudeCodeVersionSyncService(
	settingRepo SettingRepository,
	settingService *SettingService,
	githubClient GitHubReleaseClient,
) *ClaudeCodeVersionSyncService {
	svc := NewClaudeCodeVersionSyncService(settingRepo, settingService, githubClient, claudeCodeVersionSyncInterval)
	svc.Start()
	return svc
}

// ProvideProxyExpiryService creates and starts ProxyExpiryService.
func ProvideProxyExpiryService(proxyRepo ProxyRepository) *ProxyExpiryService {
	svc := NewProxyExpiryService(proxyRepo, time.Minute)
	svc.Start()
	return svc
}

// ProvideSubscriptionExpiryService creates and starts SubscriptionExpiryService.
func ProvideSubscriptionExpiryService(userSubRepo UserSubscriptionRepository, settingRepo SettingRepository, notificationEmailService *NotificationEmailService, lockCache LeaderLockCache, db *sql.DB) *SubscriptionExpiryService {
	svc := NewSubscriptionExpiryService(userSubRepo, time.Minute)
	svc.SetSettingRepository(settingRepo)
	svc.SetNotificationEmailService(notificationEmailService)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideTimingWheelService creates and starts TimingWheelService
func ProvideTimingWheelService() (*TimingWheelService, error) {
	svc, err := NewTimingWheelService()
	if err != nil {
		return nil, err
	}
	svc.Start()
	return svc, nil
}

// ProvideDeferredService creates and starts DeferredService
func ProvideDeferredService(accountRepo AccountRepository, timingWheel *TimingWheelService) *DeferredService {
	svc := NewDeferredService(accountRepo, timingWheel, 10*time.Second)
	svc.Start()
	return svc
}

// ProvideConcurrencyService creates ConcurrencyService and starts slot cleanup worker.
func ProvideConcurrencyService(cache ConcurrencyCache, accountRepo AccountRepository, cfg *config.Config) *ConcurrencyService {
	svc := NewConcurrencyService(cache)
	if reader, ok := accountRepo.(PerformancePauseReader); ok {
		svc.performancePauses = reader
	}
	if err := svc.CleanupStaleProcessSlots(context.Background()); err != nil {
		logger.LegacyPrintf("service.concurrency", "Warning: startup cleanup stale process slots failed: %v", err)
	}
	if cfg != nil {
		svc.SetAPIKeyQueuePolicy(APIKeyQueuePolicy{
			MaxWaiting: cfg.Gateway.APIKeyQueue.MaxWaiting,
			Timeout:    cfg.Gateway.APIKeyQueue.Timeout(),
		})
		svc.SetAccountLoadBatchCacheTTL(time.Duration(cfg.Gateway.Scheduling.LoadBatchCacheTTLMS) * time.Millisecond)
		svc.StartSlotCleanupWorker(accountRepo, cfg.Gateway.Scheduling.SlotCleanupInterval)
	}
	return svc
}

// ProvideUserMessageQueueService 创建用户消息串行队列服务并启动清理 worker
func ProvideUserMessageQueueService(cache UserMsgQueueCache, rpmCache RPMCache, cfg *config.Config) *UserMessageQueueService {
	svc := NewUserMessageQueueService(cache, rpmCache, &cfg.Gateway.UserMessageQueue)
	if cfg.Gateway.UserMessageQueue.CleanupIntervalSeconds > 0 {
		svc.StartCleanupWorker(time.Duration(cfg.Gateway.UserMessageQueue.CleanupIntervalSeconds) * time.Second)
	}
	return svc
}

// ProvideSchedulerSnapshotService creates and starts SchedulerSnapshotService.
func ProvideSchedulerSnapshotService(
	cache SchedulerCache,
	outboxRepo SchedulerOutboxRepository,
	accountRepo AccountRepository,
	groupRepo GroupRepository,
	cfg *config.Config,
) *SchedulerSnapshotService {
	svc := NewSchedulerSnapshotService(cache, outboxRepo, accountRepo, groupRepo, cfg)
	svc.Start()
	return svc
}

// ProvideRateLimitService creates RateLimitService with optional dependencies.
func ProvideRateLimitService(
	accountRepo AccountRepository,
	usageRepo UsageLogRepository,
	cfg *config.Config,
	geminiQuotaService *GeminiQuotaService,
	tempUnschedCache TempUnschedCache,
	timeoutCounterCache TimeoutCounterCache,
	openAI403CounterCache OpenAI403CounterCache,
	settingService *SettingService,
	tokenCacheInvalidator TokenCacheInvalidator,
	ollamaCloudUsage *OllamaCloudUsageService,
	accountOps *AccountOpsService,
	redisClient *redis.Client,
) *RateLimitService {
	svc := NewRateLimitService(accountRepo, usageRepo, cfg, geminiQuotaService, tempUnschedCache)
	svc.accountOps = accountOps
	if queue := qualityqueue.NewRedis(redisClient); queue != nil {
		svc.qualityTrigger = &quality5xxTrigger{queue: queue}
	}
	if healthCache, ok := tempUnschedCache.(OpenAIAPIKeyHealthCache); ok {
		svc.SetOpenAIAPIKeyHealthCache(healthCache)
	}
	svc.SetTimeoutCounterCache(timeoutCounterCache)
	svc.SetOpenAI403CounterCache(openAI403CounterCache)
	svc.SetSettingService(settingService)
	svc.SetTokenCacheInvalidator(tokenCacheInvalidator)
	svc.SetOllamaCloudUsageProbeScheduler(ollamaCloudUsage)
	return svc
}

// ProvideOpsMetricsCollector creates and starts OpsMetricsCollector.
func ProvideOpsMetricsCollector(
	opsRepo OpsRepository,
	settingRepo SettingRepository,
	accountRepo AccountRepository,
	concurrencyService *ConcurrencyService,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *OpsMetricsCollector {
	collector := NewOpsMetricsCollector(opsRepo, settingRepo, accountRepo, concurrencyService, db, redisClient, cfg)
	collector.Start()
	return collector
}

// ProvideOpsAggregationService creates and starts OpsAggregationService (hourly/daily pre-aggregation).
func ProvideOpsAggregationService(
	opsRepo OpsRepository,
	settingRepo SettingRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *OpsAggregationService {
	svc := NewOpsAggregationService(opsRepo, settingRepo, db, redisClient, cfg)
	svc.Start()
	return svc
}

// ProvidePublicStatusSnapshotWorker writes public, immutable hour snapshots in
// the background so HTTP handlers never aggregate raw usage logs.
func ProvidePublicStatusSnapshotWorker(
	repo PublicStatusSummaryRepository,
	db *sql.DB,
) *PublicStatusSnapshotWorker {
	worker := NewPublicStatusSnapshotWorker(repo, db)
	worker.Start()
	return worker
}

// ProvideOpsAlertEvaluatorService creates and starts OpsAlertEvaluatorService.
func ProvideOpsAlertEvaluatorService(
	opsService *OpsService,
	opsRepo OpsRepository,
	emailService *EmailService,
	redisClient *redis.Client,
	cfg *config.Config,
	proxyRepo ProxyRepository,
) *OpsAlertEvaluatorService {
	svc := NewOpsAlertEvaluatorService(opsService, opsRepo, emailService, redisClient, cfg, proxyRepo)
	svc.Start()
	return svc
}

// ProvideOpsCleanupService creates and starts OpsCleanupService (cron scheduled).
// channelMonitorSvc 让维护任务（聚合 + 历史/聚合软删）跟随 ops 清理 cron 一起跑，
// 共享 leader lock + heartbeat。
// settingRepo 让 cleanup service 自己读 ops_advanced_settings.data_retention 覆盖 cfg；
// opsService 用来反向注入 cleanup hook，以便 UI 改清理设置时能 Reload cron。
func ProvideOpsCleanupService(
	opsRepo OpsRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
	channelMonitorSvc *ChannelMonitorService,
	settingRepo SettingRepository,
	opsService *OpsService,
) *OpsCleanupService {
	svc := NewOpsCleanupService(opsRepo, db, redisClient, cfg, channelMonitorSvc, settingRepo)
	svc.Start()
	if opsService != nil {
		opsService.SetCleanupReloader(svc)
	}
	return svc
}

func ProvideOpsSystemLogSink(opsRepo OpsRepository) *OpsSystemLogSink {
	sink := NewOpsSystemLogSink(opsRepo)
	sink.Start()
	logger.SetSink(sink)
	return sink
}

// ProvideAuditLogService 创建操作审计日志服务并启动异步写入与保留期清理协程。
// 停止逻辑挂在 cmd/server 的 provideCleanup。
func ProvideAuditLogService(repo AuditLogRepository, settingService *SettingService) *AuditLogService {
	svc := NewAuditLogService(repo, settingService)
	svc.Start()
	return svc
}

func buildIdempotencyConfig(cfg *config.Config) IdempotencyConfig {
	idempotencyCfg := DefaultIdempotencyConfig()
	if cfg != nil {
		if cfg.Idempotency.DefaultTTLSeconds > 0 {
			idempotencyCfg.DefaultTTL = time.Duration(cfg.Idempotency.DefaultTTLSeconds) * time.Second
		}
		if cfg.Idempotency.SystemOperationTTLSeconds > 0 {
			idempotencyCfg.SystemOperationTTL = time.Duration(cfg.Idempotency.SystemOperationTTLSeconds) * time.Second
		}
		if cfg.Idempotency.ProcessingTimeoutSeconds > 0 {
			idempotencyCfg.ProcessingTimeout = time.Duration(cfg.Idempotency.ProcessingTimeoutSeconds) * time.Second
		}
		if cfg.Idempotency.FailedRetryBackoffSeconds > 0 {
			idempotencyCfg.FailedRetryBackoff = time.Duration(cfg.Idempotency.FailedRetryBackoffSeconds) * time.Second
		}
		if cfg.Idempotency.MaxStoredResponseLen > 0 {
			idempotencyCfg.MaxStoredResponseLen = cfg.Idempotency.MaxStoredResponseLen
		}
		idempotencyCfg.ObserveOnly = cfg.Idempotency.ObserveOnly
	}
	return idempotencyCfg
}

func ProvideIdempotencyCoordinator(repo IdempotencyRepository, cfg *config.Config) *IdempotencyCoordinator {
	coordinator := NewIdempotencyCoordinator(repo, buildIdempotencyConfig(cfg))
	SetDefaultIdempotencyCoordinator(coordinator)
	return coordinator
}

func ProvideSystemOperationLockService(repo IdempotencyRepository, cfg *config.Config) *SystemOperationLockService {
	return NewSystemOperationLockService(repo, buildIdempotencyConfig(cfg))
}

func ProvideIdempotencyCleanupService(repo IdempotencyRepository, cfg *config.Config) *IdempotencyCleanupService {
	svc := NewIdempotencyCleanupService(repo, cfg)
	svc.Start()
	return svc
}

// ProvideGeminiCachedContentService creates GeminiCachedContentService and starts its mutation recovery loop.
func ProvideGeminiCachedContentService(repo GeminiCachedContentRepository, compat *GeminiMessagesCompatService, cfg *config.Config) *GeminiCachedContentService {
	svc := NewGeminiCachedContentService(repo, compat, cfg)
	svc.Start()
	return svc
}

// ProvideScheduledTestService creates ScheduledTestService.
func ProvideScheduledTestService(
	planRepo ScheduledTestPlanRepository,
	resultRepo ScheduledTestResultRepository,
	accountTests *AccountTestService,
	templateRepo QualityRuleTemplateRepository,
) *ScheduledTestService {
	svc := NewScheduledTestService(planRepo, resultRepo, templateRepo)
	svc.SetAccountTestService(accountTests)
	return svc
}

// ProvideScheduledTestRunnerService creates and starts ScheduledTestRunnerService.
func ProvideScheduledTestRunnerService(
	planRepo ScheduledTestPlanRepository,
	scheduledSvc *ScheduledTestService,
	accountTestSvc *AccountTestService,
	rateLimitSvc *RateLimitService,
	cfg *config.Config,
	qualityJudge *ContentModerationService,
	monitorV2Repo ChannelMonitorV2Repository,
	settingService *SettingService,
	pelicanGroupTests *PelicanGroupTestService,
	concurrency *ConcurrencyService,
) *ScheduledTestRunnerService {
	svc := NewScheduledTestRunnerService(planRepo, scheduledSvc, accountTestSvc, rateLimitSvc, cfg, qualityJudge)
	svc.SetChannelMonitorV2CandyService(NewChannelMonitorV2CandyService(monitorV2Repo, accountTestSvc, settingService))
	svc.SetPelicanGroupTestService(pelicanGroupTests)
	if accountTestSvc != nil {
		repo, _ := accountTestSvc.accountRepo.(OAuth429Repository)
		svc.BindOAuth429Worker(repo, concurrency)
	}
	svc.Start()
	return svc
}

func ProvidePelicanGroupTestService(
	repo PelicanGroupTestRepository,
	groups GroupRepository,
	gateway *GatewayService,
	openai *OpenAIGatewayService,
	concurrency *ConcurrencyService,
	accountTest *AccountTestService,
	showcase *PelicanShowcaseService,
	billing *BillingService,
) *PelicanGroupTestService {
	return NewPelicanGroupTestService(repo, groups, gateway, openai, concurrency, accountTest, showcase, billing)
}

// ProvideOpsScheduledReportService creates and starts OpsScheduledReportService.
func ProvideOpsScheduledReportService(
	opsService *OpsService,
	userService *UserService,
	emailService *EmailService,
	redisClient *redis.Client,
	cfg *config.Config,
) *OpsScheduledReportService {
	svc := NewOpsScheduledReportService(opsService, userService, emailService, redisClient, cfg)
	svc.Start()
	return svc
}

// ProvideAPIKeyAuthCacheInvalidator 提供 API Key 认证缓存失效能力
func ProvideAPIKeyAuthCacheInvalidator(apiKeyService *APIKeyService) APIKeyAuthCacheInvalidator {
	// Start Pub/Sub subscriber for L1 cache invalidation across instances
	apiKeyService.StartAuthCacheInvalidationSubscriber(context.Background())
	return apiKeyService
}

// ProvideImageStorageSettingService 构造异步生图对象存储的后台设置服务。
//
// config.yaml 里的 image_storage 作为回落：后台从未保存过设置时沿用它，
// 使升级前已通过配置文件开启该功能的部署不被打断。
func ProvideImageStorageSettingService(
	settingRepo SettingRepository,
	encryptor SecretEncryptor,
	backup *BackupService,
	factory ImageStorageFactory,
	cfg *config.Config,
) *ImageStorageSettingService {
	if cfg.ImageStorage.Enabled && !cfg.ImageStorage.Active() {
		// 列出具体缺失的键。若这些键其实已在环境变量里设过，说明它们没被读进来，
		// 请确认 setDefaults 中已为其注册默认值（见 config.setEnvReachableDefaults）。
		logger.L().Warn("image_storage.enabled is true in config but object storage is not fully configured; configure it in the admin UI or complete the config file",
			zap.Strings("missing_keys", cfg.ImageStorage.MissingCredentialKeys()))
	}
	return NewImageStorageSettingService(settingRepo, encryptor, backup, factory, cfg.ImageStorage)
}

// ProvideImageTaskService 构造异步图片任务服务。
//
// 图片结果持久化是异步图片任务的启用前提：本地持久卷或 S3 兼容存储均可。
// 未启用或显式 S3 后端凭证不全时，handler 返回 404，不创建任务、不写 Redis，
// 从而避免大 base64 结果撑爆 Redis。
func ProvideImageTaskRuntimeState(queue ImageTaskQueue, cfg *config.Config) *ImageTaskRuntimeState {
	if cfg == nil {
		return NewImageTaskRuntimeState(queue, false, false, false)
	}
	return NewImageTaskRuntimeState(
		queue,
		cfg.ImageAsync.Enabled,
		cfg.ImageAsync.QueueEnabled,
		cfg.ImageStorage.Active(),
	)
}

func ProvideImageTaskService(
	store ImageTaskStore,
	queue ImageTaskQueue,
	settings *ImageStorageSettingService,
	encryptor SecretEncryptor,
	runtime *ImageTaskRuntimeState,
	cfg *config.Config,
) *ImageTaskService {
	if settings == nil {
		return NewImageTaskService(store)
	}
	if cfg != nil && cfg.ImageStorage.Enabled && !cfg.ImageStorage.Active() {
		logger.L().Warn("image_storage.enabled is true but async image storage is not available; async image tasks are disabled")
	}
	return NewQueuedImageTaskServiceWithResolver(store, queue, settings.Resolver(), encryptor, runtime, defaultImageTaskTTL, defaultImageTaskExecutionTimeout)
}

func ProvideOpenAIImageResultService(
	store OpenAIImageResultStore,
	storage ImageStorage,
	cfg *config.Config,
) *OpenAIImageResultService {
	reader, _ := storage.(ImageAssetReader)
	ttl := 24 * time.Hour
	if cfg != nil && cfg.ImageStorage.PresignExpiry > 0 {
		ttl = time.Duration(cfg.ImageStorage.PresignExpiry) * time.Hour
	}
	prefix := ""
	if cfg != nil {
		prefix = cfg.ImageStorage.Prefix
	}
	svc := NewOpenAIImageResultService(store, storage, reader, prefix, ttl)
	if cfg != nil {
		svc.ConfigureCleanup(
			time.Duration(cfg.ImageStorage.CleanupIntervalSeconds)*time.Second,
			cfg.ImageStorage.CleanupBatchSize,
		)
	}
	svc.Start()
	return svc
}

func ProvideBatchImageRuntimeState(queue BatchImageQueue, db *sql.DB, cfg *config.Config) *BatchImageRuntimeState {
	return NewBatchImageRuntimeState(queue, db, cfg)
}

// ProvideBackupService creates and starts BackupService
func ProvideBackupService(
	settingRepo SettingRepository,
	cfg *config.Config,
	encryptor SecretEncryptor,
	storeFactory BackupObjectStoreFactory,
	dumper DBDumper,
) *BackupService {
	svc := NewBackupService(settingRepo, cfg, encryptor, storeFactory, dumper)
	svc.Start()
	return svc
}

// ProvideOpsService constructs OpsService and wires the SettingService-backed quota
// auto-pause cache sink. Mirrors the SetCleanupReloader pattern: OpsService doesn't
// hold a *SettingService reference, but wire injects a tiny callback so writes to
// ops_advanced_settings immediately propagate into the scheduler hot-path cache.
func ProvideOpsService(
	opsRepo OpsRepository,
	settingRepo SettingRepository,
	cfg *config.Config,
	accountRepo AccountRepository,
	userRepo UserRepository,
	concurrencyService *ConcurrencyService,
	gatewayService *GatewayService,
	openAIGatewayService *OpenAIGatewayService,
	geminiCompatService *GeminiMessagesCompatService,
	antigravityGatewayService *AntigravityGatewayService,
	systemLogSink *OpsSystemLogSink,
	settingService *SettingService,
	authCacheInvalidationWorker *AuthCacheInvalidationWorker,
	apiKeyService *APIKeyService,
) *OpsService {
	svc := NewOpsService(
		opsRepo,
		settingRepo,
		cfg,
		accountRepo,
		userRepo,
		concurrencyService,
		gatewayService,
		openAIGatewayService,
		geminiCompatService,
		antigravityGatewayService,
		systemLogSink,
	)
	if settingService != nil {
		svc.SetOpenAIQuotaAutoPauseSettingsSink(settingService.SetOpenAIQuotaAutoPauseSettings)
		// Optional warm-up so the first scheduled request after process start observes
		// a populated cache rather than zero defaults. Best-effort, sync-bounded.
		settingService.WarmOpenAIQuotaAutoPauseSettings(context.Background())
	}
	svc.authCacheInvalidationWorker = authCacheInvalidationWorker
	svc.apiKeyService = apiKeyService
	svc.StartRuntimeSettingsRefresh(context.Background())
	svc.StartAIOpsController(context.Background())
	return svc
}

func ProvideOAuthAutomationService(settings SettingRepository, accounts AccountRepository, groups GroupRepository, ops *OpsService, settingSvc *SettingService, admin AdminService, crs *CRSSyncService, cfg *config.Config) *OAuthAutomationService {
	svc := NewOAuthAutomationService(settings, accounts, groups)
	if repo, ok := accounts.(OAuth429Repository); ok {
		if routing, ok := accounts.(OAuth429RoutingConfigurator); ok {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			policy, err := routing.ConfigureOAuth429Routing(ctx, oauth429ConfiguredCompactModel(cfg))
			cancel()
			if err == nil {
				svc.oauth429Repo, svc.oauth429Routing = repo, policy
			} else {
				logger.LegacyPrintf("service.oauth_automation", "OAuth429 routing initialization failed: %v", err)
			}
		}
	}
	svc.AttachOps(ops, settingSvc)
	if creator, ok := admin.(interface {
		ApplyOAuthAutoConfig(context.Context, *CreateAccountInput) error
	}); ok {
		crs.SetOAuthAutoConfigure(creator.ApplyOAuthAutoConfig)
	}
	svc.Start()
	return svc
}

func ProvideAccountOpsService(settings SettingRepository, repo AccountOpsRepository, email *EmailService, accounts AccountRepository, cfg *config.Config, encryptor SecretEncryptor, usageCache *UsageCache, usageLogs UsageLogRepository, geminiQuota *GeminiQuotaService, newAPI NewAPIAuthorizationRepository) *AccountOpsService {
	svc := NewAccountOpsService(settings, repo, email)
	svc.SetNotificationDependencies(accounts, encryptor, cfg.Totp.EncryptionKeyConfigured, cfg.Timezone)
	svc.SetNewAPIGroupReader(newAPI)
	svc.SetNotificationUsageCache(usageCache)
	svc.SetNotificationQuotaReaders(usageLogs, geminiQuota)
	svc.Start()
	return svc
}

// ProvideOpsIngressRejectAggregator starts the bounded security aggregation
// runtime and attaches it to OpsService, which is the middleware recorder.
func ProvideOpsIngressRejectAggregator(opsRepo OpsRepository, opsService *OpsService) *OpsIngressRejectAggregator {
	repo, ok := opsRepo.(OpsIngressRejectRepository)
	if !ok {
		return nil
	}
	aggregator := NewOpsIngressRejectAggregator(repo)
	aggregator.Start()
	opsService.SetIngressRejectAggregator(aggregator)
	return aggregator
}

// ProvideSettingService wires SettingService with group reader and proxy repo.
func ProvideSettingService(scopedKeys ScopedAdminKeyRepository, settingRepo SettingRepository, groupRepo GroupRepository, proxyRepo ProxyRepository, cfg *config.Config) *SettingService {
	svc := NewSettingService(settingRepo, cfg)
	svc.scopedAdminKeyRepo = scopedKeys
	svc.SetDefaultSubscriptionGroupReader(groupRepo)
	svc.SetModelBillingGroupReader(groupRepo)
	svc.SetProxyRepository(proxyRepo)
	if err := svc.LoadForwardedClientIPSettings(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: load forwarded client IP settings failed: %v", err)
	}
	if err := svc.MigrateOpenAIAllowClaudeCodeCodexPluginSetting(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate openai allow Claude Code Codex plugin setting failed: %v", err)
	}
	if err := svc.MigrateCodexBodyFingerprintToSignals(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate codex body fingerprint to signals failed: %v", err)
	}
	if err := svc.MigrateGrokDefaultTextModel(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate Grok default text model failed: %v", err)
	}
	antigravity.SetUserAgentVersionResolver(svc.GetAntigravityUserAgentVersion)
	configureCodexCanonicalUserAgentResolver(svc)
	return svc
}

// configureCodexCanonicalUserAgentResolver connects the process-wide Codex
// identity resolver to the persisted settings service. Codex outbound paths
// do not carry a SettingService reference, so this binding is required for
// the auto-synced client version to reach User-Agent and version headers.
func configureCodexCanonicalUserAgentResolver(settingService *SettingService) {
	if settingService == nil {
		SetCodexCanonicalUserAgentResolver(nil)
		return
	}
	SetCodexCanonicalUserAgentResolver(func() string {
		return settingService.GetOpenAICodexCanonicalUserAgent(context.Background())
	})
	// Claude CLI 伪装版本号同理：运行期解析（面板手动值 → 后台同步值 → 内置基线），
	// 解析器内部自带 60s TTL 缓存，热路径不触库。
	claude.SetCLIVersionResolver(func() string {
		return settingService.GetClaudeCodeClientVersion(context.Background())
	})
}

// ProvideBillingCacheService wires BillingCacheService with its RPM dependencies.
func ProvideBillingCacheService(
	cache BillingCache,
	userRepo UserRepository,
	subRepo UserSubscriptionRepository,
	apiKeyRepo APIKeyRepository,
	rpmCache UserRPMCache,
	rateRepo UserGroupRateRepository,
	cfg *config.Config,
	userPlatformQuotaRepo UserPlatformQuotaRepository,
) *BillingCacheService {
	return NewBillingCacheService(cache, userRepo, subRepo, apiKeyRepo, rpmCache, rateRepo, cfg, userPlatformQuotaRepo)
}

func ProvideIPRiskHasher(cfg *config.Config) *IPRiskHasher {
	if cfg == nil {
		return nil
	}
	if configured := strings.TrimSpace(cfg.IPRisk.HMACKey); configured != "" {
		if decoded, err := hex.DecodeString(configured); err == nil && len(decoded) >= 32 {
			return NewIPRiskHasher(decoded)
		}
		return NewIPRiskHasher([]byte(configured))
	}
	jwtSecret := strings.TrimSpace(cfg.JWT.Secret)
	if jwtSecret == "" {
		return nil
	}
	mac := hmac.New(sha256.New, []byte(jwtSecret))
	_, _ = mac.Write([]byte("sub2api:ip-risk:hmac:v1"))
	return NewIPRiskHasher(mac.Sum(nil))
}

func ProvideIPRiskRuntimeConfig(cfg *config.Config) IPRiskRuntimeConfig {
	runtime := DefaultIPRiskRuntimeConfig()
	if cfg == nil {
		return runtime
	}
	runtime.Enabled = cfg.IPRisk.Enabled
	runtime.ShadowMode = true
	runtime.HistoricalBackfillEnabled = cfg.IPRisk.HistoricalBackfillEnabled
	if cfg.IPRisk.IncrementalDelaySeconds > 0 {
		runtime.IncrementalDelay = time.Duration(cfg.IPRisk.IncrementalDelaySeconds) * time.Second
	}
	if cfg.IPRisk.ReconcileIntervalMinutes > 0 {
		runtime.ReconcileInterval = time.Duration(cfg.IPRisk.ReconcileIntervalMinutes) * time.Minute
	}
	if cfg.IPRisk.DailyScanIntervalHours > 0 {
		runtime.DailyScanInterval = time.Duration(cfg.IPRisk.DailyScanIntervalHours) * time.Hour
	}
	if cfg.IPRisk.EventRetentionDays > 0 {
		runtime.EventRetention = time.Duration(cfg.IPRisk.EventRetentionDays) * 24 * time.Hour
	}
	if cfg.IPRisk.CaseRetentionDays > 0 {
		runtime.CaseRetention = time.Duration(cfg.IPRisk.CaseRetentionDays) * 24 * time.Hour
	}
	if cfg.IPRisk.HistoricalBackfillMaxDays > 0 {
		runtime.HistoricalBackfillMaxRange = time.Duration(cfg.IPRisk.HistoricalBackfillMaxDays) * 24 * time.Hour
	}
	if cfg.IPRisk.ManualScanMaxDays > 0 {
		runtime.ManualScanMaxRange = time.Duration(cfg.IPRisk.ManualScanMaxDays) * 24 * time.Hour
	}
	if cfg.IPRisk.RetentionBatchSize > 0 {
		runtime.RetentionBatchSize = cfg.IPRisk.RetentionBatchSize
	}
	if cfg.IPRisk.EvaluationQueueCapacity > 0 {
		runtime.EvaluationQueueCapacity = cfg.IPRisk.EvaluationQueueCapacity
	}
	return runtime
}

func ProvideIPRiskService(
	repo IPRiskRepository,
	lockCache LeaderLockCache,
	db *sql.DB,
	hasher *IPRiskHasher,
	runtime IPRiskRuntimeConfig,
	alertNotifier *IPRiskAlertEmailNotifier,
	auditRecorder *AuditLogService,
) *IPRiskService {
	svc := NewIPRiskService(repo, lockCache, db, hasher, runtime)
	svc.SetAlertNotifier(alertNotifier)
	svc.SetAuditRecorder(auditRecorder)
	svc.Start()
	return svc
}

func ProvideAuthService(
	entClient *dbent.Client,
	userRepo UserRepository,
	redeemRepo RedeemCodeRepository,
	refreshTokenCache RefreshTokenCache,
	cfg *config.Config,
	settingService *SettingService,
	emailService *EmailService,
	turnstileService *TurnstileService,
	tencentCaptchaService *TencentCaptchaService,
	aliyunCaptchaService *AliyunCaptchaService,
	emailQueueService *EmailQueueService,
	promoService *PromoService,
	defaultSubAssigner DefaultSubscriptionAssigner,
	affiliateService *AffiliateService,
	userPlatformQuotaRepo UserPlatformQuotaRepository,
	balanceLedger *BalanceLedgerService,
	ipRiskService *IPRiskService,
	mcpOAuthService *MCPOAuthService,
) *AuthService {
	svc := NewAuthService(
		entClient,
		userRepo,
		redeemRepo,
		refreshTokenCache,
		cfg,
		settingService,
		emailService,
		turnstileService,
		emailQueueService,
		promoService,
		defaultSubAssigner,
		affiliateService,
		userPlatformQuotaRepo,
		balanceLedger,
	)
	svc.SetTencentCaptchaService(tencentCaptchaService)
	svc.SetAliyunCaptchaService(aliyunCaptchaService)
	svc.SetIPRiskRecorder(ipRiskService)
	if mcpOAuthService != nil {
		svc.SetMCPGrantRevoker(mcpOAuthService)
	}
	return svc
}

func ProvideUsageService(
	usageRepo UsageLogRepository,
	userRepo UserRepository,
	entClient *dbent.Client,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	balanceLedger *BalanceLedgerService,
) *UsageService {
	return NewUsageService(usageRepo, userRepo, entClient, authCacheInvalidator, balanceLedger)
}

func ProvideAffiliateService(
	repo AffiliateRepository,
	settingService *SettingService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService *BillingCacheService,
	balanceLedger *BalanceLedgerService,
) *AffiliateService {
	return NewAffiliateService(repo, settingService, authCacheInvalidator, billingCacheService, balanceLedger)
}

func ProvidePlayService(
	repo PlayRepository,
	userRepo UserRepository,
	channelService *ChannelService,
	settingService *SettingService,
	affiliateService *AffiliateService,
	entClient *dbent.Client,
	balanceLedger *BalanceLedgerService,
	mobilePush *MobilePushService,
	couponService *CouponService,
	redeemService *RedeemService,
) *PlayService {
	svc := NewPlayService(repo, userRepo, channelService, settingService, affiliateService, entClient, balanceLedger)
	// The deployed repository must include the growth qualification port and
	// migrations; otherwise reward endpoints fail closed instead of reverting
	// to the legacy redeemable path.
	svc.RequireGrowthQualification(true)
	// Existing activity switches, published pools, and per-user limits control
	// rewards. Cohort approval is retained for historical inspection only.
	svc.SetMobilePushService(mobilePush)
	svc.SetCouponRewardIssuer(couponService)
	svc.SetRedeemCodeRewardIssuer(redeemService)
	return svc
}

// ProvideAPIKeyService wires APIKeyService and connects rate-limit cache invalidation.
func ProvideAutoCreditEmailWorker(repo AutoCreditEmailOutboxRepository, mail *NotificationEmailService) *AutoCreditEmailWorker {
	worker := NewAutoCreditEmailWorker(repo, mail)
	worker.Start()
	return worker
}

func ProvideAPIKeyService(
	apiKeyRepo APIKeyRepository,
	userRepo UserRepository,
	groupRepo GroupRepository,
	userSubRepo UserSubscriptionRepository,
	userGroupRateRepo UserGroupRateRepository,
	cache APIKeyCache,
	cfg *config.Config,
	billingCacheService *BillingCacheService,
	concurrencyService *ConcurrencyService,
) *APIKeyService {
	svc := NewAPIKeyService(apiKeyRepo, userRepo, groupRepo, userSubRepo, userGroupRateRepo, cache, cfg)
	svc.SetRateLimitCacheInvalidator(billingCacheService)
	svc.SetConcurrencyService(concurrencyService)
	return svc
}

func ProvideAPIKeyServiceWithGroupProtection(
	apiKeyRepo APIKeyRepository,
	userRepo UserRepository,
	groupRepo GroupRepository,
	userSubRepo UserSubscriptionRepository,
	userGroupRateRepo UserGroupRateRepository,
	cache APIKeyCache,
	cfg *config.Config,
	billingCacheService *BillingCacheService,
	concurrencyService *ConcurrencyService,
	protection *GroupAntiDistillationService,
	autoCredit AutoCreditRepository,
	settings SettingRepository,
	authority RegionalAuthAuthority,
) (*APIKeyService, error) {
	svc := ProvideAPIKeyService(apiKeyRepo, userRepo, groupRepo, userSubRepo, userGroupRateRepo, cache, cfg, billingCacheService, concurrencyService)
	svc.SetGroupAntiDistillationService(protection)
	svc.SetGroupPolicy(NewSettingService(settings, cfg))
	if cfg != nil && cfg.Runtime.RegionalAuthFile != "" {
		runtime, err := startRegionalAuthRuntime(cfg, authority)
		if err != nil {
			return nil, err
		}
		if runtime.replica != nil {
			reader, err := NewRegionalAuthReader(runtime.replica, runtime.cfg.AuthLookupKey)
			if err != nil {
				runtime.stop()
				return nil, err
			}
			svc.localAuth = reader
		}
		svc.regionalAuthRuntime = runtime
	}
	if svc.localAuth == nil {
		svc.SetAutoCredit(autoCredit, billingCacheService)
	}
	return svc, nil
}

func ProvideOpenAIGatewayServiceWithGroupProtection(
	accountRepo AccountRepository,
	usageLogRepo UsageLogRepository,
	usageBillingRepo UsageBillingRepository,
	userRepo UserRepository,
	userSubRepo UserSubscriptionRepository,
	userGroupRateRepo UserGroupRateRepository,
	cache GatewayCache,
	cfg *config.Config,
	schedulerSnapshot *SchedulerSnapshotService,
	concurrencyService *ConcurrencyService,
	billingService *BillingService,
	rateLimitService *RateLimitService,
	billingCacheService *BillingCacheService,
	httpUpstream HTTPUpstream,
	deferredService *DeferredService,
	openAITokenProvider *OpenAITokenProvider,
	grokTokenProvider *GrokTokenProvider,
	resolver *ModelPricingResolver,
	channelService *ChannelService,
	balanceNotifyService *BalanceNotifyService,
	settingService *SettingService,
	userPlatformQuotaRepo UserPlatformQuotaRepository,
	apiKeyService *APIKeyService,
	liveSettlementOutbox LiveSettlementOutboxRepository,
	starframeVideos StarframeVideoRepository,
	requestLedger *requestledger.Ledger,
	rpmCache RPMCache,
	protection *GroupAntiDistillationService,
) *OpenAIGatewayService {
	svc := NewOpenAIGatewayServiceWithLiveBilling(
		accountRepo, usageLogRepo, usageBillingRepo, userRepo, userSubRepo, userGroupRateRepo,
		cache, cfg, schedulerSnapshot, concurrencyService, billingService, rateLimitService,
		billingCacheService, httpUpstream, deferredService, openAITokenProvider, grokTokenProvider,
		resolver, channelService, balanceNotifyService, settingService, userPlatformQuotaRepo,
		apiKeyService, liveSettlementOutbox, starframeVideos, requestLedger, rpmCache,
	)
	svc.SetGroupAntiDistillationService(protection)
	return svc
}

// ProvideAccountTokenGuardV2Service starts the account credential probe loop.
func ProvideAccountTokenGuardV2Service(
	repo AccountTokenGuardV2Repository,
	settings SettingRepository,
	accounts AdminService,
	prober *OpenAIGatewayService,
	reauth *OpenAIOAuthReauthService,
) *AccountTokenGuardV2Service {
	svc := NewAccountTokenGuardV2Service(repo, settings, accounts, prober, reauth)
	svc.Start()
	return svc
}

func ProvideAccountPerformanceService(repo AccountPerformanceRepository) *AccountPerformanceService {
	svc := NewAccountPerformanceService(repo)
	svc.Start()
	return svc
}

// ProviderSet is the Wire provider set for all services
var ProviderSet = wire.NewSet(
	requestledger.NewStarted,
	// Core services
	ProvideIPRiskHasher,
	ProvideIPRiskRuntimeConfig,
	ProvideIPRiskService,
	NewMobilePushService,
	NewMobilePlayBillingService,
	NewMobileAppReleaseService,
	ProvideMobileAttributionService,
	ProvideMobilePushWorker,
	ProvideAuthService,
	NewMCPOAuthService,
	NewPasskeyService,
	NewUserService,
	ProvideAPIKeyServiceWithGroupProtection,
	NewSecurityPenaltyService,
	NewGroupAntiDistillationService,
	ProvideAPIKeyAuthCacheInvalidator,
	ProvideAuthCacheInvalidationWorker,
	NewGroupService,
	NewCompositeRouteResolver,
	NewAccountService,
	NewProxyService,
	ProvideRedeemService,
	NewPromoService,
	NewCouponService,
	ProvideUsageService,
	NewBalanceLedgerService,
	NewWalletService,
	NewWithdrawableRecomputeService,
	NewDashboardService,
	NewPublicHomeStatsService,
	NewPublicStatusSummaryService,
	ProvidePublicStatusSnapshotWorker,
	ProvidePricingService,
	NewBillingService,
	ProvideBillingCacheService,
	NewAnnouncementService,
	NewAdminService,
	NewGatewayService,
	wire.Bind(new(ImageStudioModelResolver), new(*GatewayService)),
	wire.Bind(new(NextChatAvailableModelResolver), new(*GatewayService)),
	wire.Bind(new(ChannelCacheInvalidator), new(*ChannelService)),
	ProvideOpenAIGatewayServiceWithGroupProtection,
	ProvideImageStorageSettingService,
	ProvideAnnouncementAssetService,
	ProvideImageTaskRuntimeState,
	ProvideImageTaskService,
	ProvideOpenAIImageResultService,
	ProvideBatchImageModelPricingResolver,
	ProvideBatchImageRuntimeState,
	NewImageRuntimesHealthService,
	NewBatchImagePublicService,
	NewBatchImageDownloadService,
	ProvideBatchImageCleanupService,
	ProvideBatchImageWorkerRuntime,
	wire.Bind(new(AccountRuntimeBlocker), new(*OpenAIGatewayService)),
	NewOAuthService,
	ProvideClaudeResetCreditService,
	ProvideOpenAIOAuthService,
	ProvideOpenAIExcelOAuthService,
	ProvideOpenAIOAuthReauthService,
	ProvideGrokOAuthService,
	wire.Bind(new(GrokOAuthTokenService), new(*GrokOAuthService)),
	NewGeminiOAuthService,
	ProvideGeminiCachedContentService,
	NewGeminiQuotaService,
	NewCompositeTokenCacheInvalidator,
	wire.Bind(new(TokenCacheInvalidator), new(*CompositeTokenCacheInvalidator)),
	NewAntigravityOAuthService,
	ProvideOAuthRefreshAPI,
	ProvideGeminiTokenProvider,
	NewGeminiMessagesCompatService,
	ProvideAntigravityTokenProvider,
	ProvideGrokTokenProvider,
	ProvideOpenAITokenProvider,
	ProvideOpenAIQuotaService,
	ProvideOpenAIQuotaAutoResetService,
	ProvideGrokQuotaService,
	ProvideCNProviderQuotaService,
	ProvideCNProviderBalanceService,
	ProvideCNProviderBalanceCheckService,
	ProvideClaudeTokenProvider,
	NewAntigravityGatewayService,
	ProvideRateLimitService,
	ProvideAccountUsageService,
	ProvideAccountTestService,
	ProvideUpstreamBillingProbeService,
	ProvideOllamaCloudUsageService,
	ProvideOpenCodeGoUsageService,
	ProvideSettingService,
	NewDataManagementService,
	ProvideBackupService,
	ProvideOpsSystemLogSink,
	ProvideOpsService,
	ProvideAccountOpsService,
	ProvideOAuthAutomationService,
	ProvideOpsIngressRejectAggregator,
	ProvideAuditLogService,
	ProvideOpsMetricsCollector,
	ProvideOpsAggregationService,
	ProvideOpsAlertEvaluatorService,
	ProvideOpsCleanupService,
	ProvideOpsScheduledReportService,
	ProvideAccountTokenGuardV2Service,
	ProvideAccountPerformanceService,
	ProvideEmailService,
	NewNotificationEmailService,
	ProvideAutoCreditEmailWorker,
	NewIPRiskAlertEmailNotifier,
	NewWithdrawalService,
	NewFundManagementService,
	ProvideEmailQueueService,
	NewTurnstileService,
	NewTencentCaptchaService,
	NewAliyunCaptchaService,
	NewSubscriptionService,
	wire.Bind(new(DefaultSubscriptionAssigner), new(*SubscriptionService)),
	ProvideConcurrencyService,
	ProvideUserMessageQueueService,
	ProvideUsageRecordWorkerPool,
	ProvideSchedulerSnapshotService,
	NewIdentityService,
	NewCRSSyncService,
	ProvideUpdateService,
	ProvideTokenRefreshService,
	wire.Bind(new(GrokOAuthReconciler), new(*TokenRefreshService)),
	ProvideAccountExpiryService,
	ProvideOpenAICodexVersionSyncService,
	ProvideClaudeCodeVersionSyncService,
	ProvideProxyExpiryService,
	ProvideSubscriptionExpiryService,
	ProvideTimingWheelService,
	ProvideDashboardAggregationService,
	ProvideUsageCleanupService,
	ProvideDeferredService,
	NewAntigravityQuotaFetcher,
	NewGrokQuotaFetcher,
	NewUserAttributeService,
	NewUsageCache,
	NewTotpService,
	NewErrorPassthroughService,
	NewTLSFingerprintProfileService,
	ProvidePluginManager,
	NewDigestSessionStore,
	ProvideIdempotencyCoordinator,
	ProvideSystemOperationLockService,
	ProvideIdempotencyCleanupService,
	ProvideScheduledTestService,
	ProvideScheduledTestRunnerService,
	NewPelicanShowcaseService,
	ProvidePelicanGroupTestService,
	NewGroupCapacityService,
	NewChannelService,
	NewModelPricingResolver,
	NewModelPlazaService,
	ProvideContentModerationService,
	ProvideAffiliateService,
	ProvidePaymentConfigService,
	ProvidePaymentService,
	ProvidePaymentOrderExpiryService,
	ProvideBalanceNotifyService,
	ProvideChannelMonitorService,
	ProvideChannelMonitorRunner,
	NewChannelMonitorQuotaFetcher,
	ProvideChannelMonitorV2Service,
	ProvideChannelMonitorV2Aggregator,
	ProvideChannelMonitorV3Service,
	ProvideChannelMonitorV3Prober,
	NewSupportTicketService,
	NewChannelMonitorRequestTemplateService,
	ProvideUserPlatformQuotaUsageFlusher,
	ProvidePlayService,
	NewModelCatalogService,
	NewPromptLibraryService,
	ProvideImageStudioService,
	ProvidePlayGrowthRunner,
	ProvideForumSSOService,
)

func ProvideMobilePushWorker(push *MobilePushService, cfg config.MobilePushConfig) *MobilePushWorker {
	worker := NewMobilePushWorker(push, cfg.PollInterval, cfg.BatchSize)
	worker.Start()
	return worker
}

func ProvideImageStudioService(
	repo ImageStudioRepository,
	apiKeyService *APIKeyService,
	userRepo UserRepository,
	settingService *SettingService,
	playService *PlayService,
	pricing *BatchImageModelPricingResolver,
	gateway ImageStudioModelResolver,
	catalog *ModelCatalogService,
	promptRepo PromptLibraryRepository,
	cfg *config.Config,
	encryptor SecretEncryptor,
	billingRepo UsageBillingRepository,
	billingCache *BillingCacheService,
) *ImageStudioService {
	store := NewImageStudioAssetStore(cfg.Pricing.DataDir)
	svc := NewImageStudioService(repo, store, apiKeyService, userRepo, settingService, playService, pricing, gateway, encryptor, billingRepo, billingCache)
	svc.catalog = catalog
	svc.promptRepo = promptRepo
	return svc
}

// ProvideUserPlatformQuotaUsageFlusher 创建并启动 UserPlatformQuotaUsageFlusher。
func ProvideUserPlatformQuotaUsageFlusher(cfg *config.Config, cache BillingCache, quotaRepo UserPlatformQuotaRepository, tw *TimingWheelService) *UserPlatformQuotaUsageFlusher {
	svc := NewUserPlatformQuotaUsageFlusher(cfg, cache, quotaRepo, tw)
	svc.Start()
	return svc
}

// ProvidePaymentConfigService wraps NewPaymentConfigService to accept the named
// payment.EncryptionKey type instead of raw []byte, avoiding Wire ambiguity.
func ProvidePaymentConfigService(entClient *dbent.Client, settingRepo SettingRepository, key payment.EncryptionKey) *PaymentConfigService {
	return NewPaymentConfigService(entClient, settingRepo, []byte(key))
}

// ProvideBalanceNotifyService creates BalanceNotifyService
func ProvideBalanceNotifyService(emailService *EmailService, settingRepo SettingRepository, accountRepo AccountRepository, notificationEmailService *NotificationEmailService, db *sql.DB, users UserRepository) *BalanceNotifyService {
	svc := NewBalanceNotifyService(emailService, settingRepo, accountRepo)
	svc.SetNotificationEmailService(notificationEmailService)
	svc.forecast = NewBalanceForecastService(db, settingRepo, users, notificationEmailService)
	svc.forecast.Start()
	return svc
}

// ProvidePaymentService creates PaymentService and attaches notification email delivery.
func ProvidePaymentService(entClient *dbent.Client, registry *payment.Registry, loadBalancer payment.LoadBalancer, redeemService *RedeemService, subscriptionSvc *SubscriptionService, configService *PaymentConfigService, userRepo UserRepository, groupRepo GroupRepository, affiliateService *AffiliateService, notificationEmailService *NotificationEmailService, playService *PlayService, balanceLedger *BalanceLedgerService, couponService *CouponService) *PaymentService {
	svc := NewPaymentService(entClient, registry, loadBalancer, redeemService, subscriptionSvc, configService, userRepo, groupRepo, affiliateService, balanceLedger)
	svc.SetNotificationEmailService(notificationEmailService)
	svc.SetPlayService(playService)
	svc.SetCouponService(couponService)
	return svc
}

// ProvidePaymentOrderExpiryService creates and starts PaymentOrderExpiryService.
func ProvidePaymentOrderExpiryService(paymentSvc *PaymentService, lockCache LeaderLockCache, db *sql.DB) *PaymentOrderExpiryService {
	svc := NewPaymentOrderExpiryService(paymentSvc, 60*time.Second)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideChannelMonitorService 创建渠道监控服务（CRUD + RunCheck + 用户视图聚合）。
// 加密器复用 wire 中已注入的 SecretEncryptor（AES-256-GCM）。
func ProvideChannelMonitorService(
	repo ChannelMonitorRepository,
	encryptor SecretEncryptor,
) *ChannelMonitorService {
	return NewChannelMonitorService(repo, encryptor)
}

// ProvideChannelMonitorRunner 创建并启动渠道监控调度器。
// 通过 SetScheduler 注入回 service 后再 Start，确保启动时加载所有 enabled monitor，
// 后续 CRUD 也能即时同步任务表。Runner.Stop 由 cleanup function 调用。
// settingService 用于 runner 每次 fire 读取功能开关。
// quotaFetcher（账号侧用量聚合）也在此注入：accountUsage/CN 服务在 wire 图中
// 晚于 channelMonitorService 构造，走 setter 注入避免调整既有构造顺序。
func ProvideChannelMonitorRunner(
	svc *ChannelMonitorService,
	settingService *SettingService,
	quotaFetcher *ChannelMonitorQuotaFetcher,
) *ChannelMonitorRunner {
	r := NewChannelMonitorRunner(svc, settingService)
	if svc != nil {
		svc.SetRuntimeReader(settingService)
		svc.SetScheduler(r)
		svc.SetQuotaFetcher(quotaFetcher)
	}
	r.Start()
	return r
}

// ProvideChannelMonitorV2Service wires settings for user-facing privacy flags
// (for example, hiding throughput counters from non-admin viewers).
func ProvideChannelMonitorV2Service(repo ChannelMonitorV2Repository, settingService *SettingService) *ChannelMonitorV2Service {
	svc := NewChannelMonitorV2Service(repo)
	svc.SetRuntimeReader(settingService)
	return svc
}

// ProvideChannelMonitorV2Aggregator starts the passive minute-rollup worker.
// Aggregation is gated by the channel monitor runtime mode and V2 config.
func ProvideChannelMonitorV2Aggregator(repo ChannelMonitorV2Repository, db *sql.DB, settingService *SettingService) *ChannelMonitorV2Aggregator {
	aggregator := NewChannelMonitorV2Aggregator(repo, db, settingService)
	if os.Getenv("CHANNEL_MONITOR_V2_DISABLE_AGGREGATOR") == "1" {
		return aggregator
	}
	aggregator.Start()
	return aggregator
}

func ProvideChannelMonitorV3Service(repo ChannelMonitorV3Repository, groupRepo GroupRepository) *ChannelMonitorV3Service {
	return NewChannelMonitorV3Service(repo, groupRepo)
}

func ProvideChannelMonitorV3Prober(repo ChannelMonitorV3Repository, groupRepo GroupRepository, tests *AccountTestService, settings *SettingService, gateway *GatewayService, openai *OpenAIGatewayService, concurrency *ConcurrencyService) *ChannelMonitorV3Prober {
	prober := NewChannelMonitorV3Prober(repo, groupRepo, tests, settings,
		&gatewayChannelMonitorV3ProbeRouter{gateway: gateway, openai: openai, concurrency: concurrency}, concurrency)
	prober.Start()
	return prober
}

// ProvideClaudeResetCreditService wires the Claude reset query and, with the
// idempotency store and Redis leases, manual redemption.
func ProvideClaudeResetCreditService(accounts AccountRepository, tokens *ClaudeTokenProvider, proxies ProxyRepository, settings *SettingService, idem *IdempotencyCoordinator, locks LeaderLockCache) *ClaudeResetCreditService {
	s := NewClaudeResetCreditService(accounts, tokens, proxies, settings)
	s.ConfigureRedemption(idem, locks)
	return s
}

// ProvideRedeemService keeps the balance ledger wired: NewRedeemService takes it
// as a variadic argument, which Wire cannot inject on its own.
func ProvideRedeemService(redeemRepo RedeemCodeRepository, userRepo UserRepository, subscriptionService *SubscriptionService, cache RedeemCache, billingCacheService *BillingCacheService, entClient *dbent.Client, authCacheInvalidator APIKeyAuthCacheInvalidator, affiliateService *AffiliateService, balanceLedger *BalanceLedgerService) *RedeemService {
	return NewRedeemService(redeemRepo, userRepo, subscriptionService, cache, billingCacheService, entClient, authCacheInvalidator, affiliateService, balanceLedger)
}
