package gamecatalog

import (
	gameAgg "GList/internal/domain/aggregate/game"
	"context"
	"slices"
	"strings"
)

func (s *Service) claimLive(ctx context.Context) (gameAgg.SyncJob, bool) {
	var claimed gameAgg.SyncJob
	state, snapshotErr := s.live.Snapshot(ctx)
	if snapshotErr != nil {
		if ctx.Err() == nil {
			s.recordWorkerError(snapshotErr)
		}
		return claimed, false
	}
	queued := false
	for _, job := range state.Jobs {
		if job.Status != gameAgg.SyncJobQueued || job.CancelRequested {
			continue
		}
		busy := slices.ContainsFunc(state.Jobs, func(other gameAgg.SyncJob) bool {
			return other.GameID == job.GameID && other.Status == gameAgg.SyncJobRunning
		})
		if busy {
			continue
		}
		queued = true
		break
	}
	if !queued {
		return claimed, false
	}
	_, err := s.live.Transact(ctx, func(state *gameAgg.CatalogState) error {
		slices.SortFunc(state.Jobs, func(a, b gameAgg.SyncJob) int {
			if a.CreatedAt.Before(b.CreatedAt) {
				return -1
			}
			if a.CreatedAt.After(b.CreatedAt) {
				return 1
			}
			return strings.Compare(a.ID, b.ID)
		})
		for i := range state.Jobs {
			job := state.Jobs[i]
			if job.Status != gameAgg.SyncJobQueued || job.CancelRequested {
				continue
			}
			busy := false
			for _, other := range state.Jobs {
				if other.GameID == job.GameID && other.Mode == job.Mode && other.Status == gameAgg.SyncJobRunning {
					busy = true
					break
				}
			}
			if busy {
				continue
			}
			job.Status = gameAgg.SyncJobRunning
			job.Revision++
			job.OwnerBootID = s.bootID
			job.ClaimCount++
			started := s.now().UTC()
			job.StartedAt = timePointer(started)
			job.FinishedAt = nil
			state.Jobs[i] = job
			claimed = job
			return nil
		}
		return nil
	})
	if err != nil && ctx.Err() == nil {
		s.recordWorkerError(err)
	}
	return claimed, err == nil && claimed.ID != ""
}
