package gamecatalog

import (
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	"context"
	"errors"
	"time"
)

func (s *Service) runLiveJob(ctx context.Context, job gameAgg.SyncJob) {
	jobCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	s.workerMu.Lock()
	s.active[job.ID] = cancel
	s.workerMu.Unlock()
	defer func() { s.workerMu.Lock(); delete(s.active, job.ID); s.workerMu.Unlock(); cancel() }()
	results := 0
	failures := 0
	for _, link := range job.SourceLinks {
		for _, capability := range job.Capabilities {
			if jobCtx.Err() != nil {
				if ctx.Err() == nil && errors.Is(jobCtx.Err(), context.DeadlineExceeded) {
					failures++
					results++
					if err := s.commitLiveResult(context.WithoutCancel(ctx), &job, link, capability, gameAgg.SourceResult{Provider: link.Provider, Capability: capability, Status: catalogSourceStatusFailed, ErrorCode: "SOURCE_TIMEOUT"}, nil); err != nil && errors.Is(err, errSourceChanged) {
						if recordErr := s.recordSourceChanged(context.WithoutCancel(ctx), &job, link, capability); recordErr != nil && !errors.Is(recordErr, errSourceChanged) {
							s.recordWorkerError(recordErr)
						}
					}
				}
				continue
			}
			result, err := s.readLive(jobCtx, link, capability, &job)
			if err != nil {
				failures++
			} else if result.Status != catalogSourceStatusSucceeded && result.Status != catalogSourceStatusNoData {
				failures++
			}
			results++
		}
	}
	status := gameAgg.SyncJobSucceeded
	if ctx.Err() != nil {
		status = gameAgg.SyncJobInterrupted
	} else if jobCtx.Err() != nil {
		status = gameAgg.SyncJobFailed
		if results > failures {
			status = gameAgg.SyncJobPartial
		}
	} else {
		if failures > 0 && results > failures {
			status = gameAgg.SyncJobPartial
		}
		if results == 0 || failures == results {
			status = gameAgg.SyncJobFailed
		}
	}
	_, commitErr := s.live.Transact(context.WithoutCancel(ctx), func(state *gameAgg.CatalogState) error {
		for i := range state.Jobs {
			if state.Jobs[i].ID != job.ID || state.Jobs[i].OwnerBootID != s.bootID || state.Jobs[i].Status != gameAgg.SyncJobRunning || state.Jobs[i].Revision != job.Revision {
				continue
			}
			state.Jobs[i].Status = status
			state.Jobs[i].FinishedAt = timePointer(s.now().UTC())
			state.Jobs[i].Revision++
		}
		return nil
	})
	if commitErr != nil {
		s.recordWorkerError(commitErr)
	}
}

func (s *Service) cancelActive(jobID string) {
	s.workerMu.Lock()
	defer s.workerMu.Unlock()
	if cancel, ok := s.active[jobID]; ok {
		cancel()
	}
}

func (s *Service) readLive(ctx context.Context, link gameAgg.SourceStamp, capability string, job *gameAgg.SyncJob) (repo.GameSourceReadResult, error) {
	if err := s.liveWorkCurrent(ctx, job, link); err != nil {
		if errors.Is(err, errSourceChanged) {
			return repo.GameSourceReadResult{}, errors.Join(err, s.recordSourceChanged(context.WithoutCancel(ctx), job, link, capability))
		}
		return repo.GameSourceReadResult{}, err
	}
	source, err := s.liveSource(link.Provider)
	if err != nil {
		code := "SOURCE_NOT_CONFIGURED"
		if commitErr := s.commitLiveResult(context.WithoutCancel(ctx), job, link, capability, gameAgg.SourceResult{Provider: link.Provider, Capability: capability, Status: catalogSourceStatusFailed, ErrorCode: code}, nil); commitErr != nil {
			return repo.GameSourceReadResult{}, errors.Join(err, commitErr)
		}
		return repo.GameSourceReadResult{}, err
	}
	readCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	result, readErr := source.Read(readCtx, repo.GameSourceReadRequest{ExternalID: link.ExternalID, Capability: capability, Country: job.Country, Currency: job.Currency})
	if readErr != nil {
		var sourceErr *repo.GameSourceError
		code := "SOURCE_UNAVAILABLE"
		var retryAfter *time.Time
		if errors.Is(readErr, context.DeadlineExceeded) {
			code = "SOURCE_TIMEOUT"
		}
		if errors.As(readErr, &sourceErr) {
			code = sourceErr.Code
			retryAfter = cloneTime(sourceErr.RetryAfter)
		}
		if commitErr := s.commitLiveResult(context.WithoutCancel(ctx), job, link, capability, gameAgg.SourceResult{Provider: link.Provider, Capability: capability, Status: catalogSourceStatusFailed, ErrorCode: code, RetryAfter: retryAfter}, nil); commitErr != nil {
			return result, errors.Join(readErr, commitErr)
		}
		return result, readErr
	}
	if result.FetchedAt.IsZero() {
		result.FetchedAt = s.now().UTC()
	}
	status := result.Status
	if status == "" {
		status = catalogSourceStatusSucceeded
	}
	if commitErr := s.commitLiveResult(context.WithoutCancel(ctx), job, link, capability, gameAgg.SourceResult{Provider: link.Provider, Capability: capability, Status: status, FetchedAt: timePointer(result.FetchedAt)}, &result); commitErr != nil {
		if errors.Is(commitErr, errSourceChanged) {
			return result, errors.Join(commitErr, s.recordSourceChanged(context.WithoutCancel(ctx), job, link, capability))
		}
		return result, commitErr
	}
	return result, nil
}

func (s *Service) recordWorkerError(err error) {
	s.workerMu.Lock()
	defer s.workerMu.Unlock()
	if s.workerErr == nil {
		s.workerErr = err
	}
}
