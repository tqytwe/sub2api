package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/requestledger"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/util/logredact"
)

type usageBillingRepository struct {
	db            *sql.DB
	balanceLedger *service.BalanceLedgerService
	admission     billingAdmission
	stagedLanes   stagedBillingLanes
	recoveryScan  usageBillingRecoveryScan
}

const imageStudioBillingReconciliationTimeout = 5 * time.Second

type usageBillingTransactionContextKey struct{}

func withUsageBillingTransaction(ctx context.Context, tx *sql.Tx) context.Context {
	if tx == nil {
		return ctx
	}
	return context.WithValue(ctx, usageBillingTransactionContextKey{}, tx)
}

func usageBillingTransactionFromContext(ctx context.Context) *sql.Tx {
	tx, _ := ctx.Value(usageBillingTransactionContextKey{}).(*sql.Tx)
	return tx
}

func NewUsageBillingRepository(_ *dbent.Client, sqlDB *sql.DB) service.UsageBillingRepository {
	return &usageBillingRepository{db: sqlDB}
}

func NewUsageBillingRepositoryWithLedger(_ *dbent.Client, sqlDB *sql.DB, balanceLedger *service.BalanceLedgerService) service.UsageBillingRepository {
	return &usageBillingRepository{db: sqlDB, balanceLedger: balanceLedger}
}

func (r *usageBillingRepository) Apply(ctx context.Context, cmd *service.UsageBillingCommand) (*service.UsageBillingApplyResult, error) {
	if cmd != nil {
		cmd.Normalize()
		if receipt := requestledger.CurrentSubscriptionReceipt(ctx); receipt != nil && cmd.SubscriptionReceiptID != receipt.ID {
			return nil, service.ErrUsageBillingOwnershipMismatch
		}
	}
	if cmd != nil {
		if err := requestledger.PrepareBilling(ctx, ledgerBillingIntent(cmd)); err != nil {
			return nil, err
		}
	}
	result, applyErr := r.applyUsageBillingTransaction(ctx, cmd, nil)
	if applyErr == nil || cmd == nil || !service.IsImageStudioManagedBilling(ctx) {
		return result, applyErr
	}
	reconciliationCtx, cancel := detachedImageStudioBillingReconciliationContext(ctx)
	defer cancel()
	if reconciliationErr := r.persistImageStudioBillingReconciliation(reconciliationCtx, cmd, applyErr); reconciliationErr != nil {
		return nil, errors.Join(
			applyErr,
			fmt.Errorf("%w: %w", service.ErrImageStudioBillingReconciliationPersistence, reconciliationErr),
		)
	}
	return nil, applyErr
}

func detachedImageStudioBillingReconciliationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	base := context.Background()
	if ctx != nil {
		base = context.WithoutCancel(ctx)
	}
	return context.WithTimeout(base, imageStudioBillingReconciliationTimeout)
}

