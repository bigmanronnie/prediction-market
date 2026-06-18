"use client";

import { useEffect, useRef } from "react";
import { createChart, ColorType, LineSeries } from "lightweight-charts";
import type { PricePoint } from "@/lib/api";

interface Props {
  data: PricePoint[];
}

export default function PriceChart({ data }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!containerRef.current || data.length < 2) return;

    const chart = createChart(containerRef.current, {
      layout: {
        background: { type: ColorType.Solid, color: "transparent" },
        textColor: "#52525b",
        fontSize: 10,
      },
      grid: {
        vertLines: { color: "#1c1c1f" },
        horzLines: { color: "#1c1c1f" },
      },
      width: containerRef.current.clientWidth,
      height: 240,
      rightPriceScale: {
        borderVisible: false,
        scaleMargins: { top: 0.1, bottom: 0.1 },
      },
      timeScale: {
        borderVisible: false,
        visible: true,
        tickMarkFormatter: (ts: number) => {
          const d = new Date(ts * 1000);
          return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
        },
      },
      crosshair: {
        vertLine: { color: "#3f3f46", width: 1, style: 2 },
        horzLine: { color: "#3f3f46", width: 1, style: 2 },
      },
      handleScroll: false,
      handleScale: false,
    });

    const yesSeries = chart.addSeries(LineSeries, {
      color: "#00c853",
      lineWidth: 2,
      priceFormat: { type: "price", precision: 0, minMove: 1 },
      lastValueVisible: true,
      priceLineVisible: false,
      crosshairMarkerVisible: true,
      crosshairMarkerRadius: 4,
    });

    const noSeries = chart.addSeries(LineSeries, {
      color: "#ff1744",
      lineWidth: 2,
      priceFormat: { type: "price", precision: 0, minMove: 1 },
      lastValueVisible: true,
      priceLineVisible: false,
      crosshairMarkerVisible: true,
      crosshairMarkerRadius: 4,
    });

    const yesData = data.map((p) => ({
      time: Math.floor(new Date(p.timestamp).getTime() / 1000) as any,
      value: p.yes_price,
    }));

    const noData = data.map((p) => ({
      time: Math.floor(new Date(p.timestamp).getTime() / 1000) as any,
      value: p.no_price,
    }));

    yesSeries.setData(yesData);
    noSeries.setData(noData);
    chart.timeScale().fitContent();

    const handleResize = () => {
      if (containerRef.current) {
        chart.applyOptions({ width: containerRef.current.clientWidth });
      }
    };

    window.addEventListener("resize", handleResize);
    return () => {
      window.removeEventListener("resize", handleResize);
      chart.remove();
    };
  }, [data]);

  if (data.length < 2) {
    return (
      <div className="h-[240px] flex items-center justify-center text-xs text-neutral-600">
        Not enough data for chart
      </div>
    );
  }

  return <div ref={containerRef} className="w-full" />;
}
