import { useState } from "react";
import {
	platformApi,
	type Meta,
	type Mode,
	type Order,
	type Product,
} from "../api/platform";
import { ModeBadge, StateMessage, Surface } from "../components/ui";
const money = (minor: number, currency = "USD"): string =>
	`${currency} ${(minor / 100).toFixed(2)}`;
const modeFrom = (value: string): Mode => (value === "live" ? "live" : "demo");

export function CommercePage({
	products,
	orders,
	meta,
	reload,
}: {
	readonly products: Product[];
	readonly orders: Order[];
	readonly meta: Meta | null;
	readonly reload: () => void;
}) {
	const [title, setTitle] = useState("");
	const [amount, setAmount] = useState("");
	const [busy, setBusy] = useState(false);
	const [message, setMessage] = useState("");
	const [mode, setMode] = useState<Mode>("demo");
	const [orderMode, setOrderMode] = useState<Mode>("demo");
	const [orderError, setOrderError] = useState<string | null>(null);
	const createProduct = async (e: React.FormEvent) => {
		e.preventDefault();
		setBusy(true);
		try {
			await platformApi.createProduct({
				title,
				description: "学习工作台演示商品",
				amount_minor: Math.round(Number(amount) * 100),
				currency: "USD",
				stock: 10,
				mode,
				source: "local",
			});
			setTitle("");
			setAmount("");
			setMessage("商品已创建");
			reload();
		} catch (error) {
			setMessage(error instanceof Error ? error.message : "创建失败");
		} finally {
			setBusy(false);
		}
	};
	const createOrder = async (product: Product) => {
		setOrderError(null);
		if (product.mode !== orderMode) {
			setMessage(`请先选择与商品匹配的 ${product.mode} 模式`);
			return;
		}
		if (orderMode === "live" && !meta?.allow_live) {
			setMessage("Live 当前由服务端关闭");
			return;
		}
		try {
			await platformApi.createOrder({
				items: [{ product_id: product.id, quantity: 1 }],
				mode: orderMode,
			});
			setMessage(`${orderMode === "demo" ? "Demo" : "Live"} 订单已创建`);
			reload();
		} catch (error) {
			setOrderError(error instanceof Error ? error.message : "下单失败");
		}
	};
	const demoPay = async (order: Order) => {
		try {
			await platformApi.demoPay(order.id);
			reload();
		} catch (error) {
			setOrderError(
				error instanceof Error ? error.message : "Demo 支付失败",
			);
		}
	};
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">COMMERCE LAB</span>
					<h1>Commerce / Orders</h1>
					<p>用最小货币单位创建商品和订单，清楚区分 Demo 与 Live。</p>
				</div>
			</div>
			<div className="split-grid">
				<Surface title="创建商品">
					<form className="compact-form" onSubmit={createProduct}>
						<label className="field-label">
							商品模式
							<select
								value={mode}
								onChange={(e) =>
									setMode(modeFrom(e.target.value))
								}
							>
								<option value="demo">Demo</option>
								<option
									value="live"
									disabled={!meta?.allow_live}
								>
									Live
								</option>
							</select>
						</label>
						<label className="field-label">
							商品名称
							<input
								required
								value={title}
								onChange={(e) => setTitle(e.target.value)}
								placeholder="Starter pack"
							/>
						</label>
						<label className="field-label">
							价格（USD）
							<input
								required
								min="0"
								step="0.01"
								type="number"
								value={amount}
								onChange={(e) => setAmount(e.target.value)}
								placeholder="12.00"
							/>
						</label>
						<button
							className="button button-primary"
							disabled={busy}
						>
							{busy ? "保存中…" : "创建商品"}
						</button>
						{message && <p className="notice">{message}</p>}
					</form>
				</Surface>
				<Surface title="商品目录">
					<label className="field-label">
						下单模式
						<select
							value={orderMode}
							onChange={(e) =>
								setOrderMode(modeFrom(e.target.value))
							}
						>
							<option value="demo">Demo</option>
							<option value="live" disabled={!meta?.allow_live}>
								Live
							</option>
						</select>
					</label>
					<div className="product-list">
						{products.length ? (
							products.map((product) => (
								<div className="product-row" key={product.id}>
									<div>
										<strong>{product.title}</strong>
										<small>
											{product.stock} in stock ·{" "}
											{product.source}
										</small>
									</div>
									<span>
										{money(
											product.amount_minor,
											product.currency,
										)}
									</span>
									<button
										className="button button-quiet"
										onClick={() =>
											void createOrder(product)
										}
									>
										创建{" "}
										{orderMode === "demo" ? "Demo" : "Live"}{" "}
										订单
									</button>
								</div>
							))
						) : (
							<StateMessage empty="暂无商品" />
						)}
					</div>
				</Surface>
			</div>
			<Surface title="订单" eyebrow={`${orders.length} ORDERS`}>
				{orderError && <p className="error-text">{orderError}</p>}
				<div className="order-list">
					{orders.length ? (
						orders.map((order) => (
							<div className="order-row" key={order.id}>
								<div>
									<strong>{order.id.slice(0, 12)}</strong>
									<small>
										{order.lines
											.map(
												(line) =>
													`${line.title} ×${line.quantity}`,
											)
											.join("、")}
									</small>
								</div>
								<ModeBadge mode={order.mode} />
								<span>{order.status}</span>
								<strong>
									{money(order.amount_minor, order.currency)}
								</strong>
								{order.mode === "demo" &&
									order.status === "pending" && (
										<button
											className="button button-quiet"
											onClick={() => void demoPay(order)}
										>
											Demo pay
										</button>
									)}
								{order.mode === "live" &&
									order.status === "pending" &&
									order.checkout_url && (
										<a
											className="button button-quiet"
											href={order.checkout_url}
											target="_blank"
											rel="noreferrer"
										>
											Open checkout
										</a>
									)}
							</div>
						))
					) : (
						<StateMessage empty="暂无订单" />
					)}
				</div>
			</Surface>
		</>
	);
}
