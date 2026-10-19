package platform

import (
	"errors"
	"time"
)

type Mode string

const (
	Demo Mode = "demo"
	Live Mode = "live"
)

var (
	ErrInvalidInput  = errors.New("invalid platform input")
	ErrNotFound      = errors.New("platform resource not found")
	ErrConflict      = errors.New("platform state conflict")
	ErrNotConfigured = errors.New("provider not configured")
	ErrLiveDisabled  = errors.New("live requests disabled")
	ErrUpstream      = errors.New("provider request failed")
	ErrTimeout       = errors.New("provider request timed out")
	ErrUnauthorized  = errors.New("unauthorized")
)

type InputField struct {
	Key         string
	Label       string
	Placeholder string
	Required    bool
	Default     string
	Secret      bool
}

type Action struct {
	ID          string
	Label       string
	Description string
	Mutating    bool
	RequiredEnv []string
	Fields      []InputField
}

type Provider struct {
	ID               string
	Name             string
	Category         string
	Description      string
	DocumentationURL string
	RequiredEnv      []string
	MissingEnv       []string
	Configuration    string
	Actions          []Action
}

type Item struct {
	ID       string
	Title    string
	Subtitle string
	URL      string
}

type ActionInput map[string]string

type ActionRequest struct {
	Provider       string
	Action         string
	Mode           Mode
	Input          ActionInput
	IdempotencyKey string
}

type ActionResult struct {
	Summary  string
	Items    []Item
	Text     string
	Products []Product
}

type Execution struct {
	ID         string
	Provider   string
	Action     string
	Mode       Mode
	Status     string
	StartedAt  time.Time
	DurationMS int64
	Summary    string
	Items      []Item
	Text       string
	Error      string
}

type Product struct {
	ID          string
	Title       string
	Description string
	AmountMinor int64
	Currency    string
	Stock       int
	Source      string
	ExternalID  string
	Mode        Mode
}

type OrderLine struct {
	ProductID       string
	Title           string
	Quantity        int
	UnitAmountMinor int64
}

type Order struct {
	ID          string
	Lines       []OrderLine
	AmountMinor int64
	Currency    string
	Mode        Mode
	Status      string
	CreatedAt   time.Time
	IntentID    string
	SessionID   string
	CheckoutURL string
}

type CheckoutIntent struct {
	ID          string
	OrderID     string
	AmountMinor int64
	Currency    string
	Lines       []OrderLine
}

type CheckoutSession struct {
	ID  string
	URL string
}

type PaymentEvent struct {
	ID          string
	Type        string
	OrderID     string
	IntentID    string
	SessionID   string
	AmountMinor int64
	Currency    string
	LiveMode    bool
	Status      string
}

type WebhookReceipt struct {
	ID         string
	Type       string
	OrderID    string
	Status     string
	ReceivedAt time.Time
}
