package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Keep only the two round IDs needed for backfill, independently of history retention.
type quality429State struct {
	Seq      int64          `json:"seq"`
	Account  int64          `json:"account"`
	Revision string         `json:"revision"`
	Rounds   []string       `json:"rounds"`
	Models   map[string]int `json:"models"`
}

// The claim sequence also advances for canceled, skipped and abandoned rounds.
// A completion with an expired lease cannot fill a gap behind the current owner.
func markQuality429Tx(ctx context.Context, tx *sql.Tx, plan *service.ScheduledTestPlan, until time.Time, results []*service.ScheduledTestResult, outcome string) (string, bool, error) {
	models := service.Quality429Models(plan, results)
	if len(models) == 0 {
		return outcome, false, nil
	}
	var raw []byte
	var seq int64
	var revision string
	err := tx.QueryRowContext(ctx, `SELECT quality_round_seq, quality_429_state, md5(jsonb_build_array(model_id,pelican_config)::text)
 FROM scheduled_test_plans WHERE id=$1 AND account_id=$2 AND enabled AND updated_at=$3
 AND running_until=$4 AND running_until>clock_timestamp() FOR UPDATE`, plan.ID, plan.AccountID, plan.UpdatedAt, until).Scan(&seq, &raw, &revision)
	if err == sql.ErrNoRows {
		return outcome, false, nil
	}
	if err != nil {
		return "", false, err
	}
	var prev quality429State
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &prev); err != nil {
			return "", false, err
		}
		if prev.Seq == seq {
			return outcome, true, nil
		}
	}
	if prev.Seq+1 != seq || prev.Account != plan.AccountID || prev.Revision != revision {
		prev = quality429State{}
	}
	next := quality429State{Seq: seq, Account: plan.AccountID, Revision: revision, Models: map[string]int{}}
	for _, model := range models {
		n := min(3, prev.Models[model]+1)
		next.Models[model] = n
		allowAction := true
		for _, result := range results {
			cfg := result.PelicanConfig
			if cfg.ModelID != model {
				continue
			}
			cfg.Quality429Streak = n
			if cfg.QuestionKind == service.QualityRandomQuestionKind && (cfg.QualityBatch == nil || !plan.QualityBatchEvaluated || cfg.QualityBatch.PeerPassed == 0 || cfg.QualityBatch.Decision != "inconclusive") {
				allowAction = false
			}
		}
		if n != 3 {
			continue
		}
		if prev.Models[model] == 2 {
			_, err = tx.ExecContext(ctx, `UPDATE scheduled_test_results SET pelican_config=jsonb_set(pelican_config,'{quality_429_streak}','3')
 WHERE plan_id=$1 AND quality_round_id=ANY($2) AND pelican_config->>'model_id'=$3
 AND pelican_config->>'quality_http_status'='429' AND pelican_config->>'quality_429_streak' IN ('1','2')`, plan.ID, pq.Array(prev.Rounds), model)
			if err != nil {
				return "", false, err
			}
		}
		if !allowAction || plan.PelicanConfig.Quality.Action == service.QualityActionObserveOnly {
			continue
		}
		outcome = "failed"
	}
	next.Rounds = append(prev.Rounds, results[0].QualityRoundID)
	if len(next.Rounds) > 2 {
		next.Rounds = next.Rounds[len(next.Rounds)-2:]
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return "", false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE scheduled_test_plans SET quality_429_state=$2 WHERE id=$1`, plan.ID, string(encoded))
	return outcome, false, err
}

// SaveQuality429Round shares the normal Fork claim, action, and history transaction.
func (r *scheduledTestPlanRepository) SaveQuality429Round(ctx context.Context, plan *service.ScheduledTestPlan, until time.Time, results []*service.ScheduledTestResult, outcome string) (string, error) {
	snapshot := *plan
	snapshot.RunningUntil = &until
	for _, result := range results {
		if result != nil {
			result.PlanID = plan.ID
			result.QualityRoundID = until.Format(time.RFC3339Nano)
		}
	}
	return r.CommitQualityRound(ctx, &snapshot, outcome, results, plan.MaxResults)
}
