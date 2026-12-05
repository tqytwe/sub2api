package service

import (
	"context"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/robfig/cron/v3"
)

const scheduledTestDefaultMaxWorkers = 10

// ScheduledTestRunnerService periodically scans due test plans and executes them.
type ScheduledTestRunnerService struct {
	oauth429Repo  OAuth429Repository
	oauth429Slots interface {
		AcquireAccountSlot(context.Context, int64, int) (*AcquireResult, error)
	}
	oauth429PlanSlots         chan struct{}
	oauth429Cancel            context.CancelFunc
	oauth429WG                sync.WaitGroup
	oauth429Start             sync.Once
	oauth429Mu                sync.Mutex
	oauth429Stopped           bool
	runOAuth429Probe          func(context.Context, int64, string, string, string) (*ScheduledTestResult, error)
	planRepo                  ScheduledTestPlanRepository
	scheduledSvc              *ScheduledTestService
	accountTestSvc            *AccountTestService
	rateLimitSvc              *RateLimitService
	qualityJudge              *qualityJevJudge
	qualityTrigger            *quality5xxTrigger
	triggerCancel             context.CancelFunc
	triggerWG                 sync.WaitGroup
	runQualityProbe           func(context.Context, int64, string, string) (*ScheduledTestResult, error)
	runQualityProbeWithEffort func(context.Context, int64, string, string, string) (*ScheduledTestResult, error)
	runPelican                func(context.Context, int64, string, *PelicanTestConfig) (*ScheduledTestResult, error)
	candyService              *ChannelMonitorV2CandyService
	pelicanGroupTests         *PelicanGroupTestService
	cfg                       *config.Config

	cron      *cron.Cron
	startOnce sync.Once
	stopOnce  sync.Once
}

// NewScheduledTestRunnerService creates a new runner.
func NewScheduledTestRunnerService(
	planRepo ScheduledTestPlanRepository,
	scheduledSvc *ScheduledTestService,
	accountTestSvc *AccountTestService,
	rateLimitSvc *RateLimitService,
	cfg *config.Config,
	moderationSvc *ContentModerationService,
) *ScheduledTestRunnerService {
	s := &ScheduledTestRunnerService{
		planRepo:                  planRepo,
		scheduledSvc:              scheduledSvc,
		accountTestSvc:            accountTestSvc,
		rateLimitSvc:              rateLimitSvc,
		qualityJudge:              newQualityJevJudge(moderationSvc, accountTestSvc),
		runQualityProbe:           accountTestSvc.RunQualityProbeBackground,
		runQualityProbeWithEffort: accountTestSvc.RunQualityProbeWithEffortBackground,
		runPelican:                accountTestSvc.RunPelicanBackground,
		runOAuth429Probe:          accountTestSvc.RunQualityProbeWithEffortBackground,
		cfg:                       cfg,
	}
	if rateLimitSvc != nil {
		s.qualityTrigger = rateLimitSvc.qualityTrigger
	}
	return s
}

// BindOAuth429Worker supplies the durable queue and existing account admission service before Start.
func (s *ScheduledTestRunnerService) BindOAuth429Worker(repo OAuth429Repository, slots *ConcurrencyService) {
	if repo == nil || slots == nil {
		return
	}
	s.oauth429Repo = repo
	s.oauth429Slots = slots
	s.oauth429PlanSlots = make(chan struct{}, scheduledTestDefaultMaxWorkers)
}

// Start begins the cron ticker (every minute).
func (s *ScheduledTestRunnerService) Start() {
	if s == nil {
		return
	}
	s.startOnce.Do(func() {
		loc := time.Local
		if s.cfg != nil {
			if parsed, err := time.LoadLocation(s.cfg.Timezone); err == nil && parsed != nil {
				loc = parsed
			}
		}

		c := cron.New(cron.WithParser(scheduledTestCronParser), cron.WithLocation(loc))
		_, err := c.AddFunc("* * * * *", func() { s.runScheduled() })
		if err != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] not started (invalid schedule): %v", err)
			return
		}
		s.cron = c
		s.cron.Start()
		s.startQualityTriggers()
		s.StartOAuth429Worker()
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] started (tick=every minute)")
	})
}

// Stop gracefully shuts down the cron scheduler.
func (s *ScheduledTestRunnerService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		s.oauth429Mu.Lock()
		s.oauth429Stopped = true
		if s.oauth429Cancel != nil {
			s.oauth429Cancel()
		}
		s.oauth429Mu.Unlock()
		s.oauth429WG.Wait()
		if s.triggerCancel != nil {
			s.triggerCancel()
		}
		if s.cron != nil {
			ctx := s.cron.Stop()
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
				logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] cron stop timed out")
			}
		}
		s.triggerWG.Wait()
		if s.qualityTrigger != nil && s.qualityTrigger.queue != nil {
			_ = s.qualityTrigger.queue.Close()
		}
	})
}

