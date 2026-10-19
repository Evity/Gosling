package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"GList/internal/domain/platform"
)

const maxResponse = 1 << 20

func safeClient(client *http.Client) *http.Client {
	copyClient := *client
	copyClient.Timeout = 15 * time.Second
	copyClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) == 0 || sameOrigin(req.URL, via[0].URL) {
			return nil
		}
		return http.ErrUseLastResponse
	}
	return &copyClient
}

func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

func (r *Registry) request(ctx context.Context, method, endpoint string, headers map[string]string, body io.Reader) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, 0, platform.ErrInvalidInput
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	response, err := r.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, 0, platform.ErrTimeout
		}
		return nil, 0, platform.ErrUpstream
	}
	defer closeBody(response.Body)
	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return nil, response.StatusCode, platform.ErrUpstream
	}
	if len(payload) > maxResponse {
		return nil, response.StatusCode, platform.ErrUpstream
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, response.StatusCode, platform.ErrUpstream
	}
	return payload, response.StatusCode, nil
}

func decode(payload []byte, target any) error {
	if err := json.Unmarshal(payload, target); err != nil {
		return platform.ErrUpstream
	}
	return nil
}

func closeBody(body io.Closer) {
	if err := body.Close(); err != nil {
		return
	}
}
func header(token string) map[string]string {
	result := map[string]string{"Accept": jsonContentType}
	if token != "" {
		result["Authorization"] = "Bearer " + token
	}
	return result
}
func queryValue(input platform.ActionInput, key, fallback string) string {
	if value := strings.TrimSpace(input[key]); value != "" {
		return value
	}
	return fallback
}
