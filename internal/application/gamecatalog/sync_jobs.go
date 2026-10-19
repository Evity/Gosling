package gamecatalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

func (s *Service) CreateSyncJob(ctx context.Context, gameID string, request dto.CatalogSyncJobRequest, key string) (dto.CatalogJobDTO, int, error) {
	mode, store, err := s.resolve(request.Mode)
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	if mode == gameAgg.CatalogModeLive {
		return s.createLiveSyncJob(ctx, store, gameID, request, key)
	}
	if gameID == "" || s.source == nil || s.source.Provider() != gameAgg.SourceProviderDemo {
		return dto.CatalogJobDTO{}, 0, ErrSourceUnavailable
	}
	capabilities := normalizeCapabilities(request.Capabilities)
	if len(capabilities) == 0 || len(capabilities) > 4 {
		return dto.CatalogJobDTO{}, 0, ErrInvalidInput
	}
	for _, capability := range capabilities {
		if capability != catalogCapabilityMetadata && capability != catalogCapabilityRatings && capability != catalogCapabilityOffers && capability != catalogCapabilityPlayers && capability != catalogCapabilityNews {
			return dto.CatalogJobDTO{}, 0, ErrInvalidInput
		}
	}
	country := strings.ToUpper(strings.TrimSpace(request.Country))
	if country == "" {
		country = "US"
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if currency == "" {
		currency = catalogDefaultCurrency
	}
	if len(country) != 2 || len(currency) != 3 {
		return dto.CatalogJobDTO{}, 0, ErrInvalidInput
	}
	keyHash, err := idempotencyKeyHash(key)
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	fingerprint, err := requestFingerprint(struct {
		Mode         string
		GameID       string
		Capabilities []string
		Country      string
		Currency     string
	}{string(mode), gameID, capabilities, country, currency})
	if err != nil {
		return dto.CatalogJobDTO{}, 0, fmt.Errorf("fingerprint sync request: %w", err)
	}
	now := s.now().UTC()
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	if cached := findIdempotency(state, "sync_create", mode, keyHash, now); cached != nil {
		if cached.RequestFingerprint != fingerprint {
			return dto.CatalogJobDTO{}, 0, ErrIdempotencyConflict
		}
		job, exists := findJob(state.Jobs, cached.ResourceID)
		if !exists {
			return dto.CatalogJobDTO{}, 0, ErrJobNotFound
		}
		return s.assembler.Job(job), cached.StatusCode, nil
	}
	link, exists := confirmedLink(state, gameID, mode, gameAgg.SourceProviderDemo)
	if !exists {
		return dto.CatalogJobDTO{}, 0, ErrSourceNotLinked
	}
	candidate, err := s.source.Find(ctx, link.ExternalID)
	if errors.Is(err, repo.ErrGameCandidateNotFound) {
		return dto.CatalogJobDTO{}, 0, ErrSourceUnavailable
	}
	if err != nil {
		return dto.CatalogJobDTO{}, 0, fmt.Errorf("read demo source for sync: %w", err)
	}
	jobID, err := newID("job_")
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	job := gameAgg.SyncJob{
		ID: jobID, Mode: mode, GameID: gameID, Capabilities: capabilities,
		Country: country, Currency: currency,
		Status: gameAgg.SyncJobSucceeded, Revision: 1, CreatedAt: now,
		StartedAt: timePointer(now), FinishedAt: timePointer(now),
	}
	stamp := gameAgg.SourceStamp{
		GameID: gameID, Mode: mode, LinkID: link.ID, LinkRevision: link.LinkRevision,
		Provider: link.Provider, ExternalID: link.ExternalID, SourceURL: candidate.SourceURL,
	}
	job.SourceLinks = []gameAgg.SourceStamp{stamp}
	_, err = store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		if cached := findIdempotency(*next, "sync_create", mode, keyHash, now); cached != nil {
			if cached.RequestFingerprint != fingerprint {
				return ErrIdempotencyConflict
			}
			cachedJob, ok := findJob(next.Jobs, cached.ResourceID)
			if !ok {
				return ErrJobNotFound
			}
			job = cachedJob
			return nil
		}
		current, linked := confirmedLink(*next, gameID, mode, gameAgg.SourceProviderDemo)
		if !linked || current.ID != link.ID || current.LinkRevision != link.LinkRevision {
			return ErrRevisionConflict
		}
		if _, ok := next.Games[gameID]; !ok {
			return ErrGameNotFound
		}
		for _, existing := range next.Jobs {
			if existing.GameID == gameID && existing.Mode == mode && (existing.Status == gameAgg.SyncJobQueued || existing.Status == gameAgg.SyncJobRunning) {
				return ErrSourceUnavailable
			}
		}
		for _, capability := range capabilities {
			if appendErr := appendDemoSyncResult(next, &job, candidate, stamp, capability, country, currency, now); appendErr != nil {
				return appendErr
			}
		}
		job.Status = summarizeSourceResults(job.SourceResults)
		next.Jobs = append(next.Jobs, job)
		appendIdempotency(next, gameAgg.IdempotencyRecord{
			Operation: "sync_create", Mode: mode, KeyHash: keyHash,
			RequestFingerprint: fingerprint, StatusCode: 202, ResourceID: job.ID,
			CreatedAt: now, ExpiresAt: now.Add(24 * time.Hour),
		}, now)
		return nil
	})
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	return s.assembler.Job(job), 202, nil
}

