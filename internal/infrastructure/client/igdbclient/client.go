package igdbclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	apiURL        = "https://api.igdb.com/v4/games"
	oauthEndpoint = "https://id.twitch.tv/oauth2/token"
	maxResponse   = 1 << 20
	requestLimit  = 3
)

type Options struct {
	ClientID, ClientSecret string
	HTTPClient             *http.Client
}
type Client struct {
	client                 *http.Client
	clientID, clientSecret string
	limit                  chan struct{}
	rateMu                 sync.Mutex
	lastRequest            time.Time
	tokenMu                sync.Mutex
	tokenFlight            chan struct{}
	token                  string
	tokenExpiry            time.Time
	tokenValidatedAt       time.Time
}
type Error struct {
	Code       string
	RetryAfter *time.Time
}

func (e *Error) Error() string { return e.Code }

type Game struct {
	ID                   int64
	Name, Summary        string
	FirstReleaseDate     *time.Time
	CoverURL, URL        string
	UpdatedAt            time.Time
	Platforms, Genres    []string
	Developer, Publisher string
	Rating               *float64
	RatingCount          *int64
	AggregatedRating     *float64
	AggregatedCount      *int64
	GameTypeID           *int64
	GameType             string
	VersionParent        *int64
	VersionTitle         string
	SteamExternalIDs     []string
}

func New(options Options) *Client {
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	copyClient := *httpClient
	copyClient.Timeout = 15 * time.Second
	copyClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{client: &copyClient, clientID: strings.TrimSpace(options.ClientID), clientSecret: strings.TrimSpace(options.ClientSecret), limit: make(chan struct{}, 2), tokenFlight: make(chan struct{}, 1)}
}
func (c *Client) Configured() bool { return c != nil && c.clientID != "" && c.clientSecret != "" }

func (c *Client) Search(ctx context.Context, query string) ([]Game, error) {
	if c == nil || !c.Configured() {
		return nil, &Error{Code: "NOT_CONFIGURED"}
	}
	if ctx == nil || len(query) > 200 {
		return nil, &Error{Code: errInvalidInput}
	}
	quoted, err := json.Marshal(strings.TrimSpace(query))
	if err != nil {
		return nil, &Error{Code: errInvalidInput}
	}
	return c.query(ctx, "fields "+fields+"; search "+string(quoted)+"; limit 10;")
}
func (c *Client) Find(ctx context.Context, externalID string) (Game, error) {
	if c == nil || !c.Configured() {
		return Game{}, &Error{Code: "NOT_CONFIGURED"}
	}
	if ctx == nil || externalID == "" {
		return Game{}, &Error{Code: errInvalidInput}
	}
	id, err := strconv.ParseInt(externalID, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != externalID {
		return Game{}, &Error{Code: errInvalidInput}
	}
	games, err := c.query(ctx, "fields "+fields+"; where id = "+externalID+"; limit 1;")
	if err != nil {
		return Game{}, err
	}
	if len(games) == 0 {
		return Game{}, &Error{Code: "NOT_FOUND"}
	}
	return games[0], nil
}

const fields = "name,summary,first_release_date,cover.url,url,updated_at,platforms.name,genres.name,involved_companies.company.name,involved_companies.developer,involved_companies.publisher,rating,rating_count,aggregated_rating,aggregated_rating_count,game_type.id,game_type.type,version_parent,version_title,external_games.uid,external_games.external_game_source.id,external_games.external_game_source.name"

func (c *Client) query(ctx context.Context, body string) ([]Game, error) {
	token, err := c.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 2; attempt++ {
		payload, status, _, requestErr := c.do(ctx, apiURL, http.MethodPost, map[string]string{"Client-ID": c.clientID, "Authorization": "Bearer " + token, "Content-Type": "text/plain"}, []byte(body))
		if requestErr == nil {
			return parseGames(payload)
		}
		if status != http.StatusUnauthorized || attempt != 0 {
			return nil, requestErr
		}
		c.invalidate(token)
		token, err = c.accessToken(ctx)
		if err != nil {
			return nil, err
		}
	}
	return nil, &Error{Code: errUpstream}
}

func (c *Client) accessToken(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", &Error{Code: errInvalidInput}
	}
	c.tokenMu.Lock()
	if c.token != "" && time.Now().Before(c.tokenExpiry.Add(-60*time.Second)) && time.Since(c.tokenValidatedAt) < time.Hour {
		token := c.token
		c.tokenMu.Unlock()
		return token, nil
	}
	c.tokenMu.Unlock()
	select {
	case c.tokenFlight <- struct{}{}:
		defer func() { <-c.tokenFlight }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	for attempt := 0; attempt < 2; attempt++ {
		c.tokenMu.Lock()
		token, expiry, validatedAt := c.token, c.tokenExpiry, c.tokenValidatedAt
		c.tokenMu.Unlock()
		if token != "" && time.Now().Before(expiry.Add(-60*time.Second)) {
			if time.Since(validatedAt) < time.Hour {
				return token, nil
			}
			if err := c.validateToken(ctx, token, expiry); err == nil {
				c.tokenMu.Lock()
				if c.token == token {
					c.tokenValidatedAt = time.Now()
				}
				c.tokenMu.Unlock()
				return token, nil
			} else if validationErr, ok := err.(*Error); !ok || validationErr.Code != "HTTP_401" || attempt == 1 {
				return "", err
			}
			c.invalidate(token)
			continue
		}
		form := url.Values{"client_id": {c.clientID}, "client_secret": {c.clientSecret}, "grant_type": {"client_credentials"}}
		payload, status, retryAfter, err := c.do(ctx, oauthEndpoint, http.MethodPost, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, []byte(form.Encode()))
		if err != nil {
			return "", err
		}
		var response struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int64  `json:"expires_in"`
		}
		if json.Unmarshal(payload, &response) != nil || response.AccessToken == "" || response.ExpiresIn <= 0 || response.ExpiresIn > int64(time.Duration(1<<63-1)/time.Second) {
			return "", &Error{Code: errInvalidResponse}
		}
		if status < 200 || status >= 300 {
			return "", &Error{Code: errUpstream, RetryAfter: retryAfter}
		}
		tokenExpiry := time.Now().Add(time.Duration(response.ExpiresIn) * time.Second)
		c.tokenMu.Lock()
		c.token, c.tokenExpiry, c.tokenValidatedAt = response.AccessToken, tokenExpiry, time.Time{}
		token = c.token
		c.tokenMu.Unlock()
		if err := c.validateToken(ctx, token, tokenExpiry); err == nil {
			c.tokenMu.Lock()
			if c.token == token {
				c.tokenValidatedAt = time.Now()
			}
			c.tokenMu.Unlock()
			return token, nil
		} else if validationErr, ok := err.(*Error); ok && validationErr.Code == "HTTP_401" && attempt == 0 {
			c.invalidate(token)
			continue
		} else {
			return "", err
		}
	}
	return "", &Error{Code: errUpstream}
}
func (c *Client) invalidate(token string) {
	c.tokenMu.Lock()
	if c.token == token {
		c.token, c.tokenExpiry, c.tokenValidatedAt = "", time.Time{}, time.Time{}
	}
	c.tokenMu.Unlock()
}
