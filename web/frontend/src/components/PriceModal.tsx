import { useEffect, useRef, useState } from "react";
import { Game, UpdatePriceRequest } from "../types/game";

interface PriceModalProps {
	game: Game;
	onSubmit: (id: string, data: UpdatePriceRequest) => void;
	onCancel: () => void;
}

export function PriceModal({ game, onSubmit, onCancel }: PriceModalProps) {
	const modalRef = useRef<HTMLDivElement>(null);
	useEffect(() => {
		modalRef.current?.focus();
		const handler = (event: KeyboardEvent) => {
			if (event.key === "Escape") onCancel();
		};
		document.addEventListener("keydown", handler);
		return () => document.removeEventListener("keydown", handler);
	}, [onCancel]);
	const [price, setPrice] = useState(
		game.current_price?.price?.toString() || "0",
	);
	const [currency, setCurrency] = useState(
		game.current_price?.currency || "USD",
	);

	const handleSubmit = (e: React.FormEvent) => {
		e.preventDefault();
		onSubmit(game.id, {
			price: parseFloat(price) || 0,
			currency,
		});
	};

	return (
		<div
			className="modal-overlay"
			role="presentation"
			onMouseDown={(event) => {
				if (event.target === event.currentTarget) onCancel();
			}}
		>
			<div
				className="modal"
				ref={modalRef}
				role="dialog"
				aria-modal="true"
				aria-label={`更新价格 - ${game.name}`}
				tabIndex={-1}
				onClick={(e) => e.stopPropagation()}
			>
				<h2>更新价格 - {game.name}</h2>

				<form onSubmit={handleSubmit}>
					<div className="form-row">
						<div className="form-group">
							<label htmlFor="currency">货币</label>
							<select
								id="currency"
								value={currency}
								onChange={(e) => setCurrency(e.target.value)}
							>
								<option value="USD">USD</option>
								<option value="CNY">CNY</option>
								<option value="EUR">EUR</option>
								<option value="JPY">JPY</option>
								<option value="GBP">GBP</option>
							</select>
						</div>

						<div className="form-group">
							<label htmlFor="price">价格</label>
							<input
								type="number"
								id="price"
								value={price}
								onChange={(e) => setPrice(e.target.value)}
								min="0"
								step="0.01"
								required
							/>
						</div>
					</div>

					{game.price_histories &&
						game.price_histories.length > 0 && (
							<div className="price-history">
								<h4>价格历史</h4>
								<ul>
									{game.price_histories
										.slice(-5)
										.reverse()
										.map((h, i) => (
											<li key={i}>
												{h.currency}{" "}
												{h.price.toFixed(2)} -{" "}
												{new Date(
													h.time,
												).toLocaleString("zh-CN")}
											</li>
										))}
								</ul>
							</div>
						)}

					<div className="form-actions">
						<button
							type="button"
							className="btn btn-secondary"
							onClick={onCancel}
						>
							取消
						</button>
						<button type="submit" className="btn btn-primary">
							更新价格
						</button>
					</div>
				</form>
			</div>
		</div>
	);
}