func (s *ScheduledTestRunnerService) runScheduled() {
	// Delay 10s so execution lands at ~:10 of each minute instead of :00.
	time.Sleep(10 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	now := time.Now()
	s.finalizeQualityBatches(ctx)
	if s.candyService != nil {
		s.candyService.RunDue(ctx, now)
	}
	if s.pelicanGroupTests != nil {
		s.pelicanGroupTests.RunDue(ctx, now)
		s.pelicanGroupTests.Cleanup(ctx, now)
	}
	if s.scheduledSvc != nil {
		if created, err := s.scheduledSvc.SyncQualityTemplates(ctx); err != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality template sync error: %v", err)
		} else if created > 0 {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality templates added %d rules", created)
		}
	}
	plans, err := s.planRepo.ListDue(ctx, now)
	if err != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] ListDue error: %v", err)
		return
	}
	if len(plans) == 0 {
		return
	}

	logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] found %d due plans", len(plans))

	sem := make(chan struct{}, scheduledTestDefaultMaxWorkers)
	var wg sync.WaitGroup

	for _, plan := range plans {
		sem <- struct{}{}
		wg.Add(1)
		go func(p *ScheduledTestPlan) {
			defer wg.Done()
			defer func() { <-sem }()
			s.runOnePlan(ctx, p)
		}(plan)
	}

	wg.Wait()
	s.finalizeQualityBatches(ctx)
}

func (s *ScheduledTestRunnerService) finalizeQualityBatches(ctx context.Context) {
	if repo, ok := s.planRepoForQuality().(QualitySharedBatchRepository); ok {
		if err := repo.FinalizeQualityBatches(ctx); err != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality batch finalize failed: %v", err)
		}
	}
}

func (s *ScheduledTestRunnerService) SetChannelMonitorV2CandyService(candy *ChannelMonitorV2CandyService) {
	if s != nil {
		s.candyService = candy
	}
}

func (s *ScheduledTestRunnerService) SetPelicanGroupTestService(pelican *PelicanGroupTestService) {
	if s != nil {
		s.pelicanGroupTests = pelican
	}
}

func (s *ScheduledTestRunnerService) runOnePlan(ctx context.Context, plan *ScheduledTestPlan) {
	if plan.PelicanConfig != nil && plan.PelicanConfig.Quality != nil {
		s.runQualityPlan(ctx, plan)
		return
	}
	if isPelicanSVGConfig(plan.PelicanConfig) {
		s.runPelicanPlan(ctx, plan)
		return
	}
	result, err := s.accountTestSvc.RunTestBackground(ctx, plan.AccountID, plan.ModelID)
	if err != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d RunTestBackground error: %v", plan.ID, err)
		return
	}

	saved, saveErr := s.scheduledSvc.saveResult(ctx, plan.ID, plan.MaxResults, result)
	if saveErr != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d SaveResult error: %v", plan.ID, saveErr)
	}
	if !saved {
		return
	}
	if result.Status == "success" {
		result.grokRecovery.complete(ctx, s.accountTestSvc.accountRepo)
		if plan.AutoRecover && s.rateLimitSvc != nil {
			if result.grokRecovery != nil && result.grokRecovery.observed {
				_, err := s.rateLimitSvc.RecoverAccountState(ctx, plan.AccountID, AccountRecoveryOptions{preserveGrokRuntimeState: true})
				if err != nil {
					logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d auto-recover failed: %v", plan.ID, err)
				}
			} else {
				s.tryRecoverAccount(ctx, plan.AccountID, plan.ID)
			}
		}
	}

	nextRun, err := computeNextRun(plan.CronExpression, time.Now())
	if err != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d computeNextRun error: %v", plan.ID, err)
		return
	}

	if err := s.planRepo.UpdateAfterRun(ctx, plan.ID, time.Now(), nextRun); err != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d UpdateAfterRun error: %v", plan.ID, err)
	}
}

