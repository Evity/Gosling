package game

import (
	"errors"
	"testing"
	"time"
)

func TestCatalogState_RejectsDuplicateConfirmedSourceMapping(t *testing.T) {
	state := CatalogState{
		SchemaVersion: CatalogSchemaVersion,
		Mode:          CatalogModeDemo,
		Games: map[string]CatalogGame{
			"game_a": {ID: "game_a", Name: "Game A", ContentKind: GameContentBase, Revision: 1},
			"game_b": {ID: "game_b", Name: "Game B", ContentKind: GameContentBase, Revision: 1},
		},
		Links: []ExternalGameLink{
			{ID: "link_a", GameID: "game_a", Mode: CatalogModeDemo, Provider: SourceProviderIGDB, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 1},
			{ID: "link_b", GameID: "game_b", Mode: CatalogModeDemo, Provider: SourceProviderIGDB, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 1},
		},
	}

	err := state.Validate()

	if !errors.Is(err, ErrDuplicateSourceMapping) {
		t.Fatal("expected duplicate confirmed IGDB identity to be rejected")
	}
}

func TestCatalogState_CurrentRatings_PreservesZeroAndIgnoresOldMapping(t *testing.T) {
	zero := 0.0
	now := time.Date(2026, time.October, 18, 0, 0, 0, 0, time.UTC)
	state := CatalogState{
		Mode: CatalogModeDemo,
		Games: map[string]CatalogGame{
			"game_a": {ID: "game_a", Name: "Game A", ContentKind: GameContentBase, Revision: 1},
		},
		Links: []ExternalGameLink{
			{ID: "link_a", GameID: "game_a", Mode: CatalogModeDemo, Provider: SourceProviderIGDB, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 2},
		},
		Ratings: []RatingSnapshot{
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderIGDB, ExternalID: "42"}, Metric: RatingMetricIGDBUser, Value: &zero, FetchedAt: now},
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 2, Provider: SourceProviderIGDB, ExternalID: "42"}, Metric: RatingMetricIGDBUser, Value: &zero, FetchedAt: now},
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 2, Provider: SourceProviderIGDB, ExternalID: "42"}, Metric: RatingMetricIGDBUser, Value: func() *float64 { value := 84.0; return &value }(), FetchedAt: now.Add(time.Hour), ObservedAt: now.Add(time.Hour)},
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 2, Provider: SourceProviderIGDB, ExternalID: "42"}, Metric: RatingMetricIGDBCritic, Value: nil, FetchedAt: now},
		},
	}

	ratings := state.CurrentRatings("game_a")

	if len(ratings) != 2 {
		t.Fatalf("expected two current mapping ratings, got %#v", ratings)
	}
	if ratings[0].Value == nil || *ratings[0].Value != 84 || ratings[1].Value != nil {
		t.Fatalf("expected newest score and no-data to remain distinct, got %#v", ratings)
	}
}

func TestCatalogState_CurrentOffersAndSourceStatesKeepNewestObservation(t *testing.T) {
	first := time.Date(2026, time.October, 18, 0, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	state := CatalogState{
		Mode:  CatalogModeDemo,
		Games: map[string]CatalogGame{"game_a": {ID: "game_a", Name: "Game A", ContentKind: GameContentBase, Revision: 1}},
		Links: []ExternalGameLink{{ID: "link_a", GameID: "game_a", Mode: CatalogModeDemo, Provider: SourceProviderSteam, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 1}},
		Offers: []PriceObservation{
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderSteam, ExternalID: "42"}, OfferID: "offer_a", ProductID: "product_a", Shop: "Steam", Country: "US", Currency: catalogCurrencyUSD, AmountMinor: 1999, ObservedAt: first, FetchedAt: first},
			{SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderSteam, ExternalID: "42"}, OfferID: "offer_a", ProductID: "product_a", Shop: "Steam", Country: "US", Currency: catalogCurrencyUSD, AmountMinor: 999, ObservedAt: second, FetchedAt: second},
		},
		SourceStates: []SourceState{
			{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderSteam, ExternalID: "42", Capability: "offers", Status: "succeeded", LastAttemptAt: &first},
			{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderSteam, ExternalID: "42", Capability: "offers", Status: "no_data", LastAttemptAt: &second},
		},
	}

	offers := state.CurrentOffers("game_a")
	if len(offers) != 1 || offers[0].AmountMinor != 999 {
		t.Fatalf("current offers = %#v, want newest observation only", offers)
	}
	statuses := state.CurrentSourceStates("game_a")
	if len(statuses) != 1 || statuses[0].Status != "no_data" {
		t.Fatalf("current source states = %#v, want newest state only", statuses)
	}
}

