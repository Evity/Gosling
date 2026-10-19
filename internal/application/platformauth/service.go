package platformauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"GList/internal/domain/platform"
)

const (
	maxSessions  = 1024
	demoEmail    = "learner@example.test"
	demoPassword = "demo-password"
)

var (
	ErrSessionIDUnavailable = errors.New("session id unavailable")
	ErrSessionCapacity      = errors.New("session capacity reached")
	ErrInvalidCredentials   = errors.New("invalid credentials")
)

type Session struct {
	ID        string
	UserID    string
	Email     string
	Token     string
	ExpiresAt time.Time
	Mode      platform.Mode
}

type LoginInput struct {
	Mode     platform.Mode
	Email    string
	Password string
}

type Clock func() time.Time
type IDGenerator func() (string, error)

type Options struct {
	Now         Clock
	IDGenerator IDGenerator
}

type Service struct {
	gateway   platform.AuthGateway
	allowLive bool
	now       Clock
	newID     IDGenerator
	mu        sync.Mutex
	sessions  map[string]Session
}

func New(gateway platform.AuthGateway, allowLive bool, options Options) *Service {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	newID := options.IDGenerator
	if newID == nil {
		newID = randomID
	}
	return &Service{gateway: gateway, allowLive: allowLive, now: now, newID: newID, sessions: make(map[string]Session)}
}

func (s *Service) Login(ctx context.Context, input LoginInput) (Session, error) {
	if (input.Mode != platform.Demo && input.Mode != platform.Live) || input.Email == "" || input.Password == "" || len(input.Email) > 320 || len(input.Password) > 4096 {
		return Session{}, platform.ErrInvalidInput
	}
	if input.Mode == platform.Live {
		if !s.allowLive {
			return Session{}, platform.ErrLiveDisabled
		}
		if s.gateway == nil {
			return Session{}, platform.ErrNotConfigured
		}
		identity, err := s.gateway.Login(ctx, input.Email, input.Password)
		if err != nil {
			return Session{}, err
		}
		if identity.AccessToken == "" || identity.ID == "" || identity.ExpiresIn <= 0 {
			return Session{}, platform.ErrUpstream
		}
		seconds := identity.ExpiresIn
		if seconds > int((24*time.Hour)/time.Second) {
			seconds = int((24 * time.Hour) / time.Second)
		}
		return s.issue(identity.AccessToken, identity.ID, identity.Email, platform.Live, time.Duration(seconds)*time.Second)
	}
	if input.Email != demoEmail || input.Password != demoPassword {
		return Session{}, ErrInvalidCredentials
	}
	return s.issue("demo-token", "demo-user", input.Email, platform.Demo, time.Hour)
}

func (s *Service) Resolve(id string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return Session{}, false
	}
	if !s.now().Before(session.ExpiresAt) {
		delete(s.sessions, id)
		return Session{}, false
	}
	return session, true
}

func (s *Service) Logout(ctx context.Context, id string) error {
	s.mu.Lock()
	session, ok := s.sessions[id]
	if ok {
		delete(s.sessions, id)
	}
	s.mu.Unlock()
	if !ok || session.Mode != platform.Live || s.gateway == nil {
		return nil
	}
	return s.gateway.Logout(ctx, session.Token)
}

func (s *Service) issue(token, userID, email string, mode platform.Mode, lifetime time.Duration) (Session, error) {
	if lifetime > 24*time.Hour {
		lifetime = 24 * time.Hour
	}
	id, err := s.newID()
	if err != nil {
		return Session{}, ErrSessionIDUnavailable
	}
	now := s.now()
	session := Session{ID: id, UserID: userID, Email: email, Token: token, Mode: mode, ExpiresAt: now.Add(lifetime)}
	s.mu.Lock()
	s.pruneLocked(now)
	if len(s.sessions) >= maxSessions {
		s.mu.Unlock()
		return Session{}, ErrSessionCapacity
	}
	s.sessions[id] = session
	s.mu.Unlock()
	return session, nil
}

func (s *Service) pruneLocked(now time.Time) {
	for id, session := range s.sessions {
		if !now.Before(session.ExpiresAt) {
			delete(s.sessions, id)
		}
	}
}

func randomID() (string, error) {
	var data [18]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(data[:]), nil
}
