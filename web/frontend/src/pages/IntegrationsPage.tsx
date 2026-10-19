import { useCallback, useEffect, useMemo, useState } from "react";
import {
	platformApi,
	PlatformError,
	type Action,
	type Meta,
	type Provider,
} from "../api/platform";
import { StateMessage, Surface } from "../components/ui";
export { ActionDialog } from "./ActionDialog";

export function IntegrationsPage({
	meta,
	onRun,
}: {
	readonly meta: Meta | null;
	readonly onRun: (provider: Provider, action: Action) => void;
}) {
	const [providers, setProviders] = useState<Provider[]>([]);
	const [query, setQuery] = useState("");
	const [error, setError] = useState<string | null>(null);
	const [loading, setLoading] = useState(true);
	const load = useCallback(async () => {
		setLoading(true);
		try {
			setProviders(await platformApi.providers());
			setError(null);
		} catch (e) {
			setError(e instanceof PlatformError ? e.message : "连接器加载失败");
		} finally {
			setLoading(false);
		}
	}, []);
	useEffect(() => {
		void load();
	}, [load]);
	const filtered = useMemo(
		() =>
			providers.filter((p) =>
				`${p.name} ${p.category} ${p.description}`
					.toLowerCase()
					.includes(query.toLowerCase()),
			),
		[providers, query],
	);
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">CONNECTOR CATALOG</span>
					<h1>Integrations</h1>
					<p>
						用 action
						练习调用外部服务。凭据只在后端，通过环境变量配置。
					</p>
				</div>
				<div className="status-line">
					<span className="status-dot" />
					{meta?.allow_live ? "Live enabled" : "Demo workspace"}
				</div>
			</div>
			<Surface
				title="连接器目录"
				actions={
					<input
						className="filter-input"
						aria-label="筛选连接器"
						value={query}
						onChange={(e) => setQuery(e.target.value)}
						placeholder="筛选连接器…"
					/>
				}
			>
				{loading || error ? (
					<StateMessage
						loading={loading}
						error={error}
						retry={() => void load()}
					/>
				) : (
					<div className="provider-grid">
						{filtered.map((provider) => (
							<article
								className="provider-card"
								key={provider.id}
							>
								<div className="provider-top">
									<span className="provider-mark">
										{provider.name.slice(0, 1)}
									</span>
									<div>
										<h3>{provider.name}</h3>
										<span className="mono">
											{provider.category}
										</span>
									</div>
									<span
										className={`config config-${provider.configuration}`}
									>
										{provider.configuration.replace(
											"_",
											" ",
										)}
									</span>
								</div>
								<p>{provider.description}</p>
								{provider.missing_env.length > 0 && (
									<small className="missing">
										需要配置：
										{provider.missing_env.join(", ")}
									</small>
								)}
								<div className="provider-actions">
									{provider.actions
										.slice(0, 3)
										.map((selected) => (
											<button
												className="button button-quiet"
												key={selected.id}
												onClick={() =>
													onRun(provider, selected)
												}
											>
												{selected.label}
											</button>
										))}
								</div>
							</article>
						))}
					</div>
				)}
			</Surface>
		</>
	);
}
