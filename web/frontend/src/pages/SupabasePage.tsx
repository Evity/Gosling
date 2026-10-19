import { useEffect, useState } from "react";
import {
	platformApi,
	type AuthSession,
	type Execution,
	type Meta,
	type Mode,
} from "../api/platform";
import { Surface } from "../components/ui";
import { ExecutionDetails } from "../components/ExecutionDetails";
const modeFrom = (value: string): Mode => (value === "live" ? "live" : "demo");

export function SupabasePage({
	meta: externalMeta,
	onExecution,
}: {
	readonly meta: Meta | null;
	readonly onExecution: (run: Execution) => void;
}) {
	const [meta, setMeta] = useState<Meta | null>(externalMeta);
	const [auth, setAuth] = useState<AuthSession | null>(null);
	const [email, setEmail] = useState("learner@example.test");
	const [password, setPassword] = useState("demo-password");
	const [mode, setMode] = useState<Mode>("demo");
	const [recordTitle, setRecordTitle] = useState("");
	const [recordBody, setRecordBody] = useState("");
	const [filePath, setFilePath] = useState("notes/demo.txt");
	const [fileText, setFileText] = useState("");
	const [error, setError] = useState<string | null>(null);
	const [result, setResult] = useState<Execution | null>(null);
	useEffect(() => {
		setMeta(externalMeta);
		void platformApi
			.authSession()
			.then(setAuth)
			.catch(() => setAuth(null));
	}, [externalMeta]);
	const runAction = async (action: string, input: Record<string, string>) => {
		setError(null);
		try {
			const execution = await platformApi.run("supabase", {
				action,
				mode,
				input,
			});
			setResult(execution);
			onExecution(execution);
		} catch (e) {
			setError(e instanceof Error ? e.message : "Supabase action 失败");
		}
	};
	const login = async (event: React.FormEvent) => {
		event.preventDefault();
		try {
			setAuth(await platformApi.authLogin({ mode, email, password }));
		} catch (e) {
			setError(e instanceof Error ? e.message : "登录失败");
		}
	};
	const logout = async () => {
		try {
			await platformApi.authLogout();
			setAuth(null);
		} catch (e) {
			setError(e instanceof Error ? e.message : "注销失败");
		}
	};
	const actions = [
		{ label: "Auth / Session", action: "profile" },
		{ label: "Database / Records", action: "list_records" },
		{ label: "Storage / Files", action: "list_files" },
	];
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">LEARNING MODULE</span>
					<h1>Supabase</h1>
					<p>
						Auth、Database、Storage 三条路径共用 provider
						action，默认 Demo。
					</p>
				</div>
			</div>
			<Surface title="Auth">
				<form className="compact-form" onSubmit={login}>
					<label className="field-label">
						模式
						<select
							value={mode}
							onChange={(e) => setMode(modeFrom(e.target.value))}
						>
							<option value="demo">Demo</option>
							<option value="live" disabled={!meta?.allow_live}>
								Live
							</option>
						</select>
					</label>
					<label className="field-label">
						Email
						<input
							value={email}
							onChange={(e) => setEmail(e.target.value)}
						/>
					</label>
					<label className="field-label">
						Password
						<input
							type="password"
							value={password}
							onChange={(e) => setPassword(e.target.value)}
						/>
					</label>
					<div className="form-actions">
						<button
							className="button button-primary"
							disabled={mode === "live" && !meta?.allow_live}
						>
							登录
						</button>
						<button
							type="button"
							className="button button-quiet"
							onClick={() => void logout()}
						>
							注销
						</button>
					</div>
				</form>
				<p className="muted">
					{auth?.authenticated
						? `已登录 ${auth.user?.email ?? "user"}`
						: "当前未登录"}
				</p>
			</Surface>
			<div className="supabase-grid">
				{actions.map((item) => (
					<Surface title={item.label} key={item.action}>
						<p className="muted">
							服务端只返回安全投影；Demo 不会保存浏览器 JWT。
						</p>
						<button
							className="button button-primary"
							onClick={() => void runAction(item.action, {})}
						>
							运行 {mode === "demo" ? "Demo" : "Live"} action
						</button>
					</Surface>
				))}
			</div>
			<Surface title="Database / Storage">
				<div className="split-grid">
					<form
						className="compact-form"
						onSubmit={(event) => {
							event.preventDefault();
							void runAction("create_record", {
								title: recordTitle,
								body: recordBody,
							});
						}}
					>
						<h3>Create record</h3>
						<label className="field-label">
							Title
							<input
								required
								value={recordTitle}
								onChange={(e) => setRecordTitle(e.target.value)}
							/>
						</label>
						<label className="field-label">
							Body
							<textarea
								required
								value={recordBody}
								onChange={(e) => setRecordBody(e.target.value)}
							/>
						</label>
						<button className="button button-primary">
							Create record
						</button>
					</form>
					<form
						className="compact-form"
						onSubmit={(event) => {
							event.preventDefault();
							void runAction("upload_text", {
								path: filePath,
								text: fileText,
							});
						}}
					>
						<h3>Upload text</h3>
						<label className="field-label">
							Path
							<input
								required
								value={filePath}
								onChange={(e) => setFilePath(e.target.value)}
							/>
						</label>
						<label className="field-label">
							Text
							<textarea
								required
								value={fileText}
								onChange={(e) => setFileText(e.target.value)}
							/>
						</label>
						<button className="button button-primary">
							Upload text
						</button>
					</form>
				</div>
			</Surface>
			{error && <p className="error-text">{error}</p>}
			{result && (
				<Surface title="最近结果" eyebrow="SUPABASE">
					<ExecutionDetails run={result} open />
				</Surface>
			)}
		</>
	);
}
