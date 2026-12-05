package repository

import (
	"context"
	"encoding/json"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// ReadAccountOpsProviders projects the provider catalog's stored wallet
// observations without loading authorization or initiating collection.
func (r *accountRepository) ReadAccountOpsProviders(ctx context.Context, ids []int64) ([]service.MatureProvider, error) {
	providers := []service.MatureProvider{}
	if len(ids) == 0 {
		return providers, nil
	}
	rawIDs, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	executor := r.sql
	if tx := dbent.TxFromContext(ctx); tx != nil {
		executor = tx.Client()
	}
	rows, err := executor.QueryContext(ctx, `
		SELECT id, status, metrics, observed_at, refresh_interval_seconds FROM mature_providers
		WHERE id IN (SELECT jsonb_array_elements_text($1::jsonb)::bigint)
	`, string(rawIDs))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var provider service.MatureProvider
		var metrics []byte
		if err := rows.Scan(&provider.ID, &provider.Status, &metrics, &provider.ObservedAt, &provider.RefreshIntervalSeconds); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(metrics, &provider.Metrics); err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	return providers, rows.Err()
}
