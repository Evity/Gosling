package service

import (
	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	"GList/internal/domain/repo"
	"context"
	"fmt"
	"log"

	gameAgg "GList/internal/domain/aggregate/game"

	domainService "GList/internal/domain/service"
	pkgErrors "GList/pkg/errors"
)

// SteamAPIClient Steam API 客户端接口
type SteamAPIClient interface {
	FetchGameDetails(ctx context.Context, gameID string) (*gameAgg.GameAgg, error)
}

// EventPublisher 事件发布者接口
type EventPublisher interface {
	Publish(ctx context.Context, events []gameAgg.DomainEvent) error
}

// GameService 游戏应用服务
type GameService struct {
	repo        repo.GameStore
	steamAPI    SteamAPIClient
	publisher   EventPublisher
	assembler   *assembler.GameAssembler
	syncService *domainService.GameSyncService
}

// NewGameService 创建游戏应用服务
func NewGameService(
	repo repo.GameStore,
	steamAPI SteamAPIClient,
	publisher EventPublisher,
) *GameService {
	return &GameService{
		repo:        repo,
		steamAPI:    steamAPI,
		publisher:   publisher,
		assembler:   assembler.NewGameAssembler(),
		syncService: domainService.NewGameSyncService(),
	}
}

func (s *GameService) publishEvents(ctx context.Context, events []gameAgg.DomainEvent) {
	if len(events) == 0 {
		return
	}
	if err := s.publisher.Publish(ctx, events); err != nil {
		log.Printf("[gameservice] publish events: %v", err)
	}
}

func (s *GameService) GetGameByID(ctx context.Context, gameID string) (*dto.GameDTO, error) {
	if gameID == "" {
		return nil, pkgErrors.ErrInvalidGameID
	}

	game, err := s.repo.FindByID(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, fmt.Sprintf("find game by id %s", gameID))
	}
	if game == nil {
		return nil, pkgErrors.ErrGameNotFound
	}

	return s.assembler.ToDTO(game), nil
}
