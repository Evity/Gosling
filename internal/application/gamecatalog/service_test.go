package gamecatalog

import (
	"context"
	"errors"
	"testing"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/infrastructure/client/gamesources"
	"GList/internal/infrastructure/persistence/gamefile"
)

func TestService_Import_ConfirmsAndReplaysOneCatalogResource(t *testing.T) {
	service, _, _ := testCatalogService(t, false)

	search, err := service.Search(context.Background(), "demo", "demo", "Starbound")
	if err != nil {
		t.Fatal(err)
	}
	if len(search.Candidates) != 1 || search.Candidates[0].Provider != "demo" {
		t.Fatalf("unexpected search candidates: %#v", search.Candidates)
	}
	request := dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: search.Candidates[0].ExternalID,
		CandidateRevision: search.Candidates[0].CandidateRevision,
	}
	first, firstStatus, err := service.Import(context.Background(), request, "catalog-import-key-0001")
	if err != nil {
		t.Fatal(err)
	}
	if firstStatus != 201 || !first.Created || first.GameID == "" {
		t.Fatalf("unexpected import response: %#v status=%d", first, firstStatus)
	}
	replay, replayStatus, err := service.Import(context.Background(), request, "catalog-import-key-0001")
	if err != nil {
		t.Fatal(err)
	}
	if replayStatus != firstStatus || replay.GameID != first.GameID || !replay.Created {
		t.Fatalf("idempotent replay changed response: %#v status=%d", replay, replayStatus)
	}
	_, duplicateStatus, err := service.Import(context.Background(), request, "catalog-import-key-0002")
	if err != nil {
		t.Fatal(err)
	}
	if duplicateStatus != 200 {
		t.Fatalf("same source candidate status = %d, want 200", duplicateStatus)
	}
	page, err := service.List(context.Background(), "demo", "", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Games[0].ID != first.GameID {
		t.Fatalf("duplicate imports created another game: %#v", page.Games)
	}
	if _, _, err = service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-zero-signal", CandidateRevision: "demo-v1",
	}, "catalog-import-key-0001"); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("reusing key with another request error = %v", err)
	}
}

func TestService_Import_AssociatesExistingGameAndReplaysCreatedFalse(t *testing.T) {
	service, _, _ := testCatalogService(t, false)
	created, createdStatus, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-starbound-trails", CandidateRevision: "demo-v1",
	}, "catalog-target-base-0001")
	if err != nil {
		t.Fatal(err)
	}
	if createdStatus != 201 || !created.Created {
		t.Fatalf("base import = %#v status=%d, want newly created", created, createdStatus)
	}

	request := dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-zero-signal", CandidateRevision: "demo-v1", TargetGameID: created.GameID,
	}
	associated, associatedStatus, err := service.Import(context.Background(), request, "catalog-target-associate-0001")
	if err != nil {
		t.Fatal(err)
	}
	if associatedStatus != 200 || associated.Created || associated.GameID != created.GameID {
		t.Fatalf("associated import = %#v status=%d, want existing game with Created=false", associated, associatedStatus)
	}
	replay, replayStatus, err := service.Import(context.Background(), request, "catalog-target-associate-0001")
	if err != nil {
		t.Fatal(err)
	}
	if replayStatus != 200 || replay.Created || replay.GameID != created.GameID {
		t.Fatalf("associated replay = %#v status=%d, want cached Created=false", replay, replayStatus)
	}
}

func TestService_UpdateLink_HidesRatingsFromPreviousRevision(t *testing.T) {
	service, _, _ := testCatalogService(t, false)
	imported, _, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-starbound-trails", CandidateRevision: "demo-v1",
	}, "catalog-link-import-0001")
	if err != nil {
		t.Fatal(err)
	}
	before, err := service.Game(context.Background(), "demo", imported.GameID)
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Ratings) != 1 || before.Ratings[0].Value == nil || *before.Ratings[0].Value != 84 {
		t.Fatalf("initial demo rating not attached: %#v", before.Ratings)
	}

	updated, err := service.UpdateLink(context.Background(), imported.GameID, "demo", dto.CatalogLinkUpdateRequest{
		Mode: "demo", ExternalID: "sample-zero-signal", CandidateRevision: "demo-v1", ExpectedRevision: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Ratings) != 0 || len(updated.Links) != 1 || updated.Links[0].LinkRevision != 2 {
		t.Fatalf("old mapping snapshot remained current: %#v", updated)
	}
	if _, _, err = service.CreateSyncJob(context.Background(), imported.GameID, dto.CatalogSyncJobRequest{
		Mode: "demo", Capabilities: []string{"ratings"},
	}, "catalog-sync-job-key-0001"); err != nil {
		t.Fatal(err)
	}
	after, err := service.Game(context.Background(), "demo", imported.GameID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Ratings) != 1 || after.Ratings[0].Value == nil || *after.Ratings[0].Value != 0 {
		t.Fatalf("zero rating was lost after sync: %#v", after.Ratings)
	}
}