func (r *usageBillingRepository) applyUsageBillingTransaction(ctx context.Context, cmd *service.UsageBillingCommand, usage *service.UsageLog) (_ *service.UsageBillingApplyResult, err error) {
	if cmd == nil {
		return &service.UsageBillingApplyResult{}, nil
	}
	if r == nil || r.db == nil {
		return nil, errors.New("usage billing repository db is nil")
	}

	if cmd.RequestID == "" {
		return nil, service.ErrUsageBillingRequestIDRequired
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()
	if cmd.UserID > 0 {
		if err := validateUsageBillingOwnership(ctx, tx, cmd.APIKeyID, cmd.UserID); err != nil {
			return nil, err
		}
	} else if cmd.BalanceCost > 0 || cmd.SubscriptionCost > 0 {
		return nil, service.ErrUsageBillingOwnershipMismatch
	}
	if cmd.SubscriptionCost > 0 && cmd.PackageEntitlementID == nil && cmd.SubscriptionReceiptID == "" {
		if cmd.SubscriptionID == nil || *cmd.SubscriptionID <= 0 {
			return nil, service.ErrUsageBillingOwnershipMismatch
		}
		if err := validateUsageBillingSubscriptionOwnership(ctx, tx, *cmd.SubscriptionID, cmd.UserID); err != nil {
			return nil, err
		}
	}
	applied, err := r.claimUsageBillingKey(ctx, tx, cmd)
	if err != nil {
		return nil, err
	}
	proof, err := validateSubscriptionSettlement(ctx, tx, cmd, applied)
	if err != nil {
		return nil, err
	}
	if proof != nil {
		ctx = context.WithValue(ctx, subscriptionSettlementKey{}, proof)
	}
	if cmd.PackageEntitlementID != nil && proof == nil {
		// A claim is still uncommitted here. Check ownership for new charges AND
		// exact replays; invalid claims roll back. Lock only after the claim so a
		// duplicate cannot block its first settlement while waiting on dedup.
		if err := validateUsageBillingPackageEntitlementOwnership(ctx, tx, cmd, applied); err != nil {
			return nil, err
		}
	}
	if !applied {
		if requestledger.FromContext(ctx) != nil {
			if err := requestledger.VerifyBillingTx(ctx, tx, ledgerBillingIntent(cmd), applied); err != nil {
				return nil, err
			}
			if err := finishSubscriptionSettlement(ctx, tx, proof); err != nil {
				return nil, err
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			tx = nil
		}
		return &service.UsageBillingApplyResult{Applied: false, SettlementVerified: true, SettlementFingerprint: cmd.RequestFingerprint}, nil
	}

	result := &service.UsageBillingApplyResult{Applied: true}
	if usage != nil && cmd.PlatformQuotaCost > 0 && cmd.PlatformQuotaPlatform != "" {
		if _, err := tx.ExecContext(ctx, lockActivePlatformQuotasSQL, cmd.UserID); err != nil {
			return nil, err
		}
	}
	if err := r.applyUsageBillingEffects(ctx, tx, cmd, result); err != nil {
		return nil, err
	}
	if usage != nil {
		if err := insertUsageBillingQuote(ctx, tx, cmd); err != nil {
			return nil, err
		}
		usage.BillingSettled = true
		usage.BillingRequestFingerprint = cmd.RequestFingerprint
		logs := usageLogRepository{sql: tx}
		inserted, err := logs.createSingle(ctx, tx, usage)
		if err != nil {
			return nil, err
		}
		if !inserted {
			return nil, service.ErrUsageBillingRequestConflict
		}
	}
	if cmd.GeminiCacheChange != nil {
		if err := cmd.GeminiCacheChange.Apply(ctx, &geminiCachedContentRepository{sql: tx}); err != nil {
			return nil, err
		}
	}
	if err := requestledger.VerifyBillingTx(ctx, tx, ledgerBillingIntent(cmd), applied); err != nil {
		return nil, err
	}
	if err := finishSubscriptionSettlement(ctx, tx, proof); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	tx = nil
	result.SettlementVerified = true
	result.SettlementFingerprint = cmd.RequestFingerprint
	if result.Applied && r.balanceLedger != nil && cmd.BalanceCost > 0 && cmd.UserID > 0 {
		r.balanceLedger.InvalidateUserBalanceCaches(ctx, cmd.UserID)
	}
	return result, nil
}

type imageStudioBillingReconciliationCommand struct {
	RequestID             string  `json:"request_id"`
	APIKeyID              int64   `json:"api_key_id"`
	UserID                int64   `json:"user_id"`
	AccountID             int64   `json:"account_id"`
	SubscriptionID        *int64  `json:"subscription_id,omitempty"`
	AccountType           string  `json:"account_type,omitempty"`
	Model                 string  `json:"model,omitempty"`
	ServiceTier           string  `json:"service_tier,omitempty"`
	ReasoningEffort       string  `json:"reasoning_effort,omitempty"`
	BillingType           int8    `json:"billing_type"`
	InputTokens           int     `json:"input_tokens"`
	OutputTokens          int     `json:"output_tokens"`
	CacheCreationTokens   int     `json:"cache_creation_tokens"`
	CacheReadTokens       int     `json:"cache_read_tokens"`
	ImageCount            int     `json:"image_count"`
	MediaType             string  `json:"media_type,omitempty"`
	ActualCost            float64 `json:"actual_cost"`
	BillingSurchargeCost  float64 `json:"billing_surcharge_cost,omitempty"`
	BilledCost            float64 `json:"billed_cost,omitempty"`
	BillingSurchargeMode  string  `json:"billing_surcharge_mode,omitempty"`
	BillingSurchargeValue float64 `json:"billing_surcharge_value,omitempty"`
	BalanceCost           float64 `json:"balance_cost"`
	SubscriptionCost      float64 `json:"subscription_cost"`
	APIKeyQuotaCost       float64 `json:"api_key_quota_cost"`
	APIKeyRateLimitCost   float64 `json:"api_key_rate_limit_cost"`
	AccountQuotaCost      float64 `json:"account_quota_cost"`
	RequestPayloadHash    string  `json:"request_payload_hash,omitempty"`
	RequestFingerprint    string  `json:"request_fingerprint"`
}

func marshalImageStudioBillingReconciliationCommand(cmd *service.UsageBillingCommand) ([]byte, error) {
	if cmd == nil {
		return nil, errors.New("usage billing command is nil")
	}
	return json.Marshal(imageStudioBillingReconciliationCommand{
		RequestID:             cmd.RequestID,
		APIKeyID:              cmd.APIKeyID,
		UserID:                cmd.UserID,
		AccountID:             cmd.AccountID,
		SubscriptionID:        cmd.SubscriptionID,
		AccountType:           cmd.AccountType,
		Model:                 cmd.Model,
		ServiceTier:           cmd.ServiceTier,
		ReasoningEffort:       cmd.ReasoningEffort,
		BillingType:           cmd.BillingType,
		InputTokens:           cmd.InputTokens,
		OutputTokens:          cmd.OutputTokens,
		CacheCreationTokens:   cmd.CacheCreationTokens,
		CacheReadTokens:       cmd.CacheReadTokens,
		ImageCount:            cmd.ImageCount,
		MediaType:             cmd.MediaType,
		ActualCost:            cmd.ActualCost,
		BillingSurchargeCost:  cmd.BillingSurchargeCost,
		BilledCost:            cmd.BilledCost,
		BillingSurchargeMode:  cmd.BillingSurchargeMode,
		BillingSurchargeValue: cmd.BillingSurchargeValue,
		BalanceCost:           cmd.BalanceCost,
		SubscriptionCost:      cmd.SubscriptionCost,
		APIKeyQuotaCost:       cmd.APIKeyQuotaCost,
		APIKeyRateLimitCost:   cmd.APIKeyRateLimitCost,
		AccountQuotaCost:      cmd.AccountQuotaCost,
		RequestPayloadHash:    cmd.RequestPayloadHash,
		RequestFingerprint:    cmd.RequestFingerprint,
	})
}

func (r *usageBillingRepository) persistImageStudioBillingReconciliation(
	ctx context.Context,
	cmd *service.UsageBillingCommand,
	applyErr error,
) (_ error) {
	if r == nil || r.db == nil {
		return errors.New("usage billing repository db is nil")
	}
	payload, err := marshalImageStudioBillingReconciliationCommand(cmd)
	if err != nil {
		return err
	}
	lastError := sanitizeImageStudioBillingReconciliationError(applyErr)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	var storedFingerprint string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO image_studio_billing_reconciliations (
			request_id,
			api_key_id,
			user_id,
			actual_cost,
			command_payload,
			command_fingerprint,
			last_error,
			status,
			attempts,
			first_failed_at,
			last_failed_at,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, 'pending', 1, NOW(), NOW(), NOW(), NOW())
		ON CONFLICT (request_id, api_key_id) DO UPDATE
		SET
			last_error = EXCLUDED.last_error,
			attempts = image_studio_billing_reconciliations.attempts + 1,
			last_failed_at = NOW(),
			updated_at = NOW()
		WHERE image_studio_billing_reconciliations.command_fingerprint = EXCLUDED.command_fingerprint
		  AND image_studio_billing_reconciliations.actual_cost = EXCLUDED.actual_cost
		RETURNING command_fingerprint
	`,
		cmd.RequestID,
		cmd.APIKeyID,
		cmd.UserID,
		cmd.ActualCost,
		string(payload),
		cmd.RequestFingerprint,
		lastError,
	).Scan(&storedFingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingRequestConflict
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(storedFingerprint) != strings.TrimSpace(cmd.RequestFingerprint) {
		return service.ErrUsageBillingRequestConflict
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	tx = nil
	return nil
}

func sanitizeImageStudioBillingReconciliationError(err error) string {
	if err == nil {
		return "usage billing apply failed"
	}
	message := strings.TrimSpace(strings.ReplaceAll(err.Error(), "\x00", ""))
	if message == "" {
		return "usage billing apply failed"
	}
	message = logredact.RedactText(
		message,
		"api_key",
		"apikey",
		"authorization",
		"cookie",
		"credential",
		"key",
		"payload",
		"prompt",
		"secret",
		"token",
	)
	const maxRunes = 4096
	runes := []rune(message)
	if len(runes) > maxRunes {
		message = string(runes[:maxRunes])
	}
	return message
}

func (r *usageBillingRepository) ReconcileImageStudioBilling(ctx context.Context, limit int) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("usage billing repository db is nil")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	resolved := 0
	for i := 0; i < limit; i++ {
		id, payload, ok, err := r.claimImageStudioBillingReconciliation(ctx)
		if err != nil {
			return resolved, err
		}
		if !ok {
			break
		}
		cmd, err := unmarshalImageStudioBillingReconciliationCommand(payload)
		if err == nil {
			_, err = r.applyUsageBillingTransaction(ctx, cmd, nil)
		}
		if err != nil {
			if updateErr := r.failImageStudioBillingReconciliation(ctx, id, err); updateErr != nil {
				return resolved, errors.Join(err, updateErr)
			}
			continue
		}
		if _, err := r.db.ExecContext(ctx, `
			UPDATE image_studio_billing_reconciliations
			SET status = 'resolved',
			    resolved_at = NOW(),
			    updated_at = NOW(),
			    last_error = ''
			WHERE id = $1
			  AND status = 'processing'`, id); err != nil {
			return resolved, err
		}
		resolved++
	}
	return resolved, nil
}

func (r *usageBillingRepository) claimImageStudioBillingReconciliation(
	ctx context.Context,
) (id int64, payload []byte, ok bool, err error) {
	err = r.db.QueryRowContext(ctx, `
		WITH candidate AS (
			SELECT id
			FROM image_studio_billing_reconciliations
			WHERE status = 'pending'
			   OR (status = 'failed' AND last_failed_at <= NOW() - INTERVAL '1 minute')
			   OR (status = 'processing' AND updated_at <= NOW() - INTERVAL '5 minutes')
			ORDER BY last_failed_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE image_studio_billing_reconciliations r
		SET status = 'processing',
		    updated_at = NOW()
		FROM candidate
		WHERE r.id = candidate.id
		RETURNING r.id, r.command_payload::text`,
	).Scan(&id, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, false, nil
	}
	if err != nil {
		return 0, nil, false, err
	}
	return id, payload, true, nil
}

func (r *usageBillingRepository) failImageStudioBillingReconciliation(
	ctx context.Context,
	id int64,
	reconciliationErr error,
) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE image_studio_billing_reconciliations
		SET status = 'failed',
		    attempts = attempts + 1,
		    last_failed_at = NOW(),
		    updated_at = NOW(),
		    last_error = $2
		WHERE id = $1
		  AND status = 'processing'`,
		id,
		sanitizeImageStudioBillingReconciliationError(reconciliationErr),
	)
	return err
}

func unmarshalImageStudioBillingReconciliationCommand(payload []byte) (*service.UsageBillingCommand, error) {
	var stored imageStudioBillingReconciliationCommand
	if err := json.Unmarshal(payload, &stored); err != nil {
		return nil, err
	}
	cmd := &service.UsageBillingCommand{
		RequestID:             stored.RequestID,
		APIKeyID:              stored.APIKeyID,
		UserID:                stored.UserID,
		AccountID:             stored.AccountID,
		SubscriptionID:        stored.SubscriptionID,
		AccountType:           stored.AccountType,
		Model:                 stored.Model,
		ServiceTier:           stored.ServiceTier,
		ReasoningEffort:       stored.ReasoningEffort,
		BillingType:           stored.BillingType,
		InputTokens:           stored.InputTokens,
		OutputTokens:          stored.OutputTokens,
		CacheCreationTokens:   stored.CacheCreationTokens,
		CacheReadTokens:       stored.CacheReadTokens,
		ImageCount:            stored.ImageCount,
		MediaType:             stored.MediaType,
		ActualCost:            stored.ActualCost,
		BillingSurchargeCost:  stored.BillingSurchargeCost,
		BilledCost:            stored.BilledCost,
		BillingSurchargeMode:  stored.BillingSurchargeMode,
		BillingSurchargeValue: stored.BillingSurchargeValue,
		BalanceCost:           stored.BalanceCost,
		SubscriptionCost:      stored.SubscriptionCost,
		APIKeyQuotaCost:       stored.APIKeyQuotaCost,
		APIKeyRateLimitCost:   stored.APIKeyRateLimitCost,
		AccountQuotaCost:      stored.AccountQuotaCost,
		RequestPayloadHash:    stored.RequestPayloadHash,
		RequestFingerprint:    stored.RequestFingerprint,
	}
	cmd.Normalize()
	if cmd.RequestID == "" || cmd.APIKeyID <= 0 || cmd.RequestFingerprint == "" {
		return nil, errors.New("invalid image studio billing reconciliation command")
	}
	return cmd, nil
}

func (r *usageBillingRepository) claimUsageBillingKey(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand) (bool, error) {
	return r.claimUsageBillingRequest(ctx, tx, cmd.RequestID, cmd.APIKeyID, cmd.RequestFingerprint)
}

func (r *usageBillingRepository) claimUsageBillingRequest(ctx context.Context, tx *sql.Tx, requestID string, apiKeyID int64, requestFingerprint string) (bool, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO usage_billing_dedup (request_id, api_key_id, request_fingerprint)
		VALUES ($1, $2, $3)
		ON CONFLICT (request_id, api_key_id) DO NOTHING
		RETURNING id
	`, requestID, apiKeyID, requestFingerprint).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		var existingFingerprint string
		if err := tx.QueryRowContext(ctx, `
			SELECT request_fingerprint
			FROM usage_billing_dedup
			WHERE request_id = $1 AND api_key_id = $2
		`, requestID, apiKeyID).Scan(&existingFingerprint); err != nil {
			return false, err
		}
		if strings.TrimSpace(existingFingerprint) != strings.TrimSpace(requestFingerprint) {
			return false, service.ErrUsageBillingRequestConflict
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var archivedFingerprint string
	err = tx.QueryRowContext(ctx, `
		SELECT request_fingerprint
		FROM usage_billing_dedup_archive
		WHERE request_id = $1 AND api_key_id = $2
	`, requestID, apiKeyID).Scan(&archivedFingerprint)
	if err == nil {
		if strings.TrimSpace(archivedFingerprint) != strings.TrimSpace(requestFingerprint) {
			return false, service.ErrUsageBillingRequestConflict
		}
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	return true, nil
}

func (r *usageBillingRepository) ReserveBatchImageBalance(ctx context.Context, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if r.balanceLedger != nil {
		return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationReserve, r.reserveBatchImageBalanceWithLedger)
	}
	return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationReserve, reserveUsageBillingBatchImageBalance)
}

func (r *usageBillingRepository) CaptureBatchImageBalance(ctx context.Context, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if r.balanceLedger != nil {
		return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationCapture, r.captureBatchImageBalanceWithLedger)
	}
	return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationCapture, captureUsageBillingBatchImageBalance)
}

func (r *usageBillingRepository) ReleaseBatchImageBalance(ctx context.Context, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if r.balanceLedger != nil {
		return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationRelease, r.releaseBatchImageBalanceWithLedger)
	}
	return r.applyBatchImageBalanceHold(ctx, cmd, balanceHoldOperationRelease, releaseUsageBillingBatchImageBalance)
}

type balanceHoldOperation int

const (
	balanceHoldOperationReserve balanceHoldOperation = iota
	balanceHoldOperationCapture
	balanceHoldOperationRelease
)

func (r *usageBillingRepository) applyBatchImageBalanceHold(
	ctx context.Context,
	cmd *service.BatchImageBalanceHoldCommand,
	operation balanceHoldOperation,
	apply func(context.Context, *sql.Tx, *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error),
) (_ *service.BatchImageBalanceHoldResult, err error) {
	if cmd == nil {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	if r == nil || r.db == nil {
		return nil, errors.New("usage billing repository db is nil")
	}
	cmd.Normalize()
	if cmd.RequestID == "" {
		return nil, service.ErrUsageBillingRequestIDRequired
	}
	if tx := usageBillingTransactionFromContext(ctx); tx != nil {
		return r.applyBatchImageBalanceHoldTx(ctx, tx, cmd, operation, apply)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()
	result, err := r.applyBatchImageBalanceHoldTx(ctx, tx, cmd, operation, apply)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	tx = nil
	if result != nil && result.Applied && r.balanceLedger != nil && cmd.UserID > 0 {
		r.balanceLedger.InvalidateUserBalanceCaches(ctx, cmd.UserID)
	}
	return result, nil
}

func (r *usageBillingRepository) applyBatchImageBalanceHoldTx(
	ctx context.Context,
	tx *sql.Tx,
	cmd *service.BatchImageBalanceHoldCommand,
	operation balanceHoldOperation,
	apply func(context.Context, *sql.Tx, *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error),
) (*service.BatchImageBalanceHoldResult, error) {
	if err := validateUsageBillingOwnership(ctx, tx, cmd.APIKeyID, cmd.UserID); err != nil {
		return nil, err
	}
	if operation != balanceHoldOperationReserve {
		if err := lockBalanceHoldClaim(ctx, tx, cmd); err != nil {
			return nil, err
		}
	}
	applied, err := r.claimUsageBillingRequest(ctx, tx, cmd.RequestID, cmd.APIKeyID, cmd.RequestFingerprint)
	if err != nil {
		return nil, err
	}
	if !applied {
		return &service.BatchImageBalanceHoldResult{Applied: false}, nil
	}
	if operation != balanceHoldOperationReserve {
		oppositeRequestID := cmd.ReleaseRequestID
		if operation == balanceHoldOperationRelease {
			oppositeRequestID = cmd.CaptureRequestID
		}
		if strings.TrimSpace(oppositeRequestID) == "" {
			return nil, service.ErrUsageBillingHoldTerminalConflict
		}
		claimed, err := batchImageHoldClaimExists(ctx, tx, oppositeRequestID, cmd.APIKeyID)
		if err != nil {
			return nil, err
		}
		if claimed {
			return nil, service.ErrUsageBillingHoldTerminalConflict
		}
	}
	result, err := apply(ctx, tx, cmd)
	if err != nil {
		return nil, err
	}
	if result == nil {
		result = &service.BatchImageBalanceHoldResult{}
	}
	result.Applied = true
	return result, nil
}

func lockBalanceHoldClaim(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) error {
	holdRequestID := strings.TrimSpace(cmd.HoldRequestID)
	if holdRequestID == "" {
		holdRequestID = service.BatchImageHoldRequestID(cmd.BatchID)
	}
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM usage_billing_dedup
		WHERE request_id = $1 AND api_key_id = $2
		FOR UPDATE
	`, holdRequestID, cmd.APIKeyID).Scan(&exists)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	err = tx.QueryRowContext(ctx, `
		SELECT 1
		FROM usage_billing_dedup_archive
		WHERE request_id = $1 AND api_key_id = $2
		FOR UPDATE
	`, holdRequestID, cmd.APIKeyID).Scan(&exists)
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingHoldNotFound
	}
	return err
}

