package gamecatalog

import (
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	"context"
	"errors"
)

func (s *Service) commitLiveResult(ctx context.Context, job *gameAgg.SyncJob, link gameAgg.SourceStamp, capability string, sourceResult gameAgg.SourceResult, result *repo.GameSourceReadResult) error {
	var committedRevision uint64
	_, err := s.live.Transact(ctx, func(state *gameAgg.CatalogState) error {
		index := -1
		for i := range state.Jobs {
			if state.Jobs[i].ID == job.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return ErrJobNotFound
		}
		current := state.Jobs[index]
		game, gameExists := state.Games[job.GameID]
		if current.Status != gameAgg.SyncJobRunning || current.OwnerBootID != s.bootID || current.CancelRequested || !gameExists || game.ManualRevision != job.ManualRevision || current.Revision != job.Revision {
			return errSourceChanged
		}
		if !currentLink(state, link) {
			return errSourceChanged
		}
		state.Jobs[index].SourceResults = append(state.Jobs[index].SourceResults, sourceResult)
		state.Jobs[index].Revision++
		committedRevision = state.Jobs[index].Revision
		now := s.now().UTC()
		stamp := link
		dataAt := previousDataAt(*state, link, capability)
		if result != nil {
			stamp.SourceURL = result.SourceURL
		}
		if result != nil && sourceResult.Status == catalogSourceStatusSucceeded && ((capability == catalogCapabilityMetadata && result.Metadata != nil) || (capability == catalogCapabilityRatings && len(result.Ratings) > 0) || (capability == catalogCapabilityPlayers && result.Players != nil) || (capability == catalogCapabilityNews && len(result.News) > 0)) {
			dataAt = timePointer(result.FetchedAt)
		}
		state.SourceStates = append(state.SourceStates, gameAgg.SourceState{GameID: link.GameID, Mode: link.Mode, LinkID: link.LinkID, LinkRevision: link.LinkRevision, Provider: link.Provider, ExternalID: link.ExternalID, Capability: capability, Status: sourceResult.Status, LastErrorCode: sourceResult.ErrorCode, RetryAfter: cloneTime(sourceResult.RetryAfter), LastAttemptAt: timePointer(now), LastDataAt: dataAt})
		if result == nil || sourceResult.Status != catalogSourceStatusSucceeded {
			return nil
		}
		if result.Metadata != nil && capability == catalogCapabilityMetadata {
			metadata := gameAgg.MetadataSnapshot{SourceStamp: stamp, Name: result.Metadata.Name, Description: result.Metadata.Description, Developer: result.Metadata.Developer, Publisher: result.Metadata.Publisher, Genres: cloneStrings(result.Metadata.Genres), Platforms: cloneStrings(result.Metadata.Platforms), ReleaseDate: cloneTime(result.Metadata.ReleaseDate), CoverURL: result.Metadata.CoverURL, FetchedAt: result.FetchedAt}
			state.Metadata = append(state.Metadata, metadata)
			return state.ApplyMetadataSnapshot(metadata, now)
		}
		if capability == catalogCapabilityRatings {
			for _, rating := range result.Ratings {
				state.Ratings = append(state.Ratings, gameAgg.RatingSnapshot{SourceStamp: stamp, Metric: rating.Metric, Value: cloneFloat(rating.Value), ScaleMax: rating.ScaleMax, Normalized100: cloneFloat(rating.Normalized100), SampleCount: cloneInt64(rating.SampleCount), PositiveCount: cloneInt64(rating.PositiveCount), NegativeCount: cloneInt64(rating.NegativeCount), ObservedAt: now, FetchedAt: result.FetchedAt})
			}
		}
		if capability == catalogCapabilityPlayers && result.Players != nil {
			state.Players = append(state.Players, gameAgg.PlayerSample{SourceStamp: stamp, AppID: link.ExternalID, PlayerCount: *result.Players, SampledAt: now, FetchedAt: result.FetchedAt})
		}
		if capability == catalogCapabilityNews {
			for _, item := range result.News {
				item.SourceStamp = stamp
				item.FetchedAt = result.FetchedAt
				state.News = append(state.News, item)
			}
		}
		return nil
	})
	if err == nil {
		job.Revision = committedRevision
	} else if !errors.Is(err, errSourceChanged) {
		s.recordWorkerError(err)
	}
	return err
}

func currentLink(state *gameAgg.CatalogState, stamp gameAgg.SourceStamp) bool {
	for _, link := range state.Links {
		if link.ID == stamp.LinkID && link.Status == gameAgg.SourceLinkConfirmed && link.LinkRevision == stamp.LinkRevision && link.Provider == stamp.Provider && link.ExternalID == stamp.ExternalID {
			return true
		}
	}
	return false
}
