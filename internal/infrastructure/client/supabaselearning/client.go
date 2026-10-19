package supabaselearning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"GList/internal/domain/platform"
)

const maxResponse = 1 << 20

const (
	supabaseProvider   = "supabase"
	urlEnv             = "SUPABASE_URL"
	keyEnv             = "SUPABASE_PUBLISHABLE_KEY"
	profileAction      = "profile"
	listRecordsAction  = "list_records"
	createRecordAction = "create_record"
	listFilesAction    = "list_files"
	uploadTextAction   = "upload_text"
	pathField          = "path"
	bodyField          = "body"
	titleField         = "title"
)

type Options struct {
	URL            string
	PublishableKey string
	AccessToken    string
	Bucket         string
	HTTPClient     *http.Client
}

type Client struct {
	base, key, access, bucket string
	http                      *http.Client
}

func WithToken(ctx context.Context, token string) context.Context {
	return platform.WithAuthSession(ctx, platform.AuthSession{Token: token})
}

func WithSession(ctx context.Context, token string, mode platform.Mode) context.Context {
	return platform.WithAuthSession(ctx, platform.AuthSession{Token: token, Mode: mode})
}

func Token(ctx context.Context) string {
	if value, ok := platform.AuthSessionFromContext(ctx); ok {
		return strings.TrimSpace(value.Token)
	}
	return ""
}

func New(options Options) *Client {
	base := strings.TrimRight(strings.TrimSpace(options.URL), "/")
	bucket := options.Bucket
	if bucket == "" {
		bucket = "learning-assets"
	}
	hc := options.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	copyClient := *hc
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{base: base, key: strings.TrimSpace(options.PublishableKey), access: strings.TrimSpace(options.AccessToken), bucket: bucket, http: &copyClient}
}

func (c *Client) Catalog() []platform.Provider {
	actions := []platform.Action{
		{ID: profileAction, Label: "Profile", Description: "Read the authenticated Supabase user", RequiredEnv: []string{urlEnv, keyEnv}},
		{ID: listRecordsAction, Label: "List records", Description: "List owned learning notes", RequiredEnv: []string{urlEnv, keyEnv}},
		{ID: createRecordAction, Label: "Create record", Description: "Create an owned learning note", Mutating: true, RequiredEnv: []string{urlEnv, keyEnv}, Fields: []platform.InputField{{Key: titleField, Label: "Title", Required: true}, {Key: bodyField, Label: "Body"}}},
		{ID: listFilesAction, Label: "List files", Description: "List owned learning assets", RequiredEnv: []string{urlEnv, keyEnv}, Fields: []platform.InputField{{Key: pathField, Label: "Path"}}},
		{ID: uploadTextAction, Label: "Upload text", Description: "Upload a text asset under the user's folder", Mutating: true, RequiredEnv: []string{urlEnv, keyEnv}, Fields: []platform.InputField{{Key: pathField, Label: "Filename", Required: true}, {Key: "text", Label: "Text", Required: true}}},
	}
	return []platform.Provider{{ID: supabaseProvider, Name: "Supabase", Category: "database", Description: "Auth, PostgREST notes, and private learning assets", DocumentationURL: "https://supabase.com/docs", RequiredEnv: []string{urlEnv, keyEnv}, Actions: actions}}
}

func (c *Client) Execute(ctx context.Context, request platform.ActionRequest) (platform.ActionResult, error) {
	if request.Provider != supabaseProvider {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	if request.Mode != platform.Demo && request.Mode != platform.Live {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	if !knownAction(request.Action) {
		return platform.ActionResult{}, platform.ErrNotFound
	}
	if request.Mode == platform.Demo {
		return demo(request.Action), nil
	}
	if session, ok := platform.AuthSessionFromContext(ctx); ok && session.Mode == platform.Demo {
		return platform.ActionResult{}, platform.ErrUnauthorized
	}
	if !c.configured() {
		return platform.ActionResult{}, platform.ErrNotConfigured
	}
	token := Token(ctx)
	if token == "" {
		token = c.access
	}
	if token == "" {
		return platform.ActionResult{}, platform.ErrNotConfigured
	}
	switch request.Action {
	case profileAction:
		return c.profile(ctx, token)
	case listRecordsAction:
		return c.records(ctx, token, false, request.Input)
	case createRecordAction:
		return c.records(ctx, token, true, request.Input)
	case listFilesAction:
		return c.files(ctx, token, request.Input)
	case uploadTextAction:
		return c.upload(ctx, token, request.Input)
	default:
		return platform.ActionResult{}, platform.ErrNotFound
	}
}

func (c *Client) configured() bool {
	u, err := url.Parse(c.base)
	if err != nil || c.base == "" || c.key == "" || u.User != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.IndexFunc(c.base, unicode.IsControl) >= 0 {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	if strings.EqualFold(u.Hostname(), "localhost") {
		return true
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsLoopback()
}

func knownAction(action string) bool {
	switch action {
	case profileAction, listRecordsAction, createRecordAction, listFilesAction, uploadTextAction:
		return true
	default:
		return false
	}
}

func (c *Client) request(ctx context.Context, method, path string, body io.Reader, contentType, token string) ([]byte, int, error) {
	if privilegedCredential(c.key) || privilegedCredential(token) {
		return nil, 0, platform.ErrUnauthorized
	}
	requestContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestContext, method, c.base+path, body)
	if err != nil {
		return nil, 0, platform.ErrInvalidInput
	}
	req.Header.Set("apikey", c.key)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if method == http.MethodPost && strings.HasPrefix(path, "/rest/v1/") {
		req.Header.Set("Prefer", "return=representation")
	}
	res, err := c.http.Do(req)
	if err != nil {
		if errors.Is(requestContext.Err(), context.DeadlineExceeded) {
			return nil, 0, platform.ErrTimeout
		}
		return nil, 0, platform.ErrUpstream
	}
	defer closeResponseBody(res.Body)
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil || len(data) > maxResponse {
		return nil, res.StatusCode, platform.ErrUpstream
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if res.StatusCode == http.StatusUnauthorized {
			return nil, res.StatusCode, platform.ErrUnauthorized
		}
		return nil, res.StatusCode, fmt.Errorf("%w: status %d", platform.ErrUpstream, res.StatusCode)
	}
	return data, res.StatusCode, nil
}

func closeResponseBody(body io.Closer) {
	if err := body.Close(); err != nil {
		return
	}
}

func (c *Client) Login(ctx context.Context, email, password string) (platform.AuthIdentity, error) {
	if !c.configured() {
		return platform.AuthIdentity{}, platform.ErrNotConfigured
	}
	body, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		return platform.AuthIdentity{}, platform.ErrInvalidInput
	}
	data, _, err := c.request(ctx, http.MethodPost, "/auth/v1/token?grant_type=password", strings.NewReader(string(body)), "application/json", "")
	if err != nil {
		return platform.AuthIdentity{}, err
	}
	var out struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if json.Unmarshal(data, &out) != nil || out.AccessToken == "" || out.User.ID == "" {
		return platform.AuthIdentity{}, platform.ErrUnauthorized
	}
	return platform.AuthIdentity{ID: out.User.ID, Email: out.User.Email, AccessToken: out.AccessToken, ExpiresIn: out.ExpiresIn}, nil
}

func (c *Client) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, _, err := c.request(ctx, http.MethodPost, "/auth/v1/logout", nil, "", token)
	return err
}
