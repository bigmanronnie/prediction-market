"use client";

import { useEffect, useState } from "react";
import type { Market } from "@/lib/api";
import { fetchPriceHistory } from "@/lib/api";
import type { PricePoint } from "@/lib/api";
import Sparkline from "@/components/Sparkline";

interface Props {
  market: Market;
  selected: boolean;
  onSelect: (market: Market | null) => void;
}

const CATEGORY_COLORS: Record<string, string> = {
  sports: "bg-blue-500/10 text-blue-400 border-blue-500/20",
  economics: "bg-amber-500/10 text-amber-400 border-amber-500/20",
  politics: "bg-purple-500/10 text-purple-400 border-purple-500/20",
  weather: "bg-cyan-500/10 text-cyan-400 border-cyan-500/20",
  entertainment: "bg-pink-500/10 text-pink-400 border-pink-500/20",
  technology: "bg-emerald-500/10 text-emerald-400 border-emerald-500/20",
};

const CATEGORY_EMOJIS: Record<string, string> = {
  sports: "⚽", economics: "📈", politics: "🗳️", weather: "🌦️", entertainment: "🎬", technology: "💻",
};

export default function MarketCard({ market, selected, onSelect }: Props) {
  const [sparkData, setSparkData] = useState<{ value: number }[]>([]);
  const yesPct = market.yes_price;
  const noPct = market.no_price;
  const catColor = CATEGORY_COLORS[market.category || ""] || "bg-neutral-500/10 text-neutral-400 border-neutral-500/20";
  const isResolved = market.status !== "open";

  useEffect(() => {
    fetchPriceHistory(market.id)
      .then((data) => {
        if (data.length > 1) {
          setSparkData(data.map((p: PricePoint) => ({ value: p.yes_price })));
        }
      })
      .catch(() => {});
  }, [market.id]);

  return (
    <div
      onClick={() => onSelect(selected ? null : market)}
      className={`relative rounded-xl border transition-all cursor-pointer group animate-fade-in ${
        selected
          ? "border-[#7c3aed]/40 bg-[#1c1c1f] card-glow"
          : "border-[#2a2a2e] bg-[#161618] hover:bg-[#1c1c1f] hover:border-[#3a3a3e]"
      }`}
    >
      <div className="p-4">
        <div className="flex items-start justify-between gap-3 mb-3">
          <div className="flex-1 min-w-0">
            <p className={`text-sm font-medium leading-snug ${isResolved ? "text-neutral-500" : "text-[#ededee]"} line-clamp-2`}>
              {market.question}
            </p>
          </div>
          {sparkData.length > 1 && !isResolved && (
            <Sparkline data={sparkData} width={64} height={20} color="#7c3aed" />
          )}
        </div>

        <div className="flex items-center gap-2 mb-3 flex-wrap">
          {market.category && (
            <span className={`inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-md border ${catColor}`}>
              <span>{CATEGORY_EMOJIS[market.category] || "📌"}</span>
              <span>{market.category}</span>
            </span>
          )}
          {market.volume > 0 && (
            <span className="text-xs text-neutral-600">
              Vol: {(market.volume / 100).toFixed(0)} KSH
            </span>
          )}
          {isResolved && (
            <span className="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-md bg-amber-500/10 text-amber-400 border border-amber-500/20">
              <span>✅</span>
              <span>Resolved</span>
            </span>
          )}
        </div>

        {!isResolved && (
          <div className="space-y-2">
            <div className="probability-bar">
              <div className="yes-fill" style={{ width: `${yesPct}%` }} />
            </div>
            <div className="flex justify-between items-center">
              <div className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-[#00c853]" />
                <span className="text-xs font-medium text-[#00c853]">YES {yesPct}¢</span>
              </div>
              <div className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-[#ff1744]" />
                <span className="text-xs font-medium text-[#ff1744]">NO {noPct}¢</span>
              </div>
            </div>
          </div>
        )}
      </div>

      {!isResolved && (
        <a
          href={`/market/${market.id}`}
          onClick={(e) => e.stopPropagation()}
          className="border-t border-[#2a2a2e] px-4 py-2.5 flex items-center justify-between opacity-0 group-hover:opacity-100 transition-opacity text-xs text-neutral-500 hover:text-neutral-300"
        >
          <span>View details →</span>
        </a>
      )}

      {selected && (
        <div className="absolute -top-2 -right-2 w-5 h-5 rounded-full bg-[#7c3aed] flex items-center justify-center">
          <svg className="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
          </svg>
        </div>
      )}
    </div>
  );
}
