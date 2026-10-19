package connectors

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"GList/internal/domain/platform"
)

func (r *Registry) misc(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	switch q.Provider {
	case "resend":
		body, marshalErr := json.Marshal(map[string]any{"from": r.lookup("RESEND_FROM"), "to": []string{q.Input["to"]}, "subject": q.Input["subject"], textField: q.Input["body"]})
		if marshalErr != nil {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		payload, _, err := r.request(ctx, http.MethodPost, "https://api.resend.com/emails", map[string]string{authorizationHeader: "Bearer " + r.lookup("RESEND_API_KEY"), contentTypeHeader: jsonContentType}, bytes.NewReader(body))
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			ID string `json:"id"`
		}
		if err := decode(payload, &response); err != nil {
			return platform.ActionResult{}, err
		}
		return platform.ActionResult{Summary: "resend email sent", Items: []platform.Item{{ID: response.ID, Title: "Email accepted"}}}, nil
	case "slack":
		channel := q.Input["channel"]
		if channel == "" {
			channel = r.lookup("SLACK_CHANNEL")
		}
		body, marshalErr := json.Marshal(map[string]string{"channel": channel, "text": q.Input["message"]})
		if marshalErr != nil {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		payload, _, err := r.request(ctx, http.MethodPost, "https://slack.com/api/chat.postMessage", map[string]string{authorizationHeader: "Bearer " + r.lookup("SLACK_BOT_TOKEN"), contentTypeHeader: jsonContentType}, bytes.NewReader(body))
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			OK bool   `json:"ok"`
			TS string `json:"ts"`
		}
		if err := decode(payload, &response); err != nil || !response.OK {
			return platform.ActionResult{}, platform.ErrUpstream
		}
		return platform.ActionResult{Summary: "slack notification sent", Items: []platform.Item{{ID: response.TS, Title: "Message accepted"}}}, nil
	case "discord":
		body, marshalErr := json.Marshal(map[string]string{"content": q.Input["message"]})
		if marshalErr != nil {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		_, _, err := r.request(ctx, http.MethodPost, r.lookup("DISCORD_WEBHOOK_URL"), map[string]string{contentTypeHeader: jsonContentType}, bytes.NewReader(body))
		if err != nil {
			return platform.ActionResult{}, err
		}
		return platform.ActionResult{Summary: "discord notification sent"}, nil
	case "twilio":
		sid := r.lookup("TWILIO_ACCOUNT_SID")
		basic := base64.StdEncoding.EncodeToString([]byte(sid + ":" + r.lookup("TWILIO_AUTH_TOKEN")))
		payload, _, err := r.request(ctx, http.MethodGet, "https://api.twilio.com/2010-04-01/Accounts/"+url.PathEscape(sid)+".json", map[string]string{authorizationHeader: "Basic " + basic}, nil)
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			SID    string `json:"sid"`
			Status string `json:"status"`
		}
		if err := decode(payload, &response); err != nil {
			return platform.ActionResult{}, err
		}
		return platform.ActionResult{Summary: "twilio account " + response.Status, Items: []platform.Item{{ID: response.SID, Title: response.Status}}}, nil
	case "cloudinary":
		basic := base64.StdEncoding.EncodeToString([]byte(r.lookup("CLOUDINARY_API_KEY") + ":" + r.lookup("CLOUDINARY_API_SECRET")))
		payload, _, err := r.request(ctx, http.MethodGet, "https://api.cloudinary.com/v1_1/"+url.PathEscape(r.lookup("CLOUDINARY_CLOUD_NAME"))+"/resources/image", map[string]string{authorizationHeader: "Basic " + basic}, nil)
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			Resources []struct {
				PublicID  string `json:"public_id"`
				SecureURL string `json:"secure_url"`
			} `json:"resources"`
		}
		if err := decode(payload, &response); err != nil {
			return platform.ActionResult{}, err
		}
		result := platform.ActionResult{Summary: "cloudinary resources"}
		for _, item := range response.Resources {
			result.Items = append(result.Items, platform.Item{ID: item.PublicID, Title: item.PublicID, URL: item.SecureURL})
		}
		return result, nil
	case "openai":
		body, marshalErr := json.Marshal(map[string]any{"model": r.lookup(openAIModelEnv), "input": "Summarize this text concisely:\n" + q.Input[textField]})
		if marshalErr != nil {
			return platform.ActionResult{}, platform.ErrInvalidInput
		}
		payload, _, err := r.request(ctx, http.MethodPost, "https://api.openai.com/v1/responses", map[string]string{"Authorization": "Bearer " + r.lookup(openAIKeyEnv), "Content-Type": "application/json"}, bytes.NewReader(body))
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			Output []struct {
				Type    string `json:"type"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"output"`
		}
		if err := decode(payload, &response); err != nil {
			return platform.ActionResult{}, platform.ErrUpstream
		}
		var text []string
		for _, output := range response.Output {
			if output.Type != "message" {
				continue
			}
			for _, content := range output.Content {
				if content.Type == "output_text" && strings.TrimSpace(content.Text) != "" {
					text = append(text, content.Text)
				}
			}
		}
		if len(text) == 0 {
			return platform.ActionResult{}, platform.ErrUpstream
		}
		return platform.ActionResult{Summary: "openai summary", Text: strings.Join(text, "\n")}, nil
	case "google-calendar":
		return r.google(ctx, "https://www.googleapis.com/calendar/v3/calendars/primary/events", "google calendar events")
	case "google-drive":
		return r.google(ctx, "https://www.googleapis.com/drive/v3/files?pageSize=10&fields=files(id,name,webViewLink)", "google drive files")
	case "paypal":
		basic := base64.StdEncoding.EncodeToString([]byte(r.lookup("PAYPAL_CLIENT_ID") + ":" + r.lookup("PAYPAL_CLIENT_SECRET")))
		payload, _, err := r.request(ctx, http.MethodPost, "https://api-m.sandbox.paypal.com/v1/oauth2/token", map[string]string{"Authorization": "Basic " + basic, "Content-Type": "application/x-www-form-urlencoded"}, strings.NewReader("grant_type=client_credentials"))
		if err != nil {
			return platform.ActionResult{}, err
		}
		var response struct {
			TokenType string `json:"token_type"`
			ExpiresIn int    `json:"expires_in"`
		}
		if err := decode(payload, &response); err != nil {
			return platform.ActionResult{}, err
		}
		return platform.ActionResult{Summary: "paypal sandbox token acquired", Text: response.TokenType + " expires in " + strconv.Itoa(response.ExpiresIn) + " seconds"}, nil
	default:
		return platform.ActionResult{}, platform.ErrUpstream
	}
}

func (r *Registry) google(ctx context.Context, endpoint, summary string) (platform.ActionResult, error) {
	payload, _, err := r.request(ctx, http.MethodGet, endpoint, header(r.lookup("GOOGLE_ACCESS_TOKEN")), nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Items []struct {
			ID       string `json:"id"`
			Summary  string `json:"summary"`
			HTMLLink string `json:"htmlLink"`
		} `json:"items"`
		Files []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			WebViewLink string `json:"webViewLink"`
		} `json:"files"`
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: summary}
	for _, item := range response.Items {
		result.Items = append(result.Items, platform.Item{ID: item.ID, Title: item.Summary, URL: item.HTMLLink})
	}
	for _, file := range response.Files {
		result.Items = append(result.Items, platform.Item{ID: file.ID, Title: file.Name, URL: file.WebViewLink})
	}
	return result, nil
}
