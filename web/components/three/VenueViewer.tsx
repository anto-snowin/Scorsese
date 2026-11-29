"use client";

import { useEffect, useMemo, useState } from "react";
import dynamic from "next/dynamic";
import { useRouter } from "next/navigation";
import type {
  RenderSeat,
  Target,
  Obstacle,
  Section,
  ViewScore,
} from "@/lib/seatmap";
import type { Preview } from "./VenueCanvas";
import {
  api,
  ApiRequestError,
  type Booking,
  type Recommendation,
} from "@/lib/api";
import { formatPrice } from "@/lib/merge";

// The 3D canvas is client-only and lazy-loaded so the heavy three.js bundle
// never blocks initial render or runs during SSR.
const VenueCanvas = dynamic(() => import("./VenueCanvas"), {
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
  scheduleId,
}: {
  seats: RenderSeat[];
  targets: Target[];
  obstacles: Obstacle[];
  sections: Section[];
  tier: string;
  scheduleId: string;
}) {
  const router = useRouter();
  const [selected, setSelected] = useState<RenderSeat | null>(null);
  const [highlight, setHighlight] = useState<string | null>(null);
  const [score, setScore] = useState<ViewScore | null>(null);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [booking, setBooking] = useState<Booking | null>(null);
  const [bookingBusy, setBookingBusy] = useState(false);
  const [bookingError, setBookingError] = useState<string | null>(null);
  const [recs, setRecs] = useState<Recommendation[] | null>(null);
  const [recMode, setRecMode] = useState<"best_view" | "best_value">(
    "best_view",
  );
  const [compare, setCompare] = useState<
    { seat: RenderSeat; score: ViewScore }[]
  >([]);
  const supportsWebGL = useMemo(() => webglAvailable(), []);

  function addToCompare() {
    if (!selected || !score) return;
    setCompare((prev) => {
      if (prev.some((c) => c.seat.id === selected.id) || prev.length >= 4) {
        return prev;
      }
      return [...prev, { seat: selected, score }];
    });
  }

  const seatById = useMemo(
    () => new Map(seats.map((s) => [s.id, s])),
    [seats],
  );

  // Fetch recommendations whenever the mode changes.
  useEffect(() => {
    let cancelled = false;
    api
      .getRecommendations(scheduleId, recMode, undefined, 6)
      .then((r) => !cancelled && setRecs(r.recommendations))
      .catch(() => !cancelled && setRecs([]));
    return () => {
      cancelled = true;
    };
  }, [scheduleId, recMode]);

  function selectBySeatId(seatId: string) {
    const seat = seatById.get(seatId);
    if (seat) handleSelect(seat);
  }

  // Hold -> book -> pay, each step idempotent on the server.
  async function bookSeat(seat: RenderSeat) {
    if (!seat.event_seat_id) return;
    setBookingBusy(true);
    setBookingError(null);
    try {
      const { holds } = await api.createHold(scheduleId, [seat.event_seat_id]);
      const key = crypto.randomUUID();
      const created = await api.createBooking(
        holds.map((h) => h.id),
        key,
      );
      const confirmed = await api.payBooking(created.id, crypto.randomUUID());
      setBooking(confirmed);
    } catch (e) {
      if (e instanceof ApiRequestError && e.status === 401) {
        router.push("/login");
        return;
      }
      setBookingError(
        e instanceof ApiRequestError
          ? e.message
          : "Booking failed. Please try again.",
      );
    } finally {
      setBookingBusy(false);
    }
  }

  const primaryTarget = targets.find((t) =>
    ["screen", "stage", "pitch", "goal"].includes(t.kind),
  );

  // Loading is derived, not stored: true while the current seat has no score yet.
  const scoreLoading =
    !!selected && (!score || score.seat_id !== selected.id);

  // Selecting a seat clears the previous score (avoids a stale flash) and the
  // effect below fetches the new one.
  function handleSelect(seat: RenderSeat) {
    setSelected(seat);
    setScore(null);
  }

  // Fetch the deterministic view score whenever the selected seat changes.
  // setScore runs only inside async callbacks (no synchronous setState here).
  useEffect(() => {
    if (!selected) return;
    const seatId = selected.id;
    let cancelled = false;
    api
      .getSeatView(seatId)
      .then((s) => !cancelled && setScore(s))
      .catch(() => !cancelled && setScore(null));
    return () => {
      cancelled = true;
    };
  }, [selected]);

  function enterPreview() {
    if (!selected || !primaryTarget) return;
    setPreview({
      eye: [selected.x, selected.y + selected.eye_height, selected.z],
      target: [primaryTarget.x, primaryTarget.y, primaryTarget.z],
    });
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_320px]">
      {/* Viewport */}
      <div className="relative h-[60vh] min-h-[420px] overflow-hidden rounded-[--radius] border border-line">
        {supportsWebGL ? (
          <VenueCanvas
            seats={seats}
            targets={targets}
            obstacles={obstacles}
            selectedId={selected?.id ?? null}
            highlightSection={highlight}
            onSelect={handleSelect}
            preview={preview}
          />
        ) : (
          <TwoDFallback seats={seats} onSelect={handleSelect} />
        )}
        <span className="absolute left-3 top-3 rounded-full border border-line bg-midnight/80 px-3 py-1 text-xs text-muted">
          Geometry: <span className="text-gold">{tier}</span> — not a verified
          real-world view
        </span>
        {preview && (
          <div className="absolute right-3 top-3 flex items-center gap-2">
            <span className="rounded-full border border-gold/40 bg-midnight/80 px-3 py-1 text-xs text-gold">
              First-person preview · drag to look around
            </span>
            <button
              onClick={() => setPreview(null)}
              className="rounded-full border border-line bg-midnight/80 px-3 py-1 text-xs text-ivory hover:border-gold/50"
            >
              Exit preview
            </button>
          </div>
        )}
      </div>

      {/* Side panel */}
      <aside className="space-y-6">
        {booking && (
          <div className="rounded-[--radius] border border-gold/50 bg-gold/10 p-5">
            <h3 className="font-display text-lg text-gold">
              Booking {booking.status === "confirmed" ? "confirmed" : booking.status}
            </h3>
            <p className="mt-1 text-sm text-muted">
              {formatPrice(booking.total_cents, booking.currency)} ·{" "}
              {booking.tickets?.length ?? 0} ticket(s)
            </p>
            {booking.tickets?.map((t) => (
              <div key={t.id} className="mt-3">
                <p className="text-xs text-muted">Ticket / QR code</p>
                <code className="mt-1 block break-all rounded bg-midnight px-3 py-2 text-xs text-ivory">
                  {t.qr_token}
                </code>
              </div>
            ))}
            <button
              onClick={() => setBooking(null)}
              className="mt-4 w-full rounded-[--radius] border border-line px-4 py-2 text-sm text-ivory hover:border-gold/50"
            >
              Done
            </button>
          </div>
        )}
        <div className="rounded-[--radius] border border-line bg-elevated/50 p-5">
          <h3 className="font-display text-lg text-ivory">Selected seat</h3>
          {selected ? (
            <>
              <dl className="mt-3 space-y-2 text-sm">
                <Row k="Section" v={selected.section_name} />
                <Row k="Row" v={selected.row_label} />
                <Row k="Seat" v={String(selected.seat_number)} />
                <Row
                  k="Price"
                  v={formatPrice(selected.price_cents, selected.currency)}
                />
                <Row k="Status" v={selected.status ?? "—"} />
              </dl>

              {/* Deterministic view score */}
              <div className="mt-4 border-t border-line pt-4">
                {scoreLoading && (
                  <p className="text-sm text-muted">Scoring view…</p>
                )}
                {score && (
                  <>
                    <div className="flex items-baseline justify-between">
                      <span className="text-sm text-muted">Seat quality</span>
                      <span className="font-display text-2xl text-gold">
                        {score.overall}
                        <span className="text-sm text-muted">/100</span>
                      </span>
                    </div>
                    <div className="mt-3 space-y-1.5">
                      <Meter label="Visibility" value={score.visibility} />
                      <Meter label="Distance" value={score.distance_score} />
                      <Meter label="Angle" value={score.angle_score} />
                      <Meter label="Elevation" value={score.elevation_score} />
                    </div>
                    {score.obstructed && (
                      <p className="mt-3 rounded border border-danger/40 bg-danger/10 px-3 py-2 text-xs text-danger">
                        View blocked by {score.obstruction_label}.
                      </p>
                    )}
                    <p className="mt-3 text-xs text-muted">
                      {score.distance_m} m away · {score.viewing_angle_deg}°
                      off-axis · {score.elevation_deg}° elevation
                    </p>
                  </>
                )}
              </div>

              <div className="mt-4 flex gap-2">
                <button
                  onClick={enterPreview}
                  disabled={!primaryTarget}
                  className="flex-1 rounded-[--radius] border border-gold/50 px-4 py-2.5 text-sm font-medium text-gold transition-colors hover:bg-gold/10 disabled:opacity-50"
                >
                  Preview view
                </button>
                <button
                  onClick={addToCompare}
                  disabled={!score || compare.length >= 4}
                  title="Add to comparison"
                  className="rounded-[--radius] border border-line px-4 py-2.5 text-sm text-ivory transition-colors hover:border-gold/50 disabled:opacity-50"
                >
                  + Compare
                </button>
              </div>

              {/* Booking */}
              {selected.status === "available" && selected.event_seat_id && (
                <button
                  onClick={() => bookSeat(selected)}
                  disabled={bookingBusy}
                  className="mt-2 w-full rounded-[--radius] bg-gold px-4 py-2.5 text-sm font-medium text-midnight transition-opacity disabled:opacity-60"
                >
                  {bookingBusy
                    ? "Booking…"
                    : `Book this seat · ${formatPrice(selected.price_cents, selected.currency)}`}
                </button>
              )}
              {selected.status && selected.status !== "available" && (
                <p className="mt-2 text-center text-xs text-muted">
                  This seat is {selected.status}.
                </p>
              )}
              {bookingError && (
                <p className="mt-2 text-sm text-danger">{bookingError}</p>
              )}
            </>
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

        {/* Recommendations */}
        <div className="rounded-[--radius] border border-line bg-elevated/50 p-5">
          <h3 className="font-display text-lg text-ivory">Recommended seats</h3>
          <div className="mt-3 flex gap-2">
            {(["best_view", "best_value"] as const).map((m) => (
              <button
                key={m}
                onClick={() => setRecMode(m)}
                className={`rounded-[--radius] border px-3 py-1.5 text-xs transition-colors ${
                  recMode === m
                    ? "border-gold bg-gold/10 text-gold"
                    : "border-line text-muted hover:border-gold/40"
                }`}
              >
                {m === "best_view" ? "Best view" : "Best value"}
              </button>
            ))}
          </div>
          <div className="mt-4 space-y-2">
            {recs === null && <p className="text-sm text-muted">Finding seats…</p>}
            {recs && recs.length === 0 && (
              <p className="text-sm text-muted">No available seats to recommend.</p>
            )}
            {recs?.map((r) => (
              <button
                key={r.event_seat_id}
                onClick={() => selectBySeatId(r.seat_id)}
                className="flex w-full items-center justify-between rounded-[--radius] border border-line px-3 py-2 text-left text-sm transition-colors hover:border-gold/40"
              >
                <span className="text-ivory">
                  {r.row_label}
                  {r.seat_number}
                </span>
                <span className="flex items-center gap-3 text-xs text-muted">
                  <span className="text-gold">{r.overall}/100</span>
                  <span>{formatPrice(r.price_cents, r.currency)}</span>
                </span>
              </button>
            ))}
          </div>
        </div>

        {/* Comparison */}
        {compare.length > 0 && (
          <div className="rounded-[--radius] border border-line bg-elevated/50 p-5">
            <div className="flex items-center justify-between">
              <h3 className="font-display text-lg text-ivory">Compare</h3>
              <button
                onClick={() => setCompare([])}
                className="text-xs text-muted hover:text-ivory"
              >
                Clear
              </button>
            </div>
            <div className="mt-3 space-y-2">
              {compare.map((c) => (
                <div
                  key={c.seat.id}
                  className="rounded-[--radius] border border-line p-3 text-sm"
                >
                  <div className="flex items-center justify-between">
                    <button
                      onClick={() => handleSelect(c.seat)}
                      className="text-ivory hover:text-gold"
                    >
                      {c.seat.section_name} {c.seat.row_label}
                      {c.seat.seat_number}
                    </button>
                    <span className="font-display text-gold">
                      {c.score.overall}
                    </span>
                  </div>
                  <p className="mt-1 text-xs text-muted">
                    {formatPrice(c.seat.price_cents, c.seat.currency)} ·{" "}
                    {c.score.distance_m} m ·{" "}
                    {c.score.obstructed ? "obstructed" : "clear view"}
                  </p>
                </div>
              ))}
            </div>
          </div>
        )}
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

function Meter({ label, value }: { label: string; value: number }) {
  const color =
    value >= 70 ? "var(--color-gold)" : value >= 40 ? "var(--color-bronze)" : "var(--color-danger)";
  return (
    <div>
      <div className="flex justify-between text-xs text-muted">
        <span>{label}</span>
        <span>{value}</span>
      </div>
      <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-charcoal">
        <div
          className="h-full rounded-full transition-all"
          style={{ width: `${Math.max(0, Math.min(100, value))}%`, backgroundColor: color }}
        />
      </div>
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
