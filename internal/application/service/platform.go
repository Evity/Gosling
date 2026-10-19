package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"GList/internal/domain/platform"
)

type PlatformService struct {
	store      platform.Store
	connectors platform.Connector
	payments   platform.PaymentGateway
	allowLive  bool
}

func (s *PlatformService) AllowsLive() bool { return s.allowLive }

func NewPlatformService(store platform.Store, connectors platform.Connector, payments platform.PaymentGateway, allowLive bool) *PlatformService {
	return &PlatformService{store: store, connectors: connectors, payments: payments, allowLive: allowLive}
}
func parseMode(v string) (platform.Mode, error) {
	switch platform.Mode(v) {
	case platform.Demo:
		return platform.Demo, nil
	case platform.Live:
		return platform.Live, nil
	default:
		return "", platform.ErrInvalidInput
	}
}

func randomID(prefix string) (string, error) {
	b := make([]byte, 8)
	if _, e := rand.Read(b); e != nil {
		return "", fmt.Errorf("generate platform id: %w", e)
	}
	return prefix + "-" + hex.EncodeToString(b), nil
}

func safeError(e error) string {
	if errors.Is(e, platform.ErrUpstream) || errors.Is(e, platform.ErrTimeout) || errors.Is(e, platform.ErrNotConfigured) {
		return e.Error()
	}
	return "platform action failed"
}

func lastRuns(v []platform.Execution, n int) []platform.Execution {
	if len(v) <= n {
		return v
	}
	return v[len(v)-n:]
}
