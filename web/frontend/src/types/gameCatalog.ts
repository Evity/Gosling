export type CatalogMode = "demo" | "live";

export interface CatalogSource {
	readonly mode: CatalogMode;
	readonly provider: string;
	readonly supported: boolean;
	readonly configuration_status: string;
	readonly connection_status: string;
	readonly capabilities: readonly string[];
	readonly message?: string;
}

export interface CatalogSourcesResponse {
	readonly mode: CatalogMode;
	readonly allow_live: boolean;
	readonly sources: readonly CatalogSource[];
}

export interface CatalogCandidateRating {
	readonly metric: string;
	readonly value: number | null;
	readonly scale_max: number;
	readonly normalized_100: number | null;
	readonly sample_count: number | null;
	readonly positive_count?: number | null;
	readonly negative_count?: number | null;
}

export interface CatalogCandidateOffer {
	readonly shop: string;
	readonly country: string;
	readonly currency: string;
	readonly amount_minor: number;
	readonly regular_minor?: number;
	readonly scope_confirmed: boolean;
}

export interface CatalogCandidate {
	readonly provider: string;
	readonly external_id: string;
	readonly candidate_revision: string;
	readonly name: string;
	readonly description?: string;
	readonly developer?: string;
	readonly publisher?: string;
	readonly release_date?: string;
	readonly cover_url?: string;
	readonly content_kind: string;
	readonly edition?: string;
	readonly platforms?: readonly string[];
	readonly genres?: readonly string[];
	readonly source_url?: string;
	readonly rating?: CatalogCandidateRating;
	readonly ratings?: readonly CatalogCandidateRating[];
	readonly related_sources?: readonly { readonly provider: string; readonly external_id: string }[];
	readonly offer?: CatalogCandidateOffer;
}

export interface CatalogSourceError {
	readonly provider: string;
	readonly code: string;
	readonly message: string;
}

export interface CatalogSearchResponse {
	readonly mode: CatalogMode;
	readonly candidates: readonly CatalogCandidate[];
	readonly source_errors: readonly CatalogSourceError[];
}

export interface CatalogLink {
	readonly id: string;
	readonly provider: string;
	readonly external_id: string;
	readonly link_revision: number;
	readonly status: string;
	readonly match_method?: string;
	readonly platforms?: readonly string[];
	readonly edition?: string;
	readonly confirmed_at?: string;
}

export interface CatalogRating {
	readonly provider: string;
	readonly external_id: string;
	readonly source_url?: string;
	readonly metric: string;
	readonly platform?: string;
	readonly value: number | null;
	readonly scale_max: number;
	readonly normalized_100: number | null;
	readonly sample_count: number | null;
	readonly positive_count?: number | null;
	readonly negative_count?: number | null;
	readonly observed_at: string;
	readonly fetched_at: string;
}

export interface CatalogOffer {
	readonly provider: string;
	readonly external_id: string;
	readonly source_url?: string;
	readonly offer_id: string;
	readonly product_id?: string;
	readonly edition?: string;
	readonly platform?: string;
	readonly drm?: string;
	readonly shop: string;
	readonly country: string;
	readonly currency: string;
	readonly amount_minor: number;
	readonly regular_minor?: number;
	readonly observed_at: string;
	readonly fetched_at: string;
	readonly valid_until?: string;
	readonly scope_confirmed: boolean;
}

export interface CatalogPlayerSample {
	readonly provider: string;
	readonly external_id: string;
	readonly app_id: string;
	readonly player_count: number;
	readonly sampled_at: string;
	readonly fetched_at: string;
}

export interface CatalogNewsItem {
	readonly provider: string;
	readonly external_id: string;
	readonly source_url?: string;
	readonly id: string;
	readonly title: string;
	readonly url: string;
	readonly published_at: string;
	readonly fetched_at: string;
}

export interface CatalogSourceState {
	readonly provider: string;
	readonly capability: string;
	readonly status: string;
	readonly last_attempt_at?: string;
	readonly last_data_at?: string;
	readonly last_error_code?: string;
	readonly retry_after?: string;
}

export interface CatalogGame {
	readonly id: string;
	readonly name: string;
	readonly description?: string;
	readonly developer?: string;
	readonly publisher?: string;
	readonly release_date?: string;
	readonly cover_url?: string;
	readonly content_kind: string;
	readonly edition?: string;
	readonly platforms?: readonly string[];
	readonly genres?: readonly string[];
	readonly parent_game_id?: string;
	readonly manual_overrides?: Readonly<Record<string, string>>;
	readonly manual_revision: number;
	readonly revision: number;
	readonly created_at: string;
	readonly updated_at: string;
	readonly links: readonly CatalogLink[];
	readonly ratings?: readonly CatalogRating[];
	readonly offers?: readonly CatalogOffer[];
	readonly players?: readonly CatalogPlayerSample[];
	readonly news?: readonly CatalogNewsItem[];
	readonly suggested_sources?: readonly { readonly provider: string; readonly external_id: string }[];
	readonly source_states?: readonly CatalogSourceState[];
}

export interface CatalogGameListResponse {
	readonly mode: CatalogMode;
	readonly games: readonly CatalogGame[];
	readonly total: number;
	readonly page: number;
	readonly page_size: number;
	readonly total_pages: number;
}

export interface CatalogImportResponse {
	readonly game_id: string;
	readonly created: boolean;
}

export interface CatalogJobSourceResult {
	readonly provider: string;
	readonly capability: string;
	readonly status: string;
	readonly error_code?: string;
	readonly fetched_at?: string;
}

export interface CatalogJob {
	readonly id: string;
	readonly mode: CatalogMode;
	readonly game_id: string;
	readonly capabilities: readonly string[];
	readonly status: string;
	readonly source_results: readonly CatalogJobSourceResult[];
	readonly revision: number;
	readonly created_at: string;
	readonly started_at?: string;
	readonly finished_at?: string;
}

export interface CatalogJobListResponse {
	readonly mode: CatalogMode;
	readonly jobs: readonly CatalogJob[];
	readonly total: number;
}
