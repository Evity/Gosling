import { useEffect, useRef, useState } from "react";
import { gameCatalogApi } from "../../api/gameCatalogApi";
import { Dialog, ModeBadge, StateMessage } from "../../components/ui";
import type { CatalogGame, CatalogLink, CatalogMode } from "../../types/gameCatalog";
import { SourceLinkDialog } from "./SourceLinkDialog";

const money = (minor: number, currency: string) =>
	new Intl.NumberFormat("zh-CN", { style: "currency", currency }).format(minor / 100);

export function GameDetailView({ mode, game, onBack, onUpdated, notify }: {
	readonly mode: CatalogMode;
	readonly game: CatalogGame;
	readonly onBack: () => void;
	readonly onUpdated: (game: CatalogGame) => void;
	readonly notify: (message: string) => void;
}) {
	const [editing, setEditing] = useState(false);
	const [linkToEdit, setLinkToEdit] = useState<CatalogLink | null>(null);
	const [addProvider, setAddProvider] = useState<string | null>(null);
	const [name, setName] = useState(game.name);
	const [description, setDescription] = useState(game.description ?? "");
	const [country, setCountry] = useState("US");
	const [currency, setCurrency] = useState("USD");
	const [saving, setSaving] = useState(false);
	const [syncing, setSyncing] = useState(false);
	const mounted = useRef(true);
	const syncGeneration = useRef(0);
	const manualFields = Object.keys(game.manual_overrides ?? {});
	const ratings = game.ratings ?? [];
	const offers = (game.offers ?? []).filter((offer) => offer.country === country && offer.currency === currency);
	const players = game.players ?? [];
	const news = game.news ?? [];
	const sourceStates = game.source_states ?? [];
	useEffect(() => {
		mounted.current = true;
		return () => { mounted.current = false; syncGeneration.current += 1; };
	}, []);

	const openEditor = () => {
		setName(game.name);
		setDescription(game.description ?? "");
		setEditing(true);
	};
	const save = async () => {
		setSaving(true);
		try {
			onUpdated(await gameCatalogApi.updateFields(mode, game, { name, description }));
			setEditing(false);
			notify("游戏资料已更新");
		} catch (cause: unknown) {
			notify(cause instanceof Error ? cause.message : "更新失败");
		} finally {
			setSaving(false);
		}
	};
	const restoreSource = async () => {
		setSaving(true);
		try {
			onUpdated(await gameCatalogApi.updateFields(mode, game, { clear_overrides: manualFields }));
			notify("已恢复当前来源资料");
		} catch (cause: unknown) {
			notify(cause instanceof Error ? cause.message : "恢复来源资料失败");
		} finally {
			setSaving(false);
		}
	};
	const sync = async () => {
		setSyncing(true);
		const generation = syncGeneration.current + 1;
		syncGeneration.current = generation;
		try {
			const job = await gameCatalogApi.createSyncJob(mode, game.id);
			if (!mounted.current || syncGeneration.current !== generation) return;
			notify(`同步任务已${job.status === "queued" ? "排队" : "启动"}`);
			let current = job;
			while (mounted.current && (current.status === "queued" || current.status === "running")) {
				await new Promise<void>((resolve) => window.setTimeout(resolve, 1500));
				if (!mounted.current || syncGeneration.current !== generation) return;
				current = await gameCatalogApi.job(mode, job.id);
			}
			if (!mounted.current || syncGeneration.current !== generation) return;
			onUpdated(await gameCatalogApi.game(mode, game.id));
			if (!mounted.current || syncGeneration.current !== generation) return;
			notify(current.status === "succeeded" ? "来源资料已刷新" : `同步结束：${current.status}`);
		} catch (cause: unknown) {
			if (mounted.current && syncGeneration.current === generation) notify(cause instanceof Error ? cause.message : "同步任务创建失败");
		} finally {
			if (mounted.current) setSyncing(false);
		}
	};

	return <section className="surface">
		<div className="detail-toolbar">
			<button className="button button-quiet" onClick={onBack}>← 返回 Library</button>
			<span className="source-pill">{mode === "demo" ? "Demo data" : "Live source"}</span>
			<ModeBadge mode={mode} />
		</div>
		<div className="detail-hero">
			<div className="detail-cover">{game.cover_url ? <img src={game.cover_url} alt={`${game.name} 封面`} /> : <span>{game.name.slice(0, 1)}</span>}</div>
			<div>
				<span className="eyebrow">GAME DETAIL</span><h2>{game.name}</h2>
				<p className="muted">{game.developer || "开发商未知"} · {game.release_date ? new Date(game.release_date).toLocaleDateString() : "发行日期未知"} · {game.platforms?.join(" / ") || "平台未知"}</p>
				{game.description && <p>{game.description}</p>}
				<div className="tag-row">{game.genres?.map((genre) => <span className="tag" key={genre}>{genre}</span>)}</div>
				<div className="detail-actions">
					<button className="button button-primary" disabled={syncing} onClick={() => void sync()}>{syncing ? "同步中…" : "同步来源"}</button>
					<button className="button" onClick={openEditor}>编辑资料</button>
					{manualFields.length > 0 && <button className="button button-quiet" disabled={saving} onClick={() => void restoreSource()}>恢复来源资料</button>}
				</div>
			</div>
		</div>
		<div className="detail-grid">
			<section><h3>Ratings</h3>{ratings.length === 0 ? <StateMessage empty="暂无评分" /> : <div className="rating-grid">{ratings.map((rating) => <article className="rating-card" key={`${rating.provider}:${rating.metric}:${rating.platform ?? ""}`}>
				<span>{rating.provider}</span><strong>{rating.value === null ? "—" : Number.isInteger(rating.value) ? rating.value : rating.value.toFixed(2)}</strong>
				<small>{rating.metric} / {rating.scale_max} · {rating.platform ?? "全平台"} · {rating.sample_count ?? "样本未知"} samples</small>
				{(rating.positive_count !== undefined || rating.negative_count !== undefined) && <small>正面 {rating.positive_count ?? "—"} · 负面 {rating.negative_count ?? "—"}</small>}
				{rating.source_url && <a href={rating.source_url} target="_blank" rel="noreferrer">查看来源</a>}
				<em>{mode === "demo" ? "Demo data" : `更新于 ${new Date(rating.fetched_at).toLocaleDateString()}`}</em>
			</article>)}</div>}</section>
			<section>
				<div className="section-title"><h3>Offers</h3><div className="offer-filters">
					<select value={country} onChange={(event) => setCountry(event.target.value)} aria-label="筛选地区"><option value="US">US</option><option value="GB">GB</option><option value="CN">CN</option></select>
					<select value={currency} onChange={(event) => setCurrency(event.target.value)} aria-label="筛选货币"><option value="USD">USD</option><option value="GBP">GBP</option><option value="CNY">CNY</option></select>
				</div></div>
				{offers.length === 0 ? <StateMessage empty="该地区暂无报价" /> : <div className="offer-list">{offers.map((offer) => <div className="offer-row" key={`${offer.offer_id}:${offer.fetched_at}`}>
					<div><strong>{offer.shop}</strong><small>{offer.edition || "标准版"} · {offer.platform || "平台未知"}</small></div>
					<strong>{money(offer.amount_minor, offer.currency)}</strong><span className="source-pill">{offer.scope_confirmed ? "已确认范围" : "范围待确认"}</span>
				</div>)}</div>}
			</section>
		</div>
		<section className="detail-grid detail-support-grid"><section><h3>Players</h3>{players.length === 0 ? <StateMessage empty="暂无玩家数据" /> : <div className="metric-grid compact-metrics">{players.map((sample) => <article className="metric" key={`${sample.provider}:${sample.app_id}:${sample.sampled_at}`}><span>{sample.provider} · {sample.app_id}</span><strong>{sample.player_count.toLocaleString()}</strong><small>当前玩家 · {new Date(sample.sampled_at).toLocaleString()}</small></article>)}</div>}</section><section><h3>News</h3>{news.length === 0 ? <StateMessage empty="暂无新闻" /> : <div className="news-list">{news.slice(0, 5).map((item) => <a className="news-row" href={item.url} target="_blank" rel="noreferrer" key={`${item.provider}:${item.id}`}><strong>{item.title}</strong><small>{item.provider} · {new Date(item.published_at).toLocaleDateString()}</small></a>)}</div>}</section></section>
		<section className="source-section">
			<div className="section-title"><h3>Source provenance</h3><span className="muted">revision {game.revision}</span></div>
			{sourceStates.length > 0 && <div className="source-state-grid">{sourceStates.map((state) => <div className="source-state" key={`${state.provider}:${state.capability}`}><strong>{state.provider} / {state.capability}</strong><span>{state.status}</span>{state.last_data_at && <small>数据：{new Date(state.last_data_at).toLocaleString()}</small>}{state.last_error_code && <small className="error-text">错误：{state.last_error_code}</small>}</div>)}</div>}
			{game.links.map((link) => <div className="source-link-row" key={link.id}>
				<div><strong>{link.provider}</strong><small>{link.external_id} · {link.status} · 映射版本 {link.link_revision}</small></div>
				<button className="button button-quiet" onClick={() => setLinkToEdit(link)}>更换链接</button>
			</div>)}
			{mode === "live" && (game.links.some((link) => link.provider === "steam") ? <button className="button button-quiet" onClick={() => setLinkToEdit(game.links.find((link) => link.provider === "steam") ?? null)}>更换 Steam 来源</button> : <button className="button button-quiet" onClick={() => setAddProvider("steam")}>+ 添加 Steam 来源</button>)}
		</section>
		{editing && <Dialog onClose={() => setEditing(false)} label="编辑游戏资料">
			<h2>编辑资料</h2>
			<label className="field-label"><span>名称</span><input value={name} onChange={(event) => setName(event.target.value)} /></label>
			<label className="field-label"><span>描述</span><textarea rows={4} value={description} onChange={(event) => setDescription(event.target.value)} /></label>
			<div className="form-actions"><button className="button button-quiet" onClick={() => setEditing(false)}>取消</button><button className="button button-primary" disabled={saving || !name.trim()} onClick={() => void save()}>{saving ? "保存中…" : "保存"}</button></div>
		</Dialog>}
		{(linkToEdit || addProvider) && <SourceLinkDialog mode={mode} gameID={game.id} gameName={game.name} link={linkToEdit} provider={addProvider ?? linkToEdit?.provider ?? "steam"} suggestedSources={game.suggested_sources} onClose={() => { setLinkToEdit(null); setAddProvider(null); }} onUpdated={onUpdated} notify={notify} />}
	</section>;
}
