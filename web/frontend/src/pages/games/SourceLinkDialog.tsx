import { useState } from "react";
import { gameCatalogApi } from "../../api/gameCatalogApi";
import { Dialog, StateMessage } from "../../components/ui";
import type { CatalogCandidate, CatalogGame, CatalogLink, CatalogMode } from "../../types/gameCatalog";

function editionLabel(candidate: CatalogCandidate): string {
	return candidate.edition ?? (candidate.content_kind === "unknown" ? "版本未确认" : "标准版");
}

export function SourceLinkDialog({ mode, gameID, gameName, link, provider, suggestedSources, onClose, onUpdated, notify }: {
	readonly mode: CatalogMode;
	readonly gameID: string;
	readonly gameName: string;
	readonly link: CatalogLink | null;
	readonly provider: string;
	readonly suggestedSources?: readonly { readonly provider: string; readonly external_id: string }[];
	readonly onClose: () => void;
	readonly onUpdated: (game: CatalogGame) => void;
	readonly notify: (message: string) => void;
}) {
	const suggestion = suggestedSources?.find((item) => item.provider === provider);
	const [query, setQuery] = useState(link?.external_id ?? suggestion?.external_id ?? (provider === "steam" ? "" : gameName));
	const [candidates, setCandidates] = useState<readonly CatalogCandidate[]>([]);
	const [selected, setSelected] = useState<CatalogCandidate | null>(null);
	const [loading, setLoading] = useState(false);
	const [saving, setSaving] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const search = async () => {
		if (!query.trim()) return;
		setLoading(true); setError(null);
		try {
			setCandidates((await gameCatalogApi.search(mode, query.trim(), provider)).candidates);
		} catch (cause: unknown) {
			setError(cause instanceof Error ? cause.message : "来源搜索失败");
		} finally {
			setLoading(false);
		}
	};
	const confirm = async () => {
		if (!selected) return;
		setSaving(true); setError(null);
		try {
			onUpdated(await gameCatalogApi.updateLink(mode, gameID, selected, link?.link_revision ?? 0));
			onClose();
			notify("来源映射已更新；同步后可查看支持的数据");
		} catch (cause: unknown) {
			setError(cause instanceof Error ? cause.message : "来源映射更新失败");
		} finally {
			setSaving(false);
		}
	};
	return <Dialog onClose={onClose} label={link ? "更换来源链接" : "添加来源链接"}>
		<h2>{selected ? (link ? "确认更换来源链接" : "确认添加来源链接") : (link ? "搜索替换来源" : `添加 ${provider} 来源`)}</h2>
		<p className="muted">{link ? `当前映射：${link.provider} / ${link.external_id}` : "建议值只用于初始查询，必须搜索、选择并确认后才会保存。"}</p>
		{error && <StateMessage error={error} />}
		{selected ? <>
			<div className="candidate-confirm"><strong>{selected.name}</strong><span>{selected.provider} / {selected.external_id}</span><span>{editionLabel(selected)} · {selected.platforms?.join(" / ") || "平台未知"}</span></div>
			{link && <p className="muted">确认后旧映射的评分和报价将停止展示，历史记录仍会保留。</p>}
			<div className="form-actions"><button className="button button-quiet" disabled={saving} onClick={() => setSelected(null)}>返回候选</button><button className="button button-primary" disabled={saving} onClick={() => void confirm()}>{saving ? "保存中…" : link ? "确认更换" : "确认添加"}</button></div>
		</> : <>
			<form className="discover-search" onSubmit={(event) => { event.preventDefault(); void search(); }}>
				<label className="field-label"><span>{provider === "steam" ? "Steam 数字 AppID" : "候选名称"}</span><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder={provider === "steam" ? "例如 730" : "游戏名称"} inputMode={provider === "steam" ? "numeric" : "text"} /></label>
				<button className="button button-primary" disabled={loading || !query.trim()}>{loading ? "搜索中…" : "搜索候选"}</button>
			</form>
			{loading ? <StateMessage loading /> : <div className="candidate-list">{candidates.map((candidate) => <article className="candidate-card" key={`${candidate.provider}:${candidate.external_id}`}>
				<div><h3>{candidate.name}</h3><small>{candidate.external_id} · {editionLabel(candidate)}</small></div>
				<button className="button" disabled={candidate.external_id === link?.external_id} onClick={() => setSelected(candidate)}>{candidate.external_id === link?.external_id ? "当前映射" : "选择候选"}</button>
			</article>)}</div>}
			<div className="form-actions"><button className="button button-quiet" onClick={onClose}>取消</button></div>
		</>}
	</Dialog>;
}
