package stripelearning

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"GList/internal/domain/platform"
)

func TestCreateCheckout_sendsTestFormAndIdempotency(t *testing.T) {
	var got http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = *r
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		values, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("parse request: %v", err)
			return
		}
		if values.Get("mode") != "payment" || values.Get("line_items[0][price_data][currency]") != "usd" || values.Get("metadata[intent_id]") != "intent-1" {
			t.Errorf("unexpected checkout form: %v", values)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"id":"cs_test","url":"http://127.0.0.1/checkout"}`); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()
	g, err := New(Options{SecretKey: "sk_test_key", BaseURL: server.URL, AppURL: "http://localhost:19084"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.CreateCheckout(context.Background(), platform.CheckoutIntent{ID: "intent-1", OrderID: "order-1", Currency: "USD", Lines: []platform.OrderLine{{Title: "Game", Quantity: 2, UnitAmountMinor: 120}}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Header.Get("Idempotency-Key") != "intent-1" || got.Header.Get("Authorization") != "Bearer sk_test_key" {
		t.Fatalf("headers not preserved: %v", got.Header)
	}
}

func TestCreateCheckout_rejectsLiveKeyAndUpstreamError(t *testing.T) {
	if _, err := New(Options{SecretKey: "sk_live_bad"}); err == nil {
		t.Fatal("expected live key rejection")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "secret details", http.StatusPaymentRequired)
	}))
	defer server.Close()
	g, err := New(Options{SecretKey: "sk_test_key", BaseURL: server.URL, AppURL: "http://localhost:19084"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.CreateCheckout(context.Background(), platform.CheckoutIntent{ID: "intent"})
	if err != platform.ErrUpstream {
		t.Fatalf("got %v, want upstream", err)
	}
}

func TestVerifyWebhook_validatesSignatureAndMapsEvent(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	raw := []byte(`{"id":"evt_1","type":"checkout.session.completed","livemode":false,"data":{"object":{"id":"cs_1","payment_status":"paid","amount_total":1250,"currency":"USD","metadata":{"order_id":"order-1","intent_id":"intent-1"}}}}`)
	sig := sign("whsec_test", now, raw)
	g, err := New(Options{WebhookSecret: "whsec_test", Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	event, err := g.VerifyWebhook(context.Background(), raw, "t="+fmt.Sprint(now.Unix())+",v1=bad,v1="+sig)
	if err != nil {
		t.Fatal(err)
	}
	if event.Status != "paid" || event.OrderID != "order-1" || event.Currency != "USD" || event.AmountMinor != 1250 {
		t.Fatalf("unexpected event: %+v", event)
	}
	if _, err := g.VerifyWebhook(context.Background(), []byte(`{}`), "t=1,v1="+sign("whsec_test", time.Unix(1, 0), []byte(`{}`))); err == nil {
		t.Fatal("expected expired signature")
	}
}

func TestVerifyWebhook_rejectsTamperedAndLiveAndIgnoresOtherEvents(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	g, err := New(Options{WebhookSecret: "whsec_test", Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"id":"evt_2","type":"charge.succeeded","livemode":false}`)
	signature := "t=" + fmt.Sprint(now.Unix()) + ",v1=" + sign("whsec_test", now, raw)
	event, err := g.VerifyWebhook(context.Background(), raw, signature)
	if err != nil || event.Status != "ignored" {
		t.Fatalf("unexpected ignored event: %+v %v", event, err)
	}
	if _, err := g.VerifyWebhook(context.Background(), []byte(`{"livemode":true}`), "t="+fmt.Sprint(now.Unix())+",v1="+sign("whsec_test", now, []byte(`{"livemode":true}`))); err != platform.ErrLiveDisabled {
		t.Fatalf("got %v, want live disabled", err)
	}
	if _, err := g.VerifyWebhook(context.Background(), []byte(`x`), signature); err != platform.ErrUnauthorized {
		t.Fatalf("got %v, want unauthorized", err)
	}
}

func TestGateway_returnsNotConfiguredWithoutCredentials(t *testing.T) {
	g, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = g.CreateCheckout(context.Background(), platform.CheckoutIntent{}); err != platform.ErrNotConfigured {
		t.Fatalf("checkout: %v", err)
	}
	if _, err = g.VerifyWebhook(context.Background(), nil, ""); err != platform.ErrNotConfigured {
		t.Fatalf("webhook: %v", err)
	}
}

func TestVerifyWebhook_rejectsNonZeroNoPaymentRequired(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	raw := []byte(`{"id":"evt_invalid","type":"checkout.session.completed","data":{"object":{"payment_status":"no_payment_required","amount_total":1,"currency":"usd"}}}`)
	g, err := New(Options{WebhookSecret: "whsec_test", Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.VerifyWebhook(context.Background(), raw, fmt.Sprintf("t=%d,v1=%s", now.Unix(), sign("whsec_test", now, raw)))
	if err != platform.ErrInvalidInput {
		t.Fatalf("got %v, want invalid input", err)
	}
}

func sign(secret string, at time.Time, raw []byte) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(fmt.Sprint(at.Unix()) + "."))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}
