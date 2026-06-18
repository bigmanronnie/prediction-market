const API = "";
const WALLET = "";

export interface Market {
  id: string;
  question: string;
  category?: string;
  yes_price: number;
  no_price: number;
  spread: number;
  volume: number;
  open_interest: number;
  status: string;
}

export interface OrderRequest {
  user_id: string;
  market_id: string;
  side: string;
  order_type: string;
  price_cents: number;
  quantity: number;
}

export interface OrderResponse {
  order_id: string;
  status: string;
  filled: number;
  quantity: number;
  trades: { trade_id: string; price_cents: number; quantity: number }[];
}

export interface Trade {
  id: string;
  market_id: string;
  buy_order_id: string;
  sell_order_id: string;
  price_cents: number;
  quantity: number;
  executed_at: string;
}

export interface Position {
  market_id: string;
  question: string;
  category?: string;
  yes_contracts: number;
  no_contracts: number;
  total_cost: number;
  current_value: number;
  pnl: number;
}

export interface Balance {
  user_id: string;
  available_cents: number;
  held_cents: number;
  total_cents: number;
}

export interface PricePoint {
  yes_price: number;
  no_price: number;
  timestamp: string;
}

export interface Order {
  id: string;
  user_id: string;
  market_id: string;
  side: string;
  order_type: string;
  price_cents: number;
  quantity: number;
  filled: number;
  fee: number;
  status: string;
  created_at: string;
}

export function formatKSH(cents: number): string {
  return (cents / 100).toLocaleString("en-KE", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export async function fetchMarkets(): Promise<Market[]> {
  const res = await fetch(`${API}/api/v1/markets`);
  if (!res.ok) throw new Error("Failed to fetch markets");
  return res.json();
}

export async function fetchMarket(id: string): Promise<Market> {
  const res = await fetch(`${API}/api/v1/markets/${id}`);
  if (!res.ok) throw new Error("Failed to fetch market");
  return res.json();
}

export async function placeOrder(req: OrderRequest): Promise<OrderResponse> {
  const res = await fetch(`${API}/api/v1/orders`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Failed to place order" }));
    throw new Error(err.error || "Failed to place order");
  }
  return res.json();
}

export async function createMarket(question: string, category: string) {
  const res = await fetch(`${API}/api/v1/markets`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ question, category }),
  });
  if (!res.ok) throw new Error("Failed to create market");
  return res.json();
}

export async function fetchPositions(userId: string): Promise<Position[]> {
  const res = await fetch(`${API}/api/v1/users/${userId}/positions`);
  if (!res.ok) throw new Error("Failed to fetch positions");
  return res.json();
}

export async function fetchTrades(marketId: string): Promise<Trade[]> {
  const res = await fetch(`${API}/api/v1/markets/${marketId}/trades`);
  if (!res.ok) throw new Error("Failed to fetch trades");
  return res.json();
}

export async function fetchPriceHistory(marketId: string): Promise<PricePoint[]> {
  const res = await fetch(`${API}/api/v1/markets/${marketId}/price-history`);
  if (!res.ok) throw new Error("Failed to fetch price history");
  return res.json();
}

export async function fetchUserOrders(userId: string): Promise<Order[]> {
  const res = await fetch(`${API}/api/v1/users/${userId}/orders`);
  if (!res.ok) throw new Error("Failed to fetch orders");
  return res.json();
}

export async function cancelOrder(orderId: string) {
  const res = await fetch(`${API}/api/v1/orders/${orderId}/cancel`, {
    method: "POST",
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Failed to cancel" }));
    throw new Error(err.error || "Failed to cancel order");
  }
  return res.json();
}

export async function resolveMarket(marketId: string, resolution: string) {
  const res = await fetch(`${API}/api/v1/admin/markets/${marketId}/resolve`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ resolution }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Unknown error" }));
    throw new Error(err.error || "Failed to resolve market");
  }
  return res.json();
}

export async function fetchBalance(userId: string): Promise<Balance> {
  const res = await fetch(`${WALLET}/api/v1/wallet/${userId}/balance`);
  if (!res.ok) throw new Error("Failed to fetch balance");
  return res.json();
}

export async function depositFunds(userId: string, amountCents: number) {
  const res = await fetch(`${WALLET}/api/v1/wallet/${userId}/deposit`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ amount_cents: amountCents }),
  });
  if (!res.ok) throw new Error("Failed to deposit");
  return res.json();
}
