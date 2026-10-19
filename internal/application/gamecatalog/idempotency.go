package gamecatalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
)

func idempotencyKeyHash(key string) (string, error) {
	if len(key) < 16 || len(key) > 128 {
		return "", ErrInvalidInput
	}
	for _, character := range key {
		if character < 0x21 || character > 0x7e {
			return "", ErrInvalidInput
		}
	}
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:]), nil
}

func requestFingerprint(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:]), nil
}

func findIdempotency(state gameAgg.CatalogState, operation string, mode gameAgg.CatalogMode, keyHash string, now time.Time) *gameAgg.IdempotencyRecord {
	for _, record := range state.Idempotency {
		if record.Operation == operation && record.Mode == mode && record.KeyHash == keyHash && record.ExpiresAt.After(now) {
			copy := record
			return &copy
		}
	}
	return nil
}

func appendIdempotency(state *gameAgg.CatalogState, record gameAgg.IdempotencyRecord, now time.Time) {
	active := make([]gameAgg.IdempotencyRecord, 0, len(state.Idempotency)+1)
	for _, existing := range state.Idempotency {
		if existing.ExpiresAt.After(now) {
			active = append(active, existing)
		}
	}
	state.Idempotency = append(active, record)
}

func normalizeCapabilities(values []string) []string {
	unique := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			unique[value] = struct{}{}
		}
	}
	result := make([]string, 0, len(unique))
	for value := range unique {
		result = append(result, value)
	}
	slices.Sort(result)
	return result
}
