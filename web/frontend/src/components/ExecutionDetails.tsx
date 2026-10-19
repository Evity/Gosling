import type { Execution } from "../api/platform";
import { ModeBadge } from "./ui";

const safeURL = (value: string): string | null => {
	if (!value) return null;
	try {
		const url = new URL(value, window.location.origin);
		if (value.startsWith("/") && url.origin !== window.location.origin) return null;
		return url.protocol === "http:" || url.protocol === "https:"
			? url.toString()
			: null;
	} catch {
		return null;
	}
};

export function ExecutionDetails({
	run,
	open = false,
}: {
	readonly run: Execution;
	readonly open?: boolean;
}) {
	return (
		<details className="execution-details" open={open}>
			<summary>查看结果</summary>
			<div className="execution-result">
				<div className="execution-meta">
					<ModeBadge mode={run.mode} />
					<span>{run.status}</span>
					<span>{run.duration_ms} ms</span>
				</div>
				{run.summary && <p>{run.summary}</p>}
				{run.error && <p className="error-text">{run.error}</p>}
				{run.text && <p className="execution-text">{run.text}</p>}
				{run.items.length > 0 && (
					<ul className="execution-items">
						{run.items.map((item) => {
							const href = safeURL(item.url);
							return (
								<li key={item.id}>
									{href ? (
										<a
											href={href}
											target="_blank"
											rel="noopener noreferrer"
										>
											{item.title || item.id}
										</a>
									) : (
										<strong>{item.title || item.id}</strong>
									)}
									{item.subtitle && (
										<small>{item.subtitle}</small>
									)}
								</li>
							);
						})}
					</ul>
				)}
			</div>
		</details>
	);
}
