package dto

import (
	"time"
)

type AuthUserDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type AuthSessionDTO struct {
	Authenticated bool         `json:"authenticated"`
	Mode          string       `json:"mode"`
	User          *AuthUserDTO `json:"user"`
	ExpiresAt     *time.Time   `json:"expires_at"`
}