func (s *ScheduledTestRunnerService) runQualityPlan(ctx context.Context, plan *ScheduledTestPlan) bool {
	now := time.Now()
	leaseUntil := now.Add(15 * time.Minute).Truncate(time.Microsecond)
	claimVersion, claimed, err := s.scheduledSvc.ClaimQualityRun(ctx, plan, leaseUntil)
	if err != nil || !claimed {
		if err != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d claim failed: %v", plan.ID, err)
		}
		return false
	}
	plan.UpdatedAt = claimVersion
	plan.RunningUntil = &leaseUntil
	available, quotaErr := s.qualityTemplateQuotaAvailable(ctx, plan)
	if quotaErr != nil || !available {
		next, nextErr := computeNextRun(plan.CronExpression, time.Now())
		if repo, ok := s.planRepoForQuality().(QualityQuotaSkipRepository); ok && nextErr == nil {
			finishCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := repo.FinishQuotaSkippedQuality(finishCtx, plan, next); err != nil {
				logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d quota-skip release failed: %v", plan.ID, err)
			}
		}
		return false
	}
	snapshot := cloneQualityPelicanConfig(plan.PelicanConfig)
	snapshot.TriggerSource = plan.TriggerSource
	if snapshot.TriggerSource == "" {
		snapshot.TriggerSource = "scheduled"
		if plan.ManualQualityRun {
			snapshot.TriggerSource = "manual"
		}
	}
	plan.PelicanConfig = snapshot
	ctx = context.WithValue(ctx, qualityIsolationProbeKey{}, true)
	var batchRepo QualitySharedBatchRepository
	if snapshot.QuestionKind == QualityRandomQuestionKind {
		repo, ok := s.planRepoForQuality().(QualitySharedBatchRepository)
		candidate, batchErr := newQualitySharedBatch(now)
		var batch *QualitySharedBatch
		if ok && batchErr == nil {
			batch, batchErr = repo.StartQualityBatch(ctx, candidate, plan, leaseUntil)
		}
		if !ok || batchErr != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d shared batch unavailable", plan.ID)
			// No paid request occurs without durable participation. Release the
			// claim with the normal next schedule rather than retrying in a loop.
			next, e := computeNextRun(plan.CronExpression, time.Now())
			if e == nil {
				_ = s.scheduledSvc.finishQualityPlan(ctx, plan, now, next)
			}
			return false
		}
		batchRepo = repo
		ctx = context.WithValue(ctx, qualitySharedBatchContextKey{}, batch)
	}

	results, outcome := s.runQualityRound(ctx, plan, now)
	if plan.TriggerObservedAt != nil && s.qualityTrigger != nil && !s.qualityTrigger.signalIsCurrent(ctx, plan.AccountID, *plan.TriggerObservedAt) {
		// A newer real failure cannot be cleared by this older probe. Completed
		// incorrect answers may still isolate; correct samples cannot restore.
		plan.PelicanConfig.Quality.AutoRestore = false
		if outcome == "passed" {
			outcome = "inconclusive"
		}
	}

	saveCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if snapshot.QuestionKind == QualityRandomQuestionKind {
		run := &QualityBatchRun{Plan: plan, Until: leaseUntil, Apply: true, Trigger: plan.TriggerSource, ObservedAt: plan.TriggerObservedAt, Results: results, OAuth401: QualityOAuth401Evidence(plan, results)}
		for _, result := range results {
			result.PlanID = plan.ID
			sanitizeQualityResult(result)
		}
		if err := batchRepo.CollectQualityBatch(saveCtx, run); err != nil {
			logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d batch collection failed: %v", plan.ID, err)
			return false
		}
		return true // Finalization owns the delayed action and lease completion.
	}
	action, actionErr := s.scheduledSvc.CommitQualityRound(saveCtx, plan, outcome, results)
	if actionErr != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d outcome apply failed: %v", plan.ID, actionErr)
		return false
	}
	if action == "stale_run" || action == "account_deleted" || action == "oauth401_rule_deleted" {
		return false
	}
	if action != "stale_run" && action != "account_deleted" && action != "oauth401_rule_deleted" {
		s.reviewDegradationCandyRound(ctx, plan, leaseUntil, results)
	}
	for _, result := range results {
		result.QualityAction = action
	}
	nextRun, nextErr := computeNextRun(plan.CronExpression, time.Now())
	if nextErr != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d computeNextRun failed: %v", plan.ID, nextErr)
		return false
	}
	if finishErr := s.scheduledSvc.finishQualityPlan(saveCtx, plan, now, nextRun); finishErr != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "quality plan=%d finish failed: %v", plan.ID, finishErr)
		return false
	}
	return true
}

func (s *ScheduledTestRunnerService) planRepoForQuality() ScheduledTestPlanRepository {
	if s.planRepo != nil {
		return s.planRepo
	}
	return s.scheduledSvc.planRepo
}

