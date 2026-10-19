package gamesources

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"

	"GList/pkg/errors"
)

const (
	steamAPIBaseURL      = "https://api.steampowered.com"
	steamStoreBaseURL    = "https://store.steampowered.com/app/"
	steamCandidateRev    = "steam-app-v1"
	steamRequestTimeout  = 15 * time.Second
	steamResponseMaxSize = 1 << 20
)

type SteamCatalogSource struct {
	client      *http.Client
	rateMu      sync.Mutex
	nextRequest time.Time
}

func NewSteamCatalogSource(client *http.Client) *SteamCatalogSource {
	if client == nil {
		client = &http.Client{}
	}
	copyClient := *client
	copyClient.Timeout = steamRequestTimeout
	copyClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return errSteamRedirect
	}
	return &SteamCatalogSource{client: &copyClient}
}

func (s *SteamCatalogSource) Provider() gameAgg.SourceProvider { return gameAgg.SourceProviderSteam }

func (s *SteamCatalogSource) Info() repo.GameSourceInfo {
	return repo.GameSourceInfo{Configured: true, Public: true, Capabilities: []string{"link", sourceCapabilityRatings, sourceCapabilityPlayers, sourceCapabilityNews, "sync"}}
}

func (s *SteamCatalogSource) Search(ctx context.Context, query string) ([]gameAgg.GameCandidate, error) {
	appID, err := parseSteamAppID(query)
	if err != nil {
		return nil, err
	}
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	return []gameAgg.GameCandidate{steamCandidate(appID)}, nil
}

func (s *SteamCatalogSource) Find(ctx context.Context, externalID string) (gameAgg.GameCandidate, error) {
	appID, err := parseSteamAppID(externalID)
	if err != nil {
		return gameAgg.GameCandidate{}, err
	}
	if err := contextErr(ctx); err != nil {
		return gameAgg.GameCandidate{}, err
	}
	return steamCandidate(appID), nil
}

func (s *SteamCatalogSource) Read(ctx context.Context, request repo.GameSourceReadRequest) (repo.GameSourceReadResult, error) {
	appID, err := parseSteamAppID(request.ExternalID)
	if err != nil {
		return repo.GameSourceReadResult{}, err
	}
	if err := contextErr(ctx); err != nil {
		return repo.GameSourceReadResult{}, err
	}
	if request.Capability == sourceCapabilityMetadata || request.Capability == "offers" {
		return repo.GameSourceReadResult{Status: "not_supported", SourceURL: steamStoreBaseURL + appID}, nil
	}
	if request.Capability != sourceCapabilityRatings && request.Capability != sourceCapabilityPlayers && request.Capability != sourceCapabilityNews {
		return repo.GameSourceReadResult{}, steamError("SOURCE_CAPABILITY_NOT_SUPPORTED")
	}

	now := time.Now().UTC()
	result := repo.GameSourceReadResult{Status: sourceStatusSucceeded, FetchedAt: now}
	switch request.Capability {
	case sourceCapabilityRatings:
		result.SourceURL = steamReviewsURL(appID)
		rating, status, err := s.readRatings(ctx, appID)
		if err != nil {
			return repo.GameSourceReadResult{}, err
		}
		result.Status = status
		result.Ratings = rating
	case sourceCapabilityPlayers:
		result.SourceURL = steamPlayersURL(appID)
		players, err := s.readPlayers(ctx, appID)
		if err != nil {
			return repo.GameSourceReadResult{}, err
		}
		result.Players = players
	case sourceCapabilityNews:
		result.SourceURL = steamNewsURL(appID)
		news, status, err := s.readNews(ctx, appID, now)
		if err != nil {
			return repo.GameSourceReadResult{}, err
		}
		result.Status, result.News = status, news
	}
	return result, nil
}

func parseSteamAppID(value string) (string, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "steam:")
	if value == "" {
		return "", steamError("SOURCE_INVALID_QUERY")
	}
	appID, err := strconv.ParseUint(value, 10, 32)
	if err != nil || appID == 0 {
		return "", steamError("SOURCE_INVALID_QUERY")
	}
	return strconv.FormatUint(appID, 10), nil
}

func steamCandidate(appID string) gameAgg.GameCandidate {
	return gameAgg.GameCandidate{
		Provider: gameAgg.SourceProviderSteam, ExternalID: appID,
		CandidateRevision: steamCandidateRev + ":" + appID,
		Name:              "Steam App " + appID,
		Description:       "Local AppID reference; the name has not been verified against Steam.",
		ContentKind:       gameAgg.GameContentUnknown, SourceURL: steamStoreBaseURL + appID,
	}
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return errors.ErrInvalidInput
	}
	return ctx.Err()
}

func steamError(code string) error { return &repo.GameSourceError{Code: code} }
