package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

type todayStatsRepo struct {
	UsageLogRepository
	stats map[int64]*usagestats.AccountStats
	err   error
}

func (r *todayStatsRepo) GetAccountTodayStats(_ context.Context, id int64) (*usagestats.AccountStats, error) {
	return r.stats[id], r.err
}

type todayStatsBatchRepo struct {
	todayStatsRepo
	start time.Time
	ids   []int64
}

func (r *todayStatsBatchRepo) GetAccountWindowStatsBatch(_ context.Context, ids []int64, start time.Time) (map[int64]*usagestats.AccountStats, error) {
	r.start = start
	r.ids = append([]int64(nil), ids...)
	return r.stats, r.err
}

func TestAccountUsageService_TodayStatsPreservesCostSemantics(t *testing.T) {
	// Encode different account, standard and billed costs. A real zero is supplied
	// by the repository. No account metadata or lifetime-history query is needed.
	stats := map[int64]*usagestats.AccountStats{
		17: {Requests: 2, Tokens: 100, Cost: 3, StandardCost: 5, UserCost: 7},
		18: {},
	}
	repo := &todayStatsBatchRepo{todayStatsRepo: todayStatsRepo{stats: stats}}
	svc := &AccountUsageService{usageLogRepo: repo}
	before := timezone.Today()
	batch, err := svc.GetTodayStatsBatch(context.Background(), []int64{18, 17, 17, 0, -1})
	require.NoError(t, err)
	require.Len(t, batch, 2)
	require.Equal(t, []int64{17, 18}, repo.ids)
	require.True(t, repo.start.Equal(before) || repo.start.Equal(timezone.Today()))
	require.Equal(t, &WindowStats{Requests: 2, Tokens: 100, Cost: 3, StandardCost: 5, UserCost: 7, UpdatedAt: batch[17].UpdatedAt, LifetimeStatus: "unavailable"}, batch[17])
	require.NotNil(t, batch[17].UpdatedAt)
	require.Equal(t, &WindowStats{UpdatedAt: batch[17].UpdatedAt, LifetimeStatus: "unavailable"}, batch[18])

	svc = &AccountUsageService{usageLogRepo: &todayStatsRepo{stats: stats}}
	single, err := svc.GetTodayStats(context.Background(), 17)
	require.NoError(t, err)
	want := *batch[17]
	want.UpdatedAt = single.UpdatedAt
	require.Equal(t, &want, single)
}

func TestAccountUsageService_TodayStatsDoesNotInventZero(t *testing.T) {
	readErr := errors.New("today unavailable")
	for name, repo := range map[string]UsageLogRepository{
		"failed single":  &todayStatsRepo{err: readErr},
		"failed batch":   &todayStatsBatchRepo{todayStatsRepo: todayStatsRepo{err: readErr}},
		"missing single": &todayStatsRepo{},
		"missing batch":  &todayStatsBatchRepo{},
	} {
		t.Run(name, func(t *testing.T) {
			svc := &AccountUsageService{usageLogRepo: repo}
			stats, err := svc.GetTodayStats(context.Background(), 17)
			require.Error(t, err)
			if name == "failed single" || name == "failed batch" {
				require.ErrorIs(t, err, readErr)
			}
			require.Nil(t, stats)
		})
	}
}

func TestAccountUsageService_TodayStatsBatchValidatesIDsBeforeQueries(t *testing.T) {
	// A service without a repository panics if validation lets a query through.
	svc := &AccountUsageService{}
	stats, err := svc.GetTodayStatsBatch(context.Background(), []int64{0, -1})
	require.NoError(t, err)
	require.Empty(t, stats)

	stats, err = svc.GetTodayStatsBatch(context.Background(), make([]int64, 1001))
	require.Error(t, err)
	require.Nil(t, stats)
}
