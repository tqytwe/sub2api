package repository

import (
	"context"
	"encoding/json"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *accountRepository) createWithInitialQuality(ctx context.Context, a *service.Account) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err = createAccountRecord(ctx, tx.Client(), a); err != nil {
		return err
	}
	for _, p := range []*service.ScheduledTestPlan{a.InitialQualityPlan, a.InitialAdmissionPlan} {
		if p == nil {
			continue
		}
		var planID int64
		err = scanSingleRow(ctx, tx, `INSERT INTO scheduled_test_plans(account_id,model_id,cron_expression,enabled,max_results,auto_recover,next_run_at,pelican_config,created_at,updated_at) VALUES($1,$2,$3,$4,$5,false,$6,$7,NOW(),NOW()) RETURNING id`, []any{a.ID, p.ModelID, p.CronExpression, p.Enabled, p.MaxResults, p.NextRunAt, qualityJSONArg(p.PelicanConfig)}, &planID)
		if err != nil {
			return err
		}
		if p == a.InitialAdmissionPlan {
			state, ok := a.Extra[service.OpenAITwoFAAdmissionExtraKey].(service.OpenAITwoFAAdmissionState)
			if !ok {
				return service.ErrAccountNilInput
			}
			state.PlanID = planID
			encoded, marshalErr := json.Marshal(state)
			if marshalErr != nil {
				return marshalErr
			}
			if _, err = tx.Client().ExecContext(ctx, `UPDATE accounts SET extra=jsonb_set(extra,'{openai_two_fa_admission}',$2::jsonb) WHERE id=$1`, a.ID, string(encoded)); err != nil {
				return err
			}
			a.Extra[service.OpenAITwoFAAdmissionExtraKey] = state
		}
	}
	if err = enqueueSchedulerOutbox(ctx, tx.Client(), service.SchedulerOutboxEventAccountChanged, &a.ID, nil, nil); err != nil {
		return err
	}
	return tx.Commit()
}
