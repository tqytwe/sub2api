package service

import (
	"context"
	"maps"
	"math"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	ContentModerationEngineOpenAI   = "openai"
	ContentModerationEngineTypeSafe = "typesafe"
)

// ContentModerationCategorySetting controls the optional TypeSafe categories.
type ContentModerationCategorySetting struct {
	Enabled bool `json:"enabled"`
}

var optionalTypeSafeModerationCategories = [...]string{"jailbreak", "control_bypass"}

const defaultTypeSafeOptionalThreshold = 0.95

func mergeModerationCategorySettings(engine string, base, override map[string]ContentModerationCategorySetting) map[string]ContentModerationCategorySetting {
	if engine != ContentModerationEngineTypeSafe {
		return nil
	}
	out := make(map[string]ContentModerationCategorySetting, len(optionalTypeSafeModerationCategories))
	for _, category := range optionalTypeSafeModerationCategories {
		out[category] = base[category]
		if setting, ok := override[category]; ok {
			out[category] = setting
		}
	}
	return out
}

func mergeModerationEngineThresholds(engine string, override map[string]float64) map[string]float64 {
	out := mergeContentModerationThresholds(ContentModerationDefaultThresholds(), override)
	if engine == ContentModerationEngineTypeSafe {
		for _, category := range optionalTypeSafeModerationCategories {
			if threshold, ok := override[category]; ok {
				out[category] = math.Min(math.Max(threshold, 0), 1)
			}
		}
	}
	return out
}

func applyEnabledCategoryThresholdDefaults(thresholds map[string]float64, settings map[string]ContentModerationCategorySetting) {
	for _, category := range optionalTypeSafeModerationCategories {
		if _, ok := thresholds[category]; !ok && settings[category].Enabled {
			thresholds[category] = defaultTypeSafeOptionalThreshold
		}
	}
}

type ContentModerationEngineConfig struct {
	BaseURL          string                                      `json:"base_url"`
	Model            string                                      `json:"model"`
	ProxyID          *int64                                      `json:"proxy_id,omitempty"`
	APIKeyBaseURLs   map[string]string                           `json:"api_key_base_urls,omitempty"`
	APIKeys          []string                                    `json:"api_keys,omitempty"`
	TimeoutMS        int                                         `json:"timeout_ms"`
	RetryCount       int                                         `json:"retry_count"`
	Thresholds       map[string]float64                          `json:"thresholds"`
	CategorySettings map[string]ContentModerationCategorySetting `json:"category_settings,omitempty"`
}

type UpdateContentModerationEngineInput struct {
	BaseURL            *string                                      `json:"base_url"`
	Model              *string                                      `json:"model"`
	ProxyID            *int64                                       `json:"proxy_id"`
	APIKey             *string                                      `json:"api_key"`
	APIKeys            *[]string                                    `json:"api_keys"`
	APIKeysMode        string                                       `json:"api_keys_mode"`
	DeleteAPIKeyHashes *[]string                                    `json:"delete_api_key_hashes"`
	ClearAPIKey        bool                                         `json:"clear_api_key"`
	TimeoutMS          *int                                         `json:"timeout_ms"`
	RetryCount         *int                                         `json:"retry_count"`
	Thresholds         *map[string]float64                          `json:"thresholds"`
	CategorySettings   *map[string]ContentModerationCategorySetting `json:"category_settings"`
}

type ContentModerationEngineMeta struct {
	Engine           string                                      `json:"engine"`
	Model            string                                      `json:"model"`
	RulesVersion     string                                      `json:"rules_version"`
	SkippedImages    int                                         `json:"skipped_images"`
	CategorySettings map[string]ContentModerationCategorySetting `json:"category_settings,omitempty"`
}

func moderationEngine(engine string) string {
	if engine == "" {
		return ContentModerationEngineOpenAI
	}
	return engine
}

func validModerationEngine(engine string) bool {
	return engine == ContentModerationEngineOpenAI || engine == ContentModerationEngineTypeSafe
}

func moderationEngineDefaults(engine string) *ContentModerationEngineConfig {
	p := &ContentModerationEngineConfig{BaseURL: defaultContentModerationBaseURL, Model: defaultContentModerationModel, TimeoutMS: 3000, RetryCount: 2, Thresholds: ContentModerationDefaultThresholds()}
	if engine == ContentModerationEngineTypeSafe {
		p.BaseURL, p.Model = "https://api.typesafe.ai", "jev-latest"
		p.CategorySettings = mergeModerationCategorySettings(engine, nil, nil)
	}
	return p
}

func (cfg *ContentModerationConfig) engineProfile(engine string) *ContentModerationEngineConfig {
	var p ContentModerationEngineConfig
	if engine == ContentModerationEngineTypeSafe {
		if cfg.TypeSafe == nil {
			return moderationEngineDefaults(engine)
		}
		p = *cfg.TypeSafe
	} else {
		p = ContentModerationEngineConfig{BaseURL: cfg.BaseURL, Model: cfg.Model, ProxyID: cfg.ProxyID, APIKeys: cfg.apiKeys(), TimeoutMS: cfg.TimeoutMS, RetryCount: cfg.RetryCount, Thresholds: cfg.Thresholds}
	}
	p.ProxyID = cloneInt64Ptr(p.ProxyID)
	p.APIKeyBaseURLs = cloneModerationKeyURLs(p.APIKeyBaseURLs)
	p.APIKeys = append([]string(nil), p.APIKeys...)
	p.Thresholds = mergeModerationEngineThresholds(engine, p.Thresholds)
	p.CategorySettings = mergeModerationCategorySettings(engine, nil, p.CategorySettings)
	applyEnabledCategoryThresholdDefaults(p.Thresholds, p.CategorySettings)
	return &p
}

