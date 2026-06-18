"use client";

import { useEffect, useState, useCallback, useMemo } from "react";
import { fetchMarkets, placeOrder, fetchBalance } from "@/lib/api";
import { useMarketStore } from "@/stores/market";
import type { Market } from "@/lib/api";
import MarketCard from "@/components/MarketCard";
import OrderPanel from "@/components/OrderPanel";

const DEMO_USER = "11111111-1111-1111-1111-111111111111";
const CATEGORIES = ["all", "sports", "economics", "politics", "weather", "entertainment", "technology"];
const CATEGORY_EMOJIS: Record<string, string> = {
  all: "🔥", sports: "⚽", economics: "📈", politics: "🗳️", weather: "🌦️", entertainment: "🎬", technology: "💻",
};

export default function Home() {
  const { markets, setMarkets, setBalance } = useMarketStore();
  const { connect } = useMarketStore();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeCategory, setActiveCategory] = useState("all");
  const [search, setSearch] = useState("");
  const [selectedMarket, setSelectedMarket] = useState<Market | null>(null);

  const load = useCallback(async () => {
    try {
      const [data, bal] = await Promise.all([
        fetchMarkets(),
        fetchBalance(DEMO_USER),
      ]);
      setMarkets(data);
      setBalance(bal);
      setLoading(false);
    } catch (err: any) {
      setError(err.message);
      setLoading(false);
    }
  }, [setMarkets, setBalance]);

  useEffect(() => {
    load();
    const interval = setInterval(load, 5000);
    const unsub = connect();
    return () => { clearInterval(interval); unsub(); };
  }, [load, connect]);

  const filtered = useMemo(() => {
    return markets.filter((m) => {
      if (activeCategory !== "all" && m.category !== activeCategory) return false;
      if (search && !m.question.toLowerCase().includes(search.toLowerCase())) return false;
      return true;
    });
  }, [markets, activeCategory, search]);

  const handlePlaceOrder = async (marketId: string, side: string, _priceCents: number, quantity: number) => {
    await placeOrder({ user_id: DEMO_USER, market_id: marketId, side, order_type: "market", price_cents: 0, quantity });
    const bal = await fetchBalance(DEMO_USER);
    setBalance(bal);
    load();
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-32">
        <div className="w-10 h-10 rounded-full border-2 border-[#2a2a2e] border-t-[#00c853] animate-spin" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center py-32 gap-4">
        <div className="w-16 h-16 rounded-2xl bg-red-900/20 border border-red-900/30 flex items-center justify-center text-2xl">⚠️</div>
        <p className="text-red-400 text-sm">{error}</p>
        <p className="text-neutral-500 text-xs">Make sure services are running on ports 8082 and 8083</p>
      </div>
    );
  }

  return (
    <div className="flex flex-col lg:flex-row gap-6">
      <div className="flex-1 min-w-0 space-y-5">
        <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">Markets</h1>
            <p className="text-sm text-neutral-500 mt-0.5">Predict outcomes and earn KSH</p>
          </div>
          <div className="relative w-full sm:w-64">
            <input type="text" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search markets..."
              className="w-full bg-[#161618] border border-[#2a2a2e] rounded-lg pl-9 pr-3 py-2 text-sm text-white placeholder-neutral-500 focus:outline-none focus:border-[#7c3aed]/50 transition-colors" />
            <svg className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-neutral-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
        </div>

        <div className="flex gap-1.5 overflow-x-auto pb-1 -mx-1 px-1">
          {CATEGORIES.map((cat) => (
            <button key={cat} onClick={() => setActiveCategory(cat)}
              className={`flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-medium whitespace-nowrap transition-all ${
                activeCategory === cat ? "bg-white/10 text-white border border-white/10" : "bg-[#161618] text-neutral-500 border border-[#2a2a2e] hover:border-neutral-600 hover:text-neutral-300"
              }`}>
              <span>{CATEGORY_EMOJIS[cat] || "📌"}</span>
              <span className="capitalize">{cat}</span>
            </button>
          ))}
        </div>

        <div className="market-grid">
          {filtered.map((market) => (
            <MarketCard key={market.id} market={market} selected={selectedMarket?.id === market.id}
              onSelect={(m) => { setSelectedMarket(m); window.scrollTo({ top: 0, behavior: "smooth" }); }} />
          ))}
        </div>

        {filtered.length === 0 && (
          <div className="text-center py-20">
            <div className="text-4xl mb-3">🔍</div>
            <p className="text-neutral-500">No markets found</p>
            <p className="text-neutral-600 text-xs mt-1">Try a different category or search term</p>
          </div>
        )}
      </div>

      <div className="lg:w-80 shrink-0">
        <div className="lg:sticky lg:top-20">
          {selectedMarket ? (
            <OrderPanel market={selectedMarket} onPlaceOrder={handlePlaceOrder} onClose={() => setSelectedMarket(null)} />
          ) : (
            <div className="border border-[#2a2a2e] rounded-xl p-6 text-center bg-[#161618]">
              <div className="w-12 h-12 rounded-xl bg-[#1c1c1f] border border-[#2a2a2e] flex items-center justify-center mx-auto mb-3">
                <svg className="w-6 h-6 text-neutral-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
                </svg>
              </div>
              <p className="text-sm text-neutral-500">Select a market to trade</p>
              <p className="text-xs text-neutral-600 mt-1">Click any card or visit its detail page</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
