import type { Mode } from "./platform";

type Json = Record<string, unknown>;
class InvalidApiResponse extends Error {
	constructor(path: string) {
		super(`Invalid API response: ${path}`);
		this.name = "InvalidApiResponse";
	}
}
export const invalid = (path: string): never => {
	throw new InvalidApiResponse(path);
};
export const record = (value: unknown): Json =>
	typeof value === "object" && value !== null && !Array.isArray(value)
		? Object.fromEntries(Object.entries(value))
		: invalid("expected object");
export const text = (value: unknown): string =>
	value === undefined || value === null
		? ""
		: typeof value === "string"
			? value
			: invalid("expected string");
export const requiredText = (value: unknown, path: string): string =>
	typeof value === "string" && value.length > 0 ? value : invalid(path);
export const integer = (value: unknown): number =>
	typeof value === "number" && Number.isSafeInteger(value)
		? value
		: invalid("expected safe integer");
export const requiredInteger = (value: unknown, path: string): number =>
	typeof value === "number" && Number.isSafeInteger(value)
		? value
		: invalid(path);
export const flag = (value: unknown): boolean =>
	value === undefined || value === null
		? false
		: typeof value === "boolean"
			? value
			: invalid("expected boolean");
export const mode = (value: unknown): Mode =>
	value === "live" || value === "demo"
		? value
		: invalid("mode must be demo or live");
export const list = (value: unknown): unknown[] =>
	Array.isArray(value) ? value : invalid("expected array");
export const strings = (value: unknown): readonly string[] =>
	list(value).filter((item): item is string => typeof item === "string");
