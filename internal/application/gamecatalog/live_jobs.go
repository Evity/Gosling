package gamecatalog

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

func (s *Service) createLiveSyncJob(ctx context.Context, store repo.CatalogStore, gameID string, request dto.CatalogSyncJobRequest, key string) (dto.CatalogJobDTO, int, error) {
	s.workerMu.Lock()
	defer s.workerMu.Unlock()
	if s.closing || s.workerCancel == nil {
		return dto.CatalogJobDTO{}, 0, &repo.GameSourceError{Code: "SOURCE_UNAVAILABLE"}
	}
	if gameID == "" {
		return dto.CatalogJobDTO{}, 0, ErrInvalidInput
	}
	capabilities := normalizeCapabilities(request.Capabilities)
	if len(capabilities) == 0 || len(capabilities) > 5 {
		return dto.CatalogJobDTO{}, 0, ErrInvalidInput
	}
	for _, capability := range capabilities {
		if capability != catalogCapabilityMetadata && capability != catalogCapabilityRatings && capability != catalogCapabilityOffers && capability != catalogCapabilityPlayers && capability != catalogCapabilityNews {
			return dto.CatalogJobDTO{}, 0, ErrInvalidInput
		}
	}
	country, currency := strings.ToUpper(strings.TrimSpace(request.Country)), strings.ToUpper(strings.TrimSpace(request.Currency))
	if country == "" {
		country = "US"
	}
	if currency == "" {
		currency = catalogDefaultCurrency
	}
	if len(country) != 2 || (currency != catalogDefaultCurrency && currency != "EUR" && currency != "GBP" && currency != "CNY" && currency != "JPY") {
		return dto.CatalogJobDTO{}, 0, ErrInvalidInput
	}
	keyHash, err := idempotencyKeyHash(key)
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	requestHash, err := requestFingerprint(struct {
		GameID            string
		Capabilities      []string
		Country, Currency string
	}{gameID, capabilities, country, currency})
	if err != nil {
		return dto.CatalogJobDTO{}, 0, fmt.Errorf("fingerprint live request: %w", err)
	}
	now := s.now().UTC()
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	if cached := findIdempotency(state, "sync_create", gameAgg.CatalogModeLive, keyHash, now); cached != nil {
		if cached.RequestFingerprint != requestHash {
			return dto.CatalogJobDTO{}, 0, ErrIdempotencyConflict
		}
		job, ok := findJob(state.Jobs, cached.ResourceID)
		if !ok {
			return dto.CatalogJobDTO{}, 0, ErrJobNotFound
		}
		return s.assembler.Job(job), cached.StatusCode, nil
	}
	item, ok := state.Games[gameID]
	if !ok {
		return dto.CatalogJobDTO{}, 0, ErrGameNotFound
	}
	links := liveJobLinks(state, gameID)
	if len(links) == 0 {
		return dto.CatalogJobDTO{}, 0, ErrSourceNotLinked
	}
	workHash, err := requestFingerprint(struct {
		Request        string
		Links          []gameAgg.SourceStamp
		ManualRevision uint64
	}{requestHash, links, item.ManualRevision})
	if err != nil {
		return dto.CatalogJobDTO{}, 0, fmt.Errorf("fingerprint live work: %w", err)
	}
	jobID, err := newID("job_")
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	job := gameAgg.SyncJob{ID: jobID, Mode: gameAgg.CatalogModeLive, GameID: gameID, Capabilities: capabilities, Country: country, Currency: currency, SourceLinks: links, Status: gameAgg.SyncJobQueued, Revision: 1, ManualRevision: item.ManualRevision, CreatedAt: now, WorkFingerprint: workHash}
	_, err = store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		if cached := findIdempotency(*next, "sync_create", gameAgg.CatalogModeLive, keyHash, now); cached != nil {
			if cached.RequestFingerprint != requestHash {
				return ErrIdempotencyConflict
			}
			var exists bool
			job, exists = findJob(next.Jobs, cached.ResourceID)
			if !exists {
				return ErrJobNotFound
			}
			return nil
		}
		current, exists := next.Games[gameID]
		if !exists {
			return ErrGameNotFound
		}
		if current.ManualRevision != item.ManualRevision || !slices.Equal(liveJobLinks(*next, gameID), links) {
			return ErrRevisionConflict
		}
		queued := 0
		for _, existing := range next.Jobs {
			if existing.Status == gameAgg.SyncJobQueued {
				queued++
			}
			if (existing.Status == gameAgg.SyncJobQueued || existing.Status == gameAgg.SyncJobRunning) && existing.WorkFingerprint == workHash {
				job = existing
				break
			}
		}
		if job.ID == jobID {
			if queued >= maxQueuedJobs {
				return &repo.GameSourceError{Code: "QUEUE_FULL"}
			}
			next.Jobs = append(next.Jobs, job)
		}
		appendIdempotency(next, gameAgg.IdempotencyRecord{Operation: "sync_create", Mode: gameAgg.CatalogModeLive, KeyHash: keyHash, RequestFingerprint: requestHash, StatusCode: 202, ResourceID: job.ID, CreatedAt: now, ExpiresAt: now.Add(24 * time.Hour)}, now)
		return nil
	})
	if err != nil {
		return dto.CatalogJobDTO{}, 0, err
	}
	return s.assembler.Job(job), 202, nil
}

func liveJobLinks(state gameAgg.CatalogState, gameID string) []gameAgg.SourceStamp {
	links := make([]gameAgg.SourceStamp, 0)
	for _, link := range state.Links {
		if link.GameID == gameID && link.Mode == gameAgg.CatalogModeLive && link.Status == gameAgg.SourceLinkConfirmed {
			links = append(links, gameAgg.SourceStamp{GameID: gameID, Mode: gameAgg.CatalogModeLive, LinkID: link.ID, LinkRevision: link.LinkRevision, Provider: link.Provider, ExternalID: link.ExternalID})
		}
	}
	slices.SortFunc(links, func(left, right gameAgg.SourceStamp) int {
		if result := strings.Compare(string(left.Provider), string(right.Provider)); result != 0 {
			return result
		}
		return strings.Compare(left.LinkID, right.LinkID)
	})
	return links
}
