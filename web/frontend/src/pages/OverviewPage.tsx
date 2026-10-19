import type { Execution, Overview } from "../api/platform";
const money = (minor: number, currency = "USD"): string =>
	`${currency} ${(minor / 100).toFixed(2)}`;
import { ModeBadge, StateMessage, Surface } from "../components/ui";

export function RunList({ runs }: { readonly runs: readonly Execution[] }) {
	const recent = [...runs].sort((a, b) => Date.parse(b.started_at) - Date.parse(a.started_at));
	return runs.length ? (
		<div className="run-list">
			{recent.slice(0, 8).map((run) => (
				<div className="run-row" key={run.id}>
					<span className={`run-status status-${run.status}`} />
					<div>
						<strong>{run.summary || run.action}</strong>
						<small>
							{run.provider} ·{" "}
							{new Date(run.started_at).toLocaleString("zh-CN")}
						</small>
					</div>
					<ModeBadge mode={run.mode} />
				</div>
			))}
		</div>
	) : (
		<StateMessage empty="还没有运行记录" />
	);
}
export function OverviewPage({
	overview,
	loading,
	error,
	retry,
}: {
	readonly overview: Overview | null;
	readonly loading: boolean;
	readonly error: string | null;
	readonly retry: () => void;
}) {
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">WORKSPACE OVERVIEW</span>
					<h1>Good morning, builder.</h1>
					<p>
						这是你的 Gosling
						学习工作台，所有运行结果都带有来源和模式。
					</p>
				</div>
				<span className="date-stamp">
					{new Date().toLocaleDateString("zh-CN", {
						month: "short",
						day: "numeric",
						weekday: "short",
					})}
				</span>
			</div>
			{loading || error ? (
				<StateMessage loading={loading} error={error} retry={retry} />
			) : (
				overview && (
					<>
						<div className="metric-grid">
							{[
								["Products", overview.product_count],
								["Orders", overview.order_count],
								["Runs", overview.run_count],
								["Providers", overview.provider_count],
							].map(([label, value]) => (
								<div className="metric" key={String(label)}>
									<span>{label}</span>
									<strong>{value}</strong>
									<small>来自当前工作区</small>
								</div>
							))}
						</div>
						<div className="overview-grid">
							<Surface title="最近运行" eyebrow="ACTIVITY">
								<RunList runs={overview.recent_runs} />
							</Surface>
							<Surface title="Revenue" eyebrow="COMMERCE">
								<div className="revenue-list">
									{overview.revenue.length ? (
										overview.revenue.map((item) => (
											<div
												className="revenue-row"
												key={`${item.currency}-${item.mode}`}
											>
												<ModeBadge mode={item.mode} />
												<span>{item.currency}</span>
												<strong>
													{money(
														item.amount_minor,
														item.currency,
													)}
												</strong>
											</div>
										))
									) : (
										<StateMessage empty="还没有收入记录" />
									)}
								</div>
							</Surface>
						</div>
					</>
				)
			)}
		</>
	);
}