func (r *usageBillingRepository) applyUsageBillingEffects(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand, result *service.UsageBillingApplyResult) error {
	proof, _ := ctx.Value(subscriptionSettlementKey{}).(*subscriptionSettlementProof)
	if cmd.PackageEntitlementID != nil {
		var err error
		if proof != nil && proof.revoked {
			err = incrementRevokedEntitlement(ctx, tx, cmd)
		} else {
			requestCount := 1
			if cmd.GeminiCacheChange.StorageOnly() {
				requestCount = 0
			}
			err = incrementPackageEntitlementUsage(ctx, tx, *cmd.PackageEntitlementID, cmd.UserID, cmd.BilledCost, packageEntitlementTokenCount(cmd), requestCount, cmd.GeminiCacheChange != nil)
		}
		if err != nil {
			return err
		}
	}
	if cmd.SubscriptionCost > 0 && cmd.SubscriptionID != nil {
		var err error
		if proof != nil {
			err = incrementAdmittedSubscription(ctx, tx, cmd)
		} else {
			err = incrementUsageBillingSubscription(ctx, tx, *cmd.SubscriptionID, cmd.UserID, cmd.SubscriptionCost)
		}
		if err != nil {
			return err
		}
	}

	if cmd.BalanceCost > 0 {
		if r.balanceLedger != nil {
			transaction, err := r.deductUsageBillingBalanceWithLedger(ctx, tx, cmd)
			if err != nil {
				return err
			}
			if transaction.BalanceAfter != nil {
				result.NewBalance = transaction.BalanceAfter
			}
			if transaction.BalanceBefore != nil {
				result.BalanceOverdrafted = *transaction.BalanceBefore < cmd.BalanceCost
			}
			if transaction.BalanceDelta < 0 {
				if err := r.advanceAutoCreditAfterDebit(ctx, tx, cmd, result); err != nil {
					return err
				}
			}
		} else {
			newBalance, sufficient, err := deductUsageBillingBalance(ctx, tx, cmd.UserID, cmd.BalanceCost)
			if err != nil {
				return err
			}
			result.NewBalance = &newBalance
			result.BalanceOverdrafted = !sufficient
		}
	}

	// Key 已不存在时跳过其自身的额度/限速计数，其余结算项不受影响。
	if cmd.APIKeyQuotaCost > 0 {
		exhausted, err := incrementUsageBillingAPIKeyQuota(ctx, tx, cmd.APIKeyID, cmd.APIKeyQuotaCost)
		if err != nil && !errors.Is(err, service.ErrAPIKeyNotFound) {
			return err
		}
		result.APIKeyQuotaExhausted = exhausted
	}

	if cmd.APIKeyRateLimitCost > 0 {
		if err := incrementUsageBillingAPIKeyRateLimit(ctx, tx, cmd.APIKeyID, cmd.APIKeyRateLimitCost); err != nil && !errors.Is(err, service.ErrAPIKeyNotFound) {
			return err
		}
	}

	if cmd.AccountQuotaCost > 0 && (strings.EqualFold(cmd.AccountType, service.AccountTypeAPIKey) || strings.EqualFold(cmd.AccountType, service.AccountTypeBedrock)) {
		quotaState, err := incrementUsageBillingAccountQuota(ctx, tx, cmd.AccountID, cmd.AccountQuotaCost)
		if err != nil {
			return err
		}
		result.QuotaState = quotaState
	}

	if cmd.PlatformQuotaCost > 0 && cmd.PlatformQuotaPlatform != "" {
		if err := incrementUsageBillingPlatformQuota(ctx, tx, cmd); err != nil {
			return err
		}
		result.PlatformQuotaApplied = true
	}
	return nil
}

