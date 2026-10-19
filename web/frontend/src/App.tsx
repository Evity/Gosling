import { useCallback, useEffect, useState } from "react";
import {
	platformApi,
	PlatformError,
	getAdminToken,
	setAdminToken,
	type Action,
	type Execution,
	type Meta,
	type Order,
	type Product,
	type Provider,
} from "./api/platform";
import { IntegrationsPage, ActionDialog } from "./pages/IntegrationsPage";
import { OverviewPage } from "./pages/OverviewPage";
import { CommercePage } from "./pages/CommercePage";
import { UtilityPage, BillingPage, SupabasePage } from "./pages/UtilityPages";
import { FilesPage } from "./pages/FilesPage";
import { ActivityPage } from "./pages/ActivityPage";
import { GamesPage } from "./pages/GamesPage";
import { Icon } from "./components/ui";
import { tabFromHash, tabs, type Tab } from "./navigation";
import "./App.css";

function App() {
	const [tab, setTab] = useState<Tab>(tabFromHash);
	const [meta, setMeta] = useState<Meta | null>(null);
	const [overview, setOverview] = useState<
		import("./api/platform").Overview | null
	>(null);
	const [products, setProducts] = useState<Product[]>([]);
	const [orders, setOrders] = useState<Order[]>([]);
	const [runs, setRuns] = useState<Execution[]>([]);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState<string | null>(null);
	const [action, setAction] = useState<{
		provider: Provider;
		action: Action;
	} | null>(null);
	const [reloadRevision, setReloadRevision] = useState(0);
	const navigate = (next: Tab) => {
		setTab(next);
		window.location.hash = next;
	};
	useEffect(() => {
		const sync = () => setTab(tabFromHash());
		window.addEventListener("hashchange", sync);
		return () => window.removeEventListener("hashchange", sync);
	}, []);
	const reload = useCallback(async () => {
		setLoading(true);
		try {
			const m = await platformApi.meta();
			setMeta(m);
			const [o, p, ord, r] = await Promise.all([
				platformApi.overview(),
				platformApi.products(),
				platformApi.orders(),
				platformApi.runs(),
			]);
			setOverview(o);
			setProducts(p);
			setOrders(ord);
			setRuns(r);
			setError(null);
		} catch (e) {
			setError(
				e instanceof PlatformError && e.status === 401
					? "需要管理员令牌，请在设置中配置后重试。"
					: e instanceof Error
						? e.message
						: "工作区加载失败",
			);
		} finally {
			setLoading(false);
		}
	}, []);
	useEffect(() => {
		void reload();
	}, [reload]);
	const addRun = (run: Execution) => {
		setRuns((current) => [run, ...current]);
	};
	const [token, setToken] = useState(getAdminToken());
	return (
		<div className="app-shell">
			<aside className="sidebar">
				<div className="brand">
					<span className="brand-mark">G</span>
					<div>
						<strong>Gosling</strong>
						<small>learning workspace</small>
					</div>
				</div>
				<div className="workspace-label">WORKSPACE</div>
				<nav>
					{tabs.map((item) => (
						<button
							className={
								tab === item.id ? "nav-item active" : "nav-item"
							}
							key={item.id}
							aria-label={item.label}
							title={item.label}
							aria-current={tab === item.id ? "page" : undefined}
							onClick={() => navigate(item.id)}
						>
							<Icon name={item.icon} />
							<span>{item.label}</span>
						</button>
					))}
				</nav>
				<div className="sidebar-bottom">
					<span className="env-label">ENVIRONMENT</span>
					<div className="env-card">
						<span className="status-dot" />
						<div>
							<strong>
								{meta?.allow_live
									? "Live available"
									: "Demo mode"}
							</strong>
							<small>
								{meta?.persistence ?? "loading"} persistence
							</small>
						</div>
					</div>
					<div className="token-label">
						Admin token
						<input
							type="password"
							aria-label="Admin token"
							value={token}
							onChange={(e) => setToken(e.target.value)}
							placeholder="optional"
						/>
						<button
							className="button button-quiet"
							type="button"
							onClick={() => {
								setAdminToken(token);
								setReloadRevision((value) => value + 1);
								void reload();
							}}
						>
							保存并刷新
						</button>
						<button
							className="button button-quiet"
							type="button"
							onClick={() => {
								setToken("");
								setAdminToken("");
								setReloadRevision((value) => value + 1);
								void reload();
							}}
						>
							清除
						</button>
					</div>
				</div>
			</aside>
			<main className="main-content">
				<header className="topbar">
					<span className="breadcrumb">
						GOSLING / {tab.toUpperCase()}
					</span>
					<button
						className="button button-quiet"
						onClick={() => void reload()}
					>
						<Icon name="↻" />
						刷新
					</button>
				</header>
				<div className="content">
					{tab === "overview" && (
						<OverviewPage
							overview={overview}
							loading={loading}
							error={error}
							retry={() => void reload()}
						/>
					)}
					{tab === "integrations" && (
						<IntegrationsPage
							key={reloadRevision}
							meta={meta}
							onRun={(provider, selected) =>
								setAction({ provider, action: selected })
							}
						/>
					)}
					{tab === "commerce" && (
						<CommercePage
							products={products}
							orders={orders}
							meta={meta}
							reload={() => void reload()}
						/>
					)}
					{tab === "billing" && (
						<BillingPage
							orders={orders}
							meta={meta}
							reload={() => void reload()}
						/>
					)}
					{(tab === "notifications" || tab === "ai") && (
						<UtilityPage
							key={tab}
							tab={tab}
							meta={meta}
							onExecution={addRun}
						/>
					)}
					{tab === "supabase" && (
						<SupabasePage
							key={reloadRevision}
							meta={meta}
							onExecution={addRun}
						/>
					)}
					{tab === "files" && <FilesPage key={reloadRevision} />}
					{tab === "games" && <GamesPage />}
					{tab === "activity" && <ActivityPage runs={runs} />}
				</div>
			</main>
			{action && (
				<ActionDialog
					provider={action.provider}
					action={action.action}
					meta={meta}
					onClose={() => setAction(null)}
					onResult={addRun}
				/>
			)}
		</div>
	);
}
export default App;
