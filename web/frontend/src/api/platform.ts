export type Mode = "demo" | "live";

export interface Meta {
	readonly allow_live: boolean;
	readonly auth_required: boolean;
	readonly persistence: string;
	readonly game_storage: string;
}
export interface Execution {
	readonly id: string;
	readonly provider: string;
	readonly action: string;
	readonly mode: Mode;
	readonly status: string;
	readonly started_at: string;
	readonly duration_ms: number;
	readonly summary: string;
	readonly items: readonly Item[];
	readonly text: string;
	readonly error: string;
}
export interface Item {
	readonly id: string;
	readonly title: string;
	readonly subtitle: string;
	readonly url: string;
}
export interface Provider {
	readonly id: string;
	readonly name: string;
	readonly category: string;
	readonly description: string;
	readonly documentation_url: string;
	readonly required_env: readonly string[];
	readonly missing_env: readonly string[];
	readonly configuration: "public" | "configured" | "not_configured";
	readonly actions: readonly Action[];
}
export interface Action {
	readonly id: string;
	readonly label: string;
	readonly description: string;
	readonly mutating: boolean;
	readonly required_env: readonly string[];
	readonly fields: readonly Field[];
}
export interface Field {
	readonly key: string;
	readonly label: string;
	readonly placeholder: string;
	readonly required: boolean;
	readonly default: string;
	readonly secret: boolean;
}
export interface Product {
	readonly id: string;
	readonly title: string;
	readonly description: string;
	readonly amount_minor: number;
	readonly currency: string;
	readonly stock: number;
	readonly source: string;
	readonly external_id: string;
	readonly mode: Mode;
}
export interface OrderLine {
	readonly product_id: string;
	readonly title: string;
	readonly quantity: number;
	readonly unit_amount_minor: number;
}
export interface Order {
	readonly id: string;
	readonly lines: readonly OrderLine[];
	readonly amount_minor: number;
	readonly currency: string;
	readonly mode: Mode;
	readonly status: string;
	readonly created_at: string;
	readonly intent_id: string;
	readonly session_id: string;
	readonly checkout_url: string;
}
export interface Receipt {
	readonly id: string;
	readonly type: string;
	readonly order_id: string;
	readonly status: string;
	readonly received_at: string;
}
export interface Overview {
	readonly product_count: number;
	readonly order_count: number;
	readonly run_count: number;
	readonly provider_count: number;
	readonly revenue: readonly {
		readonly currency: string;
		readonly amount_minor: number;
		readonly mode: Mode;
	}[];
	readonly recent_runs: readonly Execution[];
}
export interface FileMeta {
	readonly id: string;
	readonly name: string;
	readonly size: number;
	readonly created_at: string;
}
export interface AuthUser {
	readonly id: string;
	readonly email: string;
}
export interface AuthSession {
	readonly authenticated: boolean;
	readonly mode: Mode;
	readonly user: AuthUser | null;
	readonly expires_at: string | null;
}
export {
	platformApi,
	downloadFile,
	getAdminToken,
	setAdminToken,
	PlatformError,
} from "./platformClient";
