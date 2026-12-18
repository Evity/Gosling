package game

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var ErrDuplicateSourceMapping = errors.New("duplicate confirmed source mapping")

const catalogCurrencyUSD = "USD"

func NewCatalogState(mode CatalogMode) (CatalogState, error) {
	state := CatalogState{SchemaVersion: CatalogSchemaVersion, Mode: mode, Games: map[string]CatalogGame{}}
	if err := state.Validate(); err != nil {
		return CatalogState{}, err
	}
	return state, nil
}

func (s CatalogState) Clone() CatalogState {
	copy := s
	copy.Games = make(map[string]CatalogGame, len(s.Games))
	for id, value := range s.Games {
		value.Platforms = cloneStrings(value.Platforms)
		value.Genres = cloneStrings(value.Genres)
		value.SuggestedSources = slices.Clone(value.SuggestedSources)
		value.ManualOverrides = cloneStringMap(value.ManualOverrides)
		value.ReleaseDate = cloneTime(value.ReleaseDate)
		copy.Games[id] = value
	}
	copy.Links = append([]ExternalGameLink(nil), s.Links...)
	for i := range copy.Links {
		copy.Links[i].Platforms = cloneStrings(copy.Links[i].Platforms)
		copy.Links[i].ConfirmedAt = cloneTime(copy.Links[i].ConfirmedAt)
	}
	copy.Metadata = append([]MetadataSnapshot(nil), s.Metadata...)
	for i := range copy.Metadata {
		copy.Metadata[i].Genres = cloneStrings(copy.Metadata[i].Genres)
		copy.Metadata[i].Platforms = cloneStrings(copy.Metadata[i].Platforms)
		copy.Metadata[i].ReleaseDate = cloneTime(copy.Metadata[i].ReleaseDate)
	}
	copy.Ratings = append([]RatingSnapshot(nil), s.Ratings...)
	for i := range copy.Ratings {
		copy.Ratings[i].Value = cloneFloat(copy.Ratings[i].Value)
		copy.Ratings[i].Normalized100 = cloneFloat(copy.Ratings[i].Normalized100)
		copy.Ratings[i].SampleCount = cloneInt64(copy.Ratings[i].SampleCount)
		copy.Ratings[i].PositiveCount = cloneInt64(copy.Ratings[i].PositiveCount)
		copy.Ratings[i].NegativeCount = cloneInt64(copy.Ratings[i].NegativeCount)
	}
	copy.Offers = append([]PriceObservation(nil), s.Offers...)
	for i := range copy.Offers {
		copy.Offers[i].RegularMinor = cloneInt64(copy.Offers[i].RegularMinor)
		copy.Offers[i].ValidUntil = cloneTime(copy.Offers[i].ValidUntil)
	}
	copy.Players = append([]PlayerSample(nil), s.Players...)
	copy.News = slices.Clone(s.News)
	copy.SourceStates = append([]SourceState(nil), s.SourceStates...)
	for i := range copy.SourceStates {
		copy.SourceStates[i].LastAttemptAt = cloneTime(copy.SourceStates[i].LastAttemptAt)
		copy.SourceStates[i].LastDataAt = cloneTime(copy.SourceStates[i].LastDataAt)
		copy.SourceStates[i].RetryAfter = cloneTime(copy.SourceStates[i].RetryAfter)
	}
	copy.Jobs = append([]SyncJob(nil), s.Jobs...)
	for i := range copy.Jobs {
		copy.Jobs[i].Capabilities = cloneStrings(copy.Jobs[i].Capabilities)
		copy.Jobs[i].SourceLinks = append([]SourceStamp(nil), copy.Jobs[i].SourceLinks...)
		copy.Jobs[i].SourceResults = append([]SourceResult(nil), copy.Jobs[i].SourceResults...)
		for j := range copy.Jobs[i].SourceResults {
			copy.Jobs[i].SourceResults[j].FetchedAt = cloneTime(copy.Jobs[i].SourceResults[j].FetchedAt)
			copy.Jobs[i].SourceResults[j].RetryAfter = cloneTime(copy.Jobs[i].SourceResults[j].RetryAfter)
		}
		copy.Jobs[i].StartedAt = cloneTime(copy.Jobs[i].StartedAt)
		copy.Jobs[i].FinishedAt = cloneTime(copy.Jobs[i].FinishedAt)
	}
	copy.Idempotency = append([]IdempotencyRecord(nil), s.Idempotency...)
	return copy
}

