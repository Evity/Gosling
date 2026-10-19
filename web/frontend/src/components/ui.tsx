import { useEffect, useRef, type ReactNode } from "react";
import type { Mode } from "../api/platform";

export function Icon({ name }: { readonly name: string }) {
	const paths: Record<string, string> = {
		"+": "M12 5v14M5 12h14",
		"↻": "M20 11a8 8 0 1 0 1 5M20 5v6h-6",
		"◈": "M12 3l8 9-8 9-8-9 8-9z",
		"⌘": "M9 7a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3v10a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3V7z",
		"□": "M5 5h14v14H5z",
		"◌": "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z",
		"✦": "M12 3l1.8 6.2L20 11l-6.2 1.8L12 19l-1.8-6.2L4 11l6.2-1.8L12 3z",
		"▰": "M4 5h16v14H4z",
		"↥": "M12 16V4m0 0L7 9m5-5 5 5",
		"◉": "M12 4a8 8 0 1 0 0 16 8 8 0 0 0-0-16z",
		"≡": "M5 7h14M5 12h14M5 17h14",
		$: "M12 3v18M16 7c0-2-1.8-3-4-3S8 5 8 7s1.8 3 4 3 4 1 4 3-1.8 3-4 3-4-1-4-3",
	};
	return (
		<span className="icon" aria-hidden="true">
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="1.8"
			>
				<path
					d={paths[name] ?? paths["□"]}
					strokeLinecap="round"
					strokeLinejoin="round"
				/>
			</svg>
		</span>
	);
}
export function ModeBadge({ mode }: { readonly mode: Mode }) {
	return (
		<span className={`mode-badge mode-${mode}`}>
			{mode === "demo" ? "DEMO" : "LIVE"}
		</span>
	);
}
export function Surface({
	title,
	eyebrow,
	children,
	actions,
}: {
	readonly title: string;
	readonly eyebrow?: string;
	readonly children: ReactNode;
	readonly actions?: ReactNode;
}) {
	return (
		<section className="surface">
			<div className="surface-heading">
				<div>
					{eyebrow && <span className="eyebrow">{eyebrow}</span>}
					<h2>{title}</h2>
				</div>
				{actions}
			</div>
			{children}
		</section>
	);
}
export function StateMessage({
	loading,
	error,
	empty = "没有可显示的数据",
	retry,
}: {
	readonly loading?: boolean;
	readonly error?: string | null;
	readonly empty?: string;
	readonly retry?: () => void;
}) {
	if (loading)
		return (
			<div className="state">
				<span className="spinner" />
				加载中…
			</div>
		);
	if (error)
		return (
			<div className="state state-error">
				<p>{error}</p>
				{retry && (
					<button className="button button-quiet" onClick={retry}>
						重试
					</button>
				)}
			</div>
		);
	return <div className="state">{empty}</div>;
}

export function Dialog({
	children,
	onClose,
	label,
}: {
	readonly children: ReactNode;
	readonly onClose: () => void;
	readonly label: string;
}) {
	const dialogRef = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const previous =
			document.activeElement instanceof HTMLElement
				? document.activeElement
				: null;
		dialogRef.current?.focus();
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key === "Escape") onClose();
			if (event.key === "Tab" && dialogRef.current) {
				const focusable = Array.from(
					dialogRef.current.querySelectorAll<HTMLElement>(
						"button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href], summary, [tabindex]",
					),
				).filter((element) => element.tabIndex >= 0 && element.getClientRects().length > 0);
				const first = focusable[0];
				const last = focusable[focusable.length - 1];
				const active = document.activeElement;
				const outside = active === dialogRef.current || !dialogRef.current.contains(active);
				if (!first) {
					event.preventDefault();
					dialogRef.current.focus();
				} else if (event.shiftKey && (active === first || outside)) {
					event.preventDefault();
					last?.focus();
				} else if (!event.shiftKey && (active === last || outside)) {
					event.preventDefault();
					first?.focus();
				}
			}
		};
		document.addEventListener("keydown", onKeyDown);
		return () => {
			document.removeEventListener("keydown", onKeyDown);
			previous?.focus();
		};
	}, [onClose]);
	return (
		<div
			className="modal-overlay"
			role="presentation"
			onMouseDown={(event) => {
				if (event.target === event.currentTarget) onClose();
			}}
		>
			<div
				className="modal"
				ref={dialogRef}
				role="dialog"
				aria-modal="true"
				aria-label={label}
				tabIndex={-1}
			>
				{children}
			</div>
		</div>
	);
}
