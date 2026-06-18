import { create } from "zustand";
import type { Market, Position, Balance, Trade } from "@/lib/api";

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || "ws://localhost:8082/ws";

interface MarketStore {
  markets: Market[];
  selectedMarket: Market | null;
  positions: Position[];
  trades: Trade[];
  balance: Balance | null;
  connected: boolean;
  setMarkets: (markets: Market[]) => void;
  setSelectedMarket: (market: Market | null) => void;
  setPositions: (positions: Position[]) => void;
  setTrades: (trades: Trade[]) => void;
  setBalance: (balance: Balance | null) => void;
  connect: () => () => void;
}

export const useMarketStore = create<MarketStore>((set) => ({
  markets: [],
  selectedMarket: null,
  positions: [],
  trades: [],
  balance: null,
  connected: false,

  setMarkets: (markets) => set({ markets }),
  setSelectedMarket: (market) => set({ selectedMarket: market }),
  setPositions: (positions) => set({ positions }),
  setTrades: (trades) => set({ trades }),
  setBalance: (balance) => set({ balance }),

  connect: () => {
    let ws: WebSocket | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;

    const connectWs = () => {
      ws = new WebSocket(WS_URL);

      ws.onopen = () => {
        set({ connected: true });
      };

      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          if (data.type === "market_update" && data.markets) {
            set({ markets: data.markets });
          }
        } catch { }
      };

      ws.onclose = () => {
        set({ connected: false });
        reconnectTimer = setTimeout(connectWs, 3000);
      };

      ws.onerror = () => {
        ws?.close();
      };
    };

    connectWs();

    return () => {
      if (reconnectTimer) clearTimeout(reconnectTimer);
      ws?.close();
    };
  },
}));
