package igdbclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (c *Client) do(ctx context.Context, endpoint, method string, headers map[string]string, body []byte) ([]byte, int, *time.Time, error) {
	var last *Error
	for attempt := 0; attempt < requestLimit; attempt++ {
		if err := c.wait(ctx); err != nil {
			return nil, 0, nil, err
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, 0, nil, &Error{Code: errInvalidInput}
		}
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		select {
		case c.limit <- struct{}{}:
		case <-ctx.Done():
			return nil, 0, nil, ctx.Err()
		}
		response, requestErr := c.client.Do(req)
		if requestErr != nil {
			<-c.limit
			if ctx.Err() != nil {
				return nil, 0, nil, ctx.Err()
			}
			last = &Error{Code: errUpstream}
			continue
		}
		payload, readErr := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
		closeErr := response.Body.Close()
		<-c.limit
		if readErr != nil || closeErr != nil || len(payload) > maxResponse {
			last = &Error{Code: errInvalidResponse}
			continue
		}
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return payload, response.StatusCode, nil, nil
		}
		retryAfter := parseRetryAfter(response.Header.Get("Retry-After"))
		last = &Error{Code: statusCode(response.StatusCode), RetryAfter: retryAfter}
		if response.StatusCode != http.StatusTooManyRequests && (response.StatusCode < 500 || response.StatusCode >= 600) {
			return nil, response.StatusCode, retryAfter, last
		}
		if retryAfter != nil && attempt < requestLimit-1 {
			if err := waitUntil(ctx, *retryAfter); err != nil {
				return nil, response.StatusCode, retryAfter, err
			}
		}
	}
	if last == nil {
		last = &Error{Code: errUpstream}
	}
	return nil, 0, last.RetryAfter, last
}

func (c *Client) wait(ctx context.Context) error {
	c.rateMu.Lock()
	delay := time.Until(c.lastRequest.Add(500 * time.Millisecond))
	if delay < 0 {
		delay = 0
	}
	c.lastRequest = time.Now().Add(delay)
	c.rateMu.Unlock()
	if delay == 0 {
		return nil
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
func waitUntil(ctx context.Context, until time.Time) error {
	delay := time.Until(until)
	if delay <= 0 {
		return nil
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
func parseRetryAfter(value string) *time.Time {
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && seconds >= 0 {
		result := time.Now().Add(time.Duration(seconds) * time.Second)
		return &result
	}
	if parsed, err := http.ParseTime(value); err == nil {
		return &parsed
	}
	return nil
}
func statusCode(code int) string { return fmt.Sprintf("HTTP_%d", code) }
