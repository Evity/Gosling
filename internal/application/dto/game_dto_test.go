package dto_test

import (
	"GList/internal/application/dto"
	"testing"

	pkgErrors "GList/pkg/errors"
)

func TestSearchRequestRejectsPageOffsetOverflow(t *testing.T) {
	// Given
	req := dto.GameSearchRequest{Page: int(^uint(0) >> 1), PageSize: 100}

	// When
	err := req.Validate()

	// Then
	if !pkgErrors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("overflowing page must return invalid input, got %v", err)
	}
}

func TestSearchRequestPreservesPaginationDefaults(t *testing.T) {
	// Given
	req := dto.GameSearchRequest{}

	// When
	err := req.Validate()

	// Then
	if err != nil || req.Page != 1 || req.PageSize != 20 {
		t.Fatalf("default pagination got %+v, err=%v", req, err)
	}
}
