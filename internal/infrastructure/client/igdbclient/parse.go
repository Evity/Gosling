package igdbclient

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type rawGame struct {
	ID               int64 `json:"id"`
	Name, Summary    string
	FirstReleaseDate *int64 `json:"first_release_date"`
	Cover            *struct {
		URL string `json:"url"`
	} `json:"cover"`
	URL       string `json:"url"`
	UpdatedAt *int64 `json:"updated_at"`
	Platforms []struct {
		Name string `json:"name"`
	} `json:"platforms"`
	Genres []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Companies []struct {
		Company struct {
			Name string `json:"name"`
		} `json:"company"`
		Developer bool `json:"developer"`
		Publisher bool `json:"publisher"`
	} `json:"involved_companies"`
	Rating           *float64 `json:"rating"`
	RatingCount      *int64   `json:"rating_count"`
	AggregatedRating *float64 `json:"aggregated_rating"`
	AggregatedCount  *int64   `json:"aggregated_rating_count"`
	GameType         *struct {
		ID   *int64 `json:"id"`
		Type string `json:"type"`
	} `json:"game_type"`
	VersionParent *int64 `json:"version_parent"`
	VersionTitle  string `json:"version_title"`
	ExternalGames []struct {
		UID    string `json:"uid"`
		Source *struct {
			ID *int64 `json:"id"`
		} `json:"external_game_source"`
	} `json:"external_games"`
}

func parseGames(payload []byte) ([]Game, error) {
	if strings.TrimSpace(string(payload)) == "null" {
		return nil, &Error{Code: errInvalidResponse}
	}
	var raw []rawGame
	if err := json.Unmarshal(payload, &raw); err != nil || raw == nil {
		return nil, &Error{Code: errInvalidResponse}
	}
	result := make([]Game, 0, len(raw))
	for _, item := range raw {
		if item.ID <= 0 || strings.TrimSpace(item.Name) == "" || invalidTime(item.FirstReleaseDate) || invalidTime(item.UpdatedAt) || invalidRating(item.Rating) || invalidRating(item.AggregatedRating) || invalidCount(item.RatingCount) || invalidCount(item.AggregatedCount) {
			return nil, &Error{Code: errInvalidResponse}
		}
		game := Game{ID: item.ID, Name: item.Name, Summary: item.Summary, URL: trustedURL(item.URL), Rating: item.Rating, RatingCount: item.RatingCount, AggregatedRating: item.AggregatedRating, AggregatedCount: item.AggregatedCount, VersionParent: positive(item.VersionParent), VersionTitle: item.VersionTitle}
		if item.FirstReleaseDate != nil {
			value := time.Unix(*item.FirstReleaseDate, 0).UTC()
			game.FirstReleaseDate = &value
		}
		if item.UpdatedAt != nil {
			game.UpdatedAt = time.Unix(*item.UpdatedAt, 0).UTC()
		}
		if item.Cover != nil {
			game.CoverURL = trustedURL(item.Cover.URL)
		}
		for _, platform := range item.Platforms {
			if platform.Name != "" {
				game.Platforms = append(game.Platforms, platform.Name)
			}
		}
		for _, genre := range item.Genres {
			if genre.Name != "" {
				game.Genres = append(game.Genres, genre.Name)
			}
		}
		for _, company := range item.Companies {
			if company.Developer && game.Developer == "" {
				game.Developer = company.Company.Name
			}
			if company.Publisher && game.Publisher == "" {
				game.Publisher = company.Company.Name
			}
		}
		if item.GameType != nil {
			game.GameTypeID, game.GameType = item.GameType.ID, item.GameType.Type
		}
		for _, external := range item.ExternalGames {
			if external.Source != nil && external.Source.ID != nil && *external.Source.ID == 1 && validSteamUID(external.UID) {
				game.SteamExternalIDs = append(game.SteamExternalIDs, external.UID)
			}
		}
		result = append(result, game)
	}
	return result, nil
}
func invalidTime(value *int64) bool {
	if value == nil {
		return false
	}
	year := time.Unix(*value, 0).UTC().Year()
	return year < 1 || year > 9999
}
func invalidCount(value *int64) bool { return value != nil && *value < 0 }
func invalidRating(value *float64) bool {
	return value != nil && (math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value > 100)
}
func positive(value *int64) *int64 {
	if value == nil || *value <= 0 {
		return nil
	}
	return value
}
func validSteamUID(value string) bool {
	number, err := strconv.ParseUint(value, 10, 32)
	return err == nil && number > 0 && strconv.FormatUint(number, 10) == value
}
func trustedURL(value string) string {
	if strings.HasPrefix(value, "//") {
		value = "https:" + value
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || (parsed.Port() != "" && parsed.Port() != "443") {
		return ""
	}
	switch parsed.Hostname() {
	case "igdb.com", "www.igdb.com", "api.igdb.com", "images.igdb.com":
		return parsed.String()
	default:
		return ""
	}
}
func CandidateRevision(game Game) string {
	payload, err := json.Marshal(game)
	if err != nil {
		return ""
	}
	hash := sha256.Sum256(payload)
	return hex.EncodeToString(hash[:])
}
