package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/httpclient"
	"github.com/Wei-Shaw/sub2api/internal/pkg/servertiming"
)

const (
	moderationDirectMaxIdleConns        = 256
	moderationDirectMaxIdleConnsPerHost = 128
	moderationProxyMaxIdleConns         = 128
	moderationProxyMaxIdleConnsPerHost  = 64
	moderationIdleConnTimeout           = 90 * time.Second
	maxModerationAPIResponseBytes       = 1 << 20 // 1 MiB

	moderationCleanCacheShards      = 16
	moderationCleanCacheMaxPerShard = 512 // 总上限 8192 条
	defaultModerationCleanCacheTTL  = 5 * time.Minute
)

var (
	defaultModerationHTTPClientOnce sync.Once
	defaultModerationHTTPClientInst *http.Client
)

func sharedModerationDirectHTTPClient() *http.Client {
	defaultModerationHTTPClientOnce.Do(func() {
		var transport http.RoundTripper
		if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
			cloned := base.Clone()
			cloned.MaxIdleConns = moderationDirectMaxIdleConns
			cloned.MaxIdleConnsPerHost = moderationDirectMaxIdleConnsPerHost
			cloned.IdleConnTimeout = moderationIdleConnTimeout
			cloned.ForceAttemptHTTP2 = true
			transport = cloned
		}
		defaultModerationHTTPClientInst = servertiming.InstrumentClient(&http.Client{
			Transport: transport,
		})
	})
	return defaultModerationHTTPClientInst
}

func buildModerationProxyHTTPClient(proxyURL string) (*http.Client, error) {
	client, err := httpclient.GetClient(httpclient.Options{
		ProxyURL:            proxyURL,
		MaxIdleConns:        moderationProxyMaxIdleConns,
		MaxIdleConnsPerHost: moderationProxyMaxIdleConnsPerHost,
	})
	if err != nil {
		return nil, fmt.Errorf("build moderation proxy client: %w", err)
	}
	return client, nil
}

type moderationCleanEntry struct {
	evalDigest [sha256.Size]byte
	expiresAt  int64
}

type moderationCleanShard struct {
	mu      sync.Mutex
	entries map[string]moderationCleanEntry
}

type moderationCleanCache struct {
	shards [moderationCleanCacheShards]moderationCleanShard
}

func computeModerationEvalDigest(cfg *ContentModerationConfig) [sha256.Size]byte {
	if cfg == nil {
		return [sha256.Size]byte{}
	}
	// All fields that can change the provider, verdict or request budget are
	// encoded unambiguously. The cache and flight group retain only the digest.
	policy, err := json.Marshal(struct {
		Engine, BaseURL, Model, Rules string
		ProxyID                       *int64
		TimeoutMS, RetryCount         int
		Thresholds                    map[string]float64
		Categories                    map[string]ContentModerationCategorySetting
		KeyURLs                       map[string]string
		Keys                          []string
	}{cfg.Engine, cfg.BaseURL, cfg.Model, TypeSafeModerationRulesVersion, cfg.ProxyID,
		cfg.TimeoutMS, cfg.RetryCount, cfg.Thresholds, cfg.CategorySettings, cfg.APIKeyBaseURLs, cfg.apiKeys()})
	if err != nil {
		return [sha256.Size]byte{}
	}
	return sha256.Sum256(policy)
}

