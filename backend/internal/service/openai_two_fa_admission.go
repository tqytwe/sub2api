package service

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const openAITwoFAAdmissionPrompt = `在一个黑色的袋子里放有三种口味的糖果，每种糖果有两种不同的形状（圆形和五角星形，不同的形状靠手感可以分辨）。现已知不同口味的糖和不同形状的数量统计如下表。参赛者需要在活动前决定摸出的糖果数目，那么，最少取出多少个糖果才能保证手中同时拥有不同形状的苹果味和桃子味的糖？（同时手中有圆形苹果味匹配五角星桃子味糖果，或者有圆形桃子味匹配五角星苹果味糖果都满足要求）
苹果味 桃子味 西瓜味
圆形 7 9 8
五角星形 7 6 4`

const OpenAITwoFAAdmissionExtraKey = "openai_two_fa_admission"
const QualityActionOpenAITwoFAAdmission = "openai_two_fa_admission"

// A copy is attached to each newly imported account. Editing the global
// template never changes an account's enrollment or its progress.
type OpenAITwoFAAdmissionConfig struct {
	Enabled           bool   `json:"enabled"`
	ModelID           string `json:"model_id"`
	ReasoningEffort   string `json:"reasoning_effort"`
	WaitSeconds       int    `json:"wait_seconds"`
	PassCount         int    `json:"pass_count"`
	PassedConcurrency int    `json:"passed_concurrency"`
	IsolationCount    int    `json:"isolation_count"`
	IsolationGroupID  int64  `json:"isolation_group_id"`
}

func DefaultOpenAITwoFAAdmissionConfig() OpenAITwoFAAdmissionConfig {
	return OpenAITwoFAAdmissionConfig{ModelID: "gpt-6.1-sol", ReasoningEffort: "low", WaitSeconds: 60, PassCount: 6, PassedConcurrency: 2, IsolationCount: 6}
}

func (c OpenAITwoFAAdmissionConfig) Validate() error {
	if strings.TrimSpace(c.ModelID) == "" || len(c.ModelID) > 100 || strings.ContainsAny(c.ModelID, " \t\r\n*") || normalizePelicanReasoningEffort(c.ReasoningEffort) == "" ||
		c.WaitSeconds < 1 || c.WaitSeconds > 86400 || c.PassCount < 1 || c.PassCount > 1000 || c.PassedConcurrency < 1 || c.PassedConcurrency > 10000 || c.IsolationCount < 1 || c.IsolationCount > 1000 || c.IsolationGroupID < 0 || (c.Enabled && c.IsolationGroupID == 0) {
		return fmt.Errorf("invalid OpenAI 2FA admission settings; select an active OpenAI isolation group")
	}
	return nil
}

type OpenAITwoFAAdmissionState struct {
	KeepSchedulingOnPass bool                       `json:"keep_scheduling_on_pass,omitempty"` // preserve the native scheduling flag when the import was configured to start paused
	Policy               OpenAITwoFAAdmissionConfig `json:"policy"`
	Phase                string                     `json:"phase"`
	PlanID               int64                      `json:"plan_id"`
	PassStreak           int                        `json:"pass_streak"`
	IsolationStreak      int                        `json:"isolation_streak"`
	IsolationSchedulable *bool                      `json:"isolation_schedulable,omitempty"`
	ApprovedAt           *time.Time                 `json:"approved_at,omitempty"`
	LastStartedAt        *time.Time                 `json:"last_started_at,omitempty"`
}

func AdvanceOpenAITwoFAAdmission(s OpenAITwoFAAdmissionState, outcome string, started, now time.Time) (OpenAITwoFAAdmissionState, string) {
	if s.Phase == "isolation_pending" {
		return s, "admission_isolated"
	}
	if s.Phase == "isolated" || (s.LastStartedAt != nil && !started.After(*s.LastStartedAt)) {
		return s, "observed"
	}
	s.LastStartedAt = &started
	switch outcome {
	case "passed":
		s.IsolationStreak = 0
		if s.Phase == "pending" {
			s.PassStreak++
			if s.PassStreak >= s.Policy.PassCount {
				s.Phase, s.ApprovedAt = "passed", &now
				return s, "admission_passed"
			}
		}
	case "answer_29":
		s.PassStreak = 0
		s.IsolationStreak++
		if s.IsolationStreak >= s.Policy.IsolationCount {
			s.Phase = "isolated"
			return s, "admission_isolated"
		}
	default:
		// Incomplete responses, other answers and transport errors break both
		// streaks. None can be treated as an actual answer of 29.
		s.PassStreak, s.IsolationStreak = 0, 0
	}
	return s, "observed"
}

func (s *adminServiceImpl) applyOpenAITwoFAAdmission(ctx context.Context, input *CreateAccountInput) error {
	if input.OAuthImportSource != OAuthImportTwoFA || input.Platform != PlatformOpenAI || input.Type != AccountTypeOAuth || s.settingService == nil {
		return nil
	}
	c, err := s.settingService.GetOAuthAutoConfig(ctx)
	if err != nil {
		return err
	}
	p := c.OpenAITwoFAAdmission
	if !p.Enabled {
		return nil
	}
	g, err := s.groupRepo.GetByID(ctx, p.IsolationGroupID)
	if err != nil {
		return err
	}
	if g.Platform != PlatformOpenAI || g.Status != StatusActive {
		return fmt.Errorf("OpenAI 2FA isolation group is unavailable")
	}
	config := &PelicanTestConfig{QuestionKind: "candy", Prompt: openAITwoFAAdmissionPrompt, ModelID: p.ModelID, ReasoningEffort: p.ReasoningEffort, ParallelCount: 1,
		Quality: &QualityPolicy{Action: QualityActionOpenAITwoFAAdmission, ExpectedAnswer: "21", Admission: &p}}
	now := time.Now().UTC()
	input.InitialAdmissionPlan = &ScheduledTestPlan{ModelID: p.ModelID, CronExpression: "* * * * *", Enabled: true, MaxResults: 100, NextRunAt: &now, PelicanConfig: config}
	input.Concurrency = 1
	if input.Extra == nil {
		input.Extra = map[string]any{}
	}
	input.Extra[OpenAITwoFAAdmissionExtraKey] = OpenAITwoFAAdmissionState{Policy: p, Phase: "pending", KeepSchedulingOnPass: input.initialAutoSchedule != nil && !*input.initialAutoSchedule}
	return nil
}

// OpenAITwoFAAdmission exposes the saved admission policy through OpsService for
// operational consumers that already use the shared settings repository.
func (s *OpsService) OpenAITwoFAAdmission(ctx context.Context) (OpenAITwoFAAdmissionConfig, error) {
	if s == nil || s.settingRepo == nil {
		return DefaultOpenAITwoFAAdmissionConfig(), nil
	}
	cfg, err := GetOAuthAutoConfig(ctx, s.settingRepo)
	if err != nil {
		return OpenAITwoFAAdmissionConfig{}, err
	}
	return cfg.OpenAITwoFAAdmission, nil
}
