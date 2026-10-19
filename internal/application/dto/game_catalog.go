package dto

import "time"

type CatalogSourceDTO struct {
	Mode                string   `json:"mode"`
	Provider            string   `json:"provider"`
	Supported           bool     `json:"supported"`
	ConfigurationStatus string   `json:"configuration_status"`
	ConnectionStatus    string   `json:"connection_status"`
	Capabilities        []string `json:"capabilities"`
	Message             string   `json:"message,omitempty"`
}

type CatalogSourcesResponseDTO struct {
	Mode      string             `json:"mode"`
	AllowLive bool               `json:"allow_live"`
	Sources   []CatalogSourceDTO `json:"sources"`
}

type CatalogCandidateDTO struct {
	Provider          string                      `json:"provider"`
	ExternalID        string                      `json:"external_id"`
	CandidateRevision string                      `json:"candidate_revision"`
	Name              string                      `json:"name"`
	Description       string                      `json:"description,omitempty"`
	Developer         string                      `json:"developer,omitempty"`
	Publisher         string                      `json:"publisher,omitempty"`
	ReleaseDate       *time.Time                  `json:"release_date,omitempty"`
	CoverURL          string                      `json:"cover_url,omitempty"`
	ContentKind       string                      `json:"content_kind"`
	Edition           string                      `json:"edition,omitempty"`
	Platforms         []string                    `json:"platforms,omitempty"`
	Genres            []string                    `json:"genres,omitempty"`
	SourceURL         string                      `json:"source_url,omitempty"`
	Rating            *CatalogCandidateRatingDTO  `json:"rating,omitempty"`
	Offer             *CatalogCandidateOfferDTO   `json:"offer,omitempty"`
	Ratings           []CatalogCandidateRatingDTO `json:"ratings,omitempty"`
	RelatedSources    []CatalogSuggestedSourceDTO `json:"related_sources,omitempty"`
}

type CatalogCandidateRatingDTO struct {
	Metric        string   `json:"metric"`
	Value         *float64 `json:"value"`
	ScaleMax      float64  `json:"scale_max"`
	Normalized100 *float64 `json:"normalized_100"`
	SampleCount   *int64   `json:"sample_count"`
	PositiveCount *int64   `json:"positive_count,omitempty"`
	NegativeCount *int64   `json:"negative_count,omitempty"`
}

type CatalogCandidateOfferDTO struct {
	Shop           string `json:"shop"`
	Country        string `json:"country"`
	Currency       string `json:"currency"`
	AmountMinor    int64  `json:"amount_minor"`
	RegularMinor   *int64 `json:"regular_minor,omitempty"`
	ScopeConfirmed bool   `json:"scope_confirmed"`
}

type CatalogSourceErrorDTO struct {
	Provider string `json:"provider"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

type CatalogSearchResponseDTO struct {
	Mode         string                  `json:"mode"`
	Candidates   []CatalogCandidateDTO   `json:"candidates"`
	SourceErrors []CatalogSourceErrorDTO `json:"source_errors"`
}

type CatalogLinkDTO struct {
	ID           string     `json:"id"`
	Provider     string     `json:"provider"`
	ExternalID   string     `json:"external_id"`
	LinkRevision uint64     `json:"link_revision"`
	Status       string     `json:"status"`
	MatchMethod  string     `json:"match_method,omitempty"`
	Platforms    []string   `json:"platforms,omitempty"`
	Edition      string     `json:"edition,omitempty"`
	ConfirmedAt  *time.Time `json:"confirmed_at,omitempty"`
}

type CatalogRatingDTO struct {
	Provider      string    `json:"provider"`
	ExternalID    string    `json:"external_id"`
	SourceURL     string    `json:"source_url,omitempty"`
	Metric        string    `json:"metric"`
	Platform      string    `json:"platform,omitempty"`
	Value         *float64  `json:"value"`
	ScaleMax      float64   `json:"scale_max"`
	Normalized100 *float64  `json:"normalized_100"`
	SampleCount   *int64    `json:"sample_count"`
	PositiveCount *int64    `json:"positive_count,omitempty"`
	NegativeCount *int64    `json:"negative_count,omitempty"`
	ObservedAt    time.Time `json:"observed_at"`
	FetchedAt     time.Time `json:"fetched_at"`
}

type CatalogOfferDTO struct {
	Provider       string     `json:"provider"`
	ExternalID     string     `json:"external_id"`
	SourceURL      string     `json:"source_url,omitempty"`
	OfferID        string     `json:"offer_id"`
	ProductID      string     `json:"product_id,omitempty"`
	Edition        string     `json:"edition,omitempty"`
	Platform       string     `json:"platform,omitempty"`
	DRM            string     `json:"drm,omitempty"`
	Shop           string     `json:"shop"`
	Country        string     `json:"country"`
	Currency       string     `json:"currency"`
	AmountMinor    int64      `json:"amount_minor"`
	RegularMinor   *int64     `json:"regular_minor,omitempty"`
	ObservedAt     time.Time  `json:"observed_at"`
	FetchedAt      time.Time  `json:"fetched_at"`
	ValidUntil     *time.Time `json:"valid_until,omitempty"`
	ScopeConfirmed bool       `json:"scope_confirmed"`
}

type CatalogPlayerDTO struct {
	Provider    string    `json:"provider"`
	ExternalID  string    `json:"external_id"`
	AppID       string    `json:"app_id"`
	PlayerCount int64     `json:"player_count"`
	SampledAt   time.Time `json:"sampled_at"`
	FetchedAt   time.Time `json:"fetched_at"`
}

type CatalogSourceStateDTO struct {
	Provider      string     `json:"provider"`
	Capability    string     `json:"capability"`
	Status        string     `json:"status"`
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	LastDataAt    *time.Time `json:"last_data_at,omitempty"`
	LastErrorCode string     `json:"last_error_code,omitempty"`
	RetryAfter    *time.Time `json:"retry_after,omitempty"`
}

type CatalogSuggestedSourceDTO struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
}

type CatalogNewsDTO struct {
	Provider    string    `json:"provider"`
	ExternalID  string    `json:"external_id"`
	SourceURL   string    `json:"source_url,omitempty"`
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
	FetchedAt   time.Time `json:"fetched_at"`
}

type CatalogGameDTO struct {
	ID               string                      `json:"id"`
	Name             string                      `json:"name"`
	Description      string                      `json:"description,omitempty"`
	Developer        string                      `json:"developer,omitempty"`
	Publisher        string                      `json:"publisher,omitempty"`
	ReleaseDate      *time.Time                  `json:"release_date,omitempty"`
	CoverURL         string                      `json:"cover_url,omitempty"`
	ContentKind      string                      `json:"content_kind"`
	Edition          string                      `json:"edition,omitempty"`
	Platforms        []string                    `json:"platforms,omitempty"`
	Genres           []string                    `json:"genres,omitempty"`
	ParentGameID     string                      `json:"parent_game_id,omitempty"`
	ManualOverrides  map[string]string           `json:"manual_overrides,omitempty"`
	ManualRevision   uint64                      `json:"manual_revision"`
	Revision         uint64                      `json:"revision"`
	CreatedAt        time.Time                   `json:"created_at"`
	UpdatedAt        time.Time                   `json:"updated_at"`
	Links            []CatalogLinkDTO            `json:"links"`
	Ratings          []CatalogRatingDTO          `json:"ratings"`
	Offers           []CatalogOfferDTO           `json:"offers"`
	Players          []CatalogPlayerDTO          `json:"players"`
	SourceStates     []CatalogSourceStateDTO     `json:"source_states"`
	SuggestedSources []CatalogSuggestedSourceDTO `json:"suggested_sources,omitempty"`
	News             []CatalogNewsDTO            `json:"news"`
}

type CatalogGameListResponseDTO struct {
	Mode       string           `json:"mode"`
	Games      []CatalogGameDTO `json:"games"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
}

