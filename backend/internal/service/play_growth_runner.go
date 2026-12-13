package service

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/rollout"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/google/uuid"
)

const (
	playGrowthRunnerInterval    = 5 * time.Minute
	teamRewardSettlementLockKey = "play:team_reward:settlement"
	teamRewardSettlementLockTTL = 15 * time.Minute
)

// PlayGrowthRunner settles expired daily arena periods and purges expired image studio jobs.
type PlayGrowthRunner struct {
	playService *PlayService
	imageStudio *ImageStudioService
	affiliate   *AffiliateService
	lockCache   LeaderLockCache
	db          *sql.DB
	ownerID     string
	mu          sync.Mutex
	cancel      context.CancelFunc
	done        chan struct{}
}

func NewPlayGrowthRunner(
	playService *PlayService,
	imageStudio *ImageStudioService,
	affiliate *AffiliateService,
	lockCache LeaderLockCache,
	db *sql.DB,
) *PlayGrowthRunner {
	return &PlayGrowthRunner{
		playService: playService,
		imageStudio: imageStudio,
		affiliate:   affiliate,
		lockCache:   lockCache,
		db:          db,
		ownerID:     uuid.NewString(),
	}
}

func (r *PlayGrowthRunner) Start() {
	if r == nil || r.playService == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.done = make(chan struct{})
	go func() {
		defer close(r.done)
		ticker := time.NewTicker(playGrowthRunnerInterval)
		defer ticker.Stop()
		r.runOnce(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				r.runOnce(ctx)
			}
		}
	}()
}

func (r *PlayGrowthRunner) Stop() {
	if r == nil {
		return
	}
	r.mu.Lock()
	cancel := r.cancel
	done := r.done
	r.cancel = nil
	r.done = nil
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (r *PlayGrowthRunner) runOnce(ctx context.Context) {
	if r.playService != nil {
		now := time.Now().In(timezone.Location())
		if stalled, err := r.playService.FindStalledTeamRewardSettlements(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] inspect stalled team settlements: %v", err)
		} else {
			for _, settlement := range stalled {
				logger.LegacyPrintf("play.growth_runner", "[ALERT] team reward settlement stalled for over 30 minutes: settlement_id=%d team_id=%d period=%s", settlement.ID, settlement.TeamID, settlement.PeriodStart.Format("2006-01"))
			}
		}
		if n, err := r.playService.ExpireDueTeamJoinApplications(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] expire team join applications: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] expired %d team join applications", n)
		}
		if err := r.playService.PrepareCurrentTeamCompetitionSeason(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] prepare current team competition season: %v", err)
		}
		if _, err := r.playService.PrepareCurrentArenaMonthlySeason(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] prepare monthly arena season: %v", err)
		}
		if _, err := r.playService.PrepareCurrentArenaDailySeason(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] prepare daily arena season: %v", err)
		}
		if n, err := r.playService.SettleExpiredDailyArenaPeriods(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settle daily periods: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settled %d daily arena periods", n)
		}
		if n, err := r.playService.SettleExpiredMonthlyArenaPeriods(ctx, now); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settle monthly periods: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settled %d monthly arena periods", n)
		}
		release, ok := tryAcquireSingletonLeaderLock(
			ctx,
			r.lockCache,
			r.db,
			teamRewardSettlementLockKey,
			r.ownerID,
			teamRewardSettlementLockTTL,
		)
		if ok {
			if n, err := r.playService.SettleDueTeamRewardMonths(ctx, now); err != nil {
				logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settle team rewards: %v", err)
			} else if n > 0 {
				logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] settled %d team reward months", n)
			}
			release()
		}
	}
	if r.imageStudio != nil {
		if n, err := r.imageStudio.ReconcileBilling(ctx, 100); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] reconcile image studio billing: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] reconciled %d image studio billing records", n)
		}
		if n, err := r.imageStudio.PurgeExpiredJobs(ctx, time.Now()); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] purge image studio jobs: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] purged %d expired image studio jobs", n)
		}
	}
	if r.affiliate != nil {
		if campaigns := r.affiliate.ReferralCampaign(); campaigns != nil {
			if n, err := campaigns.AdvanceDueCampaigns(ctx, time.Now().UTC()); err != nil {
				logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] advance referral campaigns: %v", err)
			} else if n > 0 {
				logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] advanced %d referral campaigns", n)
			}
		}
		if n, err := r.affiliate.ProcessReferralReconcileQueue(ctx, 100); err != nil {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] reconcile referral rewards: %v", err)
		} else if n > 0 {
			logger.LegacyPrintf("play.growth_runner", "[PlayGrowthRunner] reconciled %d referral reward orders", n)
		}
	}
}

func ProvidePlayGrowthRunner(
	playService *PlayService,
	imageStudio *ImageStudioService,
	affiliate *AffiliateService,
	lockCache LeaderLockCache,
	db *sql.DB,
) *PlayGrowthRunner {
	svc := NewPlayGrowthRunner(playService, imageStudio, affiliate, lockCache, db)
	rollout.Singleton(svc.Start)
	return svc
}
