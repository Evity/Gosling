package supabaselearning

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strings"

	"GList/internal/domain/platform"
)

func (c *Client) profile(ctx context.Context, token string) (platform.ActionResult, error) {
	data, _, err := c.request(ctx, http.MethodGet, "/auth/v1/user", nil, "", token)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var user struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if json.Unmarshal(data, &user) != nil || user.ID == "" {
		return platform.ActionResult{}, platform.ErrUnauthorized
	}
	return platform.ActionResult{Summary: "Authenticated Supabase user", Items: []platform.Item{{ID: user.ID, Title: user.Email, Subtitle: "user"}}}, nil
}

func (c *Client) records(ctx context.Context, token string, create bool, input platform.ActionInput) (platform.ActionResult, error) {
	if create {
		title := strings.TrimSpace(input[titleField])
		if title == "" || len(title) > 4096 || len(input[bodyField]) > 65536 {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		body, err := json.Marshal(map[string]string{titleField: title, bodyField: input[bodyField]})
		if err != nil {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		data, _, err := c.request(ctx, http.MethodPost, "/rest/v1/gosling_learning_notes", bytes.NewReader(body), "application/json", token)
		if err != nil {
			return platform.ActionResult{}, err
		}
		return decodeRecords(data)
	}
	data, _, err := c.request(ctx, http.MethodGet, "/rest/v1/gosling_learning_notes?select=id,title,body,created_at&order=created_at.desc", nil, "", token)
	if err != nil {
		return platform.ActionResult{}, err
	}
	return decodeRecords(data)
}

type note struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

func decodeRecords(data []byte) (platform.ActionResult, error) {
	var notes []note
	if err := json.Unmarshal(data, &notes); err != nil {
		return platform.ActionResult{}, platform.ErrUpstream
	}
	items := make([]platform.Item, 0, len(notes))
	for _, n := range notes {
		items = append(items, platform.Item{ID: n.ID, Title: n.Title, Subtitle: n.CreatedAt})
	}
	return platform.ActionResult{Summary: "Supabase learning notes", Items: items}, nil
}

func (c *Client) files(ctx context.Context, token string, input platform.ActionInput) (platform.ActionResult, error) {
	user := userID(token)
	if user == "" {
		return platform.ActionResult{}, platform.ErrUnauthorized
	}
	prefix, err := storagePrefix(user, input[pathField])
	if err != nil {
		return platform.ActionResult{}, err
	}
	body, err := json.Marshal(struct {
		Prefix string `json:"prefix"`
		Limit  int    `json:"limit"`
		Offset int    `json:"offset"`
	}{Prefix: prefix, Limit: 100, Offset: 0})
	if err != nil {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	data, _, err := c.request(ctx, http.MethodPost, "/storage/v1/object/list/"+url.PathEscape(c.bucket), bytes.NewReader(body), "application/json", token)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var files []struct {
		Name    string `json:"name"`
		ID      string `json:"id"`
		Updated string `json:"updated_at"`
	}
	if json.Unmarshal(data, &files) != nil {
		return platform.ActionResult{}, platform.ErrUpstream
	}
	items := make([]platform.Item, 0, len(files))
	for _, f := range files {
		object := path.Join(prefix, f.Name)
		if f.Name == "" {
			return platform.ActionResult{}, platform.ErrUpstream
		}
		id := f.ID
		if id == "" {
			id = object
		}
		items = append(items, platform.Item{ID: id, Title: f.Name, Subtitle: f.Updated})
	}
	return platform.ActionResult{Summary: "Supabase learning assets", Items: items}, nil
}

func (c *Client) upload(ctx context.Context, token string, input platform.ActionInput) (platform.ActionResult, error) {
	filename, err := safePath(input[pathField])
	if err != nil || filename == "" || len(input["text"]) > 65536 {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	user := userID(token)
	if user == "" {
		return platform.ActionResult{}, platform.ErrUnauthorized
	}
	object := user + "/" + filename
	_, _, err = c.request(ctx, http.MethodPost, "/storage/v1/object/"+url.PathEscape(c.bucket)+"/"+pathEscape(object), strings.NewReader(input["text"]), "text/plain; charset=utf-8", token)
	if err != nil {
		return platform.ActionResult{}, err
	}
	return platform.ActionResult{Summary: "Uploaded learning asset", Text: object}, nil
}

func safePath(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > 255 || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") {
		return "", platform.ErrInvalidInput
	}
	clean := path.Clean(value)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return "", platform.ErrInvalidInput
	}
	return clean, nil
}

func storagePrefix(user, relative string) (string, error) {
	relative = strings.TrimSpace(relative)
	if relative == "" {
		return user, nil
	}
	clean, err := safePath(relative)
	if err != nil {
		return "", err
	}
	return path.Join(user, clean), nil
}

func pathEscape(value string) string { return strings.ReplaceAll(url.PathEscape(value), "%2F", "/") }

func userID(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	data, err := base64URLDecode(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Subject string `json:"sub"`
	}
	if json.Unmarshal(data, &claims) != nil {
		return ""
	}
	return claims.Subject
}
