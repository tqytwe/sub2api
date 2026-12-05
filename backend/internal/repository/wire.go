package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// ProvideConcurrencyCache 创建并发控制缓存，从配置读取 TTL 参数
// 性能优化：TTL 可配置，支持长时间运行的 LLM 请求场景
func ProvideConcurrencyCache(rdb *redis.Client, cfg *config.Config) service.ConcurrencyCache {
	waitTTLSeconds := int(cfg.Gateway.Scheduling.StickySessionWaitTimeout.Seconds())
	if cfg.Gateway.Scheduling.FallbackWaitTimeout > cfg.Gateway.Scheduling.StickySessionWaitTimeout {
		waitTTLSeconds = int(cfg.Gateway.Scheduling.FallbackWaitTimeout.Seconds())
	}
	if waitTTLSeconds <= 0 {
		waitTTLSeconds = cfg.Gateway.ConcurrencySlotTTLMinutes * 60
	}
	return NewConcurrencyCache(rdb, cfg.Gateway.ConcurrencySlotTTLMinutes, waitTTLSeconds)
}

// ProvideGitHubReleaseClient 创建 GitHub Release 客户端
// 从配置中读取代理设置，支持国内服务器通过代理访问 GitHub
func ProvideGitHubReleaseClient(cfg *config.Config) service.GitHubReleaseClient {
	return NewGitHubReleaseClient(cfg.Update.ProxyURL, cfg.Security.ProxyFallback.AllowDirectOnError)
}

// ProvidePricingRemoteClient 创建定价数据远程客户端
// 从配置中读取代理设置，支持国内服务器通过代理访问 GitHub 上的定价数据
func ProvidePricingRemoteClient(cfg *config.Config) service.PricingRemoteClient {
	return NewPricingRemoteClient(cfg.Update.ProxyURL, cfg.Security.ProxyFallback.AllowDirectOnError)
}

// ProvideSessionLimitCache 创建会话限制缓存
// 用于 Anthropic OAuth/SetupToken 账号的并发会话数量控制
func ProvideSessionLimitCache(rdb *redis.Client, cfg *config.Config) service.SessionLimitCache {
	defaultIdleTimeoutMinutes := 5 // 默认 5 分钟空闲超时
	if cfg != nil && cfg.Gateway.SessionIdleTimeoutMinutes > 0 {
		defaultIdleTimeoutMinutes = cfg.Gateway.SessionIdleTimeoutMinutes
	}
	return NewSessionLimitCache(rdb, defaultIdleTimeoutMinutes)
}

// ProvideSchedulerCache 创建调度快照缓存，并注入快照分块参数。
func ProvideSchedulerCache(rdb *redis.Client, cfg *config.Config) service.SchedulerCache {
	mgetChunkSize := defaultSchedulerSnapshotMGetChunkSize
	writeChunkSize := defaultSchedulerSnapshotWriteChunkSize
	if cfg != nil {
		if cfg.Gateway.Scheduling.SnapshotMGetChunkSize > 0 {
			mgetChunkSize = cfg.Gateway.Scheduling.SnapshotMGetChunkSize
		}
		if cfg.Gateway.Scheduling.SnapshotWriteChunkSize > 0 {
			writeChunkSize = cfg.Gateway.Scheduling.SnapshotWriteChunkSize
		}
	}
	return newSchedulerCacheWithChunkSizes(rdb, mgetChunkSize, writeChunkSize)
}

