import { useEffect, useState } from "react";
import { gameCatalogApi } from "../../api/gameCatalogApi";
import { ModeBadge, StateMessage } from "../../components/ui";
import type { CatalogGame, CatalogMode } from "../../types/gameCatalog";

export function LibraryView({ mode, onOpen }: { readonly mode: CatalogMode; readonly onOpen: (id: string) => void }) {
	const [games, setGames] = useState<readonly CatalogGame[]>([]);
	const [query, setQuery] = useState("");
	const [page, setPage] = useState(1);
	const [totalPages, setTotalPages] = useState(0);
	const [total, setTotal] = useState(0);
	const [reload, setReload] = useState(0);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState<string | null>(null);
	useEffect(() => {
		let active = true; setLoading(true); setError(null);
		void gameCatalogApi.list(mode, query, page).then((result) => { if (active) { setGames(result.games); setTotal(result.total); setTotalPages(result.total_pages); } }).catch((cause: unknown) => { if (active) setError(cause instanceof Error ? cause.message : "目录加载失败"); }).finally(() => { if (active) setLoading(false); });
		return () => { active = false; };
	}, [mode, query, page, reload]);
	return <section className="surface"><div className="surface-heading"><div><span className="eyebrow">{mode === "demo" ? "DEMO LIBRARY" : "LIVE LIBRARY"}</span><h2>Library <ModeBadge mode={mode} /></h2></div><form className="inline-search" onSubmit={(event) => { event.preventDefault(); setQuery((event.currentTarget.elements.namedItem("query") as HTMLInputElement).value.trim()); setPage(1); }}><input name="query" aria-label="搜索已导入游戏" placeholder="搜索游戏…" defaultValue={query} /><button className="button button-quiet">搜索</button></form></div>
		{loading && <StateMessage loading />}{!loading && error && <StateMessage error={error} retry={() => setReload((value) => value + 1)} />}{!loading && !error && games.length === 0 && <StateMessage empty={query ? "没有匹配的游戏" : "目录为空，请从 Discover 导入游戏"} />}
		{!loading && !error && games.length > 0 && <div className="catalog-grid">{games.map((game) => <button className="catalog-card" key={game.id} onClick={() => onOpen(game.id)}><div className="catalog-cover">{game.cover_url ? <img src={game.cover_url} alt="" /> : <span>{game.name.slice(0, 1)}</span>}</div><div className="catalog-card-body"><div className="catalog-card-top"><strong>{game.name}</strong><span className="source-pill">{mode === "demo" ? "Demo data" : "Live"}</span></div><p>{game.developer ?? "来源未提供开发商"} · {game.release_date ?? "发行日期未知"}</p><div className="tag-row">{game.platforms?.slice(0, 3).map((item) => <span className="tag" key={item}>{item}</span>)}</div></div></button>)}</div>}
		{!loading && !error && totalPages > 1 && <div className="form-actions"><span className="muted">共 {total} 项 · {page} / {totalPages} 页</span><button className="button button-quiet" disabled={page <= 1} onClick={() => setPage((value) => value - 1)}>上一页</button><button className="button button-quiet" disabled={page >= totalPages} onClick={() => setPage((value) => value + 1)}>下一页</button></div>}
		{!loading && !error && <p className="catalog-footnote">{mode === "demo" ? "演示目录与来源值均标记为 Demo data。" : "Live 目录仅显示已验证的 Live 来源数据。"}</p>}
	</section>;
}
