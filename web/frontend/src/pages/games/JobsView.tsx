import { useCallback, useEffect, useState } from "react";
import { gameCatalogApi } from "../../api/gameCatalogApi";
import { ModeBadge, StateMessage } from "../../components/ui";
import type { CatalogJob, CatalogMode } from "../../types/gameCatalog";

const statusLabel: Record<string, string> = { queued: "排队中", running: "同步中", succeeded: "已完成", partial: "部分完成", failed: "失败", canceled: "已取消", interrupted: "已中断" };
const sourceStatusLabel: Record<string, string> = { succeeded: "已更新", no_data: "暂无数据", not_supported: "不支持", failed: "失败" };
export function JobsView({ mode }: { readonly mode: CatalogMode }) {
	const [jobs, setJobs] = useState<readonly CatalogJob[]>([]);
	const [page, setPage] = useState(1);
	const [total, setTotal] = useState(0);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState<string | null>(null);
	const [canceling, setCanceling] = useState<string | null>(null);
	const load = useCallback(() => {
		setLoading(true); setError(null);
		void gameCatalogApi.jobs(mode, page)
			.then((result) => { setJobs(result.jobs); setTotal(result.total); })
			.catch((cause: unknown) => setError(cause instanceof Error ? cause.message : "任务加载失败"))
			.finally(() => setLoading(false));
	}, [mode, page]);
	const active = jobs.some((job) => job.status === "queued" || job.status === "running");
	useEffect(() => { load(); }, [load]);
	useEffect(() => {
		if (!active) return;
		const timer = window.setInterval(load, 2000);
		return () => window.clearInterval(timer);
	}, [active, load]);
	const cancel = async (id: string) => {
		setCanceling(id); setError(null);
		try { await gameCatalogApi.cancelJob(mode, id); await load(); }
		catch (cause: unknown) { setError(cause instanceof Error ? cause.message : "取消任务失败"); }
		finally { setCanceling(null); }
	};
	const totalPages = Math.ceil(total / 50);
	return <section className="surface">
		<div className="surface-heading"><div><span className="eyebrow">SYNC JOBS</span><h2>同步任务 <ModeBadge mode={mode} /></h2><p className="muted">运行中的任务每 2 秒刷新，来源失败会保留已有数据。</p></div><button className="button button-quiet" onClick={load}>刷新状态</button></div>
		{loading && jobs.length === 0 && <StateMessage loading />}
		{error && <StateMessage error={error} retry={load} />}
		{!loading && !error && jobs.length === 0 && <StateMessage empty="暂无同步任务" />}
		{jobs.length > 0 && <div className="job-list">{jobs.map((job) => <article className="job-row" key={job.id}>
			<div><strong>{job.id}</strong><small>{job.game_id} · {job.capabilities.join(" / ")}</small></div>
			<span className={`job-status job-${job.status}`}>{statusLabel[job.status] ?? job.status}</span>
			<div className="job-sources">{job.source_results.map((item) => <span key={`${item.provider}:${item.capability}`}>{item.provider} / {item.capability}: {sourceStatusLabel[item.status] ?? item.status}</span>)}</div>
			<small>{new Date(job.created_at).toLocaleString()}</small>
			{(job.status === "queued" || job.status === "running") && <button className="button button-quiet" disabled={canceling === job.id} onClick={() => void cancel(job.id)}>{canceling === job.id ? "取消中…" : "取消任务"}</button>}
		</article>)}</div>}
		{totalPages > 1 && <div className="form-actions"><span className="muted">共 {total} 项 · {page} / {totalPages} 页</span><button className="button button-quiet" disabled={loading || page <= 1} onClick={() => setPage((value) => value - 1)}>上一页</button><button className="button button-quiet" disabled={loading || page >= totalPages} onClick={() => setPage((value) => value + 1)}>下一页</button></div>}
	</section>;
}
