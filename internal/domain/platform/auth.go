package platform

import "context"

type AuthIdentity struct {
	ID          string
	Email       string
	AccessToken string
	ExpiresIn   int
}

type AuthGateway interface {
	Login(context.Context, string, string) (AuthIdentity, error)
	Logout(context.Context, string) error
}

type AuthSession struct {
	Token string
	Mode  Mode
}

type authSessionKey struct{}

func WithAuthSession(ctx context.Context, session AuthSession) context.Context {
	return context.WithValue(ctx, authSessionKey{}, session)
}

func AuthSessionFromContext(ctx context.Context) (AuthSession, bool) {
	session, ok := ctx.Value(authSessionKey{}).(AuthSession)
	if !ok || session.Token == "" {
		return AuthSession{}, false
	}
	return session, true
}
