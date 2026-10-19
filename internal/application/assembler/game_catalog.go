package assembler

import (
	"slices"
	"time"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
)

type GameCatalogAssembler struct{}

func NewGameCatalogAssembler() *GameCatalogAssembler {
	return &GameCatalogAssembler{}
}

func (a *GameCatalogAssembler) Candidate(candidate gameAgg.GameCandidate) dto.CatalogCandidateDTO {
	result := dto.CatalogCandidateDTO{
		Provider: string(candidate.Provider), ExternalID: candidate.ExternalID,
		CandidateRevision: candidate.CandidateRevision, Name: candidate.Name,
		Description: candidate.Description, Developer: candidate.Developer, Publisher: candidate.Publisher,
		ReleaseDate: cloneTime(candidate.ReleaseDate), CoverURL: candidate.CoverURL,
		ContentKind: string(candidate.ContentKind), Edition: candidate.Edition,
		Platforms: slices.Clone(candidate.Platforms), Genres: slices.Clone(candidate.Genres), SourceURL: candidate.SourceURL,
	}
	if candidate.Rating != nil {
		result.Rating = &dto.CatalogCandidateRatingDTO{
			Metric: string(candidate.Rating.Metric), Value: cloneFloat(candidate.Rating.Value),
			ScaleMax: candidate.Rating.ScaleMax, Normalized100: cloneFloat(candidate.Rating.Normalized100),
			SampleCount:   cloneInt64(candidate.Rating.SampleCount),
			PositiveCount: cloneInt64(candidate.Rating.PositiveCount), NegativeCount: cloneInt64(candidate.Rating.NegativeCount),
		}
	}
	for _, rating := range candidate.Ratings {
		result.Ratings = append(result.Ratings, dto.CatalogCandidateRatingDTO{
			Metric: string(rating.Metric), Value: cloneFloat(rating.Value), ScaleMax: rating.ScaleMax,
			Normalized100: cloneFloat(rating.Normalized100), SampleCount: cloneInt64(rating.SampleCount),
			PositiveCount: cloneInt64(rating.PositiveCount), NegativeCount: cloneInt64(rating.NegativeCount),
		})
	}
	for _, source := range candidate.RelatedSources {
		result.RelatedSources = append(result.RelatedSources, dto.CatalogSuggestedSourceDTO{Provider: string(source.Provider), ExternalID: source.ExternalID})
	}
	if candidate.Offer != nil {
		result.Offer = &dto.CatalogCandidateOfferDTO{
			Shop: candidate.Offer.Shop, Country: candidate.Offer.Country,
			Currency: candidate.Offer.Currency, AmountMinor: candidate.Offer.AmountMinor,
			RegularMinor: cloneInt64(candidate.Offer.RegularMinor), ScopeConfirmed: candidate.Offer.ScopeConfirmed,
		}
	}
	return result
}

