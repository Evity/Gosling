export type Tab =
	| "overview"
	| "integrations"
	| "commerce"
	| "billing"
	| "notifications"
	| "ai"
	| "supabase"
	| "files"
	| "games"
	| "activity";
export const tabs: readonly { id: Tab; label: string; icon: string }[] = [
	{ id: "overview", label: "Overview", icon: "◈" },
	{ id: "integrations", label: "Integrations", icon: "⌘" },
	{ id: "commerce", label: "Commerce / Orders", icon: "□" },
	{ id: "billing", label: "Billing", icon: "$" },
	{ id: "notifications", label: "Notifications", icon: "◌" },
	{ id: "ai", label: "AI", icon: "✦" },
	{ id: "supabase", label: "Supabase", icon: "▰" },
	{ id: "files", label: "Files", icon: "↥" },
	{ id: "games", label: "Games", icon: "◉" },
	{ id: "activity", label: "Activity", icon: "≡" },
];
export const tabFromHash = (): Tab => {
	const value = window.location.hash.replace(/^#/, "");
	if (value === "games" || value.startsWith("games/")) return "games";
	const valid = (candidate: string): candidate is Tab =>
		tabs.some((item) => item.id === candidate);
	return value === "orders" ? "billing" : valid(value) ? value : "overview";
};