func validateUsageBillingPackageEntitlementOwnership(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand, newCharge bool) error {
	if cmd.UserID <= 0 || cmd.SubscriptionID == nil || *cmd.SubscriptionID <= 0 ||
		cmd.PackageEntitlementID == nil || *cmd.PackageEntitlementID <= 0 ||
		cmd.APIKeyGroupID == nil || *cmd.APIKeyGroupID <= 0 {
		return service.ErrUsageBillingOwnershipMismatch
	}
	// Compare the frozen request group, not the API key's current group or the
	// currently displayed renewal. Lock subscription then entitlement, matching
	// revocation/term updates and keeping the relationship stable through commit.
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1 FROM user_subscriptions
		WHERE id = $1 AND user_id = $2 AND group_id = $3
		  AND (NOT $4::boolean OR deleted_at IS NULL)
		FOR UPDATE
	`, *cmd.SubscriptionID, cmd.UserID, *cmd.APIKeyGroupID, newCharge).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingOwnershipMismatch
	}
	if err != nil {
		return err
	}
	// Exhaustion, expiry and revocation do not invalidate an already committed
	// exact replay. New-charge eligibility remains on the atomic increment below.
	err = tx.QueryRowContext(ctx, `
		SELECT 1 FROM subscription_package_entitlements
		WHERE id = $1 AND user_id = $2 AND group_id = $3
		FOR UPDATE
	`, *cmd.PackageEntitlementID, cmd.UserID, *cmd.APIKeyGroupID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingOwnershipMismatch
	}
	return err
}

func packageEntitlementTokenCount(cmd *service.UsageBillingCommand) int64 {
	if cmd == nil {
		return 0
	}
	return int64(cmd.InputTokens) + int64(cmd.OutputTokens) + int64(cmd.CacheCreationTokens) + int64(cmd.CacheReadTokens)
}

func incrementPackageEntitlementUsage(ctx context.Context, tx *sql.Tx, entitlementID, userID int64, billedCost float64, tokens int64, requests int, enforceAmount bool) error {
	const q = `
		UPDATE subscription_package_entitlements
		SET request_used = request_used + $5,
		    amount_used_usd = amount_used_usd + $3,
		    token_used = token_used + $4,
		    status = CASE
		      WHEN request_limit IS NOT NULL AND request_used + $5 >= request_limit THEN 'exhausted'
		      WHEN amount_limit_usd IS NOT NULL AND amount_used_usd + $3 >= amount_limit_usd THEN 'exhausted'
		      WHEN token_limit IS NOT NULL AND token_used + $4 >= token_limit THEN 'exhausted'
		      ELSE 'active' END,
		    exhausted_reason = CASE
		      WHEN request_limit IS NOT NULL AND request_used + $5 >= request_limit THEN 'request'
		      WHEN amount_limit_usd IS NOT NULL AND amount_used_usd + $3 >= amount_limit_usd THEN 'amount'
		      WHEN token_limit IS NOT NULL AND token_used + $4 >= token_limit THEN 'token'
		      ELSE NULL END,
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND status = 'active' AND expires_at > NOW()
		  AND (NOT $6 OR amount_limit_usd IS NULL OR amount_used_usd + $3 <= amount_limit_usd)`
	res, err := tx.ExecContext(ctx, q, entitlementID, userID, billedCost, tokens, requests, enforceAmount)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrPackageQuotaExhausted
	}
	return nil
}

func validateUsageBillingOwnership(ctx context.Context, tx *sql.Tx, apiKeyID, userID int64) error {
	if apiKeyID <= 0 || userID <= 0 {
		return service.ErrUsageBillingOwnershipMismatch
	}
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM api_keys
		WHERE id = $1 AND user_id = $2
	`, apiKeyID, userID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingOwnershipMismatch
	}
	return err
}