func (a *GameCatalogAssembler) Game(state gameAgg.CatalogState, item gameAgg.CatalogGame) dto.CatalogGameDTO {
	result := dto.CatalogGameDTO{
		ID: item.ID, Name: item.Name, Description: item.Description, Developer: item.Developer,
		Publisher: item.Publisher, ReleaseDate: cloneTime(item.ReleaseDate), CoverURL: item.CoverURL,
		ContentKind: string(item.ContentKind), Edition: item.Edition, Platforms: slices.Clone(item.Platforms),
		Genres: slices.Clone(item.Genres), ParentGameID: item.ParentGameID,
		ManualOverrides: cloneStringMap(item.ManualOverrides), ManualRevision: item.ManualRevision,
		Revision: item.Revision, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		Links: make([]dto.CatalogLinkDTO, 0), Ratings: make([]dto.CatalogRatingDTO, 0),
		Offers: make([]dto.CatalogOfferDTO, 0), Players: make([]dto.CatalogPlayerDTO, 0),
		SourceStates: make([]dto.CatalogSourceStateDTO, 0),
		News:         make([]dto.CatalogNewsDTO, 0),
	}
	for _, source := range item.SuggestedSources {
		result.SuggestedSources = append(result.SuggestedSources, dto.CatalogSuggestedSourceDTO{Provider: string(source.Provider), ExternalID: source.ExternalID})
	}
	activeLinks := make(map[string]gameAgg.ExternalGameLink)
	for _, link := range state.Links {
		if link.GameID != item.ID || link.Mode != state.Mode || link.Status != gameAgg.SourceLinkConfirmed {
			continue
		}
		activeLinks[link.ID] = link
		result.Links = append(result.Links, dto.CatalogLinkDTO{
			ID: link.ID, Provider: string(link.Provider), ExternalID: link.ExternalID,
			LinkRevision: link.LinkRevision, Status: string(link.Status), MatchMethod: link.MatchMethod,
			Platforms: slices.Clone(link.Platforms), Edition: link.Edition, ConfirmedAt: cloneTime(link.ConfirmedAt),
		})
	}
	for _, rating := range state.CurrentRatings(item.ID) {
		result.Ratings = append(result.Ratings, dto.CatalogRatingDTO{
			Provider: string(rating.Provider), ExternalID: rating.ExternalID, SourceURL: rating.SourceURL,
			Metric: string(rating.Metric), Platform: rating.Platform, Value: cloneFloat(rating.Value),
			ScaleMax: rating.ScaleMax, Normalized100: cloneFloat(rating.Normalized100),
			SampleCount: cloneInt64(rating.SampleCount), ObservedAt: rating.ObservedAt, FetchedAt: rating.FetchedAt,
			PositiveCount: cloneInt64(rating.PositiveCount), NegativeCount: cloneInt64(rating.NegativeCount),
		})
	}
	for _, offer := range state.CurrentOffers(item.ID) {
		if currentStamp(state.Mode, activeLinks, offer.SourceStamp) {
			result.Offers = append(result.Offers, dto.CatalogOfferDTO{
				Provider: string(offer.Provider), ExternalID: offer.ExternalID, SourceURL: offer.SourceURL,
				OfferID: offer.OfferID, ProductID: offer.ProductID, Edition: offer.Edition,
				Platform: offer.Platform, DRM: offer.DRM, Shop: offer.Shop, Country: offer.Country,
				Currency: offer.Currency, AmountMinor: offer.AmountMinor, RegularMinor: cloneInt64(offer.RegularMinor),
				ObservedAt: offer.ObservedAt, FetchedAt: offer.FetchedAt, ValidUntil: cloneTime(offer.ValidUntil),
				ScopeConfirmed: offer.ScopeConfirmed,
			})
		}
	}
	for _, player := range state.CurrentPlayers(item.ID) {
		if currentStamp(state.Mode, activeLinks, player.SourceStamp) {
			result.Players = append(result.Players, dto.CatalogPlayerDTO{
				Provider: string(player.Provider), ExternalID: player.ExternalID, AppID: player.AppID,
				PlayerCount: player.PlayerCount, SampledAt: player.SampledAt, FetchedAt: player.FetchedAt,
			})
		}
	}
	for _, item := range state.CurrentNews(item.ID) {
		result.News = append(result.News, dto.CatalogNewsDTO{
			Provider: string(item.Provider), ExternalID: item.ExternalID, SourceURL: item.SourceURL,
			ID: item.ID, Title: item.Title, URL: item.URL, PublishedAt: item.PublishedAt, FetchedAt: item.FetchedAt,
		})
	}
	for _, source := range state.CurrentSourceStates(item.ID) {
		if source.GameID == item.ID && currentStamp(state.Mode, activeLinks, gameAgg.SourceStamp{
			GameID: source.GameID, Mode: source.Mode, LinkID: source.LinkID,
			LinkRevision: source.LinkRevision, Provider: source.Provider, ExternalID: source.ExternalID,
		}) {
			result.SourceStates = append(result.SourceStates, dto.CatalogSourceStateDTO{
				Provider: string(source.Provider), Capability: source.Capability, Status: source.Status,
				LastAttemptAt: cloneTime(source.LastAttemptAt), LastDataAt: cloneTime(source.LastDataAt),
				LastErrorCode: source.LastErrorCode, RetryAfter: cloneTime(source.RetryAfter),
			})
		}
	}
	return result
}

func (a *GameCatalogAssembler) Job(job gameAgg.SyncJob) dto.CatalogJobDTO {
	result := dto.CatalogJobDTO{
		ID: job.ID, Mode: string(job.Mode), GameID: job.GameID, Capabilities: slices.Clone(job.Capabilities),
		Country: job.Country, Currency: job.Currency, SourceLinks: make([]dto.CatalogJobSourceLinkDTO, 0, len(job.SourceLinks)),
		Status: string(job.Status), Revision: job.Revision, CreatedAt: job.CreatedAt,
		StartedAt: cloneTime(job.StartedAt), FinishedAt: cloneTime(job.FinishedAt),
		SourceResults: make([]dto.CatalogJobSourceDTO, 0, len(job.SourceResults)),
	}
	for _, source := range job.SourceLinks {
		result.SourceLinks = append(result.SourceLinks, dto.CatalogJobSourceLinkDTO{
			LinkID: source.LinkID, LinkRevision: source.LinkRevision,
			Provider: string(source.Provider), ExternalID: source.ExternalID,
		})
	}
	for _, source := range job.SourceResults {
		result.SourceResults = append(result.SourceResults, dto.CatalogJobSourceDTO{
			Provider: string(source.Provider), Capability: source.Capability, Status: source.Status,
			ErrorCode: source.ErrorCode, FetchedAt: cloneTime(source.FetchedAt),
			RetryAfter: cloneTime(source.RetryAfter),
		})
	}
	return result
}

func currentStamp(mode gameAgg.CatalogMode, links map[string]gameAgg.ExternalGameLink, stamp gameAgg.SourceStamp) bool {
	link, ok := links[stamp.LinkID]
	return ok && stamp.Mode == mode && stamp.LinkRevision == link.LinkRevision && stamp.Provider == link.Provider && stamp.ExternalID == link.ExternalID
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