func (s CatalogState) CurrentRatings(gameID string) []RatingSnapshot {
	links := s.currentLinks(gameID)
	type ratingKey struct {
		LinkID, Provider, ExternalID string
		Metric                       RatingMetric
		Platform                     string
	}
	result := make([]RatingSnapshot, 0)
	positions := make(map[ratingKey]int)
	for _, rating := range s.Ratings {
		if rating.GameID != gameID || !validSourceStamp(s.Mode, s.Games, links, rating.SourceStamp) {
			continue
		}
		key := ratingKey{
			LinkID: rating.LinkID, Provider: string(rating.Provider), ExternalID: rating.ExternalID,
			Metric: rating.Metric, Platform: rating.Platform,
		}
		if index, exists := positions[key]; exists {
			if newerRating(rating, result[index]) {
				result[index] = cloneRating(rating)
			}
			continue
		}
		positions[key] = len(result)
		result = append(result, cloneRating(rating))
	}
	return result
}

func (s *CatalogState) ApplyMetadataSnapshot(snapshot MetadataSnapshot, updatedAt time.Time) error {
	if s == nil {
		return errors.New("catalog state is required")
	}
	links := s.currentLinks(snapshot.GameID)
	if !validSourceStamp(s.Mode, s.Games, links, snapshot.SourceStamp) {
		return errors.New("metadata snapshot references an invalid source mapping")
	}
	item, exists := s.Games[snapshot.GameID]
	if !exists {
		return errors.New("metadata snapshot references a missing game")
	}
	changed := false
	if !hasManualOverride(item, "name") && item.Name != snapshot.Name {
		item.Name, changed = snapshot.Name, true
	}
	if !hasManualOverride(item, "description") && item.Description != snapshot.Description {
		item.Description, changed = snapshot.Description, true
	}
	if !hasManualOverride(item, "developer") && item.Developer != snapshot.Developer {
		item.Developer, changed = snapshot.Developer, true
	}
	if !hasManualOverride(item, "publisher") && item.Publisher != snapshot.Publisher {
		item.Publisher, changed = snapshot.Publisher, true
	}
	if !slices.Equal(item.Genres, snapshot.Genres) {
		item.Genres, changed = cloneStrings(snapshot.Genres), true
	}
	if !slices.Equal(item.Platforms, snapshot.Platforms) {
		item.Platforms, changed = cloneStrings(snapshot.Platforms), true
	}
	if !hasManualOverride(item, "release_date") && !sameTime(item.ReleaseDate, snapshot.ReleaseDate) {
		item.ReleaseDate, changed = cloneTime(snapshot.ReleaseDate), true
	}
	if !hasManualOverride(item, "cover_url") && item.CoverURL != snapshot.CoverURL {
		item.CoverURL, changed = snapshot.CoverURL, true
	}
	if changed {
		item.Revision++
		item.UpdatedAt = updatedAt
		s.Games[item.ID] = item
	}
	return nil
}

func hasManualOverride(item CatalogGame, field string) bool {
	_, exists := item.ManualOverrides[field]
	return exists
}

func sameTime(left, right *time.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equal(*right)
}

func (s CatalogState) CurrentOffers(gameID string) []PriceObservation {
	links := s.currentLinks(gameID)
	type offerKey struct {
		LinkID, Provider, ExternalID, OfferID, ProductID string
		Country, Currency, Shop, Platform, Edition, DRM  string
	}
	result := make([]PriceObservation, 0)
	positions := make(map[offerKey]int)
	for _, offer := range s.Offers {
		if offer.GameID != gameID || !validSourceStamp(s.Mode, s.Games, links, offer.SourceStamp) {
			continue
		}
		key := offerKey{
			LinkID: offer.LinkID, Provider: string(offer.Provider), ExternalID: offer.ExternalID,
			OfferID: offer.OfferID, ProductID: offer.ProductID, Country: offer.Country,
			Currency: offer.Currency, Shop: offer.Shop, Platform: offer.Platform,
			Edition: offer.Edition, DRM: offer.DRM,
		}
		if index, exists := positions[key]; exists {
			if newerOffer(offer, result[index]) {
				result[index] = clonePriceObservation(offer)
			}
			continue
		}
		positions[key] = len(result)
		result = append(result, clonePriceObservation(offer))
	}
	return result
}

