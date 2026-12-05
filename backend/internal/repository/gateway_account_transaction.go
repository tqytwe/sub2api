package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.GatewayAccountTransactionRepository = (*accountRepository)(nil)

// WithinGatewayAccountTransaction reuses the established repository tx scope:
// billing settings still use updateLockedAccount and its managed-state fences,
// bulk still uses its existing SQL merge, and bindings retain their live checks.
func (r *accountRepository) WithinGatewayAccountTransaction(ctx context.Context, id int64, groups []int64, run func(context.Context) error) (writeErr error) {
	tx := dbent.TxFromContext(ctx)
	owned := tx == nil
	if owned {
		var err error
		tx, err = r.client.Tx(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
	} else {
		// Bulk callers may keep their outer transaction after a failed item.
		// Roll back this item's staged fields even in that caller-owned scope.
		if _, err := tx.Client().ExecContext(ctx, "SAVEPOINT gateway_account_update"); err != nil {
			return err
		}
		defer func() {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if writeErr != nil {
				_, err := tx.Client().ExecContext(cleanupCtx, "ROLLBACK TO SAVEPOINT gateway_account_update")
				writeErr = errors.Join(writeErr, err)
				if err != nil {
					_ = tx.Rollback()
					return
				}
			}
			_, err := tx.Client().ExecContext(cleanupCtx, "RELEASE SAVEPOINT gateway_account_update")
			writeErr = errors.Join(writeErr, err)
			if err != nil {
				_ = tx.Rollback()
			}
		}()
	}
	txctx := dbent.NewTxContext(ctx, tx)
	// Match the existing binding lock order: group policies, then account row.
	if err := lockLiveGroups(txctx, tx.Client(), groups); err != nil {
		return err
	}
	if _, err := lockOAuthDegradationGroupBindings(txctx, tx.Client(), id, groups); err != nil {
		return err
	}
	account, err := r.GetByID(txctx, id)
	if err != nil {
		return err
	}
	if !account.IsGateway() || account.Platform != service.PlatformGateway {
		return service.ErrGatewayAccountIdentity
	}
	if err := run(txctx); err != nil {
		return err
	}
	// Context-scoped repositories suppress precommit cache publication. Reuse
	// the existing commit hook for caller-owned transactions as well as ours.
	service.AfterAccountCommit(txctx, func(committed context.Context) {
		r.syncSchedulerAccountSnapshot(committed, id)
	})
	if owned {
		return tx.Commit()
	}
	return nil
}

// Membership writers share the account lock with the degradation evaluator.
// Degradation removes native bindings once; later administrator edits may restore
// them. The historical action must never filter an ordinary binding save.
func lockOAuthDegradationGroupBindings(ctx context.Context, exec sqlExecutor, accountID int64, proposed []int64) ([]int64, error) {
	rows, err := exec.QueryContext(ctx, `SELECT COALESCE(extra,'{}'::jsonb), platform, type FROM accounts WHERE id=$1 AND deleted_at IS NULL FOR NO KEY UPDATE`, accountID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAccountNotFound
	}
	var raw []byte
	var platform, kind string
	if err := rows.Scan(&raw, &platform, &kind); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return proposed, validateGatewayGroupBindings(ctx, exec, &service.Account{Platform: platform, Type: kind}, proposed)
}

// Recheck live group policy under a shared lock before staging membership changes.
func validateGatewayGroupBindings(ctx context.Context, exec sqlExecutor, a *service.Account, ids []int64) error {
	if a == nil || (!a.IsGateway() && a.Platform != service.PlatformGateway) || len(ids) == 0 {
		return nil
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	rows, err := exec.QueryContext(ctx, `SELECT id,platform,require_oauth_only FROM groups
		WHERE id IN (SELECT value::bigint FROM jsonb_array_elements_text($1::jsonb)) AND deleted_at IS NULL
		ORDER BY id FOR SHARE`, string(encoded))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	seen := make(map[int64]bool, len(ids))
	for rows.Next() {
		var group service.Group
		if err := rows.Scan(&group.ID, &group.Platform, &group.RequireOAuthOnly); err != nil {
			return err
		}
		if err := service.ValidateGatewayAccountGroup(a, &group); err != nil {
			return err
		}
		seen[group.ID] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if !seen[id] {
			return service.ErrGatewayAccountGroup
		}
	}
	return nil
}
