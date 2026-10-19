package service

import (
	"GList/internal/application/dto"
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
	valueObject "GList/internal/domain/value/game"
	pkgErrors "GList/pkg/errors"
)

func (s *GameService) CreateGame(ctx context.Context, req *dto.GameCreateRequest) (*dto.GameDTO, error) {
	if req == nil {
		return nil, pkgErrors.ErrInvalidInput
	}
	game, err := gameAgg.NewGameAgg(req.ID, req.Name)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "create game aggregate")
	}
	game.SetDescription(req.Description)
	game.SetDeveloper(req.Developer)
	game.SetPublisher(req.Publisher)
	game.SetGenres(req.Genres)
	game.SetTags(req.Tags)
	result, err := s.repo.Mutate(ctx, req.ID, func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if current != nil {
			return nil, pkgErrors.ErrDuplicateGame
		}
		return game, nil
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "create game")
	}
	s.publishEvents(ctx, result.Events)
	return s.assembler.ToDTO(result.Game), nil
}

func (s *GameService) UpdateGame(ctx context.Context, gameID string, req *dto.GameUpdateRequest) (*dto.GameDTO, error) {
	if req == nil {
		return nil, pkgErrors.ErrInvalidInput
	}
	result, err := s.repo.Mutate(ctx, gameID, func(game *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if game == nil {
			return nil, pkgErrors.ErrGameNotFound
		}
		if req.Name != nil {
			return nil, pkgErrors.NewDomainError("GAME_002", "game name cannot be changed", nil)
		}
		if req.Description != nil {
			game.SetDescription(*req.Description)
		}
		if req.Developer != nil {
			game.SetDeveloper(*req.Developer)
		}
		if req.Publisher != nil {
			game.SetPublisher(*req.Publisher)
		}
		if req.Genres != nil {
			game.SetGenres(req.Genres)
		}
		if req.Tags != nil {
			game.SetTags(req.Tags)
		}
		return game, nil
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "update game")
	}
	s.publishEvents(ctx, result.Events)
	return s.assembler.ToDTO(result.Game), nil
}

func (s *GameService) UpdateGamePrice(ctx context.Context, gameID string, req *dto.PriceUpdateRequest) (*dto.GameDTO, error) {
	if req == nil {
		return nil, pkgErrors.ErrInvalidInput
	}
	currency, err := valueObject.NewCurrency(req.Currency)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "invalid currency")
	}
	price, err := valueObject.NewPriceHistory(req.Price, currency)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "invalid price")
	}
	result, err := s.repo.Mutate(ctx, gameID, func(game *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if game == nil {
			return nil, pkgErrors.ErrGameNotFound
		}
		if updateErr := game.UpdatePrice(price); updateErr != nil {
			return nil, pkgErrors.Wrap(updateErr, "update price")
		}
		return game, nil
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "update game price")
	}
	s.publishEvents(ctx, result.Events)
	return s.assembler.ToDTO(result.Game), nil
}

func (s *GameService) DeleteGame(ctx context.Context, gameID string) error {
	_, err := s.repo.Mutate(ctx, gameID, func(game *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if game == nil {
			return nil, pkgErrors.ErrGameNotFound
		}
		return nil, nil
	})
	return pkgErrors.Wrap(err, "delete game")
}
