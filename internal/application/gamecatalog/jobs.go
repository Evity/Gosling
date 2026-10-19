package gamecatalog

import (
	"context"
	"slices"
	"strings"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
)

func (s *Service) Jobs(ctx context.Context, modeValue string, page, pageSize int) (dto.CatalogJobListResponseDTO, error) {
	mode, store, err := s.resolve(modeValue)
	if err != nil {
		return dto.CatalogJobListResponseDTO{}, err
	}
	if page < 1 || page > 1_000_000 || pageSize < 1 || pageSize > 100 {
		return dto.CatalogJobListResponseDTO{}, ErrInvalidInput
	}
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogJobListResponseDTO{}, err
	}
	jobs := append([]gameAgg.SyncJob(nil), state.Jobs...)
	slices.SortFunc(jobs, func(left, right gameAgg.SyncJob) int {
		if !left.CreatedAt.Equal(right.CreatedAt) {
			if left.CreatedAt.After(right.CreatedAt) {
				return -1
			}
			return 1
		}
		return strings.Compare(left.ID, right.ID)
	})
	total := len(jobs)
	start := min((page-1)*pageSize, total)
	end := min(start+pageSize, total)
	result := dto.CatalogJobListResponseDTO{Mode: string(mode), Total: total, Jobs: make([]dto.CatalogJobDTO, 0, end-start)}
	for _, job := range jobs[start:end] {
		result.Jobs = append(result.Jobs, s.assembler.Job(job))
	}
	return result, nil
}

func (s *Service) Job(ctx context.Context, modeValue, jobID string) (dto.CatalogJobDTO, error) {
	_, store, err := s.resolve(modeValue)
	if err != nil {
		return dto.CatalogJobDTO{}, err
	}
	if jobID == "" {
		return dto.CatalogJobDTO{}, ErrInvalidInput
	}
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogJobDTO{}, err
	}
	job, exists := findJob(state.Jobs, jobID)
	if !exists {
		return dto.CatalogJobDTO{}, ErrJobNotFound
	}
	return s.assembler.Job(job), nil
}

func (s *Service) CancelJob(ctx context.Context, modeValue, jobID string) (dto.CatalogJobDTO, error) {
	_, store, err := s.resolve(modeValue)
	if err != nil {
		return dto.CatalogJobDTO{}, err
	}
	if jobID == "" {
		return dto.CatalogJobDTO{}, ErrInvalidInput
	}
	now := s.now().UTC()
	var job gameAgg.SyncJob
	_, err = store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		for i := range next.Jobs {
			if next.Jobs[i].ID != jobID {
				continue
			}
			job = next.Jobs[i]
			if job.Status == gameAgg.SyncJobQueued || job.Status == gameAgg.SyncJobRunning {
				job.CancelRequested = true
				job.Status = gameAgg.SyncJobCanceled
				job.Revision++
				job.FinishedAt = timePointer(now)
				next.Jobs[i] = job
			}
			return nil
		}
		return ErrJobNotFound
	})
	if err != nil {
		return dto.CatalogJobDTO{}, err
	}
	s.cancelActive(jobID)
	return s.assembler.Job(job), nil
}

func findJob(jobs []gameAgg.SyncJob, id string) (gameAgg.SyncJob, bool) {
	for _, job := range jobs {
		if job.ID == id {
			return job, true
		}
	}
	return gameAgg.SyncJob{}, false
}
