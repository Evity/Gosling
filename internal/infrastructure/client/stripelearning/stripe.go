package stripelearning

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"GList/internal/domain/platform"
)

const (
	defaultBaseURL = "https://api.stripe.com"
	httpsScheme    = "https"
	paidStatus     = "paid"
)

type Options struct {
	SecretKey     string
	WebhookSecret string
	BaseURL       string
	AppURL        string
	HTTPClient    *http.Client
	Now           func() time.Time
}

type Gateway struct {
	secretKey, webhookSecret, baseURL, appURL string
	client                                    *http.Client
	now                                       func() time.Time
}

func New(options Options) (*Gateway, error) {
	base := options.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	if err := validBaseURL(base); err != nil {
		return nil, err
	}
	if options.SecretKey != "" && !strings.HasPrefix(options.SecretKey, "sk_test_") && !strings.HasPrefix(options.SecretKey, "rk_test_") {
		return nil, errors.New("stripe secret key must be a test key")
	}
	if options.AppURL != "" {
		if err := validAppURL(options.AppURL); err != nil {
			return nil, err
		}
	}
	clock := options.Now
	if clock == nil {
		clock = time.Now
	}
	client := options.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &Gateway{options.SecretKey, options.WebhookSecret, strings.TrimRight(base, "/"), strings.TrimRight(options.AppURL, "/"), client, clock}, nil
}

func (g *Gateway) CreateCheckout(ctx context.Context, intent platform.CheckoutIntent) (session platform.CheckoutSession, err error) {
	if g.secretKey == "" || g.appURL == "" {
		return platform.CheckoutSession{}, platform.ErrNotConfigured
	}
	form := url.Values{"mode": {"payment"}, "client_reference_id": {intent.ID}, "metadata[order_id]": {intent.OrderID}, "metadata[intent_id]": {intent.ID}, "success_url": {g.appURL + "/?checkout=success#orders"}, "cancel_url": {g.appURL + "/?checkout=cancel#orders"}}
	for i, line := range intent.Lines {
		prefix := fmt.Sprintf("line_items[%d]", i)
		form.Set(prefix+"[price_data][currency]", strings.ToLower(intent.Currency))
		form.Set(prefix+"[price_data][unit_amount]", strconv.FormatInt(line.UnitAmountMinor, 10))
		form.Set(prefix+"[price_data][product_data][name]", line.Title)
		form.Set(prefix+"[quantity]", strconv.Itoa(line.Quantity))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return platform.CheckoutSession{}, fmt.Errorf("create stripe request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", intent.ID)
	resp, err := g.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return platform.CheckoutSession{}, platform.ErrTimeout
		}
		return platform.CheckoutSession{}, platform.ErrUpstream
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil && err == nil {
			session = platform.CheckoutSession{}
			err = platform.ErrUpstream
		}
	}()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return platform.CheckoutSession{}, platform.ErrUpstream
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return platform.CheckoutSession{}, platform.ErrUpstream
	}
	var out struct{ ID, URL string }
	if err := json.Unmarshal(body, &out); err != nil || out.ID == "" || !validCheckoutURL(out.URL, g.baseURL) {
		return platform.CheckoutSession{}, platform.ErrUpstream
	}
	return platform.CheckoutSession{ID: out.ID, URL: out.URL}, nil
}

func (g *Gateway) VerifyWebhook(ctx context.Context, raw []byte, signature string) (platform.PaymentEvent, error) {
	if g.webhookSecret == "" {
		return platform.PaymentEvent{}, platform.ErrNotConfigured
	}
	if err := ctx.Err(); err != nil {
		return platform.PaymentEvent{}, err
	}
	ts, signed := signatureParts(signature)
	age := g.now().Sub(time.Unix(ts, 0))
	if ts == 0 || len(signed) == 0 || age > 5*time.Minute || age < -5*time.Minute {
		return platform.PaymentEvent{}, platform.ErrUnauthorized
	}
	mac := hmac.New(sha256.New, []byte(g.webhookSecret))
	_, _ = mac.Write([]byte(strconv.FormatInt(ts, 10) + "."))
	_, _ = mac.Write(raw)
	want := mac.Sum(nil)
	valid := false
	for _, got := range signed {
		decoded, err := hex.DecodeString(got)
		if err == nil && hmac.Equal(want, decoded) {
			valid = true
		}
	}
	if !valid {
		return platform.PaymentEvent{}, platform.ErrUnauthorized
	}
	var event stripeEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		return platform.PaymentEvent{}, platform.ErrInvalidInput
	}
	if event.LiveMode {
		return platform.PaymentEvent{}, platform.ErrLiveDisabled
	}
	result := platform.PaymentEvent{ID: event.ID, Type: event.Type, LiveMode: event.LiveMode, Status: "ignored"}
	if event.Type != "checkout.session.completed" && event.Type != "checkout.session.async_payment_succeeded" && event.Type != "checkout.session.async_payment_failed" && event.Type != "checkout.session.expired" {
		return result, nil
	}
	result.SessionID = event.Data.Object.ID
	result.OrderID = event.Data.Object.Metadata["order_id"]
	result.IntentID = event.Data.Object.Metadata["intent_id"]
	result.AmountMinor = event.Data.Object.AmountTotal
	result.Currency = strings.ToUpper(event.Data.Object.Currency)
	switch event.Type {
	case "checkout.session.completed":
		switch event.Data.Object.PaymentStatus {
		case paidStatus:
			result.Status = paidStatus
		case "no_payment_required":
			if event.Data.Object.AmountTotal != 0 {
				return platform.PaymentEvent{}, platform.ErrInvalidInput
			}
			result.Status = paidStatus
		}
	case "checkout.session.async_payment_succeeded":
		result.Status = paidStatus
	case "checkout.session.async_payment_failed":
		result.Status = "canceled"
	case "checkout.session.expired":
		result.Status = "canceled"
	}
	return result, nil
}

type stripeEvent struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	LiveMode bool   `json:"livemode"`
	Data     struct {
		Object stripeSession `json:"object"`
	} `json:"data"`
}

type stripeSession struct {
	ID            string            `json:"id"`
	PaymentStatus string            `json:"payment_status"`
	AmountTotal   int64             `json:"amount_total"`
	Currency      string            `json:"currency"`
	Metadata      map[string]string `json:"metadata"`
}

func signatureParts(signature string) (int64, []string) {
	var ts int64
	var values []string
	for _, part := range strings.Split(signature, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch key {
		case "t":
			parsed, err := strconv.ParseInt(value, 10, 64)
			if err == nil {
				ts = parsed
			}
		case "v1":
			values = append(values, value)
		}
	}
	return ts, values
}

func validBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Path != "" {
		return errors.New("stripe base URL is invalid")
	}
	if u.Scheme != httpsScheme && !isLoopback(u.Hostname()) {
		return errors.New("stripe base URL must use HTTPS")
	}
	return nil
}

func validAppURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("stripe app URL is invalid")
	}
	return nil
}

func validCheckoutURL(raw, base string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme == "" {
		return false
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return false
	}
	if isLoopback(baseURL.Hostname()) {
		return u.Hostname() == baseURL.Hostname() && (u.Scheme == baseURL.Scheme || u.Scheme == httpsScheme)
	}
	return u.Scheme == httpsScheme && (u.Hostname() == "stripe.com" || strings.HasSuffix(u.Hostname(), ".stripe.com"))
}

func isLoopback(host string) bool { return host == "127.0.0.1" || host == "localhost" || host == "::1" }
