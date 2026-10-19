import type { Execution } from "../api/platform";
import { ExecutionDetails } from "../components/ExecutionDetails";
import { ModeBadge, StateMessage, Surface } from "../components/ui";

export function RunList({ runs }: { readonly runs: readonly Execution[] }) {
	const newestFirst = [...runs].sort(
		(a, b) => Date.parse(b.started_at) - Date.parse(a.started_at),
	);
	return runs.length ? (
		<div className="run-list">
			{newestFirst.map((run) => (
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
					<ExecutionDetails run={run} />
				</div>
			))}
		</div>
	) : (
		<StateMessage empty="还没有运行记录" />
	);
}
export function ActivityPage({
	runs,
}: {
	readonly runs: readonly Execution[];
}) {
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">EXECUTION LOG</span>
					<h1>Activity</h1>
					<p>每次 action 的状态、模式和结果都在这里。</p>
				</div>
			</div>
			<Surface title="运行日志">
				<RunList runs={runs} />
			</Surface>
		</>
	);
}
