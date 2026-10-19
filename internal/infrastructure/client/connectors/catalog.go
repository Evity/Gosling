package connectors

import "GList/internal/domain/platform"

type providerSpec struct {
	id, name, category, description, docs string
	env                                   []string
	actions                               []platform.Action
}

var specs = []providerSpec{
	{providerGitHub, "GitHub", "development", "Public repository and release data", "https://docs.github.com/en/rest", nil, []platform.Action{{ID: actionReleases, Label: "Releases", Description: "List repository releases", Fields: []platform.InputField{{Key: "repo", Label: "Repository", Default: "golang/go"}}}}},
	{providerShopify, "Shopify", "commerce", "Products from a Shopify store", "https://shopify.dev/docs/api/admin-graphql", []string{shopifyStoreDomainEnv, shopifyAccessTokenEnv}, []platform.Action{{ID: "products", Label: "Products", Description: "Read the first ten products", RequiredEnv: []string{shopifyStoreDomainEnv, shopifyAccessTokenEnv}}}},
	{"stripe", "Stripe", "payments", "Test balance information", "https://docs.stripe.com/api/balance", []string{"STRIPE_SECRET_KEY"}, []platform.Action{{ID: "balance", Label: "Balance", Description: "Read test balance", RequiredEnv: []string{"STRIPE_SECRET_KEY"}}}},
	{providerSupabase, "Supabase", "database", "Supabase data and storage", "https://supabase.com/docs", []string{supabaseURLEnv, "SUPABASE_PUBLISHABLE_KEY"}, []platform.Action{{ID: "auth", Label: "Auth", Description: "Supabase authentication"}, {ID: "records", Label: "Records", Description: "Read PostgREST records"}, {ID: storageAction, Label: "Storage", Description: "List storage objects"}}},
	{providerIGDB, "IGDB", "games", "Game catalog search", "https://api-docs.igdb.com", []string{twitchClientIDEnv, twitchClientSecretEnv}, []platform.Action{{ID: "games", Label: "Games", Description: "Search games", RequiredEnv: []string{twitchClientIDEnv, twitchClientSecretEnv}, Fields: []platform.InputField{{Key: queryField, Label: queryLabel, Required: true}}}}},
	{providerTMDB, "TMDB", "movies", "Popular movie titles", "https://developer.themoviedb.org/docs", []string{tmdbAPIKeyEnv}, []platform.Action{{ID: "popular", Label: "Popular", Description: "List popular movies", RequiredEnv: []string{tmdbAPIKeyEnv}}}},
	{"youtube", "YouTube", "video", "Video search", "https://developers.google.com/youtube/v3", []string{"YOUTUBE_API_KEY"}, []platform.Action{{ID: actionSearch, Label: "Search", Description: "Search public videos", RequiredEnv: []string{"YOUTUBE_API_KEY"}, Fields: []platform.InputField{{Key: queryField, Label: queryLabel, Required: true}}}}},
	{providerNotion, "Notion", "productivity", "Search Notion pages", "https://developers.notion.com", []string{notionAPIKeyEnv}, []platform.Action{{ID: actionSearch, Label: "Search", Description: "Search pages", RequiredEnv: []string{notionAPIKeyEnv}, Fields: []platform.InputField{{Key: queryField, Label: queryLabel, Required: true}}}}},
	{providerResend, "Resend", providerMessaging, "Send transactional email", "https://resend.com/docs", []string{"RESEND_API_KEY", "RESEND_FROM"}, []platform.Action{{ID: "email", Label: "Email", Description: "Send an email", Mutating: true, RequiredEnv: []string{"RESEND_API_KEY", "RESEND_FROM"}, Fields: []platform.InputField{{Key: "to", Label: "To", Required: true}, {Key: "subject", Label: "Subject", Required: true}, {Key: "body", Label: "Body", Required: true}}}}},
	{providerSlack, "Slack", providerMessaging, "Send a Slack notification", "https://api.slack.com", []string{"SLACK_BOT_TOKEN", "SLACK_CHANNEL"}, []platform.Action{{ID: actionNotify, Label: "Notify", Description: "Send a message", Mutating: true, RequiredEnv: []string{"SLACK_BOT_TOKEN", "SLACK_CHANNEL"}, Fields: []platform.InputField{{Key: messageField, Label: "Message", Required: true}, {Key: "channel", Label: "Channel"}}}}},
	{providerDiscord, "Discord", providerMessaging, "Send a Discord notification", "https://discord.com/developers/docs", []string{"DISCORD_WEBHOOK_URL"}, []platform.Action{{ID: actionNotify, Label: "Notify", Description: "Send a message", Mutating: true, RequiredEnv: []string{"DISCORD_WEBHOOK_URL"}, Fields: []platform.InputField{{Key: messageField, Label: "Message", Required: true}}}}},
	{providerTwilio, "Twilio", providerMessaging, "Read Twilio account status", "https://www.twilio.com/docs/usage/api", []string{"TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN"}, []platform.Action{{ID: "account", Label: "Account", Description: "Read account status", RequiredEnv: []string{"TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN"}}}},
	{providerCloudinary, "Cloudinary", "media", "List Cloudinary resources", "https://cloudinary.com/documentation/admin_api", []string{"CLOUDINARY_CLOUD_NAME", "CLOUDINARY_API_KEY", "CLOUDINARY_API_SECRET"}, []platform.Action{{ID: "resources", Label: "Resources", Description: "List resources", RequiredEnv: []string{"CLOUDINARY_CLOUD_NAME", "CLOUDINARY_API_KEY", "CLOUDINARY_API_SECRET"}}}},
	{providerOpenAI, "OpenAI", "ai", "Summarize supplied text", "https://platform.openai.com/docs/api-reference/responses", []string{openAIKeyEnv, openAIModelEnv}, []platform.Action{{ID: "summarize", Label: "Summarize", Description: "Summarize text", Mutating: true, RequiredEnv: []string{openAIKeyEnv, openAIModelEnv}, Fields: []platform.InputField{{Key: textField, Label: "Text", Required: true}}}}},
	{providerGoogleCalendar, "Google Calendar", "productivity", "Read calendar events", "https://developers.google.com/calendar/api", []string{googleAccessTokenEnv}, []platform.Action{{ID: "events", Label: "Events", Description: "List events", RequiredEnv: []string{googleAccessTokenEnv}}}},
	{providerGoogleDrive, "Google Drive", storageAction, "Read Drive files", "https://developers.google.com/drive/api", []string{googleAccessTokenEnv}, []platform.Action{{ID: "files", Label: "Files", Description: "List files", RequiredEnv: []string{googleAccessTokenEnv}}}},
	{"s3", "Amazon S3", storageAction, "List S3 objects", "https://docs.aws.amazon.com/AmazonS3/latest/API", []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_REGION", "AWS_S3_BUCKET"}, []platform.Action{{ID: objectsAction, Label: "Objects", Description: "List objects", RequiredEnv: []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_REGION", "AWS_S3_BUCKET"}}}},
	{"r2", "Cloudflare R2", storageAction, "List R2 objects", "https://developers.cloudflare.com/r2/api/s3/api", []string{cloudflareAccountEnv, r2AccessEnv, r2SecretEnv, r2BucketEnv}, []platform.Action{{ID: objectsAction, Label: "Objects", Description: "List objects", RequiredEnv: []string{cloudflareAccountEnv, r2AccessEnv, r2SecretEnv, r2BucketEnv}}}},
	{providerPayPal, "PayPal", "payments", "Get sandbox token status", "https://developer.paypal.com/api/rest/", []string{"PAYPAL_CLIENT_ID", "PAYPAL_CLIENT_SECRET"}, []platform.Action{{ID: "token", Label: "Token", Description: "Get sandbox token status", RequiredEnv: []string{"PAYPAL_CLIENT_ID", "PAYPAL_CLIENT_SECRET"}}}},
}

