package repository

import (
	"context"
	"errors"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// UpdateUpstreamBillingProbeSnapshotWithGroup commits upstream group text with
// the existing probe snapshot, rate, and scheduler outbox entry.
func (r *accountRepository) UpdateUpstreamBillingProbeSnapshotWithGroup(
	ctx context.Context,
	account *service.Account,
	snapshot *service.UpstreamBillingProbeSnapshot,
	rateMultiplier *float64,
	group service.BillingGroupInfo,
) error {
	if account == nil || snapshot == nil {
		return service.ErrAccountNilInput
	}
	probeEnabled, _ := account.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool)
	groupSync, _ := account.Extra[service.UpstreamBillingGroupSyncEnabledExtraKey].(bool)
	if snapshot.Status != service.UpstreamBillingProbeStatusOK || !probeEnabled || !groupSync || group == (service.BillingGroupInfo{}) {
		return r.UpdateUpstreamBillingProbeSnapshot(ctx, account, snapshot, rateMultiplier)
	}

	write := func(txCtx context.Context) error {
		// The existing CAS verifies the probe source and locks the account row
		// until commit. The outbox entry and both changes share that transaction.
		if err := r.updateUpstreamBillingProbeSnapshotInTx(txCtx, account, snapshot, rateMultiplier); err != nil {
			return err
		}
		// Recheck opt-in and compare each field with what the probe originally
		// read so an edit made during the upstream request wins for that field.
		_, err := clientFromContext(txCtx, r.client).ExecContext(txCtx, `
			UPDATE accounts
			SET name = CASE WHEN name IS NOT DISTINCT FROM $4::text THEN COALESCE(NULLIF($2::text, ''), name) ELSE name END,
			    notes = CASE WHEN notes IS NOT DISTINCT FROM $5::text THEN COALESCE(NULLIF($3::text, ''), notes) ELSE notes END
			WHERE id = $1 AND deleted_at IS NULL
			  AND extra @> '{"upstream_billing_probe_enabled":true,"upstream_billing_group_sync_enabled":true}'::jsonb
		`, account.ID, group.Name, group.Description, account.Name, account.Notes)
		return err
	}
	if dbent.TxFromContext(ctx) != nil {
		return write(ctx)
	}
	tx, err := r.client.Tx(ctx)
	if errors.Is(err, dbent.ErrTxStarted) {
		return write(ctx)
	}
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := write(dbent.NewTxContext(ctx, tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.syncSchedulerAccountSnapshot(ctx, account.ID)
	return nil
}
