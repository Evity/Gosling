package supabaselearning

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"GList/internal/domain/platform"
)

func TestPrivilegedCredentialsNeverReachSupabase(t *testing.T) {
	serviceRole := "header." + base64.RawURLEncoding.EncodeToString([]byte(`{"role":"service_role","sub":"admin"}`)) + ".signature"
	for _, test := range []struct {
		name, key, access, token string
	}{
		{"legacy privileged key", serviceRole, testJWT(), ""},
		{"secret key", "sb_secret_fixture", testJWT(), ""},
		{"legacy static access token", "sb_publishable_test", serviceRole, ""},
		{"secret access token", "sb_publishable_test", "sb_secret_fixture", ""},
		{"privileged session token", "sb_publishable_test", "", serviceRole},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("privileged credential sent upstream")
			}))
			defer server.Close()
			client := New(Options{URL: server.URL, PublishableKey: test.key, AccessToken: test.access, HTTPClient: server.Client()})
			_, err := client.Execute(WithToken(context.Background(), test.token), platform.ActionRequest{Provider: "supabase", Action: listRecordsAction, Mode: platform.Live})
			if !errors.Is(err, platform.ErrUnauthorized) {
				t.Fatalf("expected credential rejection, got %v", err)
			}
		})
	}
}
