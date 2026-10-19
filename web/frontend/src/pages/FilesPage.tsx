import { useCallback, useEffect, useState } from "react";
import { downloadFile, platformApi, type FileMeta } from "../api/platform";
import { Icon, StateMessage, Surface } from "../components/ui";

export function FilesPage() {
	const [files, setFiles] = useState<FileMeta[]>([]);
	const [loading, setLoading] = useState(true);
	const [message, setMessage] = useState("");
	const load = useCallback(async () => {
		try {
			setFiles(await platformApi.files());
		} catch (e) {
			setMessage(e instanceof Error ? e.message : "文件加载失败");
		} finally {
			setLoading(false);
		}
	}, []);
	useEffect(() => {
		void load();
	}, [load]);
	const upload = async (event: React.ChangeEvent<HTMLInputElement>) => {
		const file = event.target.files?.[0];
		if (!file) return;
		if (file.size > 8 * 1024 * 1024) {
			setMessage("文件不能超过 8 MiB");
			return;
		}
		try {
			await platformApi.upload(file);
			setMessage("上传完成");
			void load();
		} catch (e) {
			setMessage(e instanceof Error ? e.message : "上传失败");
		}
	};
	const download = async (file: FileMeta) => {
		try {
			const blob = await downloadFile(file.id);
			const link = document.createElement("a");
			link.href = URL.createObjectURL(blob);
			link.download = file.name;
			link.click();
			URL.revokeObjectURL(link.href);
		} catch (e) {
			setMessage(e instanceof Error ? e.message : "下载失败");
		}
	};
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">LOCAL FILES</span>
					<h1>Files</h1>
					<p>上传上限 8 MiB，下载通过带认证的 API 请求。</p>
				</div>
				<label className="button button-primary file-upload">
					上传文件
					<input type="file" aria-label="上传文件" onChange={upload} />
				</label>
			</div>
			<Surface title="文件列表">
				{message && <p className="notice">{message}</p>}
				{loading ? (
					<StateMessage loading />
				) : files.length ? (
					<div className="file-list">
						{files.map((file) => (
							<div className="file-row" key={file.id}>
								<Icon name="↥" />
								<div>
									<strong>{file.name}</strong>
									<small>
										{Math.ceil(file.size / 1024)} KB ·{" "}
										{new Date(
											file.created_at,
										).toLocaleString("zh-CN")}
									</small>
								</div>
								<button
									className="button button-quiet"
									onClick={() => void download(file)}
								>
									下载
								</button>
							</div>
						))}
					</div>
				) : (
					<StateMessage empty="还没有文件" />
				)}
			</Surface>
		</>
	);
}
