import { getAdminToken } from "./platform";
import type {
	CatalogCandidate,
	CatalogGame,
	CatalogGameListResponse,
	CatalogImportResponse,
	CatalogJob,
	CatalogJobListResponse,
	CatalogMode,
	CatalogSearchResponse,
	CatalogSourcesResponse,
} from "../types/gameCatalog";

const base = "/api/v1/game-catalog";

export class CatalogApiError extends Error {
	readonly status: number;
	readonly code?: string;
	constructor(status: number, message: string, code?: string) {
		super(code ? `[${code}] ${message}` : message);
		this.name = "CatalogApiError";
		this.status = status;
		this.code = code;
	}
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
	const controller = new AbortController();
	const timeout = window.setTimeout(() => controller.abort(), 20000);
	try {
		const headers = new Headers(init.headers);
		headers.set("Accept", "application/json");
		if (init.body) headers.set("Content-Type", "application/json");
		const token = getAdminToken();
		if (token) headers.set("Authorization", `Bearer ${token}`);
		const response = await fetch(`${base}${path}`, { ...init, headers, signal: controller.signal });
		if (!response.ok) {
			const raw = await response.text();
			let body: unknown = { message: raw };
			if (raw) {
				try {
					body = JSON.parse(raw);
				} catch {
					body = { message: raw };
				}
			}
			throw new CatalogApiError(response.status, errorMessage(body, response.statusText), errorCode(body));
		}
		return response.json();
	} catch (error) {
		if (error instanceof CatalogApiError) throw error;
		if (error instanceof DOMException && error.name === "AbortError") throw new CatalogApiError(408, "请求超时，请稍后重试");
		throw new CatalogApiError(0, error instanceof Error ? error.message : "游戏目录请求失败");
	} finally {
		window.clearTimeout(timeout);
	}
}

function errorMessage(value: unknown, fallback: string): string {
	if (typeof value !== "object" || value === null || !("message" in value)) return fallback;
	return typeof value.message === "string" ? value.message : fallback;
}

function errorCode(value: unknown): string | undefined {
	if (typeof value !== "object" || value === null || !("code" in value)) return undefined;
	return typeof value.code === "string" ? value.code : undefined;
}

function query(values: Readonly<Record<string, string>>): string {
	const params = new URLSearchParams(values);
	return `?${params.toString()}`;
}

function idempotencyKey(): string {
	return crypto.randomUUID();
}

export const gameCatalogApi = {
	sources(mode: CatalogMode): Promise<CatalogSourcesResponse> {
		return request<CatalogSourcesResponse>(`/sources${query({ mode })}`);
	},
	search(mode: CatalogMode, search: string, provider?: string): Promise<CatalogSearchResponse> {
		return request<CatalogSearchResponse>(`/search${query({ mode, provider: provider || (mode === "live" ? "igdb" : "demo"), query: search })}`);
	},
	list(mode: CatalogMode, search: string, page = 1): Promise<CatalogGameListResponse> {
		return request<CatalogGameListResponse>(`/games${query({ mode, query: search, page: String(page), page_size: "20" })}`);
	},
	game(mode: CatalogMode, id: string): Promise<CatalogGame> {
		return request<CatalogGame>(`/games/${encodeURIComponent(id)}${query({ mode })}`);
	},
	importCandidate(mode: CatalogMode, candidate: CatalogCandidate, targetGameID = ""): Promise<CatalogImportResponse> {
		return request<CatalogImportResponse>("/imports", {
			method: "POST",
			headers: { "Idempotency-Key": idempotencyKey() },
			body: JSON.stringify({
				mode,
				provider: candidate.provider,
				external_id: candidate.external_id,
				candidate_revision: candidate.candidate_revision,
				target_game_id: targetGameID || undefined,
			}),
		});
	},
	updateFields(mode: CatalogMode, game: CatalogGame, fields: { name?: string; description?: string; clear_overrides?: readonly string[] }): Promise<CatalogGame> {
		return request<CatalogGame>(`/games/${encodeURIComponent(game.id)}/fields`, {
			method: "PATCH",
			body: JSON.stringify({ mode, expected_revision: game.revision, ...fields }),
		});
	},
	updateLink(mode: CatalogMode, gameID: string, candidate: CatalogCandidate, expectedRevision: number): Promise<CatalogGame> {
		return request<CatalogGame>(`/games/${encodeURIComponent(gameID)}/links/${encodeURIComponent(candidate.provider)}`, {
			method: "PUT",
			body: JSON.stringify({ mode, external_id: candidate.external_id, candidate_revision: candidate.candidate_revision, expected_revision: expectedRevision }),
		});
	},
	createSyncJob(mode: CatalogMode, gameID: string): Promise<CatalogJob> {
		return request<CatalogJob>(`/games/${encodeURIComponent(gameID)}/sync-jobs`, {
			method: "POST",
			headers: { "Idempotency-Key": idempotencyKey() },
			body: JSON.stringify({ mode, capabilities: mode === "live" ? ["metadata", "ratings", "players", "news"] : ["metadata", "ratings", "offers", "players"], country: "US", currency: "USD" }),
		});
	},
	jobs(mode: CatalogMode, page = 1): Promise<CatalogJobListResponse> {
		return request<CatalogJobListResponse>(`/jobs${query({ mode, page: String(page), page_size: "50" })}`);
	},
	job(mode: CatalogMode, id: string): Promise<CatalogJob> {
		return request<CatalogJob>(`/jobs/${encodeURIComponent(id)}${query({ mode })}`);
	},
	cancelJob(mode: CatalogMode, id: string): Promise<CatalogJob> {
		return request<CatalogJob>(`/jobs/${encodeURIComponent(id)}/cancel${query({ mode })}`, { method: "POST", body: JSON.stringify({}) });
	},
};
