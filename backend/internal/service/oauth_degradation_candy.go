package service

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const QualityActionObserveOnly = "observe_only"

// CandyPrompt keeps the locked upstream's scheduled and independent probe question.
const CandyPrompt = `在一个黑色的袋子里放有三种口味的糖果，每种糖果有两种不同的形状（圆形和五角星形，不同的形状靠手感可以分辨）。现已知不同口味的糖和不同形状的数量统计如下表。参赛者需要在活动前决定摸出的糖果数目，那么，最少取出多少个糖果才能保证手中同时拥有不同形状的苹果味和桃子味的糖？（同时手中有圆形苹果味匹配五角星桃子味糖果，或者有圆形桃子味匹配五角星苹果味糖果都满足要求）
苹果味 桃子味 西瓜味
圆形 7 9 8
五角星形 7 6 4`

type oauthDegradationCandyRepository interface {
	ReviewOAuthDegradationCandy(context.Context, int64, OAuthDegradationCandyReview) (string, error)
}

func wrongCandyAnswer(result *ScheduledTestResult) bool {
	return result != nil && result.Status == "failed" && result.ErrorMessage == "answer_mismatch" &&
		result.QualityJudgment["verdict"] == "incorrect"
}

func (s *ScheduledTestRunnerService) reviewDegradationCandyRound(ctx context.Context, plan *ScheduledTestPlan, until time.Time, results []*ScheduledTestResult) {
	if s.accountTestSvc == nil || plan == nil || plan.PelicanConfig == nil || plan.PelicanConfig.Quality == nil || plan.PelicanConfig.QuestionKind != "candy" {
		return
	}
	repo, ok := s.accountTestSvc.accountRepo.(oauthDegradationCandyRepository)
	if !ok {
		return
	}
	ctx, cancel := context.WithDeadline(ctx, until)
	defer cancel()
	for _, result := range results {
		if result == nil || result.PelicanConfig == nil || result.PelicanConfig.ModelID == "" {
			continue
		}
		if !wrongCandyAnswer(result) && (result.PelicanConfig.Quality429Streak < 3 || plan.PelicanConfig.Quality.Action == QualityActionObserveOnly) {
			continue
		}
		// One pair per claimed round, even when several models failed.
		sample := *plan
		cfg := *plan.PelicanConfig
		cfg.QualityHTTPStatus, cfg.Quality429Streak = 0, 0
		cfg.ModelID = result.PelicanConfig.ModelID
		sample.ModelID, sample.PelicanConfig = cfg.ModelID, &cfg
		review := OAuthDegradationCandyReview{PlanID: plan.ID, RoundID: result.QualityRoundID, ModelID: sample.ModelID, LeaseUntil: until, PlanUpdatedAt: plan.UpdatedAt, StartedAt: result.StartedAt}
		revision, err := repo.ReviewOAuthDegradationCandy(ctx, plan.AccountID, review)
		if err != nil {
			slog.Error("oauth_degradation_candy_check", "account_id", plan.AccountID, "error", err)
			return
		}
		if revision == "" {
			return
		}
		review.Revision = revision
		for range 2 {
			if ctx.Err() != nil || !time.Now().Before(until) {
				return
			}
			retest := s.runCandyConfirmation(ctx, &sample)
			if wrongCandyAnswer(retest) {
				review.Incorrect++
			} else if retest != nil && retest.Status == "failed" && retest.qualityHTTPStatus == http.StatusTooManyRequests {
				review.RateLimited++
			}
		}
		if review.Confirmed() {
			if _, err := repo.ReviewOAuthDegradationCandy(ctx, plan.AccountID, review); err != nil {
				slog.Error("oauth_degradation_candy_apply", "account_id", plan.AccountID, "error", err)
			}
		}
		return
	}
}

// Run a single same-account/model sample with the Fork's existing quality judge.
// Confirmation samples do not enter scheduled result history.
func (s *ScheduledTestRunnerService) runCandyConfirmation(ctx context.Context, plan *ScheduledTestPlan) *ScheduledTestResult {
	if s.runQualityProbeWithEffort == nil {
		return nil
	}
	cfg := plan.PelicanConfig
	ctx = context.WithValue(ctx, qualityProbeContextKey{}, true)
	ctx = context.WithValue(ctx, candyConfirmationKey{}, true)
	result, err := s.runQualityProbeWithEffort(ctx, plan.AccountID, plan.ModelID, cfg.Prompt, cfg.ReasoningEffort)
	if err != nil || result == nil || ctx.Err() != nil {
		return nil
	}
	if cfg.Quality.Judge != nil && cfg.Quality.Judge.Kind == "jev" {
		result.QualityJudgment, _ = s.judgeQualityProbeWithJev(ctx, result, cfg)
	} else {
		result.QualityJudgment, _ = judgeQualityProbe(result, cfg)
	}
	return result
}

type candyConfirmationKey struct{}

func isReadOnlyDiagnostic(ctx context.Context) bool {
	return isOAuth429Execution(ctx) || isCialloRequest(ctx) || ctx.Value(candyConfirmationKey{}) == true
}
