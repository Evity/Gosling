package dto

import "time"

type PlatformActionRequest struct {
	Provider       string            `json:"provider"`
	Action         string            `json:"action"`
	Mode           string            `json:"mode"`
	Input          map[string]string `json:"input"`
	IdempotencyKey string            `json:"idempotency_key"`
}
type PlatformExecutionDTO struct {
	ID         string            `json:"id"`
	Provider   string            `json:"provider"`
	Action     string            `json:"action"`
	Mode       string            `json:"mode"`
	Status     string            `json:"status"`
	StartedAt  time.Time         `json:"started_at"`
	DurationMS int64             `json:"duration_ms"`
	Summary    string            `json:"summary"`
	Items      []PlatformItemDTO `json:"items"`
	Text       string            `json:"text"`
	Error      string            `json:"error"`
}
type PlatformItemDTO struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	URL      string `json:"url"`
}
type PlatformProviderDTO struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Category         string              `json:"category"`
	Description      string              `json:"description"`
	DocumentationURL string              `json:"documentation_url"`
	RequiredEnv      []string            `json:"required_env"`
	MissingEnv       []string            `json:"missing_env"`
	Configuration    string              `json:"configuration"`
	Actions          []PlatformActionDTO `json:"actions"`
}
type PlatformActionDTO struct {
	ID          string                  `json:"id"`
	Label       string                  `json:"label"`
	Description string                  `json:"description"`
	Mutating    bool                    `json:"mutating"`
	RequiredEnv []string                `json:"required_env"`
	Fields      []PlatformInputFieldDTO `json:"fields"`
}
type PlatformInputFieldDTO struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
	Default     string `json:"default"`
	Secret      bool   `json:"secret"`
}
type PlatformProductDTO struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
	Source      string `json:"source"`
	ExternalID  string `json:"external_id"`
	Mode        string `json:"mode"`
}
type CreatePlatformProductRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
	Source      string `json:"source"`
	ExternalID  string `json:"external_id"`
	Mode        string `json:"mode"`
}
type PlatformOrderRequest struct {
	Items []PlatformOrderItemRequest `json:"items"`
	Mode  string                     `json:"mode"`
}
type PlatformOrderItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
type PlatformOrderLineDTO struct {
	ProductID       string `json:"product_id"`
	Title           string `json:"title"`
	Quantity        int    `json:"quantity"`
	UnitAmountMinor int64  `json:"unit_amount_minor"`
}
type PlatformOrderDTO struct {
	ID          string                 `json:"id"`
	Lines       []PlatformOrderLineDTO `json:"lines"`
	AmountMinor int64                  `json:"amount_minor"`
	Currency    string                 `json:"currency"`
	Mode        string                 `json:"mode"`
	Status      string                 `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	IntentID    string                 `json:"intent_id,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	CheckoutURL string                 `json:"checkout_url,omitempty"`
}
type CheckoutDTO struct {
	ID          string `json:"id,omitempty"`
	URL         string `json:"url,omitempty"`
	OrderID     string `json:"order_id"`
	CheckoutURL string `json:"checkout_url"`
	Status      string `json:"status"`
	Mode        string `json:"mode"`
	Environment string `json:"environment"`
	SessionID   string `json:"session_id"`
}
type ImportProductsRequest struct {
	Mode string `json:"mode"`
}
type ImportProductsResponse struct {
	Imported int    `json:"imported"`
	Mode     string `json:"mode"`
}
type PlatformOverviewDTO struct {
	ProductCount  int                    `json:"product_count"`
	OrderCount    int                    `json:"order_count"`
	RunCount      int                    `json:"run_count"`
	ProviderCount int                    `json:"provider_count"`
	Revenue       []RevenueDTO           `json:"revenue"`
	RecentRuns    []PlatformExecutionDTO `json:"recent_runs"`
}
type RevenueDTO struct {
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
	Mode        string `json:"mode"`
}
type NotificationRequest struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
	To       string `json:"to"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	Message  string `json:"message"`
}
type SummarizeRequest struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
	Text     string `json:"text"`
}
type PlatformWebhookDTO struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	OrderID    string    `json:"order_id"`
	Status     string    `json:"status"`
	ReceivedAt time.Time `json:"received_at"`
}
