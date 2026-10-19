package gamecatalog

import (
	"context"
	"errors"

	gameAgg "GList/internal/domain/aggregate/game"
)

var errSourceChanged = errors.New("live source mapping changed")

func (s *Service) liveWorkCurrent(ctx context.Context, job *gameAgg.SyncJob, stamp gameAgg.SourceStamp) error {
	state, err := s.live.Snapshot(ctx)
	if err != nil {
		return err
	}
	current, ok := findJob(state.Jobs, job.ID)
	game, gameOK := state.Games[job.GameID]
	if !ok || !gameOK || current.Status != gameAgg.SyncJobRunning || current.OwnerBootID != s.bootID || current.CancelRequested || current.Revision != job.Revision || game.ManualRevision != job.ManualRevision || !currentLink(&state, stamp) {
		return errSourceChanged
	}
	return nil
}

func (s *Service) recordSourceChanged(ctx context.Context, job *gameAgg.SyncJob, stamp gameAgg.SourceStamp, capability string) error {
	var committedRevision uint64
	_, err := s.live.Transact(ctx, func(state *gameAgg.CatalogState) error {
		for i := range state.Jobs {
			current := &state.Jobs[i]
			if current.ID != job.ID || current.Status != gameAgg.SyncJobRunning || current.OwnerBootID != s.bootID {
				continue
			}
			current.SourceResults = append(current.SourceResults, gameAgg.SourceResult{Provider: stamp.Provider, Capability: capability, Status: catalogSourceStatusFailed, ErrorCode: "SOURCE_CHANGED"})
			current.Revision++
			committedRevision = current.Revision
			return nil
		}
		return errSourceChanged
	})
	if err == nil {
		job.Revision = committedRevision
	} else if !errors.Is(err, errSourceChanged) {
		s.recordWorkerError(err)
	}
	return err
}