// callModerationWithCleanCache shares provider work only. Every caller still
// evaluates the verdict and applies its own user policy, metrics and evidence.
func (s *ContentModerationService) callModerationWithCleanCache(ctx context.Context, cfg *ContentModerationConfig, content ContentModerationInput, hashText string, trackPreBlock bool) (*moderationAPIResult, error) {
	if !trackPreBlock || cfg.RecordNonHits || hashText == "" ||
		len(content.Images) > maxContentModerationInputImages || hasMutableExternalModerationImage(content.Images) ||
		(cfg.Engine == ContentModerationEngineTypeSafe && len(content.Images) > 0) {
		return s.callModeration(ctx, cfg, content.ModerationInput(), trackPreBlock)
	}

	var digest [sha256.Size]byte
	if snapshot := s.runtimeSnapshot.Load(); snapshot != nil && snapshot.config == cfg {
		digest = snapshot.evalDigest
	} else {
		digest = computeModerationEvalDigest(cfg)
	}
	if digest == ([sha256.Size]byte{}) {
		return s.callModeration(ctx, cfg, content.ModerationInput(), trackPreBlock)
	}
	// Keep the legacy flagged-hash format intact. The image count separates
	// typed inputs whose legacy text/image encoding can otherwise coincide.
	cacheKey := strconv.Itoa(len(content.Images)) + ":" + hashText
	if s.lookupCleanInputCache(cacheKey, digest) {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	key := hex.EncodeToString(digest[:]) + ":" + cacheKey
	flight := s.inflightSync.DoChan(key, func() (any, error) {
		// Recheck before calling the provider if another flight just finished.
		if s.lookupCleanInputCache(cacheKey, digest) {
			return (*moderationAPIResult)(nil), nil
		}
		// The caller can stop waiting without cancelling other callers' audit.
		timeoutMS := min(max(cfg.TimeoutMS, 1), maxContentModerationTimeoutMS)
		attempts := min(max(cfg.RetryCount+1, 1), maxContentModerationRetryCount+1)
		sharedCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Duration(timeoutMS*attempts)*time.Millisecond+contentModerationRuntimeRefreshTimeout)
		defer cancel()
		result, err := s.callModeration(sharedCtx, cfg, content.ModerationInput(), trackPreBlock)
		if err == nil && result != nil && !result.Flagged && hasCacheableModerationScores(result.CategoryScores, cfg) {
			flagged, _, _ := evaluateModerationScoresForConfig(result.CategoryScores, cfg)
			if !flagged {
				s.storeCleanInputCache(cacheKey, digest)
			}
		}
		return result, err
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case outcome := <-flight:
		result, _ := outcome.Val.(*moderationAPIResult)
		if result == nil {
			return nil, outcome.Err
		}
		copyResult := *result
		copyResult.CategoryScores = maps.Clone(result.CategoryScores)
		return &copyResult, outcome.Err
	}
}

func hasCacheableModerationScores(scores map[string]float64, cfg *ContentModerationConfig) bool {
	for _, score := range scores {
		if !(score >= 0 && score <= 1) {
			return false
		}
	}
	for _, category := range contentModerationCategoryOrder {
		if _, ok := scores[category]; ok {
			return true
		}
	}
	if cfg.Engine == ContentModerationEngineTypeSafe {
		for _, category := range optionalTypeSafeModerationCategories {
			if _, ok := scores[category]; ok && cfg.CategorySettings[category].Enabled {
				return true
			}
		}
	}
	return false
}

func moderationCleanShardIndex(hashText string) uint32 {
	h := fnv.New32a()
	_, _ = io.WriteString(h, hashText)
	return h.Sum32() % moderationCleanCacheShards
}

func (s *ContentModerationService) getOrInitCleanCache() *moderationCleanCache {
	if cache := s.cleanCache.Load(); cache != nil {
		return cache
	}
	created := &moderationCleanCache{}
	if s.cleanCache.CompareAndSwap(nil, created) {
		return created
	}
	return s.cleanCache.Load()
}

func (s *ContentModerationService) lookupCleanInputCache(hashText string, evalDigest [sha256.Size]byte) bool {
	if s == nil || hashText == "" {
		return false
	}
	cache := s.cleanCache.Load()
	if cache == nil {
		return false
	}
	now := time.Now().UnixNano()
	shard := &cache.shards[moderationCleanShardIndex(hashText)]
	shard.mu.Lock()
	defer shard.mu.Unlock()
	if len(shard.entries) == 0 {
		return false
	}
	entry, ok := shard.entries[hashText]
	if !ok {
		return false
	}
	if entry.evalDigest != evalDigest || now >= entry.expiresAt {
		delete(shard.entries, hashText)
		return false
	}
	return true
}

func (s *ContentModerationService) storeCleanInputCache(hashText string, evalDigest [sha256.Size]byte) {
	if s == nil || hashText == "" {
		return
	}
	ttl := defaultModerationCleanCacheTTL
	if s.cleanCacheTTL > 0 {
		ttl = s.cleanCacheTTL
	}
	now := time.Now()
	nowNano := now.UnixNano()
	expiresAt := now.Add(ttl).UnixNano()

	cache := s.getOrInitCleanCache()
	shard := &cache.shards[moderationCleanShardIndex(hashText)]
	shard.mu.Lock()
	defer shard.mu.Unlock()
	if shard.entries == nil {
		shard.entries = make(map[string]moderationCleanEntry, 32)
	}
	if len(shard.entries) >= moderationCleanCacheMaxPerShard {
		var oldestKey string
		var oldestExp int64
		for k, v := range shard.entries {
			if v.expiresAt <= nowNano || v.evalDigest != evalDigest {
				delete(shard.entries, k)
				continue
			}
			if oldestKey == "" || v.expiresAt < oldestExp {
				oldestKey = k
				oldestExp = v.expiresAt
			}
		}
		if len(shard.entries) >= moderationCleanCacheMaxPerShard && oldestKey != "" {
			delete(shard.entries, oldestKey)
		}
	}
	shard.entries[hashText] = moderationCleanEntry{
		evalDigest: evalDigest,
		expiresAt:  expiresAt,
	}
}

func hasMutableExternalModerationImage(images []string) bool {
	for _, img := range images {
		trimmed := strings.TrimSpace(img)
		if trimmed == "" {
			continue
		}
		if len(trimmed) >= 5 && strings.EqualFold(trimmed[:5], "data:") {
			continue
		}
		return true
	}
	return false
}

func zeroCopyModerationInputHash(in ContentModerationInput) string {
	h := sha256.New()
	_, _ = io.WriteString(h, "text:")
	_, _ = io.WriteString(h, in.Text)
	if len(in.Images) > 0 {
		imgHasher := sha256.New()
		var imgSum [sha256.Size]byte
		var hexBuf [sha256.Size * 2]byte
		for _, image := range in.Images {
			imgHasher.Reset()
			_, _ = io.WriteString(imgHasher, image)
			imgHasher.Sum(imgSum[:0])
			hex.Encode(hexBuf[:], imgSum[:])
			_, _ = io.WriteString(h, "\nimage:")
			_, _ = h.Write(hexBuf[:])
		}
	}
	var totalSum [sha256.Size]byte
	h.Sum(totalSum[:0])
	return hex.EncodeToString(totalSum[:])
}
