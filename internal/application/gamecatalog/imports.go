package gamecatalog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

func (s *Service) Import(ctx context.Context, request dto.CatalogImportRequest, key string) (dto.CatalogImportResponseDTO, int, error) {
	mode, store, err := s.resolve(request.Mode)
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, err
	}
	request.Mode = string(mode)
	request.Provider = strings.TrimSpace(request.Provider)
	request.ExternalID = strings.TrimSpace(request.ExternalID)
	request.CandidateRevision = strings.TrimSpace(request.CandidateRevision)
	request.TargetGameID = strings.TrimSpace(request.TargetGameID)
	if request.ExternalID == "" || request.CandidateRevision == "" || request.Provider == "" {
		return dto.CatalogImportResponseDTO{}, 0, ErrInvalidInput
	}
	var source repo.GameCatalogSource
	if mode == gameAgg.CatalogModeDemo {
		if request.Provider != string(gameAgg.SourceProviderDemo) || s.source == nil || s.source.Provider() != gameAgg.SourceProviderDemo {
			return dto.CatalogImportResponseDTO{}, 0, ErrSourceUnavailable
		}
		source = s.source
	} else {
		liveSource, sourceErr := s.liveSource(gameAgg.SourceProvider(request.Provider))
		if sourceErr != nil {
			return dto.CatalogImportResponseDTO{}, 0, sourceErr
		}
		source = liveSource
	}
	keyHash, err := idempotencyKeyHash(key)
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, err
	}
	fingerprint, err := requestFingerprint(request)
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, fmt.Errorf("fingerprint catalog import: %w", err)
	}
	now := s.now().UTC()
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, err
	}
	if cached := findIdempotency(state, "game_import", mode, keyHash, now); cached != nil {
		if cached.RequestFingerprint != fingerprint {
			return dto.CatalogImportResponseDTO{}, 0, ErrIdempotencyConflict
		}
		return dto.CatalogImportResponseDTO{GameID: cached.ResourceID, Created: cached.StatusCode == 201}, cached.StatusCode, nil
	}
	var targetRevision uint64
	if request.TargetGameID != "" {
		target, exists := state.Games[request.TargetGameID]
		if !exists {
			return dto.CatalogImportResponseDTO{}, 0, ErrGameNotFound
		}
		targetRevision = target.Revision
	}
	candidate, err := source.Find(ctx, request.ExternalID)
	if errors.Is(err, repo.ErrGameCandidateNotFound) {
		return dto.CatalogImportResponseDTO{}, 0, ErrCandidateNotFound
	}
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, fmt.Errorf("read catalog candidate: %w", err)
	}
	if candidate.Provider != gameAgg.SourceProvider(request.Provider) || candidate.ExternalID != request.ExternalID || candidate.CandidateRevision != request.CandidateRevision {
		return dto.CatalogImportResponseDTO{}, 0, ErrRevisionConflict
	}
	if err = validateCandidate(candidate); err != nil {
		return dto.CatalogImportResponseDTO{}, 0, err
	}
	gameID, err := newID("game_")
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, fmt.Errorf("create catalog game ID: %w", err)
	}
	linkID, err := newID("link_")
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, fmt.Errorf("create source link ID: %w", err)
	}
	created := false
	statusCode := 0
	resourceID := ""
	_, err = store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		if cached := findIdempotency(*next, "game_import", mode, keyHash, now); cached != nil {
			if cached.RequestFingerprint != fingerprint {
				return ErrIdempotencyConflict
			}
			created = cached.StatusCode == 201
			resourceID, statusCode = cached.ResourceID, cached.StatusCode
			return nil
		}
		for _, link := range next.Links {
			if link.Mode != mode || link.Provider != candidate.Provider || link.ExternalID != candidate.ExternalID || link.Status != gameAgg.SourceLinkConfirmed {
				continue
			}
			if request.TargetGameID == "" {
				resourceID, statusCode = link.GameID, 200
				appendImportRecord(next, mode, keyHash, fingerprint, statusCode, resourceID, now)
				return nil
			}
			if link.GameID == request.TargetGameID {
				resourceID, statusCode = link.GameID, 200
				appendImportRecord(next, mode, keyHash, fingerprint, statusCode, resourceID, now)
				return nil
			}
			return ErrLinkConflict
		}
		if request.TargetGameID != "" {
			target, exists := next.Games[request.TargetGameID]
			if !exists {
				return ErrGameNotFound
			}
			if target.Revision != targetRevision {
				return ErrRevisionConflict
			}
			target.Revision++
			target.UpdatedAt = now
			if candidate.Provider == gameAgg.SourceProviderIGDB {
				target.SuggestedSources = cloneSuggestedSources(candidate.RelatedSources)
			}
			next.Games[target.ID] = target
			gameID = request.TargetGameID
		} else {
			kind := candidate.ContentKind
			if kind == "" {
				kind = gameAgg.GameContentBase
			}
			next.Games[gameID] = gameAgg.CatalogGame{
				ID: gameID, Name: candidate.Name, Description: candidate.Description,
				Developer: candidate.Developer, Publisher: candidate.Publisher,
				ReleaseDate: cloneTime(candidate.ReleaseDate), CoverURL: candidate.CoverURL,
				ContentKind: kind, Edition: candidate.Edition,
				Platforms: cloneStrings(candidate.Platforms), Genres: cloneStrings(candidate.Genres),
				Revision: 1, CreatedAt: now, UpdatedAt: now,
				SuggestedSources: cloneSuggestedSources(candidate.RelatedSources),
			}
			created = true
		}
		linkRevision := uint64(1)
		if request.TargetGameID != "" {
			for i := range next.Links {
				current := &next.Links[i]
				if current.GameID == gameID && current.Mode == mode && current.Provider == candidate.Provider && current.Status == gameAgg.SourceLinkConfirmed {
					current.Status = gameAgg.SourceLinkRemoved
					linkRevision = current.LinkRevision + 1
					break
				}
			}
		}
		link := gameAgg.ExternalGameLink{
			ID: linkID, GameID: gameID, Mode: mode, Provider: candidate.Provider,
			ExternalID: candidate.ExternalID, LinkRevision: linkRevision, Status: gameAgg.SourceLinkConfirmed,
			MatchMethod: catalogLinkMatchUserConfirmed, Platforms: cloneStrings(candidate.Platforms), Edition: candidate.Edition,
			ConfirmedAt: timePointer(now),
		}
		next.Links = append(next.Links, link)
		stamp := gameAgg.SourceStamp{
			GameID: gameID, Mode: mode, LinkID: linkID, LinkRevision: link.LinkRevision,
			Provider: candidate.Provider, ExternalID: candidate.ExternalID, SourceURL: candidate.SourceURL,
		}
		next.Metadata = append(next.Metadata, gameAgg.MetadataSnapshot{
			SourceStamp: stamp, Name: candidate.Name, Description: candidate.Description,
			Developer: candidate.Developer, Publisher: candidate.Publisher,
			Genres: cloneStrings(candidate.Genres), Platforms: cloneStrings(candidate.Platforms),
			ReleaseDate: cloneTime(candidate.ReleaseDate), CoverURL: candidate.CoverURL,
			Locale: "en", FetchedAt: now,
		})
		if candidate.Rating != nil && len(candidate.Ratings) == 0 {
			next.Ratings = append(next.Ratings, gameAgg.RatingSnapshot{
				SourceStamp: stamp, Metric: candidate.Rating.Metric,
				Value: cloneFloat(candidate.Rating.Value), ScaleMax: candidate.Rating.ScaleMax,
				Normalized100: cloneFloat(candidate.Rating.Normalized100), SampleCount: cloneInt64(candidate.Rating.SampleCount),
				ObservedAt: now, FetchedAt: now,
			})
		}
		for _, rating := range candidate.Ratings {
			next.Ratings = append(next.Ratings, gameAgg.RatingSnapshot{SourceStamp: stamp, Metric: rating.Metric, Value: cloneFloat(rating.Value), ScaleMax: rating.ScaleMax, Normalized100: cloneFloat(rating.Normalized100), SampleCount: cloneInt64(rating.SampleCount), PositiveCount: cloneInt64(rating.PositiveCount), NegativeCount: cloneInt64(rating.NegativeCount), ObservedAt: now, FetchedAt: now})
		}
		if candidate.Offer != nil {
			next.Offers = append(next.Offers, gameAgg.PriceObservation{
				SourceStamp: stamp, OfferID: "demo:" + candidate.ExternalID + ":" + candidate.Offer.Shop,
				ProductID: candidate.ExternalID, Edition: candidate.Edition, Shop: candidate.Offer.Shop,
				Country: candidate.Offer.Country, Currency: candidate.Offer.Currency,
				AmountMinor: candidate.Offer.AmountMinor, RegularMinor: cloneInt64(candidate.Offer.RegularMinor),
				ObservedAt: now, FetchedAt: now, ScopeConfirmed: candidate.Offer.ScopeConfirmed,
			})
		}
		for _, capability := range []string{catalogCapabilityMetadata, catalogCapabilityRatings, catalogCapabilityOffers} {
			status := catalogSourceStatusNoData
			dataAt := (*time.Time)(nil)
			if (capability == catalogCapabilityMetadata) || (capability == catalogCapabilityRatings && (candidate.Rating != nil || len(candidate.Ratings) > 0)) || (capability == catalogCapabilityOffers && candidate.Offer != nil) {
				status = "demo_data"
				if mode == gameAgg.CatalogModeLive {
					status = "live_data"
				}
				dataAt = timePointer(now)
			}
			if mode == gameAgg.CatalogModeLive && candidate.Provider == gameAgg.SourceProviderSteam {
				status, dataAt = "not_fetched", nil
				if capability != catalogCapabilityRatings {
					status = catalogSourceStatusNotSupported
				}
			}
			next.SourceStates = append(next.SourceStates, gameAgg.SourceState{
				GameID: gameID, Mode: mode, LinkID: link.ID, LinkRevision: link.LinkRevision,
				ExternalID: link.ExternalID, Provider: candidate.Provider,
				Capability: capability, Status: status, LastAttemptAt: timePointer(now),
				LastDataAt: dataAt,
			})
		}
		resourceID, statusCode = gameID, 201
		if request.TargetGameID != "" {
			statusCode = 200
		}
		appendImportRecord(next, mode, keyHash, fingerprint, statusCode, resourceID, now)
		return nil
	})
	if errors.Is(err, gameAgg.ErrDuplicateSourceMapping) {
		err = ErrLinkConflict
	}
	if err != nil {
		return dto.CatalogImportResponseDTO{}, 0, err
	}
	return dto.CatalogImportResponseDTO{GameID: resourceID, Created: created || statusCode == 201}, statusCode, nil
}

