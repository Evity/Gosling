package supabaselearning

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"GList/internal/domain/platform"
)

func testJWT() string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"11111111-1111-1111-1111-111111111111"}`))
	return header + "." + payload + ".signature"
}

func TestLiveRecordUsesPublishableKeyAndUserJWT(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/gosling_learning_notes" || r.Header.Get("apikey") != "sb_publishable_test" || r.Header.Get("Authorization") != "Bearer "+testJWT() {
			t.Fatalf("unexpected request: %s %s", r.URL, r.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`[{"id":"n1","title":"one","body":"body","created_at":"now"}]`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	result, err := client.Execute(WithToken(context.Background(), testJWT()), platform.ActionRequest{Provider: "supabase", Action: "list_records", Mode: platform.Live})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestUploadRejectsTraversalBeforeHTTP(t *testing.T) {
	called := false
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	_, err := client.Execute(WithToken(context.Background(), testJWT()), platform.ActionRequest{Provider: "supabase", Action: "upload_text", Mode: platform.Live, Input: platform.ActionInput{"path": "../escape.txt", "text": "secret"}})
	if err != platform.ErrInvalidInput || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestCreateRecordRequestsRepresentation(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rest/v1/gosling_learning_notes" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if r.Header.Get("Prefer") != "return=representation" {
			return
		}
		if _, err := w.Write([]byte(`[{"id":"created-note","title":"Learning","body":"body","created_at":"now"}]`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	result, err := client.Execute(WithToken(context.Background(), testJWT()), platform.ActionRequest{
		Provider: "supabase", Action: createRecordAction, Mode: platform.Live,
		Input: platform.ActionInput{"title": "Learning", "body": "body"},
	})
	if err != nil || len(result.Items) != 1 || result.Items[0].ID != "created-note" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestDemoNeverCallsHTTP(t *testing.T) {
	client := New(Options{URL: "http://invalid", PublishableKey: "sb_publishable_test"})
	result, err := client.Execute(context.Background(), platform.ActionRequest{Provider: "supabase", Action: "list_files", Mode: platform.Demo})
	if err != nil || !strings.Contains(result.Summary, "Demo") {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestDemoSessionCannotRunLiveAction(t *testing.T) {
	called := false
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	_, err := client.Execute(WithSession(context.Background(), "demo-token", platform.Demo), platform.ActionRequest{Provider: "supabase", Action: "list_records", Mode: platform.Live})
	if err != platform.ErrUnauthorized || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestURLAllowsLocalHTTPAndRejectsPublicHTTP(t *testing.T) {
	local := New(Options{URL: "http://127.0.0.1:54321", PublishableKey: "sb_publishable_test"})
	if !local.configured() {
		t.Fatal("loopback HTTP should be allowed for local Supabase")
	}
	public := New(Options{URL: "http://example.com", PublishableKey: "sb_publishable_test"})
	if public.configured() {
		t.Fatal("public HTTP must be rejected")
	}
}

func TestListFilesScopesPrefixToUser(t *testing.T) {
	var prefixes []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Prefix string `json:"prefix"`
			Limit  int    `json:"limit"`
			Offset int    `json:"offset"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if body.Limit != 100 || body.Offset != 0 {
			t.Errorf("pagination=%+v", body)
		}
		prefixes = append(prefixes, body.Prefix)
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`[{"name":"lessons","id":null,"updated_at":null},{"name":"note.txt","id":"f1"}]`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	ctx := WithToken(context.Background(), testJWT())
	result, err := client.Execute(ctx, platform.ActionRequest{Provider: "supabase", Action: listFilesAction, Mode: platform.Live})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Items[0].ID == "" {
		t.Fatalf("folder must have stable identifier: %+v", result.Items)
	}
	if _, err := client.Execute(ctx, platform.ActionRequest{Provider: "supabase", Action: listFilesAction, Mode: platform.Live, Input: platform.ActionInput{pathField: "lessons/week1"}}); err != nil {
		t.Fatal(err)
	}
	want := []string{"11111111-1111-1111-1111-111111111111", "11111111-1111-1111-1111-111111111111/lessons/week1"}
	if len(prefixes) != len(want) || prefixes[0] != want[0] || prefixes[1] != want[1] {
		t.Fatalf("prefixes=%v want=%v", prefixes, want)
	}
}

func TestListFilesRequiresJWTSubject(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("request should not be sent") }))
	defer server.Close()
	client := New(Options{URL: server.URL, PublishableKey: "sb_publishable_test", HTTPClient: server.Client()})
	_, err := client.Execute(WithToken(context.Background(), "not-a-jwt"), platform.ActionRequest{Provider: "supabase", Action: listFilesAction, Mode: platform.Live})
	if err != platform.ErrUnauthorized {
		t.Fatalf("err=%v", err)
	}
}