func validateUsageBillingSubscriptionOwnership(ctx context.Context, tx *sql.Tx, subscriptionID, userID int64) error {
	if subscriptionID <= 0 || userID <= 0 {
		return service.ErrUsageBillingOwnershipMismatch
	}
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM user_subscriptions
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`, subscriptionID, userID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrUsageBillingOwnershipMismatch
	}
	return err
}

func incrementUsageBillingSubscription(ctx context.Context, tx *sql.Tx, subscriptionID, userID int64, costUSD float64) error {
	const updateSQL = `
		UPDATE user_subscriptions us
		SET
			daily_usage_usd = us.daily_usage_usd + $1,
			weekly_usage_usd = us.weekly_usage_usd + $1,
			monthly_usage_usd = us.monthly_usage_usd + $1,
			updated_at = NOW()
		FROM groups g
		WHERE us.id = $2
			AND us.user_id = $3
			AND us.deleted_at IS NULL
			AND us.group_id = g.id
			AND g.deleted_at IS NULL
	`
	res, err := tx.ExecContext(ctx, updateSQL, costUSD, subscriptionID, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		return nil
	}
	return service.ErrSubscriptionNotFound
}

func (r *usageBillingRepository) deductUsageBillingBalanceWithLedger(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand) (*service.BalanceTransaction, error) {
	if r == nil || r.balanceLedger == nil {
		return nil, service.ErrBalanceLedgerUnavailable
	}
	transaction, err := r.balanceLedger.ApplyDeltaInSQLTx(ctx, tx, service.BalanceLedgerApplyInput{
		UserID:         cmd.UserID,
		BalanceDelta:   -cmd.BalanceCost,
		SourceType:     "usage_charge",
		SourceID:       strings.TrimSpace(cmd.RequestID),
		IdempotencyKey: usageBillingBalanceLedgerKey(cmd.APIKeyID, cmd.RequestID),
		ActorType:      service.BalanceLedgerActorSystem,
		Description:    "API 消耗扣费",
		Metadata: map[string]any{
			"request_id":              strings.TrimSpace(cmd.RequestID),
			"api_key_id":              cmd.APIKeyID,
			"api_key_group_id":        cmd.APIKeyGroupID,
			"api_key_group_name":      strings.TrimSpace(cmd.APIKeyGroupName),
			"account_id":              cmd.AccountID,
			"subscription_id":         cmd.SubscriptionID,
			"account_type":            strings.TrimSpace(cmd.AccountType),
			"model":                   strings.TrimSpace(cmd.Model),
			"service_tier":            strings.TrimSpace(cmd.ServiceTier),
			"reasoning_effort":        strings.TrimSpace(cmd.ReasoningEffort),
			"billing_type":            cmd.BillingType,
			"actual_cost":             cmd.ActualCost,
			"billing_surcharge_cost":  cmd.BillingSurchargeCost,
			"billed_cost":             cmd.BilledCost,
			"billing_surcharge_mode":  strings.TrimSpace(cmd.BillingSurchargeMode),
			"billing_surcharge_value": cmd.BillingSurchargeValue,
			"balance_cost":            cmd.BalanceCost,
			"input_tokens":            cmd.InputTokens,
			"output_tokens":           cmd.OutputTokens,
			"cache_creation_tokens":   cmd.CacheCreationTokens,
			"cache_read_tokens":       cmd.CacheReadTokens,
			"image_count":             cmd.ImageCount,
			"media_type":              strings.TrimSpace(cmd.MediaType),
			"request_payload_hash":    strings.TrimSpace(cmd.RequestPayloadHash),
		},
		BalancePolicy: service.BalanceLedgerPolicyAllowOverdraft,
	})
	if err != nil {
		return nil, err
	}
	return transaction, nil
}

func usageBillingBalanceLedgerKey(apiKeyID int64, requestID string) string {
	return fmt.Sprintf("usage_billing:%d:%s", apiKeyID, strings.TrimSpace(requestID))
}

func deductUsageBillingBalance(ctx context.Context, tx *sql.Tx, userID int64, amount float64) (float64, bool, error) {
	var newBalance float64
	err := tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance - $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL AND balance >= $1
		RETURNING balance
	`, amount, userID).Scan(&newBalance)
	if err == nil {
		return newBalance, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}

	err = tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance - $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING balance
	`, amount, userID).Scan(&newBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, service.ErrUserNotFound
	}
	if err != nil {
		return 0, false, err
	}
	return newBalance, false, nil
}

func (r *usageBillingRepository) reserveBatchImageBalanceWithLedger(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	transaction, err := r.applyBatchImageBalanceLedgerDelta(ctx, tx, cmd, balanceHoldLedgerSource(cmd, "hold"), -cmd.HoldAmount, cmd.HoldAmount, balanceHoldLedgerDescription(cmd, "hold"), service.BalanceLedgerPolicyRejectNegative)
	if errors.Is(err, service.ErrBalanceLedgerInsufficientBalance) {
		return nil, service.ErrBatchImageInsufficientBalance
	}
	if err != nil {
		return nil, err
	}
	return batchImageBalanceHoldResultFromLedger(transaction), nil
}

func (r *usageBillingRepository) captureBatchImageBalanceWithLedger(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 && cmd.ActualAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	if cmd.ActualAmount-cmd.HoldAmount > 0.00000001 && !cmd.AllowBalanceOverage {
		return nil, service.ErrBatchImageSettlementCostExceedsHold
	}
	balanceDelta := 0.0
	if cmd.HoldAmount > cmd.ActualAmount {
		balanceDelta = cmd.HoldAmount - cmd.ActualAmount
	} else if cmd.ActualAmount > cmd.HoldAmount {
		balanceDelta = -(cmd.ActualAmount - cmd.HoldAmount)
	}
	transaction, err := r.applyBatchImageBalanceLedgerDelta(ctx, tx, cmd, balanceHoldLedgerSource(cmd, "capture"), balanceDelta, -cmd.HoldAmount, balanceHoldLedgerDescription(cmd, "capture"), service.BalanceLedgerPolicyAllowOverdraft)
	if errors.Is(err, service.ErrBalanceLedgerInsufficientBalance) {
		if exists, existsErr := userExistsForBilling(ctx, tx, cmd.UserID); existsErr != nil {
			return nil, existsErr
		} else if !exists {
			return nil, service.ErrUserNotFound
		}
		return nil, errors.New("batch image frozen balance is insufficient")
	}
	if err != nil {
		return nil, err
	}
	return batchImageBalanceHoldResultFromLedger(transaction), nil
}

func (r *usageBillingRepository) releaseBatchImageBalanceWithLedger(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	transaction, err := r.applyBatchImageBalanceLedgerDelta(ctx, tx, cmd, balanceHoldLedgerSource(cmd, "release"), cmd.HoldAmount, -cmd.HoldAmount, balanceHoldLedgerDescription(cmd, "release"), service.BalanceLedgerPolicyRejectNegative)
	if errors.Is(err, service.ErrBalanceLedgerInsufficientBalance) {
		if exists, existsErr := userExistsForBilling(ctx, tx, cmd.UserID); existsErr != nil {
			return nil, existsErr
		} else if !exists {
			return nil, service.ErrUserNotFound
		}
		return nil, errors.New("batch image frozen balance is insufficient")
	}
	if err != nil {
		return nil, err
	}
	return batchImageBalanceHoldResultFromLedger(transaction), nil
}

func (r *usageBillingRepository) applyBatchImageBalanceLedgerDelta(
	ctx context.Context,
	tx *sql.Tx,
	cmd *service.BatchImageBalanceHoldCommand,
	sourceType string,
	balanceDelta float64,
	frozenDelta float64,
	description string,
	balancePolicy string,
) (*service.BalanceTransaction, error) {
	if r == nil || r.balanceLedger == nil {
		return nil, service.ErrBalanceLedgerUnavailable
	}
	metadata := map[string]any{
		"kind":                  strings.TrimSpace(cmd.Kind),
		"request_id":            strings.TrimSpace(cmd.RequestID),
		"hold_request_id":       strings.TrimSpace(cmd.HoldRequestID),
		"capture_request_id":    strings.TrimSpace(cmd.CaptureRequestID),
		"release_request_id":    strings.TrimSpace(cmd.ReleaseRequestID),
		"api_key_id":            cmd.APIKeyID,
		"batch_id":              strings.TrimSpace(cmd.BatchID),
		"hold_amount":           cmd.HoldAmount,
		"actual_amount":         cmd.ActualAmount,
		"allow_balance_overage": cmd.AllowBalanceOverage,
		"request_payload_hash":  strings.TrimSpace(cmd.RequestPayloadHash),
		"request_fingerprint":   strings.TrimSpace(cmd.RequestFingerprint),
	}
	if sourceType != balanceHoldLedgerSource(cmd, "hold") && balanceDelta > 0 {
		holdRequestID := strings.TrimSpace(cmd.HoldRequestID)
		if holdRequestID == "" {
			holdRequestID = service.BatchImageHoldRequestID(cmd.BatchID)
		}
		metadata["restore_ledger_key"] = batchImageBalanceLedgerKey(balanceHoldLedgerSource(cmd, "hold"), cmd.APIKeyID, holdRequestID)
	}
	return r.balanceLedger.ApplyDeltaInSQLTx(ctx, tx, service.BalanceLedgerApplyInput{
		UserID:         cmd.UserID,
		BalanceDelta:   balanceDelta,
		FrozenDelta:    frozenDelta,
		SourceType:     sourceType,
		SourceID:       strings.TrimSpace(cmd.BatchID),
		IdempotencyKey: batchImageBalanceLedgerKey(sourceType, cmd.APIKeyID, cmd.RequestID),
		ActorType:      service.BalanceLedgerActorSystem,
		Description:    description,
		Metadata:       metadata,
		BalancePolicy:  balancePolicy,
		FrozenPolicy:   service.BalanceLedgerPolicyRejectNegative,
	})
}

func balanceHoldLedgerSource(cmd *service.BatchImageBalanceHoldCommand, operation string) string {
	kind := service.BalanceHoldKindImage
	if cmd != nil && strings.EqualFold(strings.TrimSpace(cmd.Kind), service.BalanceHoldKindMobileVideo) {
		kind = service.BalanceHoldKindMobileVideo
	}
	prefix := "image"
	if kind == service.BalanceHoldKindMobileVideo {
		prefix = "video"
	}
	return prefix + "_balance_" + strings.TrimSpace(operation)
}

func balanceHoldLedgerDescription(cmd *service.BatchImageBalanceHoldCommand, operation string) string {
	if cmd != nil && strings.EqualFold(strings.TrimSpace(cmd.Kind), service.BalanceHoldKindMobileVideo) {
		switch operation {
		case "hold":
			return "视频余额预留"
		case "capture":
			return "视频费用结算"
		case "release":
			return "视频预留释放"
		}
	}
	switch operation {
	case "hold":
		return "图片余额预留"
	case "capture":
		return "图片费用结算"
	default:
		return "图片预留释放"
	}
}

func batchImageBalanceLedgerKey(sourceType string, apiKeyID int64, requestID string) string {
	return fmt.Sprintf("%s:%d:%s", strings.TrimSpace(sourceType), apiKeyID, strings.TrimSpace(requestID))
}

func batchImageBalanceHoldResultFromLedger(transaction *service.BalanceTransaction) *service.BatchImageBalanceHoldResult {
	result := &service.BatchImageBalanceHoldResult{}
	if transaction == nil {
		return result
	}
	result.NewBalance = transaction.BalanceAfter
	result.FrozenBalance = transaction.FrozenAfter
	return result
}

func reserveUsageBillingBatchImageBalance(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	var balance, frozen float64
	err := tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance - $1,
			frozen_balance = COALESCE(frozen_balance, 0) + $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL AND balance >= $1
		RETURNING balance, frozen_balance
	`, cmd.HoldAmount, cmd.UserID).Scan(&balance, &frozen)
	if err == nil {
		return &service.BatchImageBalanceHoldResult{NewBalance: &balance, FrozenBalance: &frozen}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if exists, existsErr := userExistsForBilling(ctx, tx, cmd.UserID); existsErr != nil {
		return nil, existsErr
	} else if !exists {
		return nil, service.ErrUserNotFound
	}
	return nil, service.ErrBatchImageInsufficientBalance
}

