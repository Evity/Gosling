package gamesources

import (
	pkgErrors "GList/pkg/errors"
	"context"
	"slices"
	"strings"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

type DemoCatalogSource struct{}

const (
	demoCandidateRevision = "demo-v1"
	demoDeveloper         = "Gosling Lab"
)

func NewDemoCatalogSource() *DemoCatalogSource {
	return &DemoCatalogSource{}
}

func (s *DemoCatalogSource) Provider() gameAgg.SourceProvider {
	return gameAgg.SourceProviderDemo
}

func (s *DemoCatalogSource) Search(ctx context.Context, query string) ([]gameAgg.GameCandidate, error) {
	if ctx == nil {
		return nil, pkgErrors.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	needle := strings.ToLower(strings.TrimSpace(query))
	results := make([]gameAgg.GameCandidate, 0, len(demoCandidates))
	for _, candidate := range demoCandidates {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if needle == "" || strings.Contains(strings.ToLower(candidate.Name), needle) {
			results = append(results, cloneCandidate(candidate))
		}
	}
	return results, nil
}

func (s *DemoCatalogSource) Find(ctx context.Context, externalID string) (gameAgg.GameCandidate, error) {
	if ctx == nil {
		return gameAgg.GameCandidate{}, pkgErrors.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return gameAgg.GameCandidate{}, err
	}
	for _, candidate := range demoCandidates {
		if candidate.ExternalID == externalID {
			return cloneCandidate(candidate), nil
		}
	}
	return gameAgg.GameCandidate{}, repo.ErrGameCandidateNotFound
}

func cloneCandidate(candidate gameAgg.GameCandidate) gameAgg.GameCandidate {
	candidate.Platforms = slices.Clone(candidate.Platforms)
	candidate.Genres = slices.Clone(candidate.Genres)
	if candidate.ReleaseDate != nil {
		date := *candidate.ReleaseDate
		candidate.ReleaseDate = &date
	}
	if candidate.Rating != nil {
		rating := *candidate.Rating
		if rating.Value != nil {
			value := *rating.Value
			rating.Value = &value
		}
		if rating.Normalized100 != nil {
			value := *rating.Normalized100
			rating.Normalized100 = &value
		}
		if rating.SampleCount != nil {
			value := *rating.SampleCount
			rating.SampleCount = &value
		}
		candidate.Rating = &rating
	}
	if candidate.Offer != nil {
		offer := *candidate.Offer
		if offer.RegularMinor != nil {
			value := *offer.RegularMinor
			offer.RegularMinor = &value
		}
		candidate.Offer = &offer
	}
	return candidate
}

var demoCandidates = []gameAgg.GameCandidate{
	{
		Provider: gameAgg.SourceProviderDemo, ExternalID: "sample-starbound-trails", CandidateRevision: demoCandidateRevision,
		Name: "Gosling Sample: Starbound Trails", Description: "A fictional catalog record for demonstrating source mapping and provenance.",
		Developer: demoDeveloper, Publisher: "Learning Arcade", ReleaseDate: demoDate(2024, time.May, 21),
		ContentKind: gameAgg.GameContentBase, Platforms: []string{"PC"}, Genres: []string{"Adventure", "RPG"},
		Rating: &gameAgg.CandidateRating{Metric: gameAgg.RatingMetricDemoSample, Value: floatPointer(84), ScaleMax: 100, Normalized100: floatPointer(84)},
		Offer:  &gameAgg.CandidateOffer{Shop: "Demo Store", Country: "US", Currency: "USD", AmountMinor: 1999, RegularMinor: int64Pointer(2999), ScopeConfirmed: true},
	},
	{
		Provider: gameAgg.SourceProviderDemo, ExternalID: "sample-zero-signal", CandidateRevision: demoCandidateRevision,
		Name: "Gosling Sample: Zero Signal", Description: "A fictional record demonstrating that a score of zero is not missing data.",
		Developer: demoDeveloper, ContentKind: gameAgg.GameContentBase, Platforms: []string{"PC", "Linux"},
		Genres: []string{"Strategy"}, Rating: &gameAgg.CandidateRating{Metric: gameAgg.RatingMetricDemoSample, Value: floatPointer(0), ScaleMax: 100, Normalized100: floatPointer(0)},
	},
	{
		Provider: gameAgg.SourceProviderDemo, ExternalID: "sample-night-circuit-deluxe", CandidateRevision: demoCandidateRevision,
		Name: "Gosling Sample: Night Circuit Deluxe", Description: "A fictional deluxe-edition record; choose a version before importing.",
		Developer: demoDeveloper, Publisher: "Learning Arcade", ContentKind: gameAgg.GameContentEdition,
		Edition: "Deluxe Edition", Platforms: []string{"PC"}, Genres: []string{"Racing"},
		Offer: &gameAgg.CandidateOffer{Shop: "Demo Store", Country: "US", Currency: "USD", AmountMinor: 4200, ScopeConfirmed: false},
	},
}

func demoDate(year int, month time.Month, day int) *time.Time {
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return &date
}

func floatPointer(value float64) *float64 { return &value }
func int64Pointer(value int64) *int64     { return &value }
