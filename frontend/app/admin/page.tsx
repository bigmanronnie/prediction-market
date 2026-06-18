"use client";

import { useEffect, useState, useCallback } from "react";
import { fetchMarkets, createMarket, resolveMarket } from "@/lib/api";
import { useMarketStore } from "@/stores/market";
import type { Market } from "@/lib/api";

export default function Admin() {
  const { markets, setMarkets, connect } = useMarketStore();
  const [loading, setLoading] = useState(true);
  const [question, setQuestion] = useState("");
  const [category, setCategory] = useState("sports");
  const [creating, setCreating] = useState(false);
  const [message, setMessage] = useState<{ type: "success" | "error"; text: string } | null>(null);

  const load = useCallback(async () => {
    try {
      const data = await fetchMarkets();
      setMarkets(data);
    } catch { }
    setLoading(false);
  }, [setMarkets]);

  useEffect(() => {
    load();
    const interval = setInterval(load, 3000);
    const unsub = connect();
    return () => { clearInterval(interval); unsub(); };
  }, [load, connect]);

  const handleCreate = async () => {
    if (!question.trim()) return;
    setCreating(true);
    setMessage(null);
    try {
      await createMarket(question, category);
      setMessage({ type: "success", text: "Market created!" });
      setQuestion("");
      await load();
    } catch (err: any) {
      setMessage({ type: "error", text: err.message });
    }
    setCreating(false);
  };

  const handleResolve = async (market: Market, resolution: string) => {
    setMessage(null);
    try {
      await resolveMarket(market.id, resolution);
      setMessage({ type: "success", text: `${market.question.slice(0, 40)}... → ${resolution.toUpperCase()}` });
      await load();
    } catch (err: any) {
      setMessage({ type: "error", text: err.message });
    }
  };

  const categories = ["sports", "economics", "politics", "weather", "entertainment", "technology"];

  if (loading) {
    return (
      <div className="flex items-center justify-center py-32">
        <div className="w-10 h-10 rounded-full border-2 border-[#2a2a2e] border-t-[#00c853] animate-spin" />
      </div>
    );
  }

  return (
    <div className="max-w-3xl mx-auto space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white">Admin</h1>
        <p className="text-sm text-neutral-500 mt-0.5">Create and resolve markets</p>
      </div>

      {message && (
        <div className={`rounded-xl border px-4 py-3 text-sm ${
          message.type === "success"
            ? "bg-[#00c853]/5 border-[#00c853]/20 text-[#00c853]"
            : "bg-red-500/5 border-red-500/20 text-red-400"
        }`}>
          {message.text}
        </div>
      )}

      <div className="rounded-xl border border-[#2a2a2e] bg-[#161618] p-5">
        <h2 className="text-sm font-semibold text-neutral-200 mb-4">Create Market</h2>
        <div className="space-y-3">
          <div>
            <label className="text-xs text-neutral-500 block mb-1">Question</label>
            <input
              type="text"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder='e.g. "Will Kenya win the next AFCON match?"'
              className="w-full bg-[#1c1c1f] border border-[#2a2a2e] rounded-lg px-3 py-2.5 text-sm text-white placeholder-neutral-500 focus:outline-none focus:border-[#7c3aed]/50 transition-colors"
            />
          </div>
          <div className="flex gap-3">
            <div className="flex-1">
              <label className="text-xs text-neutral-500 block mb-1">Category</label>
              <select
                value={category}
                onChange={(e) => setCategory(e.target.value)}
                className="w-full bg-[#1c1c1f] border border-[#2a2a2e] rounded-lg px-3 py-2.5 text-sm text-white focus:outline-none focus:border-[#7c3aed]/50 transition-colors"
              >
                {categories.map((c) => (
                  <option key={c} value={c} className="capitalize">{c}</option>
                ))}
              </select>
            </div>
            <div className="flex items-end">
              <button
                onClick={handleCreate}
                disabled={creating || !question.trim()}
                className="px-5 py-2.5 rounded-lg bg-[#00c853] text-black font-semibold text-sm hover:bg-[#00e676] disabled:bg-neutral-800 disabled:text-neutral-600 transition-all shadow-lg shadow-[#00c853]/10"
              >
                {creating ? "Creating..." : "Create"}
              </button>
            </div>
          </div>
        </div>
      </div>

      <div>
        <h2 className="text-sm font-semibold text-neutral-200 mb-3">Markets ({markets.length})</h2>
        <div className="space-y-2">
          {markets.map((market) => {
            const isOpen = market.status === "open";
            return (
              <div key={market.id} className={`rounded-xl border p-4 transition-colors ${
                isOpen ? "border-[#2a2a2e] bg-[#161618] hover:bg-[#1c1c1f]" : "border-neutral-800/50 bg-[#161618]/50"
              }`}>
                <div className="flex items-center justify-between gap-4">
                  <div className="flex-1 min-w-0">
                    <p className={`text-sm ${isOpen ? "text-neutral-200" : "text-neutral-500"} line-clamp-1`}>
                      {market.question}
                    </p>
                    <div className="flex gap-3 mt-1 text-xs">
                      <span className="text-neutral-500">YES {market.yes_price}¢</span>
                      <span className="text-neutral-600">|</span>
                      <span className="text-neutral-500">NO {market.no_price}¢</span>
                      <span className={`${market.status === "resolved" ? "text-amber-400" : market.status === "open" ? "text-[#00c853]" : "text-neutral-500"}`}>
                        {market.status}
                      </span>
                    </div>
                  </div>
                  {isOpen && (
                    <div className="flex gap-1.5 shrink-0">
                      <button
                        onClick={() => handleResolve(market, "yes")}
                        className="px-3 py-1.5 rounded-lg bg-[#00c853]/10 text-[#00c853] border border-[#00c853]/20 text-xs font-medium hover:bg-[#00c853]/20 transition-all"
                      >
                        YES
                      </button>
                      <button
                        onClick={() => handleResolve(market, "no")}
                        className="px-3 py-1.5 rounded-lg bg-[#ff1744]/10 text-[#ff1744] border border-[#ff1744]/20 text-xs font-medium hover:bg-[#ff1744]/20 transition-all"
                      >
                        NO
                      </button>
                    </div>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