func captureUsageBillingBatchImageBalance(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 && cmd.ActualAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	if cmd.ActualAmount-cmd.HoldAmount > 0.00000001 && !cmd.AllowBalanceOverage {
		return nil, service.ErrBatchImageSettlementCostExceedsHold
	}
	if err := validateBalanceHoldClaim(ctx, tx, cmd); err != nil {
		return nil, err
	}
	var balance, frozen float64
	err := tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance
				+ CASE WHEN $1 > $2 THEN $1 - $2 ELSE 0 END
				- CASE WHEN $2 > $1 THEN $2 - $1 ELSE 0 END,
			frozen_balance = COALESCE(frozen_balance, 0) - $1,
			updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL AND COALESCE(frozen_balance, 0) >= $1
		RETURNING balance, frozen_balance
	`, cmd.HoldAmount, cmd.ActualAmount, cmd.UserID).Scan(&balance, &frozen)
	if err == nil {
		return &service.BatchImageBalanceHoldResult{NewBalance: &balance, FrozenBalance: &frozen}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if exists, existsErr := userExistsForBilling(ctx, tx, cmd.UserID); existsErr != nil {
		return nil, existsErr
	} else if !exists {
		return nil, service.ErrUserNotFound
	}
	return nil, errors.New("batch image frozen balance is insufficient")
}

func releaseUsageBillingBatchImageBalance(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	if cmd.HoldAmount <= 0 {
		return &service.BatchImageBalanceHoldResult{}, nil
	}
	// 释放前校验该 job 确实预留过 hold（hold request id 已被 claim），
	// 防止从未成功冻结的 job 触发"幻影释放"，从其他用户的冻结资金池中凭空生成余额。
	if err := validateBalanceHoldClaim(ctx, tx, cmd); err != nil {
		if errors.Is(err, service.ErrUsageBillingHoldNotFound) {
			if strings.TrimSpace(cmd.HoldRequestID) != "" &&
				strings.TrimSpace(cmd.HoldRequestID) != service.BatchImageHoldRequestID(cmd.BatchID) {
				return nil, err
			}
			logger.LegacyPrintf("repository.usage_billing", "[BatchImage] release skipped, hold was never reserved: batch=%s", cmd.BatchID)
			return &service.BatchImageBalanceHoldResult{}, nil
		}
		return nil, err
	}
	var balance, frozen float64
	err := tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance + $1,
			frozen_balance = COALESCE(frozen_balance, 0) - $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL AND COALESCE(frozen_balance, 0) >= $1
		RETURNING balance, frozen_balance
	`, cmd.HoldAmount, cmd.UserID).Scan(&balance, &frozen)
	if err == nil {
		return &service.BatchImageBalanceHoldResult{NewBalance: &balance, FrozenBalance: &frozen}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if exists, existsErr := userExistsForBilling(ctx, tx, cmd.UserID); existsErr != nil {
		return nil, existsErr
	} else if !exists {
		return nil, service.ErrUserNotFound
	}
	return nil, errors.New("batch image frozen balance is insufficient")
}

