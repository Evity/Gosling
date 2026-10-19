import type {
	Action,
	AuthSession,
	Execution,
	FileMeta,
	Item,
	Meta,
	Mode,
	Order,
	Overview,
	Product,
	Provider,
	Receipt,
} from "./platform";

import {
	flag,
	integer,
	invalid,
	list,
	mode,
	record,
	requiredInteger,
	requiredText,
	strings,
	text,
} from "./platformParserPrimitives";
const item = (value: unknown): Item => {
	const data = record(value);
	return {
		id: requiredText(data.id, "item.id"),
		title: text(data.title),
		subtitle: text(data.subtitle),
		url: text(data.url),
	};
};
const action = (value: unknown): Action => {
	const data = record(value);
	return {
		id: requiredText(data.id, "action.id"),
		label: text(data.label),
		description: text(data.description),
		mutating: flag(data.mutating),
		required_env: strings(data.required_env),
		fields: list(data.fields).map(field),
	};
};
const field = (value: unknown) => {
	const data = record(value);
	return {
		key: text(data.key),
		label: text(data.label),
		placeholder: text(data.placeholder),
		required: flag(data.required),
		default: text(data.default),
		secret: flag(data.secret),
	};
};
const provider = (value: unknown): Provider => {
	const data = record(value);
	const configuration =
		data.configuration === "configured" || data.configuration === "public"
			? data.configuration
			: "not_configured";
	return {
		id: requiredText(data.id, "provider.id"),
		name: requiredText(data.name, "provider.name"),
		category: text(data.category),
		description: text(data.description),
		documentation_url: text(data.documentation_url),
		required_env: strings(data.required_env),
		missing_env: strings(data.missing_env),
		configuration,
		actions: list(data.actions).map(action),
	};
};
export const parseMeta = (value: unknown): Meta => {
	const data = record(value);
	return {
		allow_live:
			typeof data.allow_live === "boolean"
				? data.allow_live
				: invalid("meta.allow_live"),
		auth_required:
			typeof data.auth_required === "boolean"
				? data.auth_required
				: invalid("meta.auth_required"),
		persistence: requiredText(data.persistence, "meta.persistence"),
		game_storage: requiredText(data.game_storage, "meta.game_storage"),
	};
};
export const parseExecution = (value: unknown): Execution => {
	const data = record(value);
	return {
		id: requiredText(data.id, "execution.id"),
		provider: requiredText(data.provider, "execution.provider"),
		action: requiredText(data.action, "execution.action"),
		mode: mode(data.mode),
		status: requiredText(data.status, "execution.status"),
		started_at: requiredText(data.started_at, "execution.started_at"),
		duration_ms: integer(data.duration_ms),
		summary: text(data.summary),
		items: list(data.items).map(item),
		text: text(data.text),
		error: text(data.error),
	};
};
export const parseProduct = (value: unknown): Product => {
	const data = record(value);
	return {
		id: requiredText(data.id, "product.id"),
		title: requiredText(data.title, "product.title"),
		description: text(data.description),
		amount_minor: requiredInteger(
			data.amount_minor,
			"product.amount_minor",
		),
		currency: text(data.currency),
		stock: integer(data.stock),
		source: text(data.source),
		external_id: text(data.external_id),
		mode: mode(data.mode),
	};
};
export const parseOrder = (value: unknown): Order => {
	const data = record(value);
	return {
		id: requiredText(data.id, "order.id"),
		lines: list(data.lines).map((line) => {
			const row = record(line);
			return {
				product_id: text(row.product_id),
				title: text(row.title),
				quantity: integer(row.quantity),
				unit_amount_minor: integer(row.unit_amount_minor),
			};
		}),
		amount_minor: requiredInteger(data.amount_minor, "order.amount_minor"),
		currency: text(data.currency),
		mode: mode(data.mode),
		status: text(data.status),
		created_at: text(data.created_at),
		intent_id: text(data.intent_id),
		session_id: text(data.session_id),
		checkout_url: text(data.checkout_url),
	};
};
export const parseReceipt = (value: unknown): Receipt => {
	const data = record(value);
	return {
		id: requiredText(data.id, "receipt.id"),
		type: requiredText(data.type, "receipt.type"),
		order_id: text(data.order_id),
		status: text(data.status),
		received_at: text(data.received_at),
	};
};
export const parseFile = (value: unknown): FileMeta => {
	const data = record(value);
	return {
		id: requiredText(data.id, "file.id"),
		name: requiredText(data.name, "file.name"),
		size: integer(data.size),
		created_at: text(data.created_at),
	};
};
export const parseAuth = (value: unknown): AuthSession => {
	const data = record(value);
	const userData = data.user === null ? null : record(data.user);
	return {
		authenticated:
			typeof data.authenticated === "boolean"
				? data.authenticated
				: invalid("auth.authenticated"),
		mode: mode(data.mode),
		user: userData
			? { id: text(userData.id), email: text(userData.email) }
			: null,
		expires_at:
			typeof data.expires_at === "string" ? data.expires_at : null,
	};
};
export const parseOverview = (value: unknown): Overview => {
	const data = record(value);
	return {
		product_count: requiredInteger(
			data.product_count,
			"overview.product_count",
		),
		order_count: requiredInteger(data.order_count, "overview.order_count"),
		run_count: requiredInteger(data.run_count, "overview.run_count"),
		provider_count: requiredInteger(
			data.provider_count,
			"overview.provider_count",
		),
		revenue: list(data.revenue).map((entry) => {
			const row = record(entry);
			return {
				currency: text(row.currency),
				amount_minor: integer(row.amount_minor),
				mode: mode(row.mode),
			};
		}),
		recent_runs: list(data.recent_runs).map(parseExecution),
	};
};
export const parseProviders = (value: unknown): Provider[] =>
	list(value).map(provider);
export const parseExecutions = (value: unknown): Execution[] =>
	list(value).map(parseExecution);
export const parseProducts = (value: unknown): Product[] =>
	list(value).map(parseProduct);
export const parseOrders = (value: unknown): Order[] =>
	list(value).map(parseOrder);
export const parseReceipts = (value: unknown): Receipt[] =>
	list(value).map(parseReceipt);
export const parseFiles = (value: unknown): FileMeta[] =>
	list(value).map(parseFile);
export const parseImport = (
	value: unknown,
): { imported: number; mode: Mode } => {
	const data = record(value);
	return { imported: integer(data.imported), mode: mode(data.mode) };
};
export const parseCheckout = (
	value: unknown,
): {
	order_id: string;
	checkout_url: string;
	status: string;
	mode: Mode;
	environment: string;
} => {
	const data = record(value);
	return {
		order_id: text(data.order_id),
		checkout_url: text(data.checkout_url),
		status: text(data.status),
		mode: mode(data.mode),
		environment: text(data.environment),
	};
};
