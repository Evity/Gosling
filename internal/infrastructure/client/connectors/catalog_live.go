package connectors

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"GList/internal/domain/platform"
	"GList/internal/infrastructure/client/igdbclient"
)

func (r *Registry) stripe(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	key := r.lookup("STRIPE_SECRET_KEY")
	if !strings.HasPrefix(key, "sk_test_") && !strings.HasPrefix(key, "rk_test_") {
		return platform.ActionResult{}, platform.ErrLiveDisabled
	}
	payload, _, err := r.request(ctx, http.MethodGet, "https://api.stripe.com/v1/balance", map[string]string{authorizationHeader: "Bearer " + key}, nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Available []struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		} `json:"available"`
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: "stripe test balance"}
	for _, item := range response.Available {
		result.Items = append(result.Items, platform.Item{ID: item.Currency, Title: item.Currency, Subtitle: strconv.FormatInt(item.Amount, 10)})
	}
	return result, nil
}

func (r *Registry) igdb(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	if r.clientIGDB == nil || !r.clientIGDB.Configured() {
		return platform.ActionResult{}, platform.ErrNotConfigured
	}
	search := queryValue(q.Input, queryField, "game")
	if len(search) > 512 {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	games, err := r.clientIGDB.Search(ctx, search)
	if err != nil {
		return platform.ActionResult{}, translateIGDBError(err)
	}
	result := platform.ActionResult{Summary: "igdb games"}
	for _, game := range games {
		result.Items = append(result.Items, platform.Item{ID: strconv.FormatInt(game.ID, 10), Title: game.Name, Subtitle: game.Summary, URL: game.URL})
	}
	return result, nil
}

func translateIGDBError(err error) error {
	var igdbErr *igdbclient.Error
	if errors.As(err, &igdbErr) {
		switch igdbErr.Code {
		case "INVALID_INPUT":
			return platform.ErrInvalidInput
		case "NOT_CONFIGURED":
			return platform.ErrNotConfigured
		case "TIMEOUT":
			return platform.ErrTimeout
		}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		if errors.Is(err, context.DeadlineExceeded) {
			return platform.ErrTimeout
		}
		return err
	}
	return platform.ErrUpstream
}

func (r *Registry) tmdb(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	payload, _, err := r.request(ctx, http.MethodGet, "https://api.themoviedb.org/3/movie/popular?api_key="+url.QueryEscape(r.lookup(tmdbAPIKeyEnv)), map[string]string{"Accept": jsonContentType}, nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Results []struct {
			ID       int64  `json:"id"`
			Title    string `json:"title"`
			Overview string `json:"overview"`
		} `json:"results"`
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: "tmdb popular"}
	for _, item := range response.Results {
		result.Items = append(result.Items, platform.Item{ID: strconv.FormatInt(item.ID, 10), Title: item.Title, Subtitle: item.Overview})
	}
	return result, nil
}

func (r *Registry) youtube(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	endpoint := "https://www.googleapis.com/youtube/v3/search?part=snippet&maxResults=10&type=video&q=" + url.QueryEscape(queryValue(q.Input, "query", "video")) + "&key=" + url.QueryEscape(r.lookup("YOUTUBE_API_KEY"))
	payload, _, err := r.request(ctx, http.MethodGet, endpoint, nil, nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Items []struct {
			ID struct {
				VideoID string `json:"videoId"`
			}
			Snippet struct {
				Title       string
				Description string
			}
		}
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: "youtube search"}
	for _, item := range response.Items {
		result.Items = append(result.Items, platform.Item{ID: item.ID.VideoID, Title: item.Snippet.Title, Subtitle: item.Snippet.Description, URL: "https://www.youtube.com/watch?v=" + item.ID.VideoID})
	}
	return result, nil
}

func (r *Registry) notion(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	body, marshalErr := json.Marshal(map[string]string{queryField: queryValue(q.Input, queryField, "")})
	if marshalErr != nil {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	payload, _, err := r.request(ctx, http.MethodPost, "https://api.notion.com/v1/search", map[string]string{authorizationHeader: "Bearer " + r.lookup(notionAPIKeyEnv), "Notion-Version": "2026-03-11", contentTypeHeader: jsonContentType}, bytes.NewReader(body))
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Results []notionResult `json:"results"`
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: "notion search"}
	for _, item := range response.Results {
		result.Items = append(result.Items, platform.Item{ID: item.ID, Title: notionTitle(item), URL: item.URL})
	}
	return result, nil
}

type notionFragment struct {
	PlainText string `json:"plain_text"`
}
type notionProperty struct {
	Type  string           `json:"type"`
	Title []notionFragment `json:"title"`
}
type notionResult struct {
	ID         string                    `json:"id"`
	URL        string                    `json:"url"`
	Title      []notionFragment          `json:"title"`
	Properties map[string]notionProperty `json:"properties"`
}

func notionTitle(result notionResult) string {
	if title := joinNotionFragments(result.Title); title != "" {
		return title
	}
	for _, property := range result.Properties {
		if property.Type == "title" {
			if title := joinNotionFragments(property.Title); title != "" {
				return title
			}
		}
	}
	return "Untitled"
}
func joinNotionFragments(fragments []notionFragment) string {
	var builder strings.Builder
	for _, fragment := range fragments {
		builder.WriteString(fragment.PlainText)
	}
	return strings.TrimSpace(builder.String())
}
