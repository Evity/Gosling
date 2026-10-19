import { useState } from "react";
import {
	platformApi,
	type Execution,
	type Meta,
	type Mode,
} from "../api/platform";
import { ModeBadge, Surface } from "../components/ui";
const modeFrom = (value: string): Mode => (value === "live" ? "live" : "demo");

export function NotificationPage({
	tab,
	meta,
	onExecution,
}: {
	readonly tab: "ai" | "notifications";
	readonly meta: Meta | null;
	readonly onExecution: (run: Execution) => void;
}) {
	const [mode, setMode] = useState<Mode>("demo");
	const [text, setText] = useState("");
	const [to, setTo] = useState("");
	const [provider, setProvider] = useState<"resend" | "slack" | "discord">(
		"resend",
	);
	const [result, setResult] = useState<Execution | null>(null);
	const [busy, setBusy] = useState(false);
	const isAI = tab === "ai";
	const submit = async (e: React.FormEvent) => {
		e.preventDefault();
		setBusy(true);
		try {
			const run = isAI
				? await platformApi.summarize({
						provider: "openai",
						mode,
						text,
					})
				: await platformApi.notify({
						provider,
						mode,
						to,
						subject: "Gosling demo notification",
						body: text,
					});
			setResult(run);
			onExecution(run);
		} catch (error) {
			setResult({
				id: "error",
				provider: isAI ? "openai" : provider,
				action: isAI ? "summarize" : "send",
				mode,
				status: "failed",
				started_at: new Date().toISOString(),
				duration_ms: 0,
				summary: error instanceof Error ? error.message : "操作失败",
				items: [],
				text: "",
				error: "request failed",
			});
		} finally {
			setBusy(false);
		}
	};
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">
						{isAI ? "AI LAB" : "MESSAGING LAB"}
					</span>
					<h1>{isAI ? "AI" : "Notifications"}</h1>
					<p>
						{isAI
							? "用 Demo 结果理解摘要调用的边界。"
							: "发送一条带有明确运行模式的通知。"}
					</p>
				</div>
			</div>
			<Surface title={isAI ? "Summarize text" : "Send notification"}>
				<form className="compact-form utility-form" onSubmit={submit}>
					<label className="field-label">
						模式
						<select
							value={mode}
							onChange={(e) => setMode(modeFrom(e.target.value))}
						>
							<option value="demo">Demo</option>
							<option value="live">Live</option>
						</select>
					</label>
					{!isAI && (
						<label className="field-label">
							Provider
							<select
								value={provider}
								onChange={(e) => {
									const value = e.target.value;
									if (
										value === "slack" ||
										value === "discord" ||
										value === "resend"
									)
										setProvider(value);
								}}
							>
								<option value="resend">Resend</option>
								<option value="discord">Discord</option>
								<option value="slack">Slack</option>
							</select>
						</label>
					)}
					{!isAI && provider === "resend" && (
						<label className="field-label">
							收件人
							<input
								required
								value={to}
								onChange={(e) => setTo(e.target.value)}
								placeholder="you@example.com"
							/>
						</label>
					)}
					<label className="field-label">
						{isAI ? "文本" : "消息正文"}
						<textarea
							required
							rows={7}
							value={text}
							onChange={(e) => setText(e.target.value)}
							placeholder={isAI ? "粘贴一段文本…" : "写一条消息…"}
						/>
					</label>
					<button
						className="button button-primary"
						disabled={
							busy || (mode === "live" && !meta?.allow_live)
						}
					>
						{busy
							? "运行中…"
							: isAI
								? "生成摘要"
								: `发送 ${mode === "demo" ? "Demo" : "Live"} 通知`}
					</button>
				</form>
				{result && (
					<div className="result">
						<div>
							<ModeBadge mode={result.mode} />
							<strong>{result.status}</strong>
						</div>
						<p>{result.text || result.summary}</p>
					</div>
				)}
			</Surface>
		</>
	);
}
