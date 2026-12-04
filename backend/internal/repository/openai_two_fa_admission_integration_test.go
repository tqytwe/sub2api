//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestOpenAITwoFAAdmissionPersistsPlanAndIsolationGroupOutbox(t *testing.T) {
	ctx := t.Context()
	client := testEntClient(t)
	suffix := time.Now().UnixNano()
	makeGroup := func(label string) int64 {
		t.Helper()
		group, err := client.Group.Create().SetName(fmt.Sprintf("2fa-admission-%s-%d", label, suffix)).SetPlatform(service.PlatformOpenAI).SetStatus(service.StatusActive).Save(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Group.DeleteOneID(group.ID).Exec(context.Background()) })
		return int64(group.ID)
	}
	priorGroup, isolationGroup := makeGroup("prior"), makeGroup("isolation")
	policy := service.DefaultOpenAITwoFAAdmissionConfig()
	policy.Enabled, policy.IsolationGroupID, policy.IsolationCount = true, isolationGroup, 1
	now := time.Now().UTC()
	plan := &service.ScheduledTestPlan{ModelID: policy.ModelID, CronExpression: "* * * * *", Enabled: true, MaxResults: 10, NextRunAt: &now,
		PelicanConfig: &service.PelicanTestConfig{QuestionKind: "candy", Prompt: "admission test prompt", ModelID: policy.ModelID, ReasoningEffort: policy.ReasoningEffort, ParallelCount: 1,
			Quality: &service.QualityPolicy{Action: service.QualityActionOpenAITwoFAAdmission, ExpectedAnswer: "21", Admission: &policy}}}
	account := &service.Account{Name: fmt.Sprintf("2fa-admission-%d", suffix), Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
		Status: service.StatusActive, Concurrency: 1, Schedulable: false, Credentials: map[string]any{"access_token": "fixture"},
		Extra: map[string]any{service.OpenAITwoFAAdmissionExtraKey: service.OpenAITwoFAAdmissionState{Policy: policy, Phase: "pending"}}, InitialAdmissionPlan: plan}
	repo := newAccountRepositoryWithSQL(client, integrationDB, nil)
	require.NoError(t, repo.Create(ctx, account))
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM scheduler_outbox WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM account_groups WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM accounts WHERE id=$1`, account.ID)
	})
	require.NoError(t, repo.BindGroups(ctx, account.ID, []int64{priorGroup}))
	plans := NewScheduledTestPlanRepository(integrationDB)
	runtime := plans.(*scheduledTestPlanRepository)
	items, err := plans.ListByAccountID(ctx, account.ID)
	require.NoError(t, err)
	require.Len(t, items, 1)
	plan = items[0]
	var state service.OpenAITwoFAAdmissionState
	var raw []byte
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT extra->'openai_two_fa_admission' FROM accounts WHERE id=$1`, account.ID).Scan(&raw))
	require.NoError(t, json.Unmarshal(raw, &state))
	require.Equal(t, plan.ID, state.PlanID)

	require.NoError(t, plans.TriggerQuality(ctx, plan.ID))
	_, err = integrationDB.ExecContext(ctx, `UPDATE scheduled_test_plans SET next_run_at=clock_timestamp()-interval '1 second' WHERE id=$1`, plan.ID)
	require.NoError(t, err)
	plan, err = plans.GetByID(ctx, plan.ID)
	require.NoError(t, err)
	until := time.Now().UTC().Add(15 * time.Minute).Truncate(time.Microsecond)
	version, claimed, err := runtime.ClaimQualityRun(ctx, plan, until)
	require.NoError(t, err)
	require.True(t, claimed)
	plan.UpdatedAt, plan.RunningUntil = version, &until
	finished := time.Now().UTC()
	result := &service.ScheduledTestResult{PlanID: plan.ID, Status: "failed", ErrorMessage: "answer_mismatch", QualityAction: "admission_isolated", StartedAt: until.Add(-15 * time.Minute), FinishedAt: finished, CreatedAt: finished}
	action, err := runtime.CommitQualityRound(ctx, plan, "answer_29", []*service.ScheduledTestResult{result}, plan.MaxResults)
	require.NoError(t, err)
	require.Equal(t, "admission_isolated", action)

	var groups []int64
	rows, err := integrationDB.QueryContext(ctx, `SELECT group_id FROM account_groups WHERE account_id=$1 ORDER BY group_id`, account.ID)
	require.NoError(t, err)
	for rows.Next() {
		var id int64
		require.NoError(t, rows.Scan(&id))
		groups = append(groups, id)
	}
	require.NoError(t, rows.Close())
	require.Equal(t, []int64{isolationGroup}, groups)
	var outbox int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM scheduler_outbox WHERE account_id=$1 AND event_type='account_groups_changed' AND payload->'group_ids' @> $2::jsonb`, account.ID, fmt.Sprintf("[%d,%d]", priorGroup, isolationGroup)).Scan(&outbox))
	require.Positive(t, outbox)
}