// ProviderSet is the Wire provider set for all repositories
var ProviderSet = wire.NewSet(
	NewRegionalAuthAuthority,
	NewUserRepository,
	NewMCPOAuthRepository,
	NewAPIKeyRepository,
	NewGroupRepository,
	NewAdminGroupRepository,
	NewCompositeModelRouteRepository,
	NewAccountRepository,
	NewNewAPIAuthorizationRepository,
	NewAccountPerformanceRepository,
	NewAdminAccountRepository,
	NewOpenAIOAuthReauthRepository,
	NewOpenAISessionExportRepository,
	NewOpenAIExcelOAuthCredentialRepository,
	NewOpenAIExcelOAuthAccessClient,
	NewAccountTokenGuardV2Repository,
	NewScheduledTestPlanRepository,   // 定时测试计划仓储
	NewScheduledTestResultRepository, // 定时测试结果仓储
	NewQualityRuleTemplateRepository,
	NewProxyRepository,
	NewRedeemCodeRepository,
	NewPromoCodeRepository,
	NewCouponRepository,
	NewAnnouncementRepository,
	NewAnnouncementReadRepository,
	NewUsageLogRepository,
	NewPublicHomeStatsRepository,
	wire.Bind(new(service.PublicHomeStatsRepository), new(*publicHomeStatsRepository)),
	wire.Bind(new(service.PublicStatusSummaryRepository), new(*publicHomeStatsRepository)),
	NewUsageBillingRepositoryWithLedger,
	NewAutoCreditRepository,
	ProvideAutoCreditEmailOutboxRepository,
	NewBatchImageRepository,
	NewGeminiCachedContentRepository,
	NewImageStudioRepository,
	NewIdempotencyRepository,
	NewUsageCleanupRepository,
	NewDashboardAggregationRepository,
	NewSettingRepository,
	NewScopedAdminKeyRepository,
	NewOpsRepository,
	NewAccountOpsRepository,
	NewAuditLogRepository,
	NewIPRiskRepository,
	NewPasskeyRepository,
	NewPasskeySessionStore,
	NewUserSubscriptionRepository,
	NewUserAttributeDefinitionRepository,
	NewUserAttributeValueRepository,
	NewUserGroupRateRepository,
	NewErrorPassthroughRepository,
	NewTLSFingerprintProfileRepository,
	NewPluginRepository,
	NewPluginKVStore,
	NewChannelRepository,
	NewModelCatalogRepository,
	NewPromptLibraryRepository,
	wire.Bind(new(service.PromptLibraryRepository), new(*PromptLibraryRepository)),
	NewPlayRepository,
	NewChannelMonitorRepository,
	NewChannelMonitorV2Repository,
	NewChannelMonitorV3Repository,
	NewPelicanGroupTestRepository,
	NewPelicanShowcaseRepository,
	NewSupportTicketRepository,
	NewChannelMonitorRequestTemplateRepository,
	NewContentModerationRepository,
	NewAffiliateRepository,
	NewUserPlatformQuotaRepository,     // T14: user × platform quota
	NewUserPlatformQuotaServiceAdapter, // T14: adapter → service.UserPlatformQuotaRepository

	// Cache implementations
	NewGatewayCache,
	NewBillingCache,
	NewGroupAntiDistillationCache,
	NewAPIKeyCache,
	NewTempUnschedCache,
	NewTimeoutCounterCache,
	NewOpenAI403CounterCache,
	NewInternal500CounterCache,
	ProvideConcurrencyCache,
	ProvideSessionLimitCache,
	NewRPMCache,
	NewUserRPMCache,
	NewUserMsgQueueCache,
	NewDashboardCache,
	NewEmailCache,
	NewIdentityCache,
	NewRedeemCache,
	NewUpdateCache,
	NewGeminiTokenCache,
	NewImageTaskStore,
	NewImageTaskQueue,
	NewOpenAIImageResultStore,
	NewBatchImageQueue,
	NewBatchImageDownloadLimiter,
	NewLeaderLockCache,
	ProvideSchedulerCache,
	NewSchedulerOutboxRepository,
	NewAuthCacheInvalidationOutboxRepository,
	NewLiveSettlementOutboxRepository,
	NewStarframeVideoRepository,
	NewProxyLatencyCache,
	NewTotpCache,
	NewRefreshTokenCache,
	NewErrorPassthroughCache,
	NewTLSFingerprintProfileCache,
	NewChannelCache,
	NewContentModerationHashCache,
	NewMobileWebSearchBudget,

	// Encryptors
	NewAESEncryptor,
	NewOpenAICredentialEncryptor,
	ProvideMobilePushConfig,
	ProvideMobilePushRepository,
	NewMobileAttributionRepository,
	NewMobileAppReleaseRepository,
	NewForumSSOStore,
	ProvideMobilePushSender,

	// Backup infrastructure
	NewPgDumper,
	NewS3BackupStoreFactory,

	// Image storage (async image task result offload)
	ProvideImageStorage,
	ProvideImageStorageFactory,
	ProvideMobileAssetStorage,
	ProvideMobileReleaseStorage,

	// HTTP service ports (DI Strategy A: return interface directly)
	NewTurnstileVerifier,
	NewTencentCaptchaVerifier,
	NewAliyunCaptchaVerifier,
	ProvidePricingRemoteClient,
	ProvideGitHubReleaseClient,
	NewProxyExitInfoProber,
	NewClaudeUsageFetcher,
	NewClaudeOAuthClient,
	NewHTTPUpstream,
	NewOpenAIOAuthClient,
	NewOpenAIReferralClient,
	NewGrokOAuthClient,
	NewGeminiOAuthClient,
	NewGeminiCliCodeAssistClient,
	NewGeminiDriveClient,

	ProvideEnt,
	ProvideSQLDB,
	ProvideRedis,
)

func ProvideMobilePushConfig() config.MobilePushConfig {
	return config.LoadMobilePushConfigFromEnv().Normalized()
}

func ProvideMobilePushRepository(db *sql.DB, cfg config.MobilePushConfig) service.MobilePushRepository {
	return NewMobilePushRepository(db, cfg.ClaimLease, cfg.MaxAttempts)
}

func ProvideMobilePushSender(cfg config.MobilePushConfig, appCfg *config.Config) (service.FCMSender, error) {
	if cfg.HasAnyCredentialSetting() && (appCfg == nil || !appCfg.Totp.EncryptionKeyConfigured) {
		return nil, fmt.Errorf("mobile push requires a persistent totp.encryption_key")
	}
	if err := cfg.ValidateCredentials(); err != nil {
		return nil, err
	}
	return NewFCMHTTPSender(cfg, nil)
}

