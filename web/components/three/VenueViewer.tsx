"use client";

import { useMemo, useState } from "react";
import dynamic from "next/dynamic";
import type { RenderSeat, Target, Obstacle, Section } from "@/lib/seatmap";
import { formatPrice } from "@/lib/merge";

// The 3D canvas is client-only and lazy-loaded so the heavy three.js bundle
// never blocks initial render or runs during SSR.
const CinemaCanvas = dynamic(() => import("./CinemaCanvas"), {
  ssr: false,
  loading: () => (
    <div className="flex h-full items-center justify-center text-muted">
      Loading 3D view…
    </div>
  ),
});

function webglAvailable(): boolean {
  if (typeof window === "undefined") return true;
  try {
    const c = document.createElement("canvas");
    return !!(
      window.WebGLRenderingContext &&
      (c.getContext("webgl") || c.getContext("experimental-webgl"))
    );
  } catch {
    return false;
  }
}

export function VenueViewer({
  seats,
  targets,
  obstacles,
  sections,
  tier,
}: {
  seats: RenderSeat[];
  targets: Target[];
  obstacles: Obstacle[];
  sections: Section[];
  tier: string;
}) {
  const [selected, setSelected] = useState<RenderSeat | null>(null);
  const [highlight, setHighlight] = useState<string | null>(null);
  const supportsWebGL = useMemo(webglAvailable, []);

  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_320px]">
      {/* Viewport */}
      <div className="relative h-[60vh] min-h-[420px] overflow-hidden rounded-[--radius] border border-line">
        {supportsWebGL ? (
          <CinemaCanvas
            seats={seats}
            targets={targets}
            obstacles={obstacles}
            selectedId={selected?.id ?? null}
            highlightSection={highlight}
            onSelect={setSelected}
          />
        ) : (
          <TwoDFallback seats={seats} onSelect={setSelected} />
        )}
        <span className="absolute left-3 top-3 rounded-full border border-line bg-midnight/80 px-3 py-1 text-xs text-muted">
          Geometry: <span className="text-gold">{tier}</span> — not a verified
          real-world view
        </span>
      </div>

      {/* Side panel */}
      <aside className="space-y-6">
        <div className="rounded-[--radius] border border-line bg-elevated/50 p-5">
          <h3 className="font-display text-lg text-ivory">Selected seat</h3>
          {selected ? (
            <dl className="mt-3 space-y-2 text-sm">
              <Row k="Section" v={selected.section_name} />
              <Row k="Row" v={selected.row_label} />
              <Row k="Seat" v={String(selected.seat_number)} />
              <Row
                k="Price"
                v={formatPrice(selected.price_cents, selected.currency)}
              />
              <Row k="Status" v={selected.status ?? "—"} />
              <Row
                k="Position"
                v={`(${selected.x.toFixed(1)}, ${selected.y.toFixed(1)}, ${selected.z.toFixed(1)})`}
              />
            </dl>
          ) : (
            <p className="mt-3 text-sm text-muted">
              Click a seat in the 3D view to inspect it.
            </p>
          )}
        </div>

        <div className="rounded-[--radius] border border-line bg-elevated/50 p-5">
          <h3 className="font-display text-lg text-ivory">Sections</h3>
          <ul className="mt-3 space-y-1.5">
            {sections.map((s) => (
              <li key={s.id}>
                <button
                  onMouseEnter={() => setHighlight(s.id)}
                  onMouseLeave={() => setHighlight(null)}
                  className="flex w-full items-center gap-2 rounded px-2 py-1 text-left text-sm text-muted transition-colors hover:bg-charcoal/60 hover:text-ivory"
                >
                  <span
                    className="inline-block h-3 w-3 rounded-sm"
                    style={{ backgroundColor: s.display_color }}
                  />
                  {s.name}
                </button>
              </li>
            ))}
          </ul>
          <p className="mt-3 text-xs text-muted">Hover to highlight a section.</p>
        </div>
      </aside>
    </div>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex justify-between">
      <dt className="text-muted">{k}</dt>
      <dd className="text-ivory">{v}</dd>
    </div>
  );
}

// Accessible 2D fallback for devices without WebGL.
function TwoDFallback({
  seats,
  onSelect,
}: {
  seats: RenderSeat[];
  onSelect: (s: RenderSeat) => void;
}) {
  return (
    <div className="h-full overflow-auto bg-midnight p-4">
      <p className="mb-3 text-sm text-muted">
        3D is unavailable on this device — showing a 2D seat list.
      </p>
      <div className="flex flex-wrap gap-1.5">
        {seats.map((s) => (
          <button
            key={s.id}
            onClick={() => onSelect(s)}
            title={`${s.section_name} ${s.row_label}${s.seat_number}`}
            className="h-6 w-6 rounded-sm text-[10px] text-midnight"
            style={{
              backgroundColor:
                s.status === "booked" || s.status === "held"
                  ? "#3a3b40"
                  : s.section_color,
            }}
          >
            {s.seat_number}
          </button>
        ))}
      </div>
    </div>
  );
}
