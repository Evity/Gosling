package config

import "testing"

func TestLearningSettingsBoundaries(t *testing.T) {
	t.Setenv("GOSLING_DATA_DIR", "")
	t.Setenv("GOSLING_APP_URL", "")
	for _, tc := range []struct {
		name, host, live, token, origin string
		wantError                       bool
	}{
		{name: "local defaults"},
		{name: "local live", host: "127.0.0.1", live: "true"},
		{name: "public demo", host: "0.0.0.0", live: "false"},
		{name: "public live blocked", host: "0.0.0.0", live: "true", wantError: true},
		{name: "public live token", host: "0.0.0.0", live: "true", token: "learning-test-token"},
		{name: "invalid bool", live: "maybe", wantError: true},
		{name: "short token", token: "short", wantError: true},
		{name: "bad origin", origin: "https://example.com/path", wantError: true},
		{name: "origin credentials", origin: "https://user:pass@example.com", wantError: true},
		{name: "valid origin", origin: "https://example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOST", tc.host)
			t.Setenv("GOSLING_ALLOW_LIVE", tc.live)
			t.Setenv("GOSLING_ADMIN_TOKEN", tc.token)
			t.Setenv("GOSLING_APP_URL", tc.origin)
			cfg := &Config{Server: ServerConfig{Port: "8081"}}
			settings, err := LearningSettings(cfg)
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v wantError=%v", err, tc.wantError)
			}
			if err == nil && (settings.DataDir != "data" || settings.AppURL == "") {
				t.Fatalf("defaults missing: %+v", settings)
			}
		})
	}
}

func TestLearningOverrides(t *testing.T) {
	t.Setenv("HOST", "::1")
	t.Setenv("GOSLING_DATA_DIR", "learning-test-data")
	t.Setenv("GOSLING_APP_URL", "http://localhost:8082")
	t.Setenv("GOSLING_ALLOW_LIVE", "true")
	t.Setenv("GOSLING_ADMIN_TOKEN", "")
	settings, err := LearningSettings(&Config{})
	if err != nil || settings.DataDir != "learning-test-data" || settings.AppURL != "http://localhost:8082" || !settings.AllowLive {
		t.Fatalf("settings=%+v error=%v", settings, err)
	}
}