// runQualityRound runs the frozen target set without changing rule identity.
// Model jobs are interleaved so a slow target cannot monopolize all workers.
func (s *ScheduledTestRunnerService) runQualityRound(ctx context.Context, plan *ScheduledTestPlan, startedAt time.Time) ([]*ScheduledTestResult, string) {
	config := cloneQualityPelicanConfig(plan.PelicanConfig)
	round := NewQualityRoundID()
	if err := validateQualityConfig(config); err != nil {
		result, judgment, outcome := unsupportedQualityConfigResult(config, startedAt)
		result.QualityJudgment = judgment
		result.QualityRoundID = round
		return []*ScheduledTestResult{result}, outcome
	}
	models := QualityProbeModels(plan)
	config.ModelIDs = qualityProbeModelIDs(models)
	var sharedSamples []*PelicanTestConfig
	if config.QuestionKind == QualityRandomQuestionKind {
		batch, _ := ctx.Value(qualitySharedBatchContextKey{}).(*QualitySharedBatch)
		var err error
		sharedSamples, err = sharedQualitySamples(config, batch)
		if err != nil {
			result, judgment, outcome := unsupportedQualityConfigResult(config, startedAt)
			result.QualityJudgment, result.QualityRoundID = judgment, round
			return []*ScheduledTestResult{result}, outcome
		}
	}
	count := len(models) * QualityProbeParallelCount(config)
	results := make([]*ScheduledTestResult, count)
	outcomes := make([]string, count)
	jobs := make(chan int, count)
	for i := 0; i < count; i++ {
		jobs <- i
	}
	close(jobs)
	workers := min(count, qualityProbeMaxWorkers)
	if config.Quality.Judge.Kind == "jev" && s.qualityJudge != nil {
		workers = min(workers, cap(s.qualityJudge.slots))
	}
	var probes sync.WaitGroup
	for i := 0; i < workers; i++ {
		probes.Add(1)
		go func() {
			defer probes.Done()
			for index := range jobs {
				sampleConfig := cloneQualityPelicanConfig(config)
				if len(sharedSamples) > 0 {
					sampleConfig = cloneQualityPelicanConfig(sharedSamples[index/len(models)])
				}
				sampleConfig.ModelID = models[index%len(models)]
				if sampleConfig.QuestionKind == QualityCialloQuestionKind {
					results[index], outcomes[index] = s.runCialloQualitySample(ctx, plan.AccountID, sampleConfig)
					results[index].QualityRoundID = round
					continue
				}
				probeStart := time.Now()
				var result *ScheduledTestResult
				err := ctx.Err()
				if sampleConfig.QualityBatch != nil && !probeStart.Before(sampleConfig.QualityBatch.StartDeadline) {
					err = context.DeadlineExceeded
				}
				evidence := &qualityProbeEvidence{Batch: sampleConfig.QualityBatch}
				probeCtx := context.WithValue(ctx, qualityProbeEvidenceKey{}, evidence)
				if err == nil {
					if s.runQualityProbeWithEffort != nil {
						result, err = s.runQualityProbeWithEffort(probeCtx, plan.AccountID, sampleConfig.ModelID, sampleConfig.Prompt, sampleConfig.ReasoningEffort)
					} else {
						result, err = s.runQualityProbe(probeCtx, plan.AccountID, sampleConfig.ModelID, sampleConfig.Prompt)
					}
				}
				if err != nil || result == nil {
					result = &ScheduledTestResult{Status: "failed", ErrorMessage: "probe_failed", StartedAt: probeStart, FinishedAt: time.Now()}
				}
				sampleConfig.QualityHTTPStatus, sampleConfig.Quality429Streak = result.qualityHTTPStatus, 0
				result.PelicanConfig = sampleConfig
				if sampleConfig.Quality.Judge.Kind == "jev" {
					result.QualityJudgment, outcomes[index] = s.judgeQualityProbeWithJev(ctx, result, sampleConfig)
				} else {
					result.QualityJudgment, outcomes[index] = judgeQualityProbe(result, sampleConfig)
				}
				// Classify own-credential 401 evidence before service-side redaction.
				result.QualityRoundID = round
				results[index] = result
			}
		}()
	}
	probes.Wait()
	outcome := "passed"
	for _, probeOutcome := range outcomes {
		if plan.PelicanConfig.Quality.Action == QualityActionOpenAITwoFAAdmission && probeOutcome == "answer_29" {
			return results, "answer_29"
		}
		if probeOutcome == "failed" {
			return results, "failed"
		}
		if probeOutcome != "passed" {
			outcome = "inconclusive"
		}
	}
	return results, outcome
}

type qualitySharedBatchContextKey struct{}

// tryRecoverAccount attempts to recover an account from recoverable runtime state.
func (s *ScheduledTestRunnerService) tryRecoverAccount(ctx context.Context, accountID int64, planID int64) {
	if s.rateLimitSvc == nil {
		return
	}

	recovery, err := s.rateLimitSvc.RecoverAccountAfterSuccessfulTest(ctx, accountID)
	if err != nil {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d auto-recover failed: %v", planID, err)
		return
	}
	if recovery == nil {
		return
	}

	if recovery.ClearedError {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d auto-recover: account=%d recovered from error status", planID, accountID)
	}
	if recovery.ClearedRateLimit {
		logger.LegacyPrintf("service.scheduled_test_runner", "[ScheduledTestRunner] plan=%d auto-recover: account=%d cleared rate-limit/runtime state", planID, accountID)
	}
}
