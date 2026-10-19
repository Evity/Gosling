import { useEffect, useState } from "react";
import {
	platformApi,
	type Meta,
	type Order,
	type Receipt,
} from "../api/platform";
import { ModeBadge, StateMessage, Surface } from "../components/ui";
const money = (minor: number, currency = "USD"): string =>
	`${currency} ${(minor / 100).toFixed(2)}`;

export function BillingPage({
	orders,
	meta,
	reload,
}: {
	readonly orders: readonly Order[];
	readonly meta: Meta | null;
	readonly reload: () => void;
}) {
	const [receipts, setReceipts] = useState<Receipt[]>([]);
	const [error, setError] = useState<string | null>(null);
	useEffect(() => {
		void platformApi
			.receipts()
			.then(setReceipts)
			.catch((e: unknown) =>
				setError(
					e instanceof Error
						? e.message
						: "Webhook receipts 加载失败",
				),
			);
	}, []);
	const checkout = async (order: Order) => {
		try {
			const result = await platformApi.checkout(order.id);
			if (result.checkout_url)
				window.open(
					result.checkout_url,
					"_blank",
					"noopener,noreferrer",
				);
			reload();
		} catch (e) {
			setError(e instanceof Error ? e.message : "Checkout 创建失败");
		}
	};
	const demoPay = async (order: Order) => {
		try {
			await platformApi.demoPay(order.id);
			reload();
		} catch (e) {
			setError(e instanceof Error ? e.message : "Demo 支付失败");
		}
	};
	return (
		<>
			<div className="page-intro">
				<div>
					<span className="eyebrow">PAYMENTS LAB</span>
					<h1>Billing</h1>
					<p>
						支付状态来自订单和 webhook；Checkout 只用于 Live
						测试订单。
					</p>
				</div>
			</div>
			<Surface title="订单支付状态">
				{error && <p className="error-text">{error}</p>}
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
									meta?.allow_live && (
										<button
											className="button button-quiet"
											onClick={() => void checkout(order)}
										>
											Stripe test Checkout
										</button>
									)}
								{order.status === "paid" && (
									<span className="muted">已确认</span>
								)}
							</div>
						))
					) : (
						<StateMessage empty="暂无订单" />
					)}
				</div>
			</Surface>
			<Surface
				title="Webhook receipts"
				eyebrow={`${receipts.length} RECEIPTS`}
			>
				{receipts.length ? (
					<div className="file-list">
						{receipts.map((receipt) => (
							<div className="file-row" key={receipt.id}>
								<div>
									<strong>{receipt.type}</strong>
									<small>
										{receipt.order_id} ·{" "}
										{new Date(
											receipt.received_at,
										).toLocaleString("zh-CN")}
									</small>
								</div>
								<span>{receipt.status}</span>
							</div>
						))}
					</div>
				) : (
					<StateMessage empty="暂无 webhook receipt" />
				)}
			</Surface>
		</>
	);
}
