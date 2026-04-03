package errors

import (
	"errors"
	"fmt"
)

// 领域错误定义
var (
	// Game 相关错误
	ErrGameNotFound     = errors.New("game not found")
	ErrInvalidGameID    = errors.New("invalid game id")
	ErrDuplicateGame    = errors.New("game already exists")
	ErrInvalidPrice     = errors.New("price must be greater than or equal to 0")
	ErrInvalidRating    = errors.New("rating must be between 0 and 100")

	// User 相关错误
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidUserID    = errors.New("invalid user id")
	ErrDuplicateUser    = errors.New("user already exists")
	ErrUserBanned       = errors.New("user is banned")
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrInvalidPassword  = errors.New("invalid password")

	// Review 相关错误
	ErrReviewNotFound   = errors.New("review not found")
	ErrDuplicateReview  = errors.New("user already reviewed this game")
	ErrInvalidContent   = errors.New("review content is invalid")

	// 通用错误
	ErrInvalidInput     = errors.New("invalid input")
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrNotAuthorized    = errors.New("not authorized")
	ErrInternalError    = errors.New("internal server error")
)

// DomainError 领域错误包装
type DomainError struct {
	Code    string
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewDomainError 创建领域错误
func NewDomainError(code, message string, err error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Wrap 包装错误
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// Is 检查错误类型
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 错误类型断言
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}