// ProvideEnt 为依赖注入提供 Ent 客户端。
//
// 该函数是 InitEnt 的包装器，符合 Wire 的依赖提供函数签名要求。
// Wire 会在编译时分析依赖关系，自动生成初始化代码。
//
// 依赖：config.Config
// 提供：*ent.Client
func ProvideEnt(cfg *config.Config) (*ent.Client, error) {
	client, _, err := InitEnt(cfg)
	return client, err
}

// ProvideImageStorage 提供异步图片任务结果转存实现。
// 默认使用本机持久数据目录；配置 S3 凭证时也可切换到 S3 兼容对象存储。
func ProvideImageStorage(cfg *config.Config) (service.ImageStorage, error) {
	if cfg == nil || !cfg.ImageStorage.Enabled {
		return nil, nil
	}
	switch cfg.ImageStorage.BackendOrDefault() {
	case "s3":
		if !cfg.ImageStorage.S3Configured() {
			return nil, nil
		}
		store, err := NewS3ImageStorage(context.Background(), &cfg.ImageStorage)
		if err != nil {
			return nil, err
		}
		return store, nil
	case "local":
		localDir := cfg.ImageStorage.LocalDir
		if localDir == "" {
			localDir = filepath.Join(cfg.Pricing.DataDir, "image-task-results")
		}
		return NewLocalImageStorage(localDir, cfg.ImageStorage.LocalURLPrefix)
	default:
		return nil, fmt.Errorf("unsupported image_storage.backend %q", cfg.ImageStorage.Backend)
	}
}

func ProvideMobileAssetStorage(cfg *config.Config) (service.MobileAssetStorage, error) {
	storage, err := ProvideImageStorage(cfg)
	if err != nil {
		return nil, err
	}
	if complete, ok := storage.(service.MobileAssetStorage); ok {
		return complete, nil
	}
	dataDir := "./data"
	if cfg != nil && strings.TrimSpace(cfg.Pricing.DataDir) != "" {
		dataDir = cfg.Pricing.DataDir
	}
	return NewLocalImageStorage(filepath.Join(dataDir, "mobile-assets"), "")
}

// ProvideImageStorageFactory 提供按需构造对象存储客户端的工厂。
//
// 这里返回工厂而不是实例：异步生图的开关与凭证可以在后台随时改动，客户端必须能在
// 设置保存后重建，而不是在启动时定死一份。
func ProvideImageStorageFactory(appCfg *config.Config) service.ImageStorageFactory {
	return func(ctx context.Context, cfg *config.ImageStorageConfig) (service.ImageStorage, error) {
		if cfg == nil || !cfg.Enabled {
			return nil, nil
		}
		switch cfg.BackendOrDefault() {
		case "s3":
			if !cfg.S3Configured() {
				return nil, nil
			}
			return NewS3ImageStorage(ctx, cfg)
		case "local":
			localDir := cfg.LocalDir
			if localDir == "" {
				dataDir := "./data"
				if appCfg != nil && appCfg.Pricing.DataDir != "" {
					dataDir = appCfg.Pricing.DataDir
				}
				localDir = filepath.Join(dataDir, "image-task-results")
			}
			return NewLocalImageStorage(localDir, cfg.LocalURLPrefix)
		default:
			return nil, fmt.Errorf("unsupported image_storage.backend %q", cfg.Backend)
		}
	}
}

// ProvideSQLDB 从 Ent 客户端提取底层的 *sql.DB 连接。
//
// 某些 Repository 需要直接执行原生 SQL（如复杂的批量更新、聚合查询），
// 此时需要访问底层的 sql.DB 而不是通过 Ent ORM。
//
// 设计说明：
//   - Ent 底层使用 sql.DB，通过 Driver 接口可以访问
//   - 这种设计允许在同一事务中混用 Ent 和原生 SQL
//
// 依赖：*ent.Client
// 提供：*sql.DB
func ProvideSQLDB(client *ent.Client) (*sql.DB, error) {
	if client == nil {
		return nil, errors.New("nil ent client")
	}
	// 从 Ent 客户端获取底层驱动
	drv, ok := client.Driver().(*entsql.Driver)
	if !ok {
		return nil, errors.New("ent driver does not expose *sql.DB")
	}
	// 返回驱动持有的 sql.DB 实例
	return drv.DB(), nil
}

// ProvideRedis 为依赖注入提供 Redis 客户端。
//
// Redis 用于：
//   - 分布式锁（如并发控制）
//   - 缓存（如用户会话、API 响应缓存）
//   - 速率限制
//   - 实时统计数据
//
// 依赖：config.Config
// 提供：*redis.Client
func ProvideRedis(cfg *config.Config) *redis.Client {
	return InitRedis(cfg)
}
