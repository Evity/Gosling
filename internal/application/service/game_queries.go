package service

import (
	"GList/internal/application/dto"
	"GList/internal/domain/repo"
	"context"

	pkgErrors "GList/pkg/errors"
)

func (s *GameService) SearchGames(ctx context.Context, req *dto.GameSearchRequest) (*dto.GameListDTO, error) {
	if err := req.Validate(); err != nil {
		return nil, pkgErrors.Wrap(err, "validate search request")
	}
	page, err := s.repo.Query(ctx, repo.GameQuery{
		Text: req.Query, Genres: req.Genres, MinPrice: req.MinPrice,
		MaxPrice: req.MaxPrice, OnSale: req.OnSale,
		Limit: req.PageSize, Offset: (req.Page - 1) * req.PageSize,
	})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "search games")
	}
	return s.assembler.ToListDTO(page.Games, page.Total, req.Page, req.PageSize), nil
}

func (s *GameService) GetOnSaleGames(ctx context.Context, page, pageSize int) (*dto.GameListDTO, error) {
	onSale := true
	return s.SearchGames(ctx, &dto.GameSearchRequest{OnSale: &onSale, Page: page, PageSize: pageSize})
}

func (s *GameService) GetTopRatedGames(ctx context.Context, limit int) ([]dto.GameDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	page, err := s.repo.Query(ctx, repo.GameQuery{Sort: repo.GameSortRatingDesc, Limit: limit})
	if err != nil {
		return nil, pkgErrors.Wrap(err, "find top rated games")
	}
	return s.assembler.ToDTOList(page.Games), nil
}