func catalog(lookup func(string) string, supabase platform.Connector) []platform.Provider {
	result := make([]platform.Provider, 0, len(specs))
	for _, spec := range specs {
		p := platform.Provider{ID: spec.id, Name: spec.name, Category: spec.category, Description: spec.description, DocumentationURL: spec.docs, RequiredEnv: append([]string(nil), spec.env...), Actions: cloneActions(spec.actions)}
		if spec.id == providerSupabase && supabase != nil {
			remote := supabase.Catalog()
			if len(remote) > 0 {
				p = cloneProvider(remote[0])
			}
		}
		p.MissingEnv = nil
		for _, key := range p.RequiredEnv {
			if lookup(key) == "" {
				p.MissingEnv = append(p.MissingEnv, key)
			}
		}
		p.Configuration = "not_configured"
		if len(p.MissingEnv) == 0 {
			p.Configuration = configuredState
		}
		if spec.id == providerGitHub && lookup(githubTokenEnv) == "" {
			p.Configuration = "public"
		}
		result = append(result, p)
	}
	return result
}

func cloneActions(actions []platform.Action) []platform.Action {
	result := make([]platform.Action, len(actions))
	for i, action := range actions {
		result[i] = action
		result[i].RequiredEnv = append([]string(nil), action.RequiredEnv...)
		result[i].Fields = append([]platform.InputField(nil), action.Fields...)
	}
	return result
}

func cloneProvider(provider platform.Provider) platform.Provider {
	provider.RequiredEnv = append([]string(nil), provider.RequiredEnv...)
	provider.MissingEnv = append([]string(nil), provider.MissingEnv...)
	provider.Actions = cloneActions(provider.Actions)
	return provider
}
func configured(id string, lookup func(string) string) bool {
	for _, s := range specs {
		if s.id == id {
			if id == providerGitHub && lookup(githubTokenEnv) == "" {
				return true
			}
			for _, e := range s.env {
				if lookup(e) == "" {
					return false
				}
			}
			return true
		}
	}
	return false
}
func knownAction(provider, action string) bool {
	for _, s := range specs {
		if s.id == provider {
			for _, a := range s.actions {
				if a.ID == action {
					return true
				}
			}
			return false
		}
	}
	return false
}

func knownProvider(provider string) bool {
	for _, s := range specs {
		if s.id == provider {
			return true
		}
	}
	return false
}