func (cfg *ContentModerationConfig) applyEngineProfile(p *ContentModerationEngineConfig) {
	cfg.BaseURL, cfg.Model, cfg.ProxyID = p.BaseURL, p.Model, cloneInt64Ptr(p.ProxyID)
	cfg.APIKeyBaseURLs = cloneModerationKeyURLs(p.APIKeyBaseURLs)
	cfg.APIKey, cfg.APIKeys = "", append([]string(nil), p.APIKeys...)
	cfg.TimeoutMS, cfg.RetryCount = p.TimeoutMS, p.RetryCount
	cfg.Thresholds = cloneFloatMap(p.Thresholds)
	cfg.CategorySettings = maps.Clone(p.CategorySettings)
}

func (cfg *ContentModerationConfig) effectiveEngine(engine string) *ContentModerationConfig {
	out := cloneContentModerationConfig(cfg)
	out.Engine = moderationEngine(engine)
	out.applyEngineProfile(cfg.engineProfile(out.Engine))
	return out
}

func (s *ContentModerationService) updateEngineProfile(ctx context.Context, cfg *ContentModerationConfig, engine string, input UpdateContentModerationEngineInput) error {
	if !validModerationEngine(engine) {
		return infraerrors.BadRequest("INVALID_CONTENT_MODERATION_ENGINE", "内容审计引擎无效")
	}
	p := cfg.engineProfile(engine)
	defaults := moderationEngineDefaults(engine)
	if input.BaseURL != nil {
		p.BaseURL = strings.TrimSpace(*input.BaseURL)
		if p.BaseURL == "" {
			p.BaseURL = defaults.BaseURL
		}
	}
	if input.Model != nil {
		p.Model = strings.TrimSpace(*input.Model)
		if p.Model == "" {
			p.Model = defaults.Model
		}
	}
	if input.ProxyID != nil {
		p.ProxyID = cloneInt64Ptr(input.ProxyID)
		if *input.ProxyID <= 0 {
			p.ProxyID = nil
		}
	}
	if input.TimeoutMS != nil {
		p.TimeoutMS = *input.TimeoutMS
	}
	if input.RetryCount != nil {
		p.RetryCount = *input.RetryCount
	}
	if input.Thresholds != nil {
		p.Thresholds = mergeModerationEngineThresholds(engine, *input.Thresholds)
	}
	if input.CategorySettings != nil {
		p.CategorySettings = mergeModerationCategorySettings(engine, p.CategorySettings, *input.CategorySettings)
	}
	if input.ClearAPIKey {
		p.APIKeys = []string{}
	} else {
		mode := normalizeContentModerationAPIKeysMode(input.APIKeysMode)
		if input.DeleteAPIKeyHashes != nil && mode != contentModerationAPIKeysModeReplace {
			p.APIKeys = deleteModerationAPIKeysByHash(p.APIKeys, *input.DeleteAPIKeyHashes, engine)
		}
		if input.APIKeys != nil {
			if mode == contentModerationAPIKeysModeReplace {
				p.APIKeys = normalizeModerationAPIKeys(*input.APIKeys)
			} else {
				p.APIKeys = normalizeModerationAPIKeys(append(p.APIKeys, *input.APIKeys...))
			}
		}
		if input.APIKey != nil {
			p.APIKeys = normalizeModerationAPIKeys(append(p.APIKeys, *input.APIKey))
		}
	}
	check := cloneContentModerationConfig(cfg)
	check.Engine = engine
	check.applyEngineProfile(p)
	if err := s.validateConfig(ctx, check); err != nil {
		return err
	}
	p = &ContentModerationEngineConfig{BaseURL: check.BaseURL, Model: check.Model, ProxyID: check.ProxyID, APIKeyBaseURLs: check.APIKeyBaseURLs, APIKeys: check.APIKeys, TimeoutMS: check.TimeoutMS, RetryCount: check.RetryCount, Thresholds: check.Thresholds, CategorySettings: check.CategorySettings}
	if engine == ContentModerationEngineTypeSafe {
		cfg.TypeSafe = p
	} else {
		cfg.applyEngineProfile(p)
	}
	return nil
}

func (s *ContentModerationService) engineConfigViewWithContext(ctx context.Context, cfg *ContentModerationConfig) (*ContentModerationConfigView, error) {
	excludedAccounts, err := s.resolveExcludedAccountsView(ctx, cfg.ExcludedAccountIDs)
	if err != nil {
		return nil, err
	}
	view := s.configView(cfg.effectiveEngine(cfg.Engine))
	view.ExcludedAccounts = excludedAccounts
	view.EngineConfigs = map[string]*ContentModerationConfigView{}
	for _, engine := range []string{ContentModerationEngineOpenAI, ContentModerationEngineTypeSafe} {
		subView := s.configView(cfg.effectiveEngine(engine))
		subView.ExcludedAccounts = excludedAccounts
		view.EngineConfigs[engine] = subView
	}
	return view, nil
}

func scopedModerationKeyHash(key string, engine ...string) string {
	if len(engine) > 0 && engine[0] == ContentModerationEngineTypeSafe {
		return moderationAPIKeyHash("typesafe\x00" + key)
	}
	return moderationAPIKeyHash(key)
}

func (cfg *ContentModerationConfig) keyBaseURL(key string) string {
	if cfg != nil && cfg.Engine == ContentModerationEngineTypeSafe {
		if base := cfg.APIKeyBaseURLs[scopedModerationKeyHash(key, cfg.Engine)]; strings.TrimSpace(base) != "" {
			return base
		}
	}
	if cfg == nil {
		return ""
	}
	return cfg.BaseURL
}

func cloneModerationKeyURLs(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	out := make(map[string]string, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}
