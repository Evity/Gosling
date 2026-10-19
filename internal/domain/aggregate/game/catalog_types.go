package game

import "time"

const CatalogSchemaVersion = 1

type CatalogMode string

const (
	CatalogModeDemo CatalogMode = "demo"
	CatalogModeLive CatalogMode = "live"
)

type SourceProvider string

const (
	SourceProviderDemo       SourceProvider = "demo"
	SourceProviderIGDB       SourceProvider = "igdb"
	SourceProviderSteam      SourceProvider = "steam"
	SourceProviderITAD       SourceProvider = "itad"
	SourceProviderOpenCritic SourceProvider = "opencritic"
	SourceProviderMetacritic SourceProvider = "metacritic"
	SourceProviderManual     SourceProvider = "manual"
)

type GameContentKind string

const (
	GameContentBase    GameContentKind = "base"
	GameContentEdition GameContentKind = "edition"
	GameContentDLC     GameContentKind = "dlc"
	GameContentBundle  GameContentKind = "bundle"
	GameContentUnknown GameContentKind = "unknown"
)

type SourceLinkStatus string

const (
	SourceLinkSuggested SourceLinkStatus = "suggested"
	SourceLinkConfirmed SourceLinkStatus = "confirmed"
	SourceLinkRemoved   SourceLinkStatus = "removed"
)

type RatingMetric string

const (
	RatingMetricDemoSample  RatingMetric = "demo_sample"
	RatingMetricIGDBUser    RatingMetric = "igdb_user"
	RatingMetricIGDBCritic  RatingMetric = "igdb_critic"
	RatingMetricSteamReview RatingMetric = "steam_review"
	RatingMetricOpenCritic  RatingMetric = "opencritic"
	RatingMetricMetacritic  RatingMetric = "metacritic"
)

type SyncJobStatus string

const (
	SyncJobQueued      SyncJobStatus = "queued"
	SyncJobRunning     SyncJobStatus = "running"
	SyncJobSucceeded   SyncJobStatus = "succeeded"
	SyncJobPartial     SyncJobStatus = "partial"
	SyncJobFailed      SyncJobStatus = "failed"
	SyncJobCanceled    SyncJobStatus = "canceled"
	SyncJobInterrupted SyncJobStatus = "interrupted"
)

