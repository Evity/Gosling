package repo

import (
	"context"
	"errors"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
)

var ErrGameCandidateNotFound = errors.New("game candidate not found")

type GameCatalogSource interface {
	Provider() gameAgg.SourceProvider
	Search(ctx context.Context, query string) ([]gameAgg.GameCandidate, error)
	Find(ctx context.Context, externalID string) (gameAgg.GameCandidate, error)
}

type GameSourceInfo struct {
	Configured   bool
	Public       bool
	Capabilities []string
}

type GameSourceReadRequest struct {
	ExternalID string
	Capability string
	Country    string
	Currency   string
}

type GameSourceReadResult struct {
	Status    string
	SourceURL string
	FetchedAt time.Time
	Metadata  *gameAgg.GameCandidate
	Ratings   []gameAgg.CandidateRating
	Players   *int64
	News      []gameAgg.NewsItem
}

type LiveGameSource interface {
	GameCatalogSource
	Info() GameSourceInfo
	Read(ctx context.Context, request GameSourceReadRequest) (GameSourceReadResult, error)
}

type GameSourceError struct {
	Code       string
	RetryAfter *time.Time
}

func (e *GameSourceError) Error() string { return e.Code }
