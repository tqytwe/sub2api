package service

import (
	"context"
	"encoding/json"
)

// RequestTimings returns the bounded diagnostic traces recorded for one usage log.
// The admin handler is responsible for authorization before calling this method.
func (s *UsageService) RequestTimings(ctx context.Context, usageLogID int64) ([]json.RawMessage, error) {
	reader, ok := s.usageRepo.(interface {
		RequestTimings(context.Context, int64) ([]json.RawMessage, error)
	})
	if !ok {
		return []json.RawMessage{}, nil
	}
	return reader.RequestTimings(ctx, usageLogID)
}
