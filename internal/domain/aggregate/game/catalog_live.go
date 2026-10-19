package game

import (
	"slices"
	"time"
)

type SuggestedSourceLink struct {
	Provider   SourceProvider `json:"provider"`
	ExternalID string         `json:"external_id"`
}

type NewsItem struct {
	SourceStamp
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
	FetchedAt   time.Time `json:"fetched_at"`
}

func (s CatalogState) CurrentPlayers(gameID string) []PlayerSample {
	links := s.currentLinks(gameID)
	result := make([]PlayerSample, 0)
	positions := make(map[string]int)
	for _, sample := range s.Players {
		if sample.GameID != gameID || !validSourceStamp(s.Mode, s.Games, links, sample.SourceStamp) {
			continue
		}
		key := sample.LinkID + ":" + sample.AppID
		if position, exists := positions[key]; exists {
			if !sample.SampledAt.Before(result[position].SampledAt) {
				result[position] = sample
			}
			continue
		}
		positions[key] = len(result)
		result = append(result, sample)
	}
	return result
}

func (s CatalogState) CurrentNews(gameID string) []NewsItem {
	links := s.currentLinks(gameID)
	result := make([]NewsItem, 0)
	positions := make(map[string]int)
	for _, item := range s.News {
		if item.GameID != gameID || !validSourceStamp(s.Mode, s.Games, links, item.SourceStamp) {
			continue
		}
		key := item.LinkID + ":" + item.ID
		if position, exists := positions[key]; exists {
			if !item.FetchedAt.Before(result[position].FetchedAt) {
				result[position] = item
			}
			continue
		}
		positions[key] = len(result)
		result = append(result, item)
	}
	slices.SortFunc(result, func(left, right NewsItem) int {
		if compared := right.PublishedAt.Compare(left.PublishedAt); compared != 0 {
			return compared
		}
		if left.ID < right.ID {
			return -1
		}
		if left.ID > right.ID {
			return 1
		}
		return 0
	})
	return result[:min(len(result), 20)]
}