type CatalogImportResponseDTO struct {
	GameID  string `json:"game_id"`
	Created bool   `json:"created"`
}

type CatalogJobDTO struct {
	ID            string                    `json:"id"`
	Mode          string                    `json:"mode"`
	GameID        string                    `json:"game_id"`
	Capabilities  []string                  `json:"capabilities"`
	Country       string                    `json:"country"`
	Currency      string                    `json:"currency"`
	SourceLinks   []CatalogJobSourceLinkDTO `json:"source_links"`
	Status        string                    `json:"status"`
	SourceResults []CatalogJobSourceDTO     `json:"source_results"`
	Revision      uint64                    `json:"revision"`
	CreatedAt     time.Time                 `json:"created_at"`
	StartedAt     *time.Time                `json:"started_at,omitempty"`
	FinishedAt    *time.Time                `json:"finished_at,omitempty"`
}

type CatalogJobSourceLinkDTO struct {
	LinkID       string `json:"link_id"`
	LinkRevision uint64 `json:"link_revision"`
	Provider     string `json:"provider"`
	ExternalID   string `json:"external_id"`
}

type CatalogJobSourceDTO struct {
	Provider   string     `json:"provider"`
	Capability string     `json:"capability"`
	Status     string     `json:"status"`
	ErrorCode  string     `json:"error_code,omitempty"`
	FetchedAt  *time.Time `json:"fetched_at,omitempty"`
	RetryAfter *time.Time `json:"retry_after,omitempty"`
}

type CatalogJobListResponseDTO struct {
	Mode  string          `json:"mode"`
	Jobs  []CatalogJobDTO `json:"jobs"`
	Total int             `json:"total"`
}

type CatalogImportRequest struct {
	Mode              string `json:"mode"`
	Provider          string `json:"provider" binding:"required"`
	ExternalID        string `json:"external_id" binding:"required"`
	CandidateRevision string `json:"candidate_revision" binding:"required"`
	TargetGameID      string `json:"target_game_id,omitempty"`
}

type CatalogFieldPatchRequest struct {
	Mode             string   `json:"mode"`
	ExpectedRevision uint64   `json:"expected_revision" binding:"required"`
	Name             *string  `json:"name"`
	Description      *string  `json:"description"`
	Developer        *string  `json:"developer"`
	Publisher        *string  `json:"publisher"`
	ClearOverrides   []string `json:"clear_overrides,omitempty"`
}

type CatalogSyncJobRequest struct {
	Mode         string   `json:"mode"`
	Capabilities []string `json:"capabilities" binding:"required"`
	Country      string   `json:"country,omitempty"`
	Currency     string   `json:"currency,omitempty"`
}

type CatalogLinkUpdateRequest struct {
	Mode              string `json:"mode"`
	ExternalID        string `json:"external_id" binding:"required"`
	CandidateRevision string `json:"candidate_revision" binding:"required"`
	ExpectedRevision  uint64 `json:"expected_revision"`
}