func validateBalanceHoldClaim(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand) error {
	holdRequestID := strings.TrimSpace(cmd.HoldRequestID)
	if holdRequestID == "" {
		holdRequestID = service.BatchImageHoldRequestID(cmd.BatchID)
	}
	held, err := batchImageHoldClaimExists(ctx, tx, holdRequestID, cmd.APIKeyID)
	if err != nil {
		return err
	}
	if !held {
		return service.ErrUsageBillingHoldNotFound
	}
	return nil
}

// batchImageHoldClaimExists 检查 hold request id 是否已在 dedup（或归档）表中被 claim，
// 即该 batch 的冻结操作确实成功提交过。
func batchImageHoldClaimExists(ctx context.Context, tx *sql.Tx, holdRequestID string, apiKeyID int64) (bool, error) {
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM usage_billing_dedup
		WHERE request_id = $1 AND api_key_id = $2
	`, holdRequestID, apiKeyID).Scan(&exists)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	err = tx.QueryRowContext(ctx, `
		SELECT 1
		FROM usage_billing_dedup_archive
		WHERE request_id = $1 AND api_key_id = $2
	`, holdRequestID, apiKeyID).Scan(&exists)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return false, err
}

func userExistsForBilling(ctx context.Context, tx *sql.Tx, userID int64) (bool, error) {
	var exists int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func incrementUsageBillingAPIKeyQuota(ctx context.Context, tx *sql.Tx, apiKeyID int64, amount float64) (bool, error) {
	var exhausted bool
	err := tx.QueryRowContext(ctx, `
		UPDATE api_keys
		SET quota_used = quota_used + $1,
			status = CASE
				WHEN quota > 0
					AND status = $3
					AND quota_used < quota
					AND quota_used + $1 >= quota
				THEN $4
				ELSE status
			END,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING quota > 0 AND quota_used >= quota AND quota_used - $1 < quota
	`, amount, apiKeyID, service.StatusAPIKeyActive, service.StatusAPIKeyQuotaExhausted).Scan(&exhausted)
	if errors.Is(err, sql.ErrNoRows) {
		return false, service.ErrAPIKeyNotFound
	}
	if err != nil {
		return false, err
	}
	return exhausted, nil
}

func incrementUsageBillingAPIKeyRateLimit(ctx context.Context, tx *sql.Tx, apiKeyID int64, cost float64) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE api_keys SET
			usage_5h = CASE WHEN window_5h_start IS NOT NULL AND window_5h_start + INTERVAL '5 hours' <= NOW() THEN $1 ELSE usage_5h + $1 END,
			usage_1d = CASE WHEN window_1d_start IS NOT NULL AND window_1d_start + INTERVAL '24 hours' <= NOW() THEN $1 ELSE usage_1d + $1 END,
			usage_7d = CASE WHEN window_7d_start IS NOT NULL AND window_7d_start + INTERVAL '7 days' <= NOW() THEN $1 ELSE usage_7d + $1 END,
			window_5h_start = CASE WHEN window_5h_start IS NULL OR window_5h_start + INTERVAL '5 hours' <= NOW() THEN NOW() ELSE window_5h_start END,
			window_1d_start = CASE WHEN window_1d_start IS NULL OR window_1d_start + INTERVAL '24 hours' <= NOW() THEN date_trunc('day', NOW()) ELSE window_1d_start END,
			window_7d_start = CASE WHEN window_7d_start IS NULL OR window_7d_start + INTERVAL '7 days' <= NOW() THEN date_trunc('day', NOW()) ELSE window_7d_start END,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`, cost, apiKeyID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrAPIKeyNotFound
	}
	return nil
}

