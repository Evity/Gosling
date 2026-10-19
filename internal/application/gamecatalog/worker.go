package gamecatalog

import (
	gameAgg "GList/internal/domain/aggregate/game"
	"context"
	"sync"
	"time"
)

const (
	maxLiveWorkers = 2
	maxQueuedJobs  = 100
	jobExpiry      = 24 * time.Hour
)

func (s *Service) Start(ctx context.Context) error {
	if ctx == nil {
		return ErrInvalidInput
	}
	s.workerMu.Lock()
	defer s.workerMu.Unlock()
	if s.closing {
		return ErrInvalidInput
	}
	if s.workerCancel != nil {
		return nil
	}
	if len(s.liveSources) == 0 || s.live == nil {
		return nil
	}
	if err := s.recoverLive(ctx); err != nil {
		return err
	}
	bootID, err := newID("boot_")
	if err != nil {
		return err
	}
	s.bootID = bootID
	workerCtx, cancel := context.WithCancel(ctx)
	s.workerCancel = cancel
	done := make(chan struct{})
	s.workerDone = done
	var workers sync.WaitGroup
	workers.Add(maxLiveWorkers)
	for i := 0; i < maxLiveWorkers; i++ {
		go func() {
			defer workers.Done()
			s.workerLoop(workerCtx)
		}()
	}
	go func() {
		workers.Wait()
		close(done)
	}()
	return nil
}

func (s *Service) Close() error {
	s.workerMu.Lock()
	if s.closing {
		done := s.workerDone
		s.workerMu.Unlock()
		if done != nil {
			<-done
		}
		s.workerMu.Lock()
		err := s.workerErr
		s.workerMu.Unlock()
		return err
	}
	s.closing = true
	cancel := s.workerCancel
	done := s.workerDone
	s.workerMu.Unlock()
	if cancel == nil {
		s.workerMu.Lock()
		s.closing = false
		err := s.workerErr
		s.workerMu.Unlock()
		return err
	}
	cancel()
	<-done
	s.workerMu.Lock()
	s.workerCancel = nil
	s.workerDone = nil
	s.closing = false
	err := s.workerErr
	s.workerMu.Unlock()
	return err
}

func (s *Service) recoverLive(ctx context.Context) error {
	now := s.now().UTC()
	_, err := s.live.Transact(ctx, func(state *gameAgg.CatalogState) error {
		for i := range state.Jobs {
			job := &state.Jobs[i]
			if (job.Status == gameAgg.SyncJobQueued || job.Status == gameAgg.SyncJobRunning) && job.CancelRequested {
				job.Status = gameAgg.SyncJobCanceled
				job.FinishedAt = timePointer(now)
				job.Revision++
				continue
			}
			switch job.Status {
			case gameAgg.SyncJobRunning:
				job.Status = gameAgg.SyncJobInterrupted
				job.FinishedAt = timePointer(now)
				job.Revision++
			case gameAgg.SyncJobQueued:
				if now.Sub(job.CreatedAt) > jobExpiry {
					job.Status = gameAgg.SyncJobFailed
					job.Revision++
					job.FinishedAt = timePointer(now)
					job.SourceResults = append(job.SourceResults, gameAgg.SourceResult{Status: catalogSourceStatusFailed, ErrorCode: "JOB_EXPIRED"})
				} else if !s.allowLive {
					job.Status = gameAgg.SyncJobFailed
					job.Revision++
					job.FinishedAt = timePointer(now)
					job.SourceResults = append(job.SourceResults, gameAgg.SourceResult{Status: catalogSourceStatusFailed, ErrorCode: "LIVE_DISABLED"})
				}
			}
		}
		return nil
	})
	return err
}

func (s *Service) workerLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			job, ok := s.claimLive(ctx)
			if !ok {
				continue
			}
			s.runLiveJob(ctx, job)
		}
	}
}
