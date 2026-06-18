"use client";

import { useState, useMemo } from "react";
import type { Market } from "@/lib/api";

interface Props {
  market: Market;
  onPlaceOrder: (marketId: string, side: string, priceCents: number, quantity: number) => Promise<void>;
  onClose?: () => void;
}

const MIN_KSH = 50;
const MAX_KSH = 2000;

export default function OrderPanel({ market, onPlaceOrder, onClose }: Props) {
  const [side, setSide] = useState<"buy_yes" | "buy_no">("buy_yes");
  const [quantity, setQuantity] = useState(100);
  const [placing, setPlacing] = useState(false);
  const [result, setResult] = useState<{ ok: boolean; msg: string } | null>(null);

  const currentPrice = side === "buy_yes" ? market.yes_price : market.no_price;
  const estimatedCost = currentPrice * quantity;

  const validation = useMemo(() => {
    if (estimatedCost < MIN_KSH * 100) return { ok: false, msg: `Minimum trade is ${MIN_KSH} KSH` };
    if (estimatedCost > MAX_KSH * 100) return { ok: false, msg: `Maximum trade is ${MAX_KSH} KSH` };
    return { ok: true, msg: "" };
  }, [estimatedCost]);

  const minQty = Math.ceil((MIN_KSH * 100) / currentPrice);
  const maxQty = Math.floor((MAX_KSH * 100) / currentPrice);

  const handleSubmit = async () => {
    if (!validation.ok) return;
    setPlacing(true);
    setResult(null);
    try {
      await onPlaceOrder(market.id, side, currentPrice, quantity);
      setResult({ ok: true, msg: "Order filled successfully!" });
    } catch (err: any) {
      setResult({ ok: false, msg: err.message });
    } finally {
      setPlacing(false);
      setTimeout(() => setResult(null), 3000);
    }
  };

  if (market.status !== "open") {
    return (
      <div className="border border-[#2a2a2e] rounded-xl p-5 bg-[#161618]">
        <div className="flex items-center justify-between mb-3">
          <h3 className="text-sm font-semibold text-neutral-400">Trading</h3>
          {onClose && (
            <button onClick={onClose} className="text-neutral-600 hover:text-neutral-400 transition-colors">
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          )}
        </div>
        <div className="text-center py-6">
          <div className="text-2xl mb-2">🔒</div>
          <p className="text-sm text-neutral-500">Market is {market.status}</p>
          <p className="text-xs text-neutral-600 mt-1">Trading is no longer available</p>
        </div>
      </div>
    );
  }

  return (
    <div className="border border-[#2a2a2e] rounded-xl bg-[#161618] overflow-hidden">
      <div className="p-4 border-b border-[#2a2a2e]">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-semibold text-neutral-200">Trade</h3>
          {onClose && (
            <button onClick={onClose} className="text-neutral-600 hover:text-neutral-400 transition-colors p-1">
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          )}
        </div>
        <p className="text-xs text-neutral-500 mt-0.5 line-clamp-1">{market.question}</p>
      </div>

      <div className="p-4 space-y-4">
        <div className="flex gap-2">
          <button
            onClick={() => setSide("buy_yes")}
            className={`flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all ${
              side === "buy_yes"
                ? "bg-[#00c853] text-black shadow-lg shadow-[#00c853]/20"
                : "bg-[#1c1c1f] text-neutral-400 border border-[#2a2a2e] hover:border-[#00c853]/30"
            }`}
          >
            <div className="text-xs opacity-60">YES</div>
            <div>{market.yes_price}¢</div>
          </button>
          <button
            onClick={() => setSide("buy_no")}
            className={`flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all ${
              side === "buy_no"
                ? "bg-[#ff1744] text-white shadow-lg shadow-[#ff1744]/20"
                : "bg-[#1c1c1f] text-neutral-400 border border-[#2a2a2e] hover:border-[#ff1744]/30"
            }`}
          >
            <div className="text-xs opacity-60">NO</div>
            <div>{market.no_price}¢</div>
          </button>
        </div>

        <div>
          <label className="text-xs text-neutral-500 block mb-1.5">Contracts</label>
          <div className="flex gap-2">
            <input
              type="number"
              min={minQty}
              max={maxQty}
              value={quantity}
              onChange={(e) => setQuantity(Math.max(1, Number(e.target.value) || 1))}
              className="flex-1 bg-[#1c1c1f] border border-[#2a2a2e] rounded-lg px-3 py-2.5 text-sm text-white font-mono focus:outline-none focus:border-[#7c3aed]/50 transition-colors"
            />
            <button
              onClick={() => setQuantity(minQty)}
              className={`px-2.5 py-2.5 rounded-lg text-xs font-medium transition-colors ${
                quantity === minQty
                  ? "bg-[#7c3aed]/20 text-[#7c3aed] border border-[#7c3aed]/30"
                  : "bg-[#1c1c1f] text-neutral-500 border border-[#2a2a2e] hover:border-neutral-600"
              }`}
            >
              Min
            </button>
          </div>
          <div className="flex gap-1 mt-1.5">
            {[minQty, Math.round((minQty + maxQty) / 2), maxQty].map((v) => (
              <button
                key={v}
                onClick={() => setQuantity(v)}
                className={`flex-1 py-1 rounded text-xs transition-colors ${
                  quantity === v
                    ? "bg-[#2a2a2e] text-neutral-300"
                    : "text-neutral-600 hover:text-neutral-400 hover:bg-[#1c1c1f]"
                }`}
              >
                {v}
              </button>
            ))}
          </div>
        </div>

        <div className="space-y-2 py-3 border-y border-[#2a2a2e]">
          <div className="flex justify-between text-xs">
            <span className="text-neutral-500">Price per contract</span>
            <span className="text-neutral-300 font-mono">{currentPrice}¢</span>
          </div>
          <div className="flex justify-between text-xs">
            <span className="text-neutral-500">Total cost</span>
            <span className="text-white font-mono font-semibold">
              {(estimatedCost / 100).toFixed(2)} KSH
            </span>
          </div>
          <div className="flex justify-between text-xs">
            <span className="text-neutral-500">Max payout if won</span>
            <span className="text-[#00c853] font-mono font-semibold">
              +{(quantity * 100 / 100).toFixed(2)} KSH
            </span>
          </div>
          <div className="flex justify-between text-xs">
            <span className="text-neutral-500">Contracts</span>
            <span className="text-neutral-300 font-mono">{quantity}</span>
          </div>
        </div>

        {!validation.ok && (
          <div className="text-xs text-amber-400 bg-amber-500/5 border border-amber-500/10 rounded-lg px-3 py-2">
            {validation.msg}
          </div>
        )}

        {result && (
          <div className={`text-xs text-center py-2 rounded-lg ${
            result.ok ? "bg-[#00c853]/10 text-[#00c853]" : "bg-red-500/10 text-red-400"
          }`}>
            {result.msg}
          </div>
        )}

        <button
          onClick={handleSubmit}
          disabled={placing || !validation.ok}
          className={`w-full py-3 rounded-lg font-semibold text-sm transition-all ${
            side === "buy_yes"
              ? "bg-[#00c853] text-black hover:bg-[#00e676] disabled:bg-neutral-800 disabled:text-neutral-600"
              : "bg-[#ff1744] text-white hover:bg-[#ff5252] disabled:bg-neutral-800 disabled:text-neutral-600"
          } shadow-lg ${side === "buy_yes" ? "shadow-[#00c853]/10" : "shadow-[#ff1744]/10"}`}
        >
          {placing ? "Processing..." : `Buy ${quantity} ${side === "buy_yes" ? "YES" : "NO"}`}
        </button>
      </div>
    </div>
  );
}
