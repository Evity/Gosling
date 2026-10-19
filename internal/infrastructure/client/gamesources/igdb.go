package gamesources

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	"GList/internal/infrastructure/client/igdbclient"
)

type IGDBCatalogSource struct {
	client *igdbclient.Client
}

func NewIGDBCatalogSource(client *igdbclient.Client) *IGDBCatalogSource {
	return &IGDBCatalogSource{client: client}
}

func (s *IGDBCatalogSource) Provider() gameAgg.SourceProvider { return gameAgg.SourceProviderIGDB }

func (s *IGDBCatalogSource) Info() repo.GameSourceInfo {
	return repo.GameSourceInfo{Configured: s != nil && s.client != nil && s.client.Configured(), Public: false, Capabilities: []string{"search", "import", sourceCapabilityMetadata, sourceCapabilityRatings, "sync"}}
}

func (s *IGDBCatalogSource) Search(ctx context.Context, query string) ([]gameAgg.GameCandidate, error) {
	if s == nil || s.client == nil || !s.client.Configured() {
		return nil, sourceError("SOURCE_NOT_CONFIGURED", nil)
	}
	games, err := s.client.Search(ctx, query)
	if err != nil {
		return nil, translateError(err)
	}
	result := make([]gameAgg.GameCandidate, 0, len(games))
	for _, game := range games {
		result = append(result, candidate(game))
	}
	return result, nil
}

func (s *IGDBCatalogSource) Find(ctx context.Context, externalID string) (gameAgg.GameCandidate, error) {
	if s == nil || s.client == nil || !s.client.Configured() {
		return gameAgg.GameCandidate{}, sourceError("SOURCE_NOT_CONFIGURED", nil)
	}
	game, err := s.client.Find(ctx, externalID)
	if err != nil {
		var igdbErr *igdbclient.Error
		if errors.As(err, &igdbErr) && igdbErr.Code == "NOT_FOUND" {
			return gameAgg.GameCandidate{}, repo.ErrGameCandidateNotFound
		}
		translated := translateError(err)
		return gameAgg.GameCandidate{}, translated
	}
	return candidate(game), nil
}

func (s *IGDBCatalogSource) Read(ctx context.Context, request repo.GameSourceReadRequest) (repo.GameSourceReadResult, error) {
	if request.Capability != sourceCapabilityMetadata && request.Capability != sourceCapabilityRatings {
		return repo.GameSourceReadResult{Status: "not_supported"}, nil
	}
	candidate, err := s.Find(ctx, request.ExternalID)
	if err != nil {
		return repo.GameSourceReadResult{}, err
	}
	fetched := time.Now().UTC()
	result := repo.GameSourceReadResult{Status: sourceStatusSucceeded, SourceURL: candidate.SourceURL, FetchedAt: fetched}
	if request.Capability == sourceCapabilityMetadata {
		result.Metadata = &candidate
	} else {
		result.Ratings = append(result.Ratings, candidate.Ratings...)
	}
	if request.Capability == "ratings" && len(result.Ratings) == 0 {
		result.Status = sourceStatusNoData
	}
	if request.Capability == sourceCapabilityMetadata && candidate.Name == "" {
		result.Status = sourceStatusNoData
		result.Metadata = nil
	}
	return result, nil
}

func candidate(game igdbclient.Game) gameAgg.GameCandidate {
	kind, edition := contentKind(game)
	result := gameAgg.GameCandidate{
		Provider: gameAgg.SourceProviderIGDB, ExternalID: strconv.FormatInt(game.ID, 10),
		CandidateRevision: igdbclient.CandidateRevision(game), Name: game.Name, Description: game.Summary,
		Developer: game.Developer, Publisher: game.Publisher, ReleaseDate: game.FirstReleaseDate,
		CoverURL: game.CoverURL, ContentKind: kind, Edition: edition, Platforms: game.Platforms,
		Genres: game.Genres, SourceURL: game.URL,
	}
	if game.Rating != nil || game.RatingCount != nil {
		result.Ratings = append(result.Ratings, gameAgg.CandidateRating{Metric: gameAgg.RatingMetricIGDBUser, Value: game.Rating, ScaleMax: 100, Normalized100: game.Rating, SampleCount: game.RatingCount})
	}
	if game.AggregatedRating != nil || game.AggregatedCount != nil {
		result.Ratings = append(result.Ratings, gameAgg.CandidateRating{Metric: gameAgg.RatingMetricIGDBCritic, Value: game.AggregatedRating, ScaleMax: 100, Normalized100: game.AggregatedRating, SampleCount: game.AggregatedCount})
	}
	if len(result.Ratings) > 0 {
		result.Rating = &result.Ratings[0]
	}
	for _, externalID := range game.SteamExternalIDs {
		result.RelatedSources = append(result.RelatedSources, gameAgg.SuggestedSourceLink{Provider: gameAgg.SourceProviderSteam, ExternalID: externalID})
	}
	return result
}

func contentKind(game igdbclient.Game) (gameAgg.GameContentKind, string) {
	if game.VersionParent != nil || game.VersionTitle != "" {
		return gameAgg.GameContentEdition, game.VersionTitle
	}
	if game.GameTypeID != nil {
		switch *game.GameTypeID {
		case 0:
			return gameAgg.GameContentBase, ""
		case 1, 2, 4:
			return gameAgg.GameContentDLC, ""
		case 3:
			return gameAgg.GameContentBundle, ""
		}
	}
	if game.VersionParent != nil || game.VersionTitle != "" {
		return gameAgg.GameContentEdition, game.VersionTitle
	}
	return gameAgg.GameContentUnknown, ""
}

func translateError(err error) error {
	var igdbErr *igdbclient.Error
	if errors.As(err, &igdbErr) {
		code := map[string]string{"NOT_CONFIGURED": "SOURCE_NOT_CONFIGURED", "INVALID_INPUT": "SOURCE_INVALID_QUERY", "INVALID_RESPONSE": "SOURCE_INVALID_RESPONSE", "HTTP_401": "SOURCE_AUTH_FAILED", "HTTP_403": "SOURCE_AUTH_FAILED", "HTTP_429": sourceErrorRateLimited, "UPSTREAM": "SOURCE_UNAVAILABLE"}[igdbErr.Code]
		if code == "" {
			code = "SOURCE_UNAVAILABLE"
		}
		return sourceError(code, igdbErr.RetryAfter)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return sourceError("UPSTREAM", nil)
}

func sourceError(code string, retryAfter *time.Time) error {
	return &repo.GameSourceError{Code: strings.ToUpper(code), RetryAfter: retryAfter}
}