func TestCatalogState_ApplyMetadataPreservesManualOverrides(t *testing.T) {
	first := time.Date(2026, time.October, 18, 0, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	state := CatalogState{
		Mode: CatalogModeDemo,
		Games: map[string]CatalogGame{
			"game_a": {ID: "game_a", Name: "Pinned Name", Description: "Old", Developer: "Old Dev", Revision: 1, ManualOverrides: map[string]string{"name": "Pinned Name"}},
		},
		Links: []ExternalGameLink{{ID: "link_a", GameID: "game_a", Mode: CatalogModeDemo, Provider: SourceProviderDemo, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 1}},
	}
	err := state.ApplyMetadataSnapshot(MetadataSnapshot{
		SourceStamp: SourceStamp{GameID: "game_a", Mode: CatalogModeDemo, LinkID: "link_a", LinkRevision: 1, Provider: SourceProviderDemo, ExternalID: "42"},
		Name:        "Source Name", Description: "New", Developer: "New Dev", FetchedAt: second,
	}, second)
	if err != nil {
		t.Fatal(err)
	}
	game := state.Games["game_a"]
	if game.Name != "Pinned Name" || game.Description != "New" || game.Developer != "New Dev" || game.Revision != 2 || !game.UpdatedAt.Equal(second) {
		t.Fatalf("metadata application changed unexpected fields: %#v", game)
	}
	if first.Equal(game.UpdatedAt) {
		t.Fatal("metadata update did not advance game timestamp")
	}
}

func TestCatalogState_ValidateSyncJobLifecycle(t *testing.T) {
	startedAt := time.Date(2026, time.October, 18, 10, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(time.Minute)
	earlier := startedAt.Add(-time.Minute)
	baseState := func(job SyncJob) CatalogState {
		job.Mode = CatalogModeDemo
		job.GameID = "game_a"
		job.Revision = 1
		return CatalogState{
			SchemaVersion: CatalogSchemaVersion,
			Mode:          CatalogModeDemo,
			Games: map[string]CatalogGame{
				"game_a": {ID: "game_a", Name: "Game A", ContentKind: GameContentBase, Revision: 1},
			},
			Jobs: []SyncJob{job},
		}
	}
	cases := []struct {
		name    string
		job     SyncJob
		wantErr bool
	}{
		{
			name: "queued job without lifecycle timestamps is valid",
			job:  SyncJob{ID: "job_queued", Status: SyncJobQueued},
		},
		{
			name:    "queued job must not record a finish time",
			job:     SyncJob{ID: "job_queued_done", Status: SyncJobQueued, FinishedAt: &finishedAt},
			wantErr: true,
		},
		{
			name:    "queued job must not record a start time",
			job:     SyncJob{ID: "job_queued_started", Status: SyncJobQueued, StartedAt: &startedAt},
			wantErr: true,
		},
		{
			name: "running job records a start without a finish",
			job:  SyncJob{ID: "job_running", Status: SyncJobRunning, StartedAt: &startedAt},
		},
		{
			name:    "running job must not record a finish time",
			job:     SyncJob{ID: "job_running_done", Status: SyncJobRunning, StartedAt: &startedAt, FinishedAt: &finishedAt},
			wantErr: true,
		},
		{
			name: "terminal job canceled before start records only a finish time",
			job:  SyncJob{ID: "job_canceled", Status: SyncJobCanceled, FinishedAt: &finishedAt},
		},
		{
			name: "terminal job finishes after it started",
			job:  SyncJob{ID: "job_succeeded", Status: SyncJobSucceeded, StartedAt: &startedAt, FinishedAt: &finishedAt},
		},
		{
			name:    "terminal job must not finish before it started",
			job:     SyncJob{ID: "job_backwards", Status: SyncJobFailed, StartedAt: &startedAt, FinishedAt: &earlier},
			wantErr: true,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := baseState(testCase.job).Validate()
			if testCase.wantErr && err == nil {
				t.Fatalf("expected %s job %q to be rejected", testCase.job.Status, testCase.job.ID)
			}
			if !testCase.wantErr && err != nil {
				t.Fatalf("expected %s job %q to be valid, got %v", testCase.job.Status, testCase.job.ID, err)
			}
		})
	}
}

func TestCatalogState_CloneDoesNotShareMutableData(t *testing.T) {
	state := CatalogState{
		SchemaVersion: CatalogSchemaVersion,
		Mode:          CatalogModeDemo,
		Games: map[string]CatalogGame{
			"game_a": {ID: "game_a", Name: "Game A", ContentKind: GameContentBase, Revision: 1, Platforms: []string{"PC"}, ManualOverrides: map[string]string{"name": "Pinned"}},
		},
		Links: []ExternalGameLink{{ID: "link_a", GameID: "game_a", Mode: CatalogModeDemo, Provider: SourceProviderIGDB, ExternalID: "42", Status: SourceLinkConfirmed, LinkRevision: 1, Platforms: []string{"PC"}}},
	}
	copy := state.Clone()
	copyGame := copy.Games["game_a"]
	copyGame.Platforms[0] = "Console"
	copyGame.ManualOverrides["name"] = "Changed"
	copy.Games["game_a"] = copyGame
	copy.Links[0].Platforms[0] = "Console"

	if state.Games["game_a"].Platforms[0] != "PC" || state.Games["game_a"].ManualOverrides["name"] != "Pinned" || state.Links[0].Platforms[0] != "PC" {
		t.Fatal("catalog clone shares mutable slices or maps with source")
	}
}
