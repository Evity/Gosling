package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"GList/internal/application/gamecatalog"
	"GList/internal/application/platformauth"
	"GList/internal/application/platformfiles"
	"GList/internal/application/service"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/infrastructure/client/connectors"
	"GList/internal/infrastructure/client/gamesources"
	"GList/internal/infrastructure/client/igdbclient"
	"GList/internal/infrastructure/client/stripelearning"
	"GList/internal/infrastructure/client/supabaselearning"
	"GList/internal/infrastructure/config"
	"GList/internal/infrastructure/interfaces/rest"
	"GList/internal/infrastructure/persistence/gamefile"
	"GList/internal/infrastructure/persistence/localfiles"
	"GList/internal/infrastructure/persistence/platformfile"
)

func NewLearningApp(cfg *config.Config) (*App, error) {
	settings, err := config.LearningSettings(cfg)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	supabase := supabaselearning.New(supabaselearning.Options{URL: os.Getenv("SUPABASE_URL"), PublishableKey: os.Getenv("SUPABASE_PUBLISHABLE_KEY"), AccessToken: os.Getenv("SUPABASE_ACCESS_TOKEN"), Bucket: os.Getenv("SUPABASE_BUCKET"), HTTPClient: client})
	payments, err := stripelearning.New(stripelearning.Options{SecretKey: os.Getenv("STRIPE_SECRET_KEY"), WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"), AppURL: settings.AppURL, HTTPClient: client})
	if err != nil {
		return nil, fmt.Errorf("configure Stripe test gateway: %w", err)
	}
	store, err := platformfile.New(filepath.Join(settings.DataDir, "platform.json"))
	if err != nil {
		return nil, fmt.Errorf("open learning workspace: %w", err)
	}
	files, err := localfiles.New(filepath.Join(settings.DataDir, "uploads"))
	if err != nil {
		return nil, err
	}
	demoGames, err := gamefile.New(settings.DataDir, gameAgg.CatalogModeDemo)
	if err != nil {
		return nil, fmt.Errorf("open Demo game catalog: %w", err)
	}
	liveGames, err := gamefile.New(settings.DataDir, gameAgg.CatalogModeLive)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open Live game catalog: %w", err), demoGames.Close())
	}
	igdb := igdbclient.New(igdbclient.Options{ClientID: os.Getenv("TWITCH_CLIENT_ID"), ClientSecret: os.Getenv("TWITCH_CLIENT_SECRET"), HTTPClient: client})
	registry := connectors.New(connectors.Options{HTTPClient: client, LookupEnv: os.Getenv, Supabase: supabase, IGDB: igdb})
	catalog := gamecatalog.NewService(demoGames, liveGames, gamesources.NewDemoCatalogSource(), settings.AllowLive, gamesources.NewIGDBCatalogSource(igdb), gamesources.NewSteamCatalogSource(client))
	if err = catalog.Start(context.Background()); err != nil {
		return nil, errors.Join(fmt.Errorf("start game catalog worker: %w", err), liveGames.Close(), demoGames.Close())
	}
	application := newApp(cfg, demoGames)
	application.GameCatalogHandler = rest.NewGameCatalogHandler(catalog)
	application.PlatformHandler = rest.NewPlatformHandler(service.NewPlatformService(store, registry, payments, settings.AllowLive), settings.AdminToken != "")
	application.SupabaseAuth = rest.NewSupabaseAuthHandler(platformauth.New(supabase, settings.AllowLive, platformauth.Options{}))
	application.FilesHandler = rest.NewFilesHandler(platformfiles.New(files))
	application.closers = []io.Closer{demoGames, liveGames, catalog}
	return application, nil
}
