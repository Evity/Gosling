package errors

import (
	"errors"
	"testing"
)

func TestDomainError_Error(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		message string
		err     error
		want    string
	}{
		{
			name:    "error with wrapped error",
			code:    "GAME_001",
			message: "game not found",
			err:     errors.New("database error"),
			want:    "[GAME_001] game not found: database error",
		},
		{
			name:    "error without wrapped error",
			code:    "GAME_002",
			message: "invalid game id",
			err:     nil,
			want:    "[GAME_002] invalid game id",
		},
		{
			name:    "empty code",
			code:    "",
			message: "some error",
			err:     nil,
			want:    "[] some error",
		},
		{
			name:    "empty message",
			code:    "ERR_001",
			message: "",
			err:     nil,
			want:    "[ERR_001] ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewDomainError(tt.code, tt.message, tt.err)
			if got := e.Error(); got != tt.want {
				t.Errorf("DomainError.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDomainError_Unwrap(t *testing.T) {
	innerErr := errors.New("inner error")
	e := NewDomainError("CODE", "message", innerErr)

	if got := e.Unwrap(); got != innerErr {
		t.Errorf("DomainError.Unwrap() = %v, want %v", got, innerErr)
	}

	// Test nil inner error
	e2 := NewDomainError("CODE", "message", nil)
	if got := e2.Unwrap(); got != nil {
		t.Errorf("DomainError.Unwrap() = %v, want nil", got)
	}
}

func TestWrap(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
		wantNil bool
	}{
		{
			name:    "wrap non-nil error",
			err:     errors.New("original"),
			message: "wrapped",
			wantNil: false,
		},
		{
			name:    "wrap nil error",
			err:     nil,
			message: "wrapped",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Wrap(tt.err, tt.message)
			if (got == nil) != tt.wantNil {
				t.Errorf("Wrap() = %v, wantNil %v", got, tt.wantNil)
			}
			if !tt.wantNil && !errors.Is(got, tt.err) {
				t.Errorf("Wrap() should contain original error")
			}
		})
	}
}

func TestIs(t *testing.T) {
	err := Wrap(ErrGameNotFound, "additional context")

	if !Is(err, ErrGameNotFound) {
		t.Error("Is() should return true for wrapped error")
	}

	if Is(err, ErrUserNotFound) {
		t.Error("Is() should return false for different error")
	}

	if Is(nil, ErrGameNotFound) {
		t.Error("Is() should return false for nil error")
	}
}

func TestAs(t *testing.T) {
	domainErr := NewDomainError("CODE", "message", nil)

	var target *DomainError
	if !As(domainErr, &target) {
		t.Error("As() should return true for matching type")
	}

	if target.Code != "CODE" {
		t.Errorf("As() target.Code = %v, want CODE", target.Code)
	}
}

func TestPredefinedErrors(t *testing.T) {
	// 测试预定义错误不为 nil
	predefinedErrors := []error{
		ErrGameNotFound,
		ErrInvalidGameID,
		ErrDuplicateGame,
		ErrInvalidPrice,
		ErrInvalidRating,
		ErrUserNotFound,
		ErrInvalidUserID,
		ErrDuplicateUser,
		ErrUserBanned,
		ErrInvalidEmail,
		ErrInvalidPassword,
		ErrReviewNotFound,
		ErrDuplicateReview,
		ErrInvalidContent,
		ErrInvalidInput,
		ErrCurrencyMismatch,
		ErrNotAuthorized,
		ErrInternalError,
	}

	for _, err := range predefinedErrors {
		if err == nil {
			t.Error("Predefined error should not be nil")
		}
		if err.Error() == "" {
			t.Error("Predefined error message should not be empty")
		}
	}
}
