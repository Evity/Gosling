import { useEffect, useState } from "react";
import { ModeBadge, StateMessage } from "../components/ui";
import { gameCatalogApi } from "../api/gameCatalogApi";
import type { CatalogGame, CatalogMode } from "../types/gameCatalog";
import { DiscoverView } from "./games/DiscoverView";
import { GameDetailView } from "./games/GameDetailView";
import { JobsView } from "./games/JobsView";
import { LibraryView } from "./games/LibraryView";

export type GamesSection = "library" | "discover" | "jobs";

function route(): { section: GamesSection; gameID: string | null } {
	const parts = window.location.hash.replace(/^#games\/?/, "").split("/");
	if (parts[0] === "discover" || parts[0] === "jobs") return { section: parts[0], gameID: null };
	if (parts[0] && parts[0] !== "library") return { section: "library", gameID: parts[0] };
	return { section: "library", gameID: null };
}

export function GamesPage() {
	const [mode, setMode] = useState<CatalogMode>("demo");
	const [location, setLocation] = useState(route);
	const [selection, setSelection] = useState<{ mode: CatalogMode; game: CatalogGame } | null>(null);
	const selected = selection?.mode === mode && selection.game.id === location.gameID ? selection.game : null;
	const [notice, setNotice] = useState<string | null>(null);
	const [error, setError] = useState<string | null>(null);
	useEffect(() => { const sync = () => setLocation(route()); window.addEventListener("hashchange", sync); return () => window.removeEventListener("hashchange", sync); }, []);
	useEffect(() => {
		setSelection(null); setError(null);
		if (!location.gameID) return;
		let active = true;
		void gameCatalogApi.game(mode, location.gameID).then((game) => { if (active) setSelection({ mode, game }); }).catch((cause: unknown) => { if (active) setError(cause instanceof Error ? cause.message : "游戏详情加载失败"); });
		return () => { active = false; };
	}, [location.gameID, mode]);
	const navigate = (target: string) => { window.location.hash = `games/${target}`; };
	const notify = (message: string) => { setNotice(message); window.setTimeout(() => setNotice(null), 3200); };
	const refreshSelected = async () => {
		if (!location.gameID) return;
		setError(null);
		try { setSelection({ mode, game: await gameCatalogApi.game(mode, location.gameID) }); }
		catch (cause: unknown) { setError(cause instanceof Error ? cause.message : "游戏详情加载失败"); }
	};
	return <div className="games-workspace">
		<div className="page-intro games-heading"><div><span className="eyebrow">GAME CATALOG</span><h1>Games</h1><p>发现、确认并维护独立的游戏数据目录。</p></div><div className="games-mode-control" aria-label="目录模式"><ModeBadge mode={mode} /><select value={mode} onChange={(event) => setMode(event.target.value as CatalogMode)} aria-label="选择目录模式"><option value="demo">演示数据</option><option value="live">Live 数据</option></select></div></div>
		<div className="games-tabs" role="navigation" aria-label="游戏目录">{(["library", "discover", "jobs"] as const).map((section) => <button key={section} className={location.section === section && !location.gameID ? "games-tab active" : "games-tab"} onClick={() => navigate(section)}>{section === "library" ? "Library" : section === "discover" ? "Discover / 导入" : "Sync jobs"}</button>)}</div>
		{notice && <div className="toast" role="status">{notice}</div>}{error && <StateMessage error={error} retry={() => void refreshSelected()} />}
		{!error && location.gameID && !selected && <StateMessage loading />}
		{!error && location.gameID && selected && <GameDetailView key={`${mode}:${selected.id}`} mode={mode} game={selected} onBack={() => navigate("library")} onUpdated={(game) => setSelection({ mode, game })} notify={notify} />}
		{!error && !location.gameID && location.section === "library" && <LibraryView key={mode} mode={mode} onOpen={(id) => navigate(id)} />}
		{!error && !location.gameID && location.section === "discover" && <DiscoverView key={mode} mode={mode} onImported={(id) => navigate(id)} notify={notify} />}
		{!error && !location.gameID && location.section === "jobs" && <JobsView key={mode} mode={mode} />}
	</div>;
}
