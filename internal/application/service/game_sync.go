package service

import (
	"GList/internal/application/dto"
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
	pkgErrors "GList/pkg/errors"
)

func (s *GameService) SyncFromSteam(ctx context.Context, gameID string) (*dto.GameDTO, error) {
	remote, err := s.steamAPI.FetchGameDetails(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "fetch from steam api")
	}
	if remote == nil {
		return nil, pkgErrors.ErrGameNotFound
	}
	if remote.ID() != gameID {
		return nil, pkgErrors.ErrInvalidGameID
	}
	result, err := s.repo.Mutate(ctx, gameID, func(local *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		merged, mergeErr := s.syncService.MergeGames(ctx, local, remote)
		if mergeErr != nil {
			return nil, pkgErrors.Wrap(mergeErr, "merge steam game")
		}
		return merged, nil
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "sync game")
	}
	s.publishEvents(ctx, result.Events)
	return s.assembler.ToDTO(result.Game), nil
}