func incrementUsageBillingAccountQuota(ctx context.Context, tx *sql.Tx, accountID int64, amount float64) (*service.AccountQuotaState, error) {
	rows, err := tx.QueryContext(ctx,
		`UPDATE accounts SET extra = (
			COALESCE(extra, '{}'::jsonb)
			|| jsonb_build_object('quota_used', COALESCE((extra->>'quota_used')::numeric, 0) + $1)
			|| CASE WHEN COALESCE((extra->>'quota_daily_limit')::numeric, 0) > 0 THEN
				jsonb_build_object(
					'quota_daily_used',
					CASE WHEN `+dailyExpiredExpr+`
					THEN $1
					ELSE COALESCE((extra->>'quota_daily_used')::numeric, 0) + $1 END,
					'quota_daily_start',
					CASE WHEN `+dailyExpiredExpr+`
					THEN `+nowUTC+`
					ELSE COALESCE(extra->>'quota_daily_start', `+nowUTC+`) END
				)
				|| CASE WHEN `+dailyExpiredExpr+` AND `+nextDailyResetAtExpr+` IS NOT NULL
				   THEN jsonb_build_object('quota_daily_reset_at', `+nextDailyResetAtExpr+`)
				   ELSE '{}'::jsonb END
			ELSE '{}'::jsonb END
			|| CASE WHEN COALESCE((extra->>'quota_weekly_limit')::numeric, 0) > 0 THEN
				jsonb_build_object(
					'quota_weekly_used',
					CASE WHEN `+weeklyExpiredExpr+`
					THEN $1
					ELSE COALESCE((extra->>'quota_weekly_used')::numeric, 0) + $1 END,
					'quota_weekly_start',
					CASE WHEN `+weeklyExpiredExpr+`
					THEN `+nowUTC+`
					ELSE COALESCE(extra->>'quota_weekly_start', `+nowUTC+`) END
				)
				|| CASE WHEN `+weeklyExpiredExpr+` AND `+nextWeeklyResetAtExpr+` IS NOT NULL
				   THEN jsonb_build_object('quota_weekly_reset_at', `+nextWeeklyResetAtExpr+`)
				   ELSE '{}'::jsonb END
			ELSE '{}'::jsonb END
		), updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING
			COALESCE((extra->>'quota_used')::numeric, 0),
			COALESCE((extra->>'quota_limit')::numeric, 0),
			COALESCE((extra->>'quota_daily_used')::numeric, 0),
			COALESCE((extra->>'quota_daily_limit')::numeric, 0),
			COALESCE((extra->>'quota_weekly_used')::numeric, 0),
			COALESCE((extra->>'quota_weekly_limit')::numeric, 0)`,
		amount, accountID)
	if err != nil {
		return nil, err
	}

	var state service.AccountQuotaState
	if rows.Next() {
		if err := rows.Scan(
			&state.TotalUsed, &state.TotalLimit,
			&state.DailyUsed, &state.DailyLimit,
			&state.WeeklyUsed, &state.WeeklyLimit,
		); err != nil {
			_ = rows.Close()
			return nil, err
		}
	} else {
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
		return nil, service.ErrAccountNotFound
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	// 必须在执行下一条 SQL 前显式关闭 rows：pq 驱动在同一连接上
	// 不允许前一条查询的结果集未耗尽时启动新查询，否则会返回
	// "unexpected Parse response" 错误。
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// 任意维度额度在本次递增中从"未超"跨越到"已超"时，必须刷新调度快照，
	// 否则 Redis 中缓存的 Account 仍显示旧的 used 值，后续请求会继续选中本账号，
	// 最终观察到 daily_used / weekly_used 大幅超过配置的 limit。
	// 对于日/周额度，即使本次触发了周期重置（pre=0、post=amount），
	// 判定式 (post-amount) < limit 同样成立，逻辑与总额度保持一致。
	crossedTotal := state.TotalLimit > 0 && state.TotalUsed >= state.TotalLimit && (state.TotalUsed-amount) < state.TotalLimit
	crossedDaily := state.DailyLimit > 0 && state.DailyUsed >= state.DailyLimit && (state.DailyUsed-amount) < state.DailyLimit
	crossedWeekly := state.WeeklyLimit > 0 && state.WeeklyUsed >= state.WeeklyLimit && (state.WeeklyUsed-amount) < state.WeeklyLimit
	if crossedTotal || crossedDaily || crossedWeekly {
		if err := enqueueSchedulerOutbox(ctx, tx, service.SchedulerOutboxEventAccountChanged, &accountID, nil, nil); err != nil {
			logger.LegacyPrintf("repository.usage_billing", "[SchedulerOutbox] enqueue quota exceeded failed: account=%d err=%v", accountID, err)
			return nil, err
		}
	}
	return &state, nil
}

func ledgerBillingIntent(cmd *service.UsageBillingCommand) requestledger.BillingIntent {
	return requestledger.BillingIntent{RequestID: cmd.RequestID, APIKeyID: cmd.APIKeyID, UserID: cmd.UserID, Fingerprint: cmd.RequestFingerprint, SubscriptionID: cmd.SubscriptionID, PackageEntitlementID: cmd.PackageEntitlementID}
}