func appendDemoSyncResult(state *gameAgg.CatalogState, job *gameAgg.SyncJob, candidate gameAgg.GameCandidate, stamp gameAgg.SourceStamp, capability, country, currency string, now time.Time) error {
	result := gameAgg.SourceResult{Provider: candidate.Provider, Capability: capability, Status: catalogSourceStatusSucceeded, FetchedAt: timePointer(now)}
	dataAt := previousDataAt(*state, stamp, capability)
	switch capability {
	case catalogCapabilityMetadata:
		metadata := gameAgg.MetadataSnapshot{
			SourceStamp: stamp, Name: candidate.Name, Description: candidate.Description,
			Developer: candidate.Developer, Publisher: candidate.Publisher,
			Genres: cloneStrings(candidate.Genres), Platforms: cloneStrings(candidate.Platforms),
			ReleaseDate: cloneTime(candidate.ReleaseDate), CoverURL: candidate.CoverURL, Locale: "en", FetchedAt: now,
		}
		state.Metadata = append(state.Metadata, metadata)
		if err := state.ApplyMetadataSnapshot(metadata, now); err != nil {
			return err
		}
		dataAt = timePointer(now)
	case catalogCapabilityRatings:
		if candidate.Rating == nil && len(candidate.Ratings) == 0 {
			result.Status = catalogSourceStatusNoData
		} else {
			ratings := candidate.Ratings
			if len(ratings) == 0 {
				ratings = []gameAgg.CandidateRating{*candidate.Rating}
			}
			for _, rating := range ratings {
				state.Ratings = append(state.Ratings, gameAgg.RatingSnapshot{SourceStamp: stamp, Metric: rating.Metric, Value: cloneFloat(rating.Value), ScaleMax: rating.ScaleMax, Normalized100: cloneFloat(rating.Normalized100), SampleCount: cloneInt64(rating.SampleCount), PositiveCount: cloneInt64(rating.PositiveCount), NegativeCount: cloneInt64(rating.NegativeCount), ObservedAt: now, FetchedAt: now})
			}
		}
	case catalogCapabilityOffers:
		if candidate.Offer == nil || candidate.Offer.Country != country || candidate.Offer.Currency != currency {
			result.Status = catalogSourceStatusNoData
		} else {
			state.Offers = append(state.Offers, gameAgg.PriceObservation{
				SourceStamp: stamp, OfferID: "demo:" + candidate.ExternalID + ":" + candidate.Offer.Shop,
				ProductID: candidate.ExternalID, Edition: candidate.Edition, Shop: candidate.Offer.Shop,
				Country: country, Currency: currency, AmountMinor: candidate.Offer.AmountMinor,
				RegularMinor: cloneInt64(candidate.Offer.RegularMinor), ObservedAt: now, FetchedAt: now,
				ScopeConfirmed: candidate.Offer.ScopeConfirmed,
			})
		}
	case catalogCapabilityPlayers:
		result.Status, result.ErrorCode = catalogSourceStatusNotSupported, "CAPABILITY_NOT_SUPPORTED"
	case catalogCapabilityNews:
		result.Status, result.ErrorCode = catalogSourceStatusNotSupported, "CAPABILITY_NOT_SUPPORTED"
	}
	state.SourceStates = append(state.SourceStates, gameAgg.SourceState{
		GameID: job.GameID, Mode: job.Mode, LinkID: stamp.LinkID, LinkRevision: stamp.LinkRevision,
		ExternalID: stamp.ExternalID, Provider: candidate.Provider, Capability: capability,
		Status: result.Status, LastAttemptAt: timePointer(now), LastDataAt: dataAt,
	})
	job.SourceResults = append(job.SourceResults, result)
	return nil
}

func previousDataAt(state gameAgg.CatalogState, stamp gameAgg.SourceStamp, capability string) *time.Time {
	for index := len(state.SourceStates) - 1; index >= 0; index-- {
		source := state.SourceStates[index]
		if source.GameID == stamp.GameID && source.Mode == stamp.Mode && source.LinkID == stamp.LinkID && source.LinkRevision == stamp.LinkRevision && source.Provider == stamp.Provider && source.ExternalID == stamp.ExternalID && source.Capability == capability {
			return cloneTime(source.LastDataAt)
		}
	}
	return nil
}

func summarizeSourceResults(results []gameAgg.SourceResult) gameAgg.SyncJobStatus {
	successes, failures := 0, 0
	for _, result := range results {
		switch result.Status {
		case catalogSourceStatusSucceeded, catalogSourceStatusNoData:
			successes++
		default:
			failures++
		}
	}
	if failures == 0 {
		return gameAgg.SyncJobSucceeded
	}
	if successes == 0 {
		return gameAgg.SyncJobFailed
	}
	return gameAgg.SyncJobPartial
}

func confirmedLink(state gameAgg.CatalogState, gameID string, mode gameAgg.CatalogMode, provider gameAgg.SourceProvider) (gameAgg.ExternalGameLink, bool) {
	for _, link := range state.Links {
		if link.GameID == gameID && link.Mode == mode && link.Provider == provider && link.Status == gameAgg.SourceLinkConfirmed {
			return link, true
		}
	}
	return gameAgg.ExternalGameLink{}, false
}