type CatalogGame struct {
	ID               string                `json:"id"`
	Name             string                `json:"name"`
	Description      string                `json:"description,omitempty"`
	Developer        string                `json:"developer,omitempty"`
	Publisher        string                `json:"publisher,omitempty"`
	ReleaseDate      *time.Time            `json:"release_date,omitempty"`
	CoverURL         string                `json:"cover_url,omitempty"`
	ContentKind      GameContentKind       `json:"content_kind"`
	Edition          string                `json:"edition,omitempty"`
	Platforms        []string              `json:"platforms,omitempty"`
	Genres           []string              `json:"genres,omitempty"`
	SuggestedSources []SuggestedSourceLink `json:"suggested_sources,omitempty"`
	ParentGameID     string                `json:"parent_game_id,omitempty"`
	ManualOverrides  map[string]string     `json:"manual_overrides,omitempty"`
	ManualRevision   uint64                `json:"manual_revision"`
	Revision         uint64                `json:"revision"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
}

type ExternalGameLink struct {
	ID           string           `json:"id"`
	GameID       string           `json:"game_id"`
	Mode         CatalogMode      `json:"mode"`
	Provider     SourceProvider   `json:"provider"`
	ExternalID   string           `json:"external_id"`
	LinkRevision uint64           `json:"link_revision"`
	Status       SourceLinkStatus `json:"status"`
	MatchMethod  string           `json:"match_method,omitempty"`
	Platforms    []string         `json:"platforms,omitempty"`
	Edition      string           `json:"edition,omitempty"`
	ConfirmedAt  *time.Time       `json:"confirmed_at,omitempty"`
}

type SourceStamp struct {
	GameID       string         `json:"game_id"`
	Mode         CatalogMode    `json:"mode"`
	LinkID       string         `json:"link_id"`
	LinkRevision uint64         `json:"link_revision"`
	Provider     SourceProvider `json:"provider"`
	ExternalID   string         `json:"external_id"`
	SourceURL    string         `json:"source_url,omitempty"`
}

type MetadataSnapshot struct {
	SourceStamp
	Name        string     `json:"name,omitempty"`
	Description string     `json:"description,omitempty"`
	Developer   string     `json:"developer,omitempty"`
	Publisher   string     `json:"publisher,omitempty"`
	Genres      []string   `json:"genres,omitempty"`
	Platforms   []string   `json:"platforms,omitempty"`
	ReleaseDate *time.Time `json:"release_date,omitempty"`
	CoverURL    string     `json:"cover_url,omitempty"`
	Locale      string     `json:"locale,omitempty"`
	FetchedAt   time.Time  `json:"fetched_at"`
}

type RatingSnapshot struct {
	SourceStamp
	Metric        RatingMetric `json:"metric"`
	Platform      string       `json:"platform,omitempty"`
	Value         *float64     `json:"value"`
	ScaleMax      float64      `json:"scale_max"`
	Normalized100 *float64     `json:"normalized_100"`
	SampleCount   *int64       `json:"sample_count"`
	PositiveCount *int64       `json:"positive_count,omitempty"`
	NegativeCount *int64       `json:"negative_count,omitempty"`
	ObservedAt    time.Time    `json:"observed_at"`
	FetchedAt     time.Time    `json:"fetched_at"`
}

type PriceObservation struct {
	SourceStamp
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

type PlayerSample struct {
	SourceStamp
	AppID       string    `json:"app_id"`
	PlayerCount int64     `json:"player_count"`
	SampledAt   time.Time `json:"sampled_at"`
	FetchedAt   time.Time `json:"fetched_at"`
}

type SourceState struct {
	GameID        string         `json:"game_id"`
	Mode          CatalogMode    `json:"mode"`
	LinkID        string         `json:"link_id"`
	LinkRevision  uint64         `json:"link_revision"`
	ExternalID    string         `json:"external_id"`
	Provider      SourceProvider `json:"provider"`
	Capability    string         `json:"capability"`
	Status        string         `json:"status"`
	LastAttemptAt *time.Time     `json:"last_attempt_at,omitempty"`
	LastDataAt    *time.Time     `json:"last_data_at,omitempty"`
	LastErrorCode string         `json:"last_error_code,omitempty"`
	RetryAfter    *time.Time     `json:"retry_after,omitempty"`
}

type SyncJob struct {
	ID              string         `json:"id"`
	Mode            CatalogMode    `json:"mode"`
	GameID          string         `json:"game_id"`
	Capabilities    []string       `json:"capabilities"`
	Country         string         `json:"country"`
	Currency        string         `json:"currency"`
	SourceLinks     []SourceStamp  `json:"source_links"`
	Status          SyncJobStatus  `json:"status"`
	SourceResults   []SourceResult `json:"source_results,omitempty"`
	Revision        uint64         `json:"revision"`
	CreatedAt       time.Time      `json:"created_at"`
	StartedAt       *time.Time     `json:"started_at,omitempty"`
	FinishedAt      *time.Time     `json:"finished_at,omitempty"`
	OwnerBootID     string         `json:"owner_boot_id,omitempty"`
	ClaimCount      uint64         `json:"claim_count,omitempty"`
	CancelRequested bool           `json:"cancel_requested,omitempty"`
	ManualRevision  uint64         `json:"manual_revision,omitempty"`
	WorkFingerprint string         `json:"work_fingerprint,omitempty"`
}

type SourceResult struct {
	Provider   SourceProvider `json:"provider"`
	Capability string         `json:"capability"`
	Status     string         `json:"status"`
	ErrorCode  string         `json:"error_code,omitempty"`
	FetchedAt  *time.Time     `json:"fetched_at,omitempty"`
	RetryAfter *time.Time     `json:"retry_after,omitempty"`
}

type IdempotencyRecord struct {
	Operation          string      `json:"operation"`
	Mode               CatalogMode `json:"mode"`
	KeyHash            string      `json:"key_hash"`
	RequestFingerprint string      `json:"request_fingerprint"`
	StatusCode         int         `json:"status_code"`
	ResourceID         string      `json:"resource_id,omitempty"`
	CreatedAt          time.Time   `json:"created_at"`
	ExpiresAt          time.Time   `json:"expires_at"`
}

type CatalogState struct {
	SchemaVersion int                    `json:"schema_version"`
	Mode          CatalogMode            `json:"mode"`
	Revision      uint64                 `json:"revision"`
	Games         map[string]CatalogGame `json:"games"`
	Links         []ExternalGameLink     `json:"links"`
	Metadata      []MetadataSnapshot     `json:"metadata_snapshots"`
	Ratings       []RatingSnapshot       `json:"rating_snapshots"`
	Offers        []PriceObservation     `json:"price_observations"`
	Players       []PlayerSample         `json:"player_samples"`
	News          []NewsItem             `json:"news_items,omitempty"`
	SourceStates  []SourceState          `json:"source_states"`
	Jobs          []SyncJob              `json:"sync_jobs"`
	Idempotency   []IdempotencyRecord    `json:"idempotency_records"`
}

type CandidateRating struct {
	Metric        RatingMetric `json:"metric"`
	Value         *float64     `json:"value"`
	ScaleMax      float64      `json:"scale_max"`
	Normalized100 *float64     `json:"normalized_100"`
	SampleCount   *int64       `json:"sample_count"`
	PositiveCount *int64       `json:"positive_count,omitempty"`
	NegativeCount *int64       `json:"negative_count,omitempty"`
}

type CandidateOffer struct {
	Shop           string `json:"shop"`
	Country        string `json:"country"`
	Currency       string `json:"currency"`
	AmountMinor    int64  `json:"amount_minor"`
	RegularMinor   *int64 `json:"regular_minor,omitempty"`
	ScopeConfirmed bool   `json:"scope_confirmed"`
}

type GameCandidate struct {
	Provider          SourceProvider        `json:"provider"`
	ExternalID        string                `json:"external_id"`
	CandidateRevision string                `json:"candidate_revision"`
	Name              string                `json:"name"`
	Description       string                `json:"description,omitempty"`
	Developer         string                `json:"developer,omitempty"`
	Publisher         string                `json:"publisher,omitempty"`
	ReleaseDate       *time.Time            `json:"release_date,omitempty"`
	CoverURL          string                `json:"cover_url,omitempty"`
	ContentKind       GameContentKind       `json:"content_kind"`
	Edition           string                `json:"edition,omitempty"`
	Platforms         []string              `json:"platforms,omitempty"`
	Genres            []string              `json:"genres,omitempty"`
	SourceURL         string                `json:"source_url,omitempty"`
	Rating            *CandidateRating      `json:"rating,omitempty"`
	Offer             *CandidateOffer       `json:"offer,omitempty"`
	Ratings           []CandidateRating     `json:"ratings,omitempty"`
	RelatedSources    []SuggestedSourceLink `json:"related_sources,omitempty"`
}
