"use client";

import { useEffect } from "react";
import { useMarketStore } from "@/stores/market";
import { fetchBalance } from "@/lib/api";

const DEMO_USER = "11111111-1111-1111-1111-111111111111";

export default function Header() {
  const { balance, setBalance, connected, connect } = useMarketStore();

  useEffect(() => {
    fetchBalance(DEMO_USER).then(setBalance).catch(() => {});
    const unsub = connect();
    return unsub;
  }, [setBalance, connect]);

  return (
    <header className="border-b border-[#2a2a2e] bg-[#0a0a0b]/80 backdrop-blur-lg sticky top-0 z-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3 flex items-center justify-between">
        <div className="flex items-center gap-8">
          <a href="/" className="flex items-center gap-2">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-[#00c853] to-[#7c3aed] flex items-center justify-center text-white font-bold text-sm">
              B
            </div>
            <span className="text-lg font-bold text-white hidden sm:block">Bashiri</span>
          </a>
          <nav className="hidden md:flex items-center gap-1">
            <a href="/" className="px-3 py-1.5 rounded-lg text-sm text-neutral-400 hover:text-white hover:bg-[#1c1c1f] transition-all">Markets</a>
            <a href="/portfolio" className="px-3 py-1.5 rounded-lg text-sm text-neutral-400 hover:text-white hover:bg-[#1c1c1f] transition-all">Portfolio</a>
            <a href="/admin" className="px-3 py-1.5 rounded-lg text-sm text-neutral-400 hover:text-white hover:bg-[#1c1c1f] transition-all">Admin</a>
          </nav>
        </div>
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-1.5 px-2 py-1 rounded-md bg-[#161618] border border-[#2a2a2e]">
            <span className={`w-1.5 h-1.5 rounded-full ${connected ? "bg-[#00c853]" : "bg-red-500"} ${connected ? "animate-pulse" : ""}`} />
            <span className="text-[10px] text-neutral-500">{connected ? "Live" : "Offline"}</span>
          </div>
          <div className="px-3 py-1.5 rounded-lg bg-[#161618] border border-[#2a2a2e] text-xs text-emerald-400 font-mono flex items-center gap-1.5">
            <svg className="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span className="font-semibold">{balance ? (balance.available_cents / 100).toFixed(2) : "—"}</span>
            <span className="text-neutral-500">KSH</span>
          </div>
        </div>
      </div>
    </header>
  );
}
