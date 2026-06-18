"use client";

import { useEffect, useState, useCallback } from "react";
import { useParams, useRouter } from "next/navigation";
import { fetchMarket, fetchTrades, fetchPriceHistory, placeOrder, fetchBalance } from "@/lib/api";
import { useMarketStore } from "@/stores/market";
import type { Market, Trade, PricePoint } from "@/lib/api";
import PriceChart from "@/components/PriceChart";

const DEMO_USER = "11111111-1111-1111-1111-111111111111";

const CATEGORY_EMOJIS: Record<string, string> = {
  sports: "⚽", economics: "📈", politics: "🗳️", weather: "🌦️", entertainment: "🎬", technology: "💻",
};

export default function MarketPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const { setBalance } = useMarketStore();
  const [market, setMarket] = useState<Market | null>(null);
  const [trades, setTrades] = useState<Trade[]>([]);
  const [priceHistory, setPriceHistory] = useState<PricePoint[]>([]);
  const [loading, setLoading] = useState(true);
  const [side, setSide] = useState<"buy_yes" | "buy_no">("buy_yes");
  const [quantity, setQuantity] = useState(100);
  const [placing, setPlacing] = useState(false);
  const [result, setResult] = useState<string | null>(null);

  const load = useCallback(async () => {
    if (!id) return;
    try {
      const [m, t, p] = await Promise.all([
        fetchMarket(id),
        fetchTrades(id),
        fetchPriceHistory(id),
      ]);
      setMarket(m);
      setTrades(t);
      setPriceHistory(p);
    } catch { }
    setLoading(false);
  }, [id]);

  useEffect(() => { load(); }, [load]);

  const currentPrice = side === "buy_yes" ? (market?.yes_price ?? 50) : (market?.no_price ?? 50);
  const estimatedCost = currentPrice * quantity;
  const minQty = Math.ceil(5000 / currentPrice);
  const maxQty = Math.floor(200000 / currentPrice);
  const valid = estimatedCost >= 5000 && estimatedCost <= 200000;

  const handleTrade = async () => {
    if (!market || !valid) return;
    setPlacing(true);
    setResult(null);
    try {
      await placeOrder({ user_id: DEMO_USER, market_id: market.id, side, order_type: "market", price_cents: 0, quantity });
      setResult("Order filled!");
      const bal = await fetchBalance(DEMO_USER);
      setBalance(bal);
      load();
    } catch (err: any) {
      setResult(err.message);
    }
    setPlacing(false);
    setTimeout(() => setResult(null), 3000);
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-32">
        <div className="w-10 h-10 rounded-full border-2 border-[#2a2a2e] border-t-[#00c853] animate-spin" />
      </div>
    );
  }

  if (!market) {
    return (
      <div className="text-center py-32">
        <p className="text-neutral-500">Market not found</p>
        <button onClick={() => router.push("/")} className="text-xs text-[#7c3aed] mt-2 hover:underline">Back to markets</button>
      </div>
    );
  }

  const isOpen = market.status === "open";

  return (
    <div className="max-w-6xl mx-auto space-y-4">
      <button onClick={() => router.push("/")} className="flex items-center gap-1.5 text-xs text-neutral-500 hover:text-neutral-300 transition-colors">
        <svg className="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
        </svg>
        Back to markets
      </button>

      <div className="flex flex-col lg:flex-row gap-6">
        <div className="flex-1 min-w-0 space-y-4">
          <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-5">
            <div className="flex items-start justify-between gap-4 mb-4">
              <div>
                <h1 className="text-lg font-semibold text-white leading-snug">{market.question}</h1>
                <div className="flex items-center gap-2 mt-2">
                  {market.category && (
                    <span className="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-md bg-neutral-800 text-neutral-400 border border-[#2a2a2e]">
                      <span>{CATEGORY_EMOJIS[market.category] || "📌"}</span>
                      <span className="capitalize">{market.category}</span>
                    </span>
                  )}
                  <span className={`text-xs px-2 py-0.5 rounded-md ${
                    isOpen ? "bg-[#00c853]/10 text-[#00c853]" : "bg-amber-500/10 text-amber-400"
                  }`}>
                    {market.status}
                  </span>
                  <span className="text-xs text-neutral-500">
                    Vol: {market.volume.toLocaleString()}¢
                  </span>
                </div>
              </div>
              <div className="flex gap-3 shrink-0">
                <div className="text-center px-3 py-2 rounded-lg bg-[#00c853]/5 border border-[#00c853]/15">
                  <div className="text-xs text-neutral-500">YES</div>
                  <div className="text-lg font-bold text-[#00c853] font-mono">{market.yes_price}¢</div>
                </div>
                <div className="text-center px-3 py-2 rounded-lg bg-[#ff1744]/5 border border-[#ff1744]/15">
                  <div className="text-xs text-neutral-500">NO</div>
                  <div className="text-lg font-bold text-[#ff1744] font-mono">{market.no_price}¢</div>
                </div>
              </div>
            </div>

            <div className="probability-bar mb-1">
              <div className="yes-fill" style={{ width: `${market.yes_price}%` }} />
            </div>
            <div className="flex justify-between text-xs text-neutral-600">
              <span>YES {market.yes_price}%</span>
              <span>NO {market.no_price}%</span>
            </div>
          </div>

          <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
            <h3 className="text-xs font-semibold text-neutral-400 uppercase tracking-wider mb-3">Price History</h3>
            <PriceChart data={priceHistory} />
          </div>

          <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-4">
            <h3 className="text-xs font-semibold text-neutral-400 uppercase tracking-wider mb-3">Trade History</h3>
            {trades.length === 0 ? (
              <p className="text-xs text-neutral-600 text-center py-6">No trades yet</p>
            ) : (
              <div className="space-y-1 max-h-64 overflow-y-auto">
                {trades.map((t) => (
                  <div key={t.id} className="flex items-center justify-between py-1.5 border-b border-[#2a2a2e]/50 last:border-0 text-xs">
                    <div className="flex items-center gap-2">
                      <span className={t.buy_order_id === "00000000-0000-0000-0000-000000000000" ? "text-[#ff1744]" : "text-[#00c853]"}>
                        {t.buy_order_id === "00000000-0000-0000-0000-000000000000" ? "SELL" : "BUY"}
                      </span>
                      <span className="text-neutral-300 font-mono">{t.price_cents}¢</span>
                    </div>
                    <div className="flex items-center gap-3 text-neutral-500">
                      <span>{t.quantity} contracts</span>
                      <span>{new Date(t.executed_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        <div className="lg:w-80 shrink-0">
          <div className="lg:sticky lg:top-20">
            {isOpen ? (
              <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] overflow-hidden">
                <div className="p-4 border-b border-[#2a2a2e]">
                  <h3 className="text-sm font-semibold text-neutral-200">Trade</h3>
                </div>
                <div className="p-4 space-y-4">
                  <div className="flex gap-2">
                    <button onClick={() => setSide("buy_yes")} className={`flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all ${side === "buy_yes" ? "bg-[#00c853] text-black shadow-lg shadow-[#00c853]/20" : "bg-[#1c1c1f] text-neutral-400 border border-[#2a2a2e]"}`}>
                      <div className="text-xs opacity-60">YES</div>
                      <div>{market.yes_price}¢</div>
                    </button>
                    <button onClick={() => setSide("buy_no")} className={`flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all ${side === "buy_no" ? "bg-[#ff1744] text-white shadow-lg shadow-[#ff1744]/20" : "bg-[#1c1c1f] text-neutral-400 border border-[#2a2a2e]"}`}>
                      <div className="text-xs opacity-60">NO</div>
                      <div>{market.no_price}¢</div>
                    </button>
                  </div>

                  <div>
                    <label className="text-xs text-neutral-500 block mb-1.5">Contracts</label>
                    <input type="number" min={minQty} max={maxQty} value={quantity} onChange={(e) => setQuantity(Math.max(1, Number(e.target.value) || 1))}
                      className="w-full bg-[#1c1c1f] border border-[#2a2a2e] rounded-lg px-3 py-2.5 text-sm text-white font-mono focus:outline-none focus:border-[#7c3aed]/50 transition-colors" />
                  </div>

                  <div className="space-y-2 py-3 border-y border-[#2a2a2e] text-xs">
                    <div className="flex justify-between"><span className="text-neutral-500">Price</span><span className="text-neutral-300 font-mono">{currentPrice}¢</span></div>
                    <div className="flex justify-between"><span className="text-neutral-500">Cost</span><span className="text-white font-mono font-semibold">{(estimatedCost / 100).toFixed(2)} KSH</span></div>
                    <div className="flex justify-between"><span className="text-neutral-500">Max payout</span><span className="text-[#00c853] font-mono font-semibold">+{(quantity * 100 / 100).toFixed(2)} KSH</span></div>
                  </div>

                  {!valid && <div className="text-xs text-amber-400 bg-amber-500/5 border border-amber-500/10 rounded-lg px-3 py-2">Min 50 KSH, max 2,000 KSH per trade</div>}
                  {result && <div className={`text-xs text-center py-2 rounded-lg ${result === "Order filled!" ? "bg-[#00c853]/10 text-[#00c853]" : "bg-red-500/10 text-red-400"}`}>{result}</div>}

                  <button onClick={handleTrade} disabled={placing || !valid}
                    className={`w-full py-3 rounded-lg font-semibold text-sm transition-all ${side === "buy_yes" ? "bg-[#00c853] text-black hover:bg-[#00e676]" : "bg-[#ff1744] text-white hover:bg-[#ff5252]"} disabled:bg-neutral-800 disabled:text-neutral-600 shadow-lg`}>
                    {placing ? "Processing..." : `Buy ${quantity} ${side === "buy_yes" ? "YES" : "NO"}`}
                  </button>
                </div>
              </div>
            ) : (
              <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-6 text-center">
                <div className="text-2xl mb-2">🔒</div>
                <p className="text-sm text-neutral-500">Market is {market.status}</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
