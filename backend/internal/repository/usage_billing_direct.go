package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/requestledger"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// ApplyUsage commits the canonical usage log with the Fork's existing settlement effects.
func (r *usageBillingRepository) ApplyUsage(ctx context.Context, cmd *service.UsageBillingCommand, usage *service.UsageLog) (*service.UsageBillingRecovery, error) {
	if cmd == nil || usage == nil || r == nil || r.db == nil {
		return nil, service.ErrUsageBillingRequestConflict
	}
	cmd.Normalize()
	if cmd.RequestID == "" || cmd.RequestID != usage.RequestID || cmd.APIKeyID != usage.APIKeyID ||
		cmd.AccountID != usage.AccountID || cmd.UserID != usage.UserID {
		return nil, service.ErrUsageBillingRequestConflict
	}
	if receipt := requestledger.CurrentSubscriptionReceipt(ctx); receipt != nil && cmd.SubscriptionReceiptID != receipt.ID {
		return nil, service.ErrUsageBillingOwnershipMismatch
	}
	if err := requestledger.PrepareBilling(ctx, ledgerBillingIntent(cmd)); err != nil {
		return nil, err
	}
	release, err := r.admission.acquireSQL(ctx, r.db.Stats().MaxOpenConnections)
	if err != nil {
		return nil, err
	}
	defer release()
	canonical := *usage
	result, err := r.applyUsageBillingTransaction(ctx, cmd, &canonical)
	if err != nil {
		return nil, err
	}
	settled := result.Applied
	if !settled {
		previous, err := scanUsageLog(r.db.QueryRowContext(ctx, "SELECT "+usageLogSelectColumns+" FROM usage_logs WHERE request_id=$1 AND api_key_id=$2 AND user_id=$3 AND billing_settled AND billing_request_fingerprint=$4", cmd.RequestID, cmd.APIKeyID, cmd.UserID, cmd.RequestFingerprint))
		if errors.Is(err, sql.ErrNoRows) {
			return &service.UsageBillingRecovery{Result: *result}, nil
		}
		if err != nil {
			return nil, err
		}
		canonical = *previous
		settled = true
	}
	return &service.UsageBillingRecovery{Result: *result, Settled: settled, Event: service.UsageBillingEvent{Command: *cmd, Usage: canonical}}, nil
}

func insertUsageBillingQuote(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand) error {
	if cmd.QuotedActualCost == nil {
		return nil
	}
	if math.IsNaN(*cmd.QuotedActualCost) || math.IsInf(*cmd.QuotedActualCost, 0) {
		return errors.New("non-finite usage quotation")
	}
	// Preserve the original float64 quotation as an exact decimal round-trip.
	// NUMERIC without a typmod does not introduce a second ten-place rounding.
	// Canonical money is the already-normalized customer command, independently
	// of the quote (and independently of AccountQuotaCost's upstream cost basis).
	quoted := strconv.FormatFloat(*cmd.QuotedActualCost, 'f', -1, 64)
	canonical := max(cmd.BalanceCost, cmd.SubscriptionCost, cmd.APIKeyQuotaCost, cmd.APIKeyRateLimitCost)
	// Both callers have already applied the normalized command's effects in tx.
	// Quota-only, subscription and legacy quotes carry no wallet-debit evidence.
	var payer, debit any
	if cmd.BalanceCost > 0 {
		payer, debit = cmd.UserID, cmd.BalanceCost
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO usage_billing_quotes
		(request_id,api_key_id,request_fingerprint,quoted_actual_cost,canonical_actual_cost,quote_encoding_version,debited_user_id,wallet_debit)
		VALUES($1,$2,$3,$4::numeric,$5,1,$6,$7)`, cmd.RequestID, cmd.APIKeyID, cmd.RequestFingerprint, quoted, canonical, payer, debit)
	return err
}
