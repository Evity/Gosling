package igdbclient

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

const validateURL = "https://id.twitch.tv/oauth2/validate"

func (c *Client) validateToken(ctx context.Context, token string, expiry time.Time) error {
	payload, status, retryAfter, err := c.do(ctx, validateURL, http.MethodGet, map[string]string{"Authorization": "Bearer " + token}, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return &Error{Code: errUpstream, RetryAfter: retryAfter}
	}
	var response struct {
		ClientID  string `json:"client_id"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if json.Unmarshal(payload, &response) != nil || response.ClientID != c.clientID || response.ExpiresIn <= 0 || response.ExpiresIn > int64(time.Until(expiry)/time.Second)+2 {
		return &Error{Code: errInvalidResponse}
	}
	return nil
}
