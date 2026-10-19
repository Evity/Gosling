package platformauth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"GList/internal/domain/platform"
)

type gatewayFixture struct {
	identity platform.AuthIdentity
	err      error
	logout   error
}

func (g gatewayFixture) Login(context.Context, string, string) (platform.AuthIdentity, error) {
	return g.identity, g.err
}
func (g gatewayFixture) Logout(context.Context, string) error { return g.logout }

type contextGateway struct {
	started chan struct{}
}

func (g contextGateway) Login(ctx context.Context, _, _ string) (platform.AuthIdentity, error) {
	close(g.started)
	<-ctx.Done()
	return platform.AuthIdentity{}, ctx.Err()
}

func (contextGateway) Logout(context.Context, string) error { return nil }

func fixedService(gateway platform.AuthGateway, now *time.Time, next IDGenerator) *Service {
	return New(gateway, true, Options{Now: func() time.Time { return *now }, IDGenerator: next})
}

func TestLoginRejectsMalformedLiveIdentity(t *testing.T) {
	now := time.Unix(100, 0)
	for _, identity := range []platform.AuthIdentity{{ID: "uid", AccessToken: "jwt"}, {ID: "uid", AccessToken: "jwt", ExpiresIn: -1}, {AccessToken: "jwt", ExpiresIn: 60}} {
		service := fixedService(gatewayFixture{identity: identity}, &now, func() (string, error) { return "sid", nil })
		if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Live, Email: "u@example.test", Password: "p"}); !errors.Is(err, platform.ErrUpstream) {
			t.Fatalf("identity=%+v err=%v", identity, err)
		}
	}
}

func TestResolveRejectsAtExactExpiry(t *testing.T) {
	now := time.Unix(100, 0)
	service := fixedService(gatewayFixture{identity: platform.AuthIdentity{ID: "uid", AccessToken: "jwt", ExpiresIn: 10}}, &now, func() (string, error) { return "sid", nil })
	session, err := service.Login(context.Background(), LoginInput{Mode: platform.Live, Email: "u@example.test", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	now = session.ExpiresAt
	if _, ok := service.Resolve(session.ID); ok {
		t.Fatal("session must expire at expires_at")
	}
}

func TestLiveLifetimeDoesNotExceedLocalMaximum(t *testing.T) {
	now := time.Unix(100, 0)
	service := fixedService(gatewayFixture{identity: platform.AuthIdentity{ID: "uid", AccessToken: "jwt", ExpiresIn: int(^uint(0) >> 1)}}, &now, func() (string, error) { return "sid", nil })
	session, err := service.Login(context.Background(), LoginInput{Mode: platform.Live, Email: "u@example.test", Password: "p"})
	if err != nil || !session.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("session=%+v err=%v", session, err)
	}
}

func TestLoginPropagatesCanceledContextToGateway(t *testing.T) {
	now := time.Unix(100, 0)
	gateway := contextGateway{started: make(chan struct{})}
	service := fixedService(gateway, &now, func() (string, error) { return "sid", nil })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := service.Login(ctx, LoginInput{Mode: platform.Live, Email: "u@example.test", Password: "p"})
		result <- err
	}()
	<-gateway.started
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("login err=%v", err)
	}
}

func TestCapacityRejectsWithoutEvictingLiveSessions(t *testing.T) {
	now := time.Unix(100, 0)
	ids := 0
	service := fixedService(nil, &now, func() (string, error) { ids++; return "sid-" + time.Duration(ids).String(), nil })
	for i := 0; i < maxSessions; i++ {
		if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Demo, Email: demoEmail, Password: demoPassword}); err != nil {
			t.Fatalf("fill %d: %v", i, err)
		}
	}
	if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Demo, Email: demoEmail, Password: demoPassword}); !errors.Is(err, ErrSessionCapacity) {
		t.Fatalf("capacity err=%v", err)
	}
	if _, ok := service.Resolve("sid-1ns"); !ok {
		t.Fatal("capacity rejection evicted an existing session")
	}
}

func TestExpiredSessionsFreeCapacity(t *testing.T) {
	now := time.Unix(100, 0)
	ids := 0
	service := fixedService(nil, &now, func() (string, error) {
		ids++
		return "sid-" + time.Duration(ids).String(), nil
	})
	for i := 0; i < maxSessions; i++ {
		if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Demo, Email: demoEmail, Password: demoPassword}); err != nil {
			t.Fatalf("fill %d: %v", i, err)
		}
	}
	now = now.Add(time.Hour)
	if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Demo, Email: demoEmail, Password: demoPassword}); err != nil {
		t.Fatalf("expired sessions did not free capacity: %v", err)
	}
}

func TestConcurrentResolveAndLogoutIsRaceSafe(t *testing.T) {
	now := time.Unix(100, 0)
	service := fixedService(gatewayFixture{}, &now, func() (string, error) { return "sid", nil })
	if _, err := service.Login(context.Background(), LoginInput{Mode: platform.Demo, Email: demoEmail, Password: demoPassword}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = service.Resolve("sid")
			if err := service.Logout(context.Background(), "sid"); err != nil {
				t.Errorf("logout err=%v", err)
			}
		}()
	}
	wg.Wait()
}
