package connectors

import (
	"context"
	"net/http"

	"GList/internal/domain/platform"
	"GList/internal/infrastructure/client/igdbclient"
)

type Options struct {
	HTTPClient *http.Client
	LookupEnv  func(string) string
	Supabase   platform.Connector
	IGDB       *igdbclient.Client
}

const providerIGDB = "igdb"

type Registry struct {
	client     *http.Client
	lookup     func(string) string
	supabase   platform.Connector
	clientIGDB *igdbclient.Client
}

func New(options Options) *Registry {
	client := options.HTTPClient
	if client == nil {
		client = &http.Client{}
	}
	lookup := options.LookupEnv
	if lookup == nil {
		lookup = func(key string) string { return "" }
	}
	igdb := options.IGDB
	if igdb == nil {
		igdb = igdbclient.New(igdbclient.Options{ClientID: lookup(twitchClientIDEnv), ClientSecret: lookup(twitchClientSecretEnv), HTTPClient: client})
	}
	return &Registry{client: safeClient(client), lookup: lookup, supabase: options.Supabase, clientIGDB: igdb}
}

func (r *Registry) Catalog() []platform.Provider { return catalog(r.lookup, r.supabase) }

func (r *Registry) Execute(ctx context.Context, request platform.ActionRequest) (platform.ActionResult, error) {
	if err := validateRequest(request); err != nil {
		return platform.ActionResult{}, err
	}
	if request.Provider == providerSupabase {
		if r.supabase == nil {
			return platform.ActionResult{}, platform.ErrNotConfigured
		}
		if !remoteAction(r.supabase, request.Action) {
			return platform.ActionResult{}, &UnknownActionError{Provider: request.Provider, Action: request.Action}
		}
		return r.supabase.Execute(ctx, request)
	}
	if !knownProvider(request.Provider) {
		return platform.ActionResult{}, &UnknownProviderError{Provider: request.Provider}
	}
	if !knownAction(request.Provider, request.Action) {
		return platform.ActionResult{}, &UnknownActionError{Provider: request.Provider, Action: request.Action}
	}
	if request.Mode == platform.Demo {
		return demoResult(request), nil
	}
	if request.Provider == providerIGDB {
		if r.clientIGDB == nil || !r.clientIGDB.Configured() {
			return platform.ActionResult{}, platform.ErrNotConfigured
		}
	} else if !configured(request.Provider, r.lookup) {
		return platform.ActionResult{}, platform.ErrNotConfigured
	}
	return r.executeLive(ctx, request)
}

func validateRequest(request platform.ActionRequest) error {
	if request.Provider == "" || request.Action == "" || (request.Mode != platform.Demo && request.Mode != platform.Live) {
		return platform.ErrInvalidInput
	}
	for key, value := range request.Input {
		if len(key) > 80 || len(value) > 8192 {
			return platform.ErrInvalidInput
		}
	}
	return nil
}

func remoteAction(connector platform.Connector, action string) bool {
	for _, provider := range connector.Catalog() {
		for _, candidate := range provider.Actions {
			if candidate.ID == action {
				return true
			}
		}
	}
	return false
}

type UnknownActionError struct{ Provider, Action string }

func (e *UnknownActionError) Error() string { return "unknown platform action" }
func (e *UnknownActionError) Unwrap() error { return platform.ErrNotFound }

type UnknownProviderError struct{ Provider string }

func (e *UnknownProviderError) Error() string { return "unknown platform provider" }
func (e *UnknownProviderError) Unwrap() error { return platform.ErrNotFound }
