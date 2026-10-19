package service_test

import (
	"context"
	"errors"
	"testing"

	"GList/internal/application/service"
	"GList/internal/domain/platform"
	"GList/internal/infrastructure/persistence/platformfile"
)

type importConnector struct{}

func (importConnector) Catalog() []platform.Provider { return nil }
func (importConnector) Execute(context.Context, platform.ActionRequest) (platform.ActionResult, error) {
	return platform.ActionResult{Products: []platform.Product{{ID: "shopify-1", Title: "Imported", AmountMinor: 100, Currency: "USD", Stock: 1, Mode: platform.Demo}}}, nil
}

type failingImportStore struct {
	platform.Store
	saveErr error
	runs    []platform.Execution
}

func (s *failingImportStore) ImportProducts(context.Context, []platform.Product) error {
	return errors.New("import failed")
}
func (s *failingImportStore) SaveExecution(_ context.Context, e platform.Execution) error {
	s.runs = append(s.runs, e)
	return s.saveErr
}

func TestPlatformServiceImportShopifyDoesNotRecordSucceededBeforeImport(t *testing.T) {
	base, err := platformfile.New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	store := &failingImportStore{Store: base}
	_, err = service.NewPlatformService(store, importConnector{}, nil, true).ImportShopify(context.Background(), "demo")
	if err == nil {
		t.Fatal("expected import failure")
	}
	if len(store.runs) != 1 || store.runs[0].Status != "failed" {
		t.Fatalf("runs=%+v", store.runs)
	}
}
