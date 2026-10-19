import type { Mode } from "./platform";
import {
	parseAuth,
	parseCheckout,
	parseExecution,
	parseExecutions,
	parseFile,
	parseFiles,
	parseImport,
	parseMeta,
	parseOrder,
	parseOrders,
	parseOverview,
	parseProduct,
	parseProducts,
	parseProviders,
	parseReceipts,
} from "./platformParsers";

const base = "/api/v1/platform";
const tokenKey = "gosling_admin_token";
export const getAdminToken = (): string =>
	sessionStorage.getItem(tokenKey) ?? "";
export const setAdminToken = (value: string): void => {
	if (value) sessionStorage.setItem(tokenKey, value);
	else sessionStorage.removeItem(tokenKey);
};

export class PlatformError extends Error {
	readonly status: number;
	constructor(status: number, message: string) {
		super(message);
		this.name = "PlatformError";
		this.status = status;
	}
}
function object(value: unknown): Record<string, unknown> {
	return typeof value === "object" && value !== null
		? Object.fromEntries(Object.entries(value))
		: {};
}
type Decoder<T> = (value: unknown) => T;
async function request<T>(
	path: string,
	decode: Decoder<T>,
	init?: RequestInit,
): Promise<T> {
	const controller = new AbortController();
	const timer = window.setTimeout(() => controller.abort(), 12000);
	try {
		const headers = new Headers(init?.headers);
		headers.set("Accept", "application/json");
		if (init?.body && !(init.body instanceof FormData))
			headers.set("Content-Type", "application/json");
		const token = getAdminToken();
		if (token) headers.set("Authorization", `Bearer ${token}`);
		const response = await fetch(`${base}${path}`, {
			...init,
			headers,
			signal: controller.signal,
		});
		const raw = await response.text();
		let parsed: unknown = {};
		if (raw) {
			try {
				parsed = JSON.parse(raw);
			} catch {
				parsed = { message: raw };
			}
		}
		if (!response.ok) {
			const body = object(parsed);
			throw new PlatformError(
				response.status,
				typeof body.message === "string"
					? body.message
					: response.statusText,
			);
		}
		return decode(parsed);
	} catch (error) {
		if (error instanceof PlatformError) throw error;
		if (error instanceof DOMException && error.name === "AbortError")
			throw new PlatformError(408, "请求超时，请稍后重试");
		throw new PlatformError(
			0,
			error instanceof Error ? error.message : "网络请求失败",
		);
	} finally {
		window.clearTimeout(timer);
	}
}
const json = (body: unknown): RequestInit => ({
	method: "POST",
	body: JSON.stringify(body),
});
export const platformApi = {
	meta: () => request("/meta", parseMeta),
	overview: () => request("/overview", parseOverview),
	providers: () => request("/integrations", parseProviders),
	runs: () => request("/runs", parseExecutions),
	products: () => request("/products", parseProducts),
	orders: () => request("/orders", parseOrders),
	receipts: () => request("/webhooks", parseReceipts),
	files: () => request("/files", parseFiles),
	run: (provider: string, body: unknown) =>
		request(
			`/integrations/${encodeURIComponent(provider)}/run`,
			parseExecution,
			json(body),
		),
	authLogin: (body: unknown) => request("/auth/login", parseAuth, json(body)),
	authSession: () => request("/auth/session", parseAuth),
	authLogout: () =>
		request("/auth/logout", object, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: "{}",
		}),
	notify: (body: unknown) =>
		request("/notifications", parseExecution, json(body)),
	summarize: (body: unknown) =>
		request("/ai/summarize", parseExecution, json(body)),
	createProduct: (body: unknown) =>
		request("/products", parseProduct, json(body)),
	importShopify: (mode: Mode) =>
		request("/import/shopify", parseImport, json({ mode })),
	createOrder: (body: unknown) => request("/orders", parseOrder, json(body)),
	checkout: (id: string) =>
		request(
			`/orders/${encodeURIComponent(id)}/checkout`,
			parseCheckout,
			json({}),
		),
	demoPay: (id: string) =>
		request(
			`/orders/${encodeURIComponent(id)}/demo-pay`,
			parseOrder,
			json({}),
		),
	upload: (file: File) => {
		const body = new FormData();
		body.append("file", file);
		return request("/files", parseFile, { method: "POST", body });
	},
};
export async function downloadFile(id: string): Promise<Blob> {
	const response = await fetch(`${base}/files/${encodeURIComponent(id)}`, {
		headers: {
			Accept: "application/octet-stream",
			...(getAdminToken()
				? { Authorization: `Bearer ${getAdminToken()}` }
				: {}),
		},
	});
	if (!response.ok)
		throw new PlatformError(response.status, response.statusText);
	return response.blob();
}