func cloneSuggestedSources(values []gameAgg.SuggestedSourceLink) []gameAgg.SuggestedSourceLink {
	return append([]gameAgg.SuggestedSourceLink(nil), values...)
}

func appendImportRecord(state *gameAgg.CatalogState, mode gameAgg.CatalogMode, keyHash, fingerprint string, statusCode int, gameID string, now time.Time) {
	appendIdempotency(state, gameAgg.IdempotencyRecord{
		Operation: "game_import", Mode: mode, KeyHash: keyHash,
		RequestFingerprint: fingerprint, StatusCode: statusCode, ResourceID: gameID,
		CreatedAt: now, ExpiresAt: now.Add(24 * time.Hour),
	}, now)
}

func validateCandidate(candidate gameAgg.GameCandidate) error {
	if candidate.Name == "" || candidate.ExternalID == "" || candidate.CandidateRevision == "" {
		return ErrInvalidInput
	}
	if candidate.Rating != nil && candidate.Rating.Value != nil && (candidate.Rating.ScaleMax <= 0 || *candidate.Rating.Value < 0 || *candidate.Rating.Value > candidate.Rating.ScaleMax) {
		return ErrInvalidInput
	}
	if candidate.Offer != nil {
		offer := candidate.Offer
		if offer.AmountMinor < 0 || offer.Shop == "" || len(offer.Country) != 2 || len(offer.Currency) != 3 {
			return ErrInvalidInput
		}
		if offer.RegularMinor != nil && *offer.RegularMinor < offer.AmountMinor {
			return ErrInvalidInput
		}
	}
	return nil
}

func newID(prefix string) (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(bytes), nil
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneInt64(value *int64) *int64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func timePointer(value time.Time) *time.Time {
	copy := value
	return &copy
}