func TestService_CreateSyncJob_KeepsOfferRegionAndCurrencyAligned(t *testing.T) {
	service, _, _ := testCatalogService(t, false)
	imported, _, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-starbound-trails", CandidateRevision: "demo-v1",
	}, "catalog-offer-import-key-001")
	if err != nil {
		t.Fatal(err)
	}
	job, status, err := service.CreateSyncJob(context.Background(), imported.GameID, dto.CatalogSyncJobRequest{
		Mode: "demo", Capabilities: []string{"offers"}, Country: "CA", Currency: "CAD",
	}, "catalog-offer-sync-key-0001")
	if err != nil {
		t.Fatal(err)
	}
	if status != 202 || job.Status != string(gameAgg.SyncJobSucceeded) {
		t.Fatalf("unexpected demo job: %#v status=%d", job, status)
	}
	detail, err := service.Game(context.Background(), "demo", imported.GameID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Offers) != 1 || detail.Offers[0].Country != "US" || detail.Offers[0].Currency != "USD" {
		t.Fatalf("an unrelated region/currency offer was added: %#v", detail.Offers)
	}
	jobs, err := service.Jobs(context.Background(), "demo", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if jobs.Total != 1 || jobs.Jobs[0].ID != job.ID {
		t.Fatalf("sync job was not persisted: %#v", jobs)
	}
}

func TestService_ImportAndSyncKeepLastDataAtForNoData(t *testing.T) {
	service, _, _ := testCatalogService(t, false)
	initial, _, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-zero-signal", CandidateRevision: "demo-v1",
	}, "catalog-no-data-initial-0001")
	if err != nil {
		t.Fatal(err)
	}
	initialDetail, err := service.Game(context.Background(), "demo", initial.GameID)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range initialDetail.SourceStates {
		if source.Capability == "offers" && source.LastDataAt != nil {
			t.Fatalf("initial no-data source state has data timestamp: %#v", source)
		}
	}
	imported, _, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-starbound-trails", CandidateRevision: "demo-v1",
	}, "catalog-no-data-import-0001")
	if err != nil {
		t.Fatal(err)
	}
	job, status, err := service.CreateSyncJob(context.Background(), imported.GameID, dto.CatalogSyncJobRequest{
		Mode: "demo", Capabilities: []string{"offers"}, Country: "CA", Currency: "CAD",
	}, "catalog-no-data-sync-0001")
	if err != nil || status != 202 || job.Status != string(gameAgg.SyncJobSucceeded) {
		t.Fatalf("no-data sync = %#v status=%d err=%v", job, status, err)
	}
	detail, err := service.Game(context.Background(), "demo", imported.GameID)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range detail.SourceStates {
		if source.Capability == "offers" {
			if source.Status != catalogSourceStatusNoData || source.LastDataAt == nil {
				t.Fatalf("no-data source state lost previous data timestamp: %#v", source)
			}
			return
		}
	}
	t.Fatal("offers source state not found")
}

func TestService_CreateSyncJobSummarizesPartialAndFailedResults(t *testing.T) {
	service, _, _ := testCatalogService(t, false)
	imported, _, err := service.Import(context.Background(), dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: "sample-starbound-trails", CandidateRevision: "demo-v1",
	}, "catalog-status-import-0001")
	if err != nil {
		t.Fatal(err)
	}
	partial, _, err := service.CreateSyncJob(context.Background(), imported.GameID, dto.CatalogSyncJobRequest{
		Mode: "demo", Capabilities: []string{"ratings", "players"},
	}, "catalog-status-sync-0001")
	if err != nil || partial.Status != string(gameAgg.SyncJobPartial) {
		t.Fatalf("mixed sync = %#v err=%v, want partial", partial, err)
	}
	failed, _, err := service.CreateSyncJob(context.Background(), imported.GameID, dto.CatalogSyncJobRequest{
		Mode: "demo", Capabilities: []string{"players"},
	}, "catalog-status-sync-0002")
	if err != nil || failed.Status != string(gameAgg.SyncJobFailed) {
		t.Fatalf("unsupported sync = %#v err=%v, want failed", failed, err)
	}
}

func TestService_LiveGate_PreventsDemoSourceFromFillingLiveCatalog(t *testing.T) {
	service, _, live := testCatalogService(t, false)
	_, err := service.Search(context.Background(), "live", "demo", "Starbound")
	if !errors.Is(err, ErrLiveDisabled) {
		t.Fatalf("Live search error = %v, want disabled", err)
	}
	liveState, snapshotErr := live.Snapshot(context.Background())
	if snapshotErr != nil {
		t.Fatal(snapshotErr)
	}
	if len(liveState.Games) != 0 {
		t.Fatalf("Demo data leaked into Live: %#v", liveState.Games)
	}
}

func testCatalogService(t *testing.T, allowLive bool) (*Service, *gamefile.Store, *gamefile.Store) {
	t.Helper()
	directory := t.TempDir()
	demo, err := gamefile.New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	live, err := gamefile.New(directory, gameAgg.CatalogModeLive)
	if err != nil {
		if closeErr := demo.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := live.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	t.Cleanup(func() {
		if closeErr := demo.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	service := NewService(demo, live, gamesources.NewDemoCatalogSource(), allowLive)
	return service, demo, live
}
