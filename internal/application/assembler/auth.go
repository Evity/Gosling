package assembler

import (
	"GList/internal/application/dto"
	"GList/internal/application/platformauth"
)

func AuthSession(session platformauth.Session) dto.AuthSessionDTO {
	expires := session.ExpiresAt
	return dto.AuthSessionDTO{Authenticated: true, Mode: string(session.Mode), User: &dto.AuthUserDTO{ID: session.UserID, Email: session.Email}, ExpiresAt: &expires}
}

func AnonymousAuthSession() dto.AuthSessionDTO {
	return dto.AuthSessionDTO{Authenticated: false, Mode: "demo"}
}
