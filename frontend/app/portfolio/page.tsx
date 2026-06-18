"use client";

import { useEffect, useState, useCallback } from "react";
import { fetchPositions, fetchBalance, depositFunds, fetchUserOrders, cancelOrder, formatKSH } from "@/lib/api";
import { useMarketStore } from "@/stores/market";
import type { Position, Balance, Order } from "@/lib/api";

const DEMO_USER = "11111111-1111-1111-1111-111111111111";

const SIDE_LABELS: Record<string, string> = { buy_yes: "Buy YES", buy_no: "Buy NO", sell_yes: "Sell YES", sell_no: "Sell NO" };

export default function Portfolio() {
  const { positions, setPositions, balance, setBalance, connect } = useMarketStore();
  const [loading, setLoading] = useState(true);
  const [depositing, setDepositing] = useState(false);
  const [orders, setOrders] = useState<Order[]>([]);
  const [cancelling, setCancelling] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const [pos, bal, ords] = await Promise.all([
        fetchPositions(DEMO_USER),
        fetchBalance(DEMO_USER),
        fetchUserOrders(DEMO_USER),
      ]);
      setPositions(pos);
      setBalance(bal);
      setOrders(ords);
    } catch { }
    setLoading(false);
  }, [setPositions, setBalance]);

  useEffect(() => {
    load();
    const interval = setInterval(load, 3000);
    const unsub = connect();
    return () => { clearInterval(interval); unsub(); };
  }, [load, connect]);

  const handleDeposit = async () => {
    setDepositing(true);
    try {
      await depositFunds(DEMO_USER, 500000);
      await load();
    } catch { }
    setDepositing(false);
  };

  const handleCancel = async (orderId: string) => {
    setCancelling(orderId);
    try {
      await cancelOrder(orderId);
      await load();
    } catch { }
    setCancelling(null);
  };

  const totalPnL = positions.reduce((sum, p) => sum + p.pnl, 0);
  const totalValue = positions.reduce((sum, p) => sum + p.current_value, 0);
  const openOrders = orders.filter((o) => o.status === "open" || o.status === "partial");

  if (loading) {
    return (
      <div className="flex items-center justify-center py-32">
        <div className="w-10 h-10 rounded-full border-2 border-[#2a2a2e] border-t-[#00c853] animate-spin" />
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">Portfolio</h1>
        <p className="text-sm text-neutral-500 mt-0.5">Your positions, orders, and performance</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
        <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
          <p className="text-xs text-neutral-500 mb-1">Available</p>
          <p className="text-xl font-bold text-white font-mono">{formatKSH(balance?.available_cents ?? 0)} KSH</p>
        </div>
        <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
          <p className="text-xs text-neutral-500 mb-1">Held</p>
          <p className="text-xl font-bold text-neutral-400 font-mono">{formatKSH(balance?.held_cents ?? 0)} KSH</p>
        </div>
        <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
          <p className="text-xs text-neutral-500 mb-1">Positions Value</p>
          <p className="text-xl font-bold text-blue-400 font-mono">{formatKSH(totalValue)} KSH</p>
        </div>
        <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
          <p className="text-xs text-neutral-500 mb-1">Total P&L</p>
          <p className={`text-xl font-bold font-mono ${totalPnL >= 0 ? "text-[#00c853]" : "text-[#ff1744]"}`}>
            {totalPnL >= 0 ? "+" : ""}{formatKSH(Math.abs(totalPnL))} KSH
          </p>
        </div>
      </div>

      <button onClick={handleDeposit} disabled={depositing}
        className="px-5 py-2.5 rounded-lg bg-[#161618] border border-[#2a2a2e] text-sm text-neutral-300 hover:bg-[#1c1c1f] hover:border-neutral-600 disabled:opacity-50 transition-all font-medium">
        {depositing ? "Depositing..." : "+ Deposit 5,000 KSH"}
      </button>

      {openOrders.length > 0 && (
        <div>
          <h2 className="text-lg font-semibold text-white mb-3">Open Orders ({openOrders.length})</h2>
          <div className="space-y-2">
            {openOrders.map((o) => (
              <div key={o.id} className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4 flex items-center justify-between gap-4">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-medium text-neutral-300">{SIDE_LABELS[o.side] || o.side}</span>
                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-neutral-800 text-neutral-500">{o.order_type}</span>
                  </div>
                  <p className="text-xs text-neutral-500 mt-0.5">{o.price_cents}¢ × {o.quantity} ({o.filled} filled)</p>
                </div>
                <button onClick={() => handleCancel(o.id)} disabled={cancelling === o.id}
                  className="shrink-0 px-3 py-1.5 rounded-lg bg-red-500/10 text-red-400 border border-red-500/20 text-xs font-medium hover:bg-red-500/20 transition-all disabled:opacity-50">
                  {cancelling === o.id ? "..." : "Cancel"}
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      <div>
        <h2 className="text-lg font-semibold text-white mb-3">Positions ({positions.length})</h2>
        {positions.length === 0 ? (
          <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-8 text-center">
            <div className="text-3xl mb-3">📋</div>
            <p className="text-sm text-neutral-500">No open positions</p>
            <p className="text-xs text-neutral-600 mt-1">Start trading on the Markets page</p>
          </div>
        ) : (
          <div className="space-y-2">
            {positions.map((pos) => {
              const pnlPct = pos.total_cost > 0 ? ((pos.pnl / pos.total_cost) * 100).toFixed(1) : "0";
              return (
                <a key={pos.market_id} href={`/market/${pos.market_id}`}
                  className="block rounded-xl border border-[#2a2a2e] bg-[#161618] p-4 hover:bg-[#1c1c1f] transition-colors">
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex-1 min-w-0">
                      <p className="text-sm text-neutral-200 line-clamp-1">{pos.question}</p>
                      <div className="flex gap-3 mt-1.5 text-xs text-neutral-500">
                        <span className="text-[#00c853]">YES: {pos.yes_contracts}</span>
                        <span className="text-[#ff1744]">NO: {pos.no_contracts}</span>
                      </div>
                    </div>
                    <div className="text-right shrink-0">
                      <p className={`text-sm font-mono font-bold ${pos.pnl >= 0 ? "text-[#00c853]" : "text-[#ff1744]"}`}>
                        {pos.pnl >= 0 ? "+" : ""}{formatKSH(pos.pnl)} KSH
                      </p>
                      <p className="text-xs text-neutral-500">{pos.pnl >= 0 ? "+" : ""}{pnlPct}%</p>
                    </div>
                  </div>
                </a>
              );
            })}
          </div>
        )}
      </div>

      <div>
        <h2 className="text-lg font-semibold text-white mb-3">Recent Orders</h2>
        {orders.length === 0 ? (
          <div className="text-xs text-neutral-600 text-center py-6 rounded-xl border border-[#2a2a2e] bg-[#161618]">No orders yet</div>
        ) : (
          <div className="space-y-1 max-h-64 overflow-y-auto rounded-xl border border-[#2a2a2e] bg-[#161618] p-2">
            {orders.slice(0, 20).map((o) => (
              <div key={o.id} className="flex items-center justify-between py-1.5 px-2 text-xs border-b border-[#2a2a2e]/50 last:border-0">
                <div className="flex items-center gap-2">
                  <span className="text-neutral-300">{SIDE_LABELS[o.side] || o.side}</span>
                  <span className="text-neutral-600">{o.price_cents}¢</span>
                </div>
                <div className="flex items-center gap-3 text-neutral-500">
                  <span>{o.filled}/{o.quantity}</span>
                  <span className={`${o.status === "filled" ? "text-[#00c853]" : o.status === "canceled" ? "text-red-400" : "text-amber-400"}`}>{o.status}</span>
                  <span>{new Date(o.created_at).toLocaleDateString()}</span>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