func (s CatalogState) CurrentSourceStates(gameID string) []SourceState {
	links := s.currentLinks(gameID)
	type sourceKey struct{ LinkID, Provider, ExternalID, Capability string }
	result := make([]SourceState, 0)
	positions := make(map[sourceKey]int)
	for _, source := range s.SourceStates {
		stamp := SourceStamp{
			GameID: source.GameID, Mode: source.Mode, LinkID: source.LinkID,
			LinkRevision: source.LinkRevision, Provider: source.Provider, ExternalID: source.ExternalID,
		}
		if source.GameID != gameID || !validSourceStamp(s.Mode, s.Games, links, stamp) {
			continue
		}
		key := sourceKey{LinkID: source.LinkID, Provider: string(source.Provider), ExternalID: source.ExternalID, Capability: source.Capability}
		if index, exists := positions[key]; exists {
			if newerSourceState(source, result[index]) {
				result[index] = cloneSourceState(source)
			}
			continue
		}
		positions[key] = len(result)
		result = append(result, cloneSourceState(source))
	}
	return result
}

func (s CatalogState) currentLinks(gameID string) map[string]ExternalGameLink {
	links := make(map[string]ExternalGameLink)
	for _, link := range s.Links {
		if link.GameID == gameID && link.Mode == s.Mode && link.Status == SourceLinkConfirmed {
			links[link.ID] = link
		}
	}
	return links
}

func newerOffer(candidate, current PriceObservation) bool {
	return candidate.FetchedAt.After(current.FetchedAt) || candidate.FetchedAt.Equal(current.FetchedAt) && (candidate.ObservedAt.After(current.ObservedAt) || candidate.ObservedAt.Equal(current.ObservedAt))
}

func newerRating(candidate, current RatingSnapshot) bool {
	return candidate.FetchedAt.After(current.FetchedAt) || candidate.FetchedAt.Equal(current.FetchedAt) && (candidate.ObservedAt.After(current.ObservedAt) || candidate.ObservedAt.Equal(current.ObservedAt))
}

func newerSourceState(candidate, current SourceState) bool {
	if candidate.LastAttemptAt == nil {
		return false
	}
	if current.LastAttemptAt == nil {
		return true
	}
	return candidate.LastAttemptAt.After(*current.LastAttemptAt) || candidate.LastAttemptAt.Equal(*current.LastAttemptAt)
}

func clonePriceObservation(value PriceObservation) PriceObservation {
	value.RegularMinor = cloneInt64(value.RegularMinor)
	value.ValidUntil = cloneTime(value.ValidUntil)
	return value
}

func cloneRating(value RatingSnapshot) RatingSnapshot {
	value.Value = cloneFloat(value.Value)
	value.Normalized100 = cloneFloat(value.Normalized100)
	value.SampleCount = cloneInt64(value.SampleCount)
	value.PositiveCount = cloneInt64(value.PositiveCount)
	value.NegativeCount = cloneInt64(value.NegativeCount)
	return value
}

func cloneSourceState(value SourceState) SourceState {
	value.LastAttemptAt = cloneTime(value.LastAttemptAt)
	value.LastDataAt = cloneTime(value.LastDataAt)
	value.RetryAfter = cloneTime(value.RetryAfter)
	return value
}

