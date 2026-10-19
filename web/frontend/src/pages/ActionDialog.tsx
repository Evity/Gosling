import { useState, type FormEvent } from "react";
import {
	platformApi,
	PlatformError,
	type Action,
	type Execution,
	type Meta,
	type Mode,
	type Provider,
} from "../api/platform";
import { ExecutionDetails } from "../components/ExecutionDetails";
import { Dialog } from "../components/ui";

const modeFrom = (value: string): Mode => (value === "live" ? "live" : "demo");

export function ActionDialog({
	provider,
	action,
	meta,
	onClose,
	onResult,
}: {
	readonly provider: Provider;
	readonly action: Action;
	readonly meta: Meta | null;
	readonly onClose: () => void;
	readonly onResult: (result: Execution) => void;
}) {
	const [mode, setMode] = useState<Mode>("demo");
	const [input, setInput] = useState<Record<string, string>>({});
	const [result, setResult] = useState<Execution | null>(null);
	const [busy, setBusy] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const submit = async (event: FormEvent) => {
		event.preventDefault();
		setBusy(true);
		setError(null);
		try {
			const next = await platformApi.run(provider.id, {
				action: action.id,
				mode,
				input,
			});
			setResult(next);
			onResult(next);
		} catch (e) {
			setError(e instanceof PlatformError ? e.message : "执行失败");
		} finally {
			setBusy(false);
		}
	};
	return (
		<Dialog onClose={onClose} label={`${provider.name} ${action.label}`}>
			<form onSubmit={submit}>
				<div className="surface-heading">
					<div>
						<span className="eyebrow">{provider.name}</span>
						<h2>{action.label}</h2>
					</div>
					<button
						type="button"
						className="icon-button"
						aria-label="关闭"
						onClick={onClose}
					>
						×
					</button>
				</div>
				<p className="muted copy">{action.description}</p>
				<label className="field-label">
					运行模式
					<select
						value={mode}
						onChange={(e) => setMode(modeFrom(e.target.value))}
					>
						<option value="demo">Demo，安全演示</option>
						<option value="live" disabled={!meta?.allow_live}>
							Live，真实请求
						</option>
					</select>
				</label>
				{action.fields.map((field) => (
					<label className="field-label" key={field.key}>
						{field.label}
						{field.secret && (
							<span className="secret-note">
								（后端环境变量，不填写凭据）
							</span>
						)}
						<input
							value={input[field.key] ?? field.default}
							required={field.required}
							placeholder={field.placeholder}
							type={field.secret ? "password" : "text"}
							onChange={(e) =>
								setInput({
									...input,
									[field.key]: e.target.value,
								})
							}
						/>
					</label>
				))}
				{!meta?.allow_live && (
					<p className="notice">
						Live 当前由服务端关闭；请使用 Demo
						或配置服务端环境变量。
					</p>
				)}
				{error && <p className="error-text">{error}</p>}
				{result && <ExecutionDetails run={result} open />}
				<div className="form-actions">
					<button
						type="button"
						className="button button-quiet"
						onClick={onClose}
					>
						关闭
					</button>
					<button
						className="button button-primary"
						disabled={
							busy || (mode === "live" && !meta?.allow_live)
						}
					>
						{busy ? "执行中…" : result ? "再次运行" : "运行 action"}
					</button>
				</div>
			</form>
		</Dialog>
	);
}
