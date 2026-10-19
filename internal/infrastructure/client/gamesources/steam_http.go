package gamesources

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

var errSteamRedirect = errors.New("steam redirect rejected")

type steamReviewResponse struct {
	Response *struct {
		QuerySummary *struct {
			TotalPositive *int64 `json:"total_positive"`
			TotalNegative *int64 `json:"total_negative"`
			TotalReviews  *int64 `json:"total_reviews"`
		} `json:"query_summary"`
	} `json:"response"`
}

type steamPlayersResponse struct {
	Response *struct {
		Result      *int   `json:"result"`
		PlayerCount *int64 `json:"player_count"`
	} `json:"response"`
}

type steamNewsResponse struct {
	AppNews *struct {
		AppID     *uint32           `json:"appid"`
		NewsItems *[]steamNewsEntry `json:"newsitems"`
	} `json:"appnews"`
}

type steamNewsEntry struct {
	GID   string `json:"gid"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Date  int64  `json:"date"`
}

func steamReviewsURL(appID string) string {
	input := `{"appid":` + appID + `,"languages":["all"],"num_per_page":1,"review_type":0,"purchase_type":1}`
	return steamAPIBaseURL + "/IUserReviewsService/GetAppReviews/v1/?input_json=" + url.QueryEscape(input)
}

func steamPlayersURL(appID string) string {
	return steamAPIBaseURL + "/ISteamUserStats/GetNumberOfCurrentPlayers/v1/?appid=" + appID
}

func steamNewsURL(appID string) string {
	return steamAPIBaseURL + "/ISteamNews/GetNewsForApp/v2/?appid=" + appID + "&count=5&maxlength=0"
}

func (s *SteamCatalogSource) readRatings(ctx context.Context, appID string) ([]gameAgg.CandidateRating, string, error) {
	var payload steamReviewResponse
	if err := s.getJSON(ctx, steamReviewsURL(appID), &payload); err != nil {
		return nil, "", err
	}
	if payload.Response == nil || payload.Response.QuerySummary == nil || payload.Response.QuerySummary.TotalPositive == nil || payload.Response.QuerySummary.TotalNegative == nil || payload.Response.QuerySummary.TotalReviews == nil {
		return nil, "", steamError("SOURCE_INVALID_RESPONSE")
	}
	positive, negative, total := *payload.Response.QuerySummary.TotalPositive, *payload.Response.QuerySummary.TotalNegative, *payload.Response.QuerySummary.TotalReviews
	if positive < 0 || negative < 0 || total < 0 || positive > total || negative > total || positive > total-negative || total != positive+negative {
		return nil, "", steamError("SOURCE_INVALID_RESPONSE")
	}
	if total == 0 {
		return nil, sourceStatusNoData, nil
	}
	value := float64(positive) * 100 / float64(total)
	positiveCopy, negativeCopy, totalCopy, valueCopy := positive, negative, total, value
	return []gameAgg.CandidateRating{{Metric: gameAgg.RatingMetricSteamReview, Value: &valueCopy, ScaleMax: 100, Normalized100: &valueCopy, SampleCount: &totalCopy, PositiveCount: &positiveCopy, NegativeCount: &negativeCopy}}, sourceStatusSucceeded, nil
}

func (s *SteamCatalogSource) readPlayers(ctx context.Context, appID string) (*int64, error) {
	var payload steamPlayersResponse
	if err := s.getJSON(ctx, steamPlayersURL(appID), &payload); err != nil {
		return nil, err
	}
	if payload.Response == nil || payload.Response.Result == nil || *payload.Response.Result != 1 || payload.Response.PlayerCount == nil || *payload.Response.PlayerCount < 0 {
		return nil, steamError("SOURCE_INVALID_RESPONSE")
	}
	players := *payload.Response.PlayerCount
	return &players, nil
}

func (s *SteamCatalogSource) readNews(ctx context.Context, appID string, fetchedAt time.Time) ([]gameAgg.NewsItem, string, error) {
	var payload steamNewsResponse
	if err := s.getJSON(ctx, steamNewsURL(appID), &payload); err != nil {
		return nil, "", err
	}
	if payload.AppNews == nil || payload.AppNews.AppID == nil || payload.AppNews.NewsItems == nil || strconv.FormatUint(uint64(*payload.AppNews.AppID), 10) != appID {
		return nil, "", steamError("SOURCE_INVALID_RESPONSE")
	}
	if len(*payload.AppNews.NewsItems) == 0 {
		return nil, sourceStatusNoData, nil
	}
	news := make([]gameAgg.NewsItem, 0, len(*payload.AppNews.NewsItems))
	for _, item := range *payload.AppNews.NewsItems {
		if item.GID == "" || item.Title == "" || item.Date <= 0 {
			return nil, "", steamError("SOURCE_INVALID_RESPONSE")
		}
		newsURL, ok := safeSteamNewsURL(item.URL)
		if !ok {
			continue
		}
		news = append(news, gameAgg.NewsItem{ID: item.GID, Title: item.Title, URL: newsURL, PublishedAt: time.Unix(item.Date, 0).UTC(), FetchedAt: fetchedAt})
	}
	if len(news) == 0 {
		return nil, sourceStatusNoData, nil
	}
	return news, sourceStatusSucceeded, nil
}

func (s *SteamCatalogSource) getJSON(ctx context.Context, rawURL string, target any) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != sourceSchemeHTTPS || parsed.Host != "api.steampowered.com" {
		return steamError("SOURCE_INVALID_URL")
	}
	for attempt := 0; attempt < 3; attempt++ {
		if err := s.waitRate(ctx); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return steamError("SOURCE_UNAVAILABLE")
		}
		response, err := s.client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < 2 {
				if err := waitContext(ctx, time.Duration(attempt+1)*time.Second); err != nil {
					return err
				}
				continue
			}
			return steamError("SOURCE_UNAVAILABLE")
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, steamResponseMaxSize+1))
		closeErr := response.Body.Close()
		if readErr != nil || closeErr != nil || len(body) > steamResponseMaxSize {
			return steamError("SOURCE_INVALID_RESPONSE")
		}
		if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
			delay := retryAfter(response.Header.Get("Retry-After"))
			if attempt < 2 {
				if delay <= 0 {
					delay = time.Duration(attempt+1) * time.Second
				}
				if err := waitContext(ctx, delay); err != nil {
					if response.StatusCode == http.StatusTooManyRequests {
						return rateLimitedError(delay)
					}
					return err
				}
				continue
			}
			if response.StatusCode == http.StatusTooManyRequests {
				return rateLimitedError(delay)
			}
			return steamError("SOURCE_UNAVAILABLE")
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return steamError("SOURCE_UNAVAILABLE")
		}
		if err := json.Unmarshal(body, target); err != nil {
			return steamError("SOURCE_INVALID_RESPONSE")
		}
		return nil
	}
	return steamError("SOURCE_UNAVAILABLE")
}

func (s *SteamCatalogSource) waitRate(ctx context.Context) error {
	s.rateMu.Lock()
	scheduled := time.Now()
	if s.nextRequest.After(scheduled) {
		scheduled = s.nextRequest
	}
	s.nextRequest = scheduled.Add(500 * time.Millisecond)
	s.rateMu.Unlock()
	return waitContext(ctx, time.Until(scheduled))
}

func waitContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return contextErr(ctx)
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func retryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		const maxRetryAfter = 1 * time.Hour
		delay := time.Duration(seconds) * time.Second
		if delay <= maxRetryAfter {
			return delay
		}
		return 0
	}
	if retryAt, err := http.ParseTime(value); err == nil {
		if delay := time.Until(retryAt); delay > 0 {
			if delay <= 1*time.Hour {
				return delay
			}
		}
	}
	return 0
}

func rateLimitedError(delay time.Duration) error {
	if delay <= 0 {
		return &repo.GameSourceError{Code: sourceErrorRateLimited}
	}
	retryAt := time.Now().Add(delay)
	return &repo.GameSourceError{Code: sourceErrorRateLimited, RetryAfter: &retryAt}
}

func safeSteamNewsURL(raw string) (string, bool) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Path == "" || parsed.User != nil {
		return "", false
	}
	if parsed.Port() != "" && parsed.Port() != "443" {
		return "", false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "steamstore-a.akamaihd.net" {
		const officialAnnouncementsPath = "/news/externalpost/steam_community_announcements/"
		if !strings.HasPrefix(parsed.Path, officialAnnouncementsPath) {
			return "", false
		}
		parsed.Scheme = sourceSchemeHTTPS
		parsed.Host = "store.steampowered.com"
		return parsed.String(), true
	}
	if host != "steampowered.com" && !strings.HasSuffix(host, ".steampowered.com") && host != "steamcommunity.com" && !strings.HasSuffix(host, ".steamcommunity.com") {
		return "", false
	}
	if parsed.Scheme == "http" {
		parsed.Scheme = sourceSchemeHTTPS
	}
	if parsed.Scheme != sourceSchemeHTTPS {
		return "", false
	}
	return parsed.String(), true
}

var _ repo.LiveGameSource = (*SteamCatalogSource)(nil)