func (s CatalogState) Validate() error {
	if s.SchemaVersion != CatalogSchemaVersion || (s.Mode != CatalogModeDemo && s.Mode != CatalogModeLive) || s.Games == nil {
		return errors.New("invalid catalog header")
	}
	for key, game := range s.Games {
		if key == "" || key != game.ID || strings.TrimSpace(game.Name) == "" || game.Revision == 0 {
			return fmt.Errorf("invalid catalog game %q", key)
		}
		if game.ContentKind != "" && game.ContentKind != GameContentBase && game.ContentKind != GameContentEdition && game.ContentKind != GameContentDLC && game.ContentKind != GameContentBundle && game.ContentKind != GameContentUnknown {
			return fmt.Errorf("invalid content kind for game %q", key)
		}
	}
	seen := make(map[string]struct{}, len(s.Links))
	gameProviders := make(map[string]struct{}, len(s.Links))
	links := make(map[string]ExternalGameLink, len(s.Links))
	for _, link := range s.Links {
		if link.ID == "" || link.GameID == "" || link.Provider == "" || link.ExternalID == "" || link.LinkRevision == 0 || link.Mode != s.Mode || (link.Status != SourceLinkSuggested && link.Status != SourceLinkConfirmed && link.Status != SourceLinkRemoved) {
			return fmt.Errorf("invalid source link %q", link.ID)
		}
		if _, ok := s.Games[link.GameID]; !ok {
			return fmt.Errorf("source link %q references missing game", link.ID)
		}
		if _, ok := links[link.ID]; ok {
			return fmt.Errorf("duplicate source link ID %q", link.ID)
		}
		links[link.ID] = link
		if link.Status == SourceLinkConfirmed {
			gameProvider := link.GameID + "\x00" + string(link.Provider)
			if _, exists := gameProviders[gameProvider]; exists {
				return fmt.Errorf("%w: multiple current links for %s", ErrDuplicateSourceMapping, gameProvider)
			}
			gameProviders[gameProvider] = struct{}{}
			key := string(link.Provider) + "\x00" + link.ExternalID
			if _, ok := seen[key]; ok {
				return fmt.Errorf("%w: %s:%s", ErrDuplicateSourceMapping, link.Provider, link.ExternalID)
			}
			seen[key] = struct{}{}
		}
	}
	for _, metadata := range s.Metadata {
		if !validSourceStamp(s.Mode, s.Games, links, metadata.SourceStamp) {
			return fmt.Errorf("invalid metadata snapshot for game %q", metadata.GameID)
		}
	}
	for _, rating := range s.Ratings {
		if !validSourceStamp(s.Mode, s.Games, links, rating.SourceStamp) || rating.Metric == "" {
			return fmt.Errorf("invalid rating snapshot for game %q", rating.GameID)
		}
		if rating.Value != nil && (rating.ScaleMax <= 0 || *rating.Value < 0 || *rating.Value > rating.ScaleMax) {
			return fmt.Errorf("rating outside scale for game %q", rating.GameID)
		}
		if rating.Normalized100 != nil && (rating.Value == nil || *rating.Normalized100 < 0 || *rating.Normalized100 > 100) {
			return fmt.Errorf("invalid normalized rating for game %q", rating.GameID)
		}
		if rating.SampleCount != nil && *rating.SampleCount < 0 {
			return fmt.Errorf("invalid rating sample count for game %q", rating.GameID)
		}
		if rating.PositiveCount != nil && *rating.PositiveCount < 0 || rating.NegativeCount != nil && *rating.NegativeCount < 0 {
			return fmt.Errorf("invalid review counts for game %q", rating.GameID)
		}
		if rating.SampleCount != nil && rating.PositiveCount != nil && rating.NegativeCount != nil {
			if *rating.PositiveCount > *rating.SampleCount || *rating.NegativeCount > *rating.SampleCount || *rating.PositiveCount != *rating.SampleCount-*rating.NegativeCount {
				return fmt.Errorf("inconsistent review counts for game %q", rating.GameID)
			}
		}
	}
	for _, offer := range s.Offers {
		if !validSourceStamp(s.Mode, s.Games, links, offer.SourceStamp) || offer.OfferID == "" || offer.Shop == "" || len(offer.Country) != 2 || !validCatalogCurrency(offer.Currency) || offer.AmountMinor < 0 {
			return fmt.Errorf("invalid price observation for game %q", offer.GameID)
		}
		if offer.RegularMinor != nil && *offer.RegularMinor < offer.AmountMinor {
			return fmt.Errorf("invalid regular price for game %q", offer.GameID)
		}
	}
	for _, player := range s.Players {
		if !validSourceStamp(s.Mode, s.Games, links, player.SourceStamp) || player.AppID == "" || player.PlayerCount < 0 {
			return fmt.Errorf("invalid player sample for game %q", player.GameID)
		}
	}
	for _, item := range s.News {
		if !validSourceStamp(s.Mode, s.Games, links, item.SourceStamp) || item.ID == "" || item.Title == "" || item.URL == "" || item.PublishedAt.IsZero() || item.FetchedAt.IsZero() {
			return fmt.Errorf("invalid news item for game %q", item.GameID)
		}
	}
	for _, source := range s.SourceStates {
		if source.GameID == "" || source.Mode != s.Mode || source.Provider == "" || source.Capability == "" || source.Status == "" {
			return fmt.Errorf("invalid source state for game %q", source.GameID)
		}
		if !validSourceStamp(s.Mode, s.Games, links, SourceStamp{
			GameID: source.GameID, Mode: source.Mode, LinkID: source.LinkID,
			LinkRevision: source.LinkRevision, Provider: source.Provider, ExternalID: source.ExternalID,
		}) {
			return fmt.Errorf("source state references invalid mapping for game %q", source.GameID)
		}
	}
	seenJobs := make(map[string]struct{}, len(s.Jobs))
	for _, job := range s.Jobs {
		if job.ID == "" || job.Mode != s.Mode || job.GameID == "" || job.Revision == 0 || !validJobStatus(job.Status) {
			return fmt.Errorf("invalid sync job %q", job.ID)
		}
		if _, ok := s.Games[job.GameID]; !ok {
			return fmt.Errorf("sync job %q references missing game", job.ID)
		}
		if _, ok := seenJobs[job.ID]; ok {
			return fmt.Errorf("duplicate sync job ID %q", job.ID)
		}
		if job.Status == SyncJobSucceeded || job.Status == SyncJobPartial || job.Status == SyncJobFailed || job.Status == SyncJobCanceled || job.Status == SyncJobInterrupted {
			if job.FinishedAt == nil {
				return fmt.Errorf("terminal sync job %q has no finish time", job.ID)
			}
		}
		if job.Status == SyncJobQueued && (job.StartedAt != nil || job.FinishedAt != nil) {
			return fmt.Errorf("queued sync job %q has lifecycle timestamps", job.ID)
		}
		if job.Status == SyncJobRunning && job.FinishedAt != nil {
			return fmt.Errorf("running sync job %q has a finish time", job.ID)
		}
		if job.StartedAt != nil && job.FinishedAt != nil && job.FinishedAt.Before(*job.StartedAt) {
			return fmt.Errorf("sync job %q finished before it started", job.ID)
		}
		for _, stamp := range job.SourceLinks {
			if stamp.GameID != job.GameID || !validSourceStamp(s.Mode, s.Games, links, stamp) {
				return fmt.Errorf("sync job %q has an invalid source mapping snapshot", job.ID)
			}
		}
		seenJobs[job.ID] = struct{}{}
	}
	seenIdempotency := make(map[string]struct{}, len(s.Idempotency))
	for _, record := range s.Idempotency {
		decoded, decodeErr := hex.DecodeString(record.KeyHash)
		if record.Operation != "game_import" && record.Operation != "sync_create" || record.Mode != s.Mode || len(decoded) != 32 || decodeErr != nil || record.RequestFingerprint == "" || record.ResourceID == "" || record.ExpiresAt.Before(record.CreatedAt) {
			return fmt.Errorf("invalid idempotency record for %s", record.Operation)
		}
		key := record.Operation + "\x00" + record.KeyHash
		if _, ok := seenIdempotency[key]; ok {
			return fmt.Errorf("duplicate idempotency record for %s", record.Operation)
		}
		seenIdempotency[key] = struct{}{}
	}
	return nil
}

func validSourceStamp(mode CatalogMode, games map[string]CatalogGame, links map[string]ExternalGameLink, stamp SourceStamp) bool {
	link, ok := links[stamp.LinkID]
	if !ok {
		return false
	}
	_, gameExists := games[stamp.GameID]
	return gameExists && stamp.GameID == link.GameID && stamp.Mode == mode && stamp.LinkRevision == link.LinkRevision && stamp.Provider == link.Provider && stamp.ExternalID == link.ExternalID
}

func validCatalogCurrency(currency string) bool {
	return currency == catalogCurrencyUSD || currency == "EUR" || currency == "GBP" || currency == "CNY" || currency == "JPY"
}

func validJobStatus(status SyncJobStatus) bool {
	return status == SyncJobQueued || status == SyncJobRunning || status == SyncJobSucceeded || status == SyncJobPartial || status == SyncJobFailed || status == SyncJobCanceled || status == SyncJobInterrupted
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	copy := make(map[string]string, len(values))
	for key, value := range values {
		copy[key] = value
	}
	return copy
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
