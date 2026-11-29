"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, ApiRequestError } from "@/lib/api";
import { mergeSeats } from "@/lib/merge";
import type {
  RenderSeat,
  Target,
  Obstacle,
  Section,
  VenueSeatMap,
} from "@/lib/seatmap";
import { VenueViewer } from "@/components/three/VenueViewer";

export function ExploreClient({ scheduleId }: { scheduleId: string }) {
  const [data, setData] = useState<{
    seats: RenderSeat[];
    targets: Target[];
    obstacles: Obstacle[];
    sections: Section[];
    venue: VenueSeatMap["venue"];
  } | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const inventory = await api.getScheduleSeatmap(scheduleId);
        const venueMap = await api.getVenueSeatmap(inventory.venue_id);
        if (cancelled) return;
        setData({
          seats: mergeSeats(venueMap, inventory),
          targets: venueMap.targets,
          obstacles: venueMap.obstacles,
          sections: venueMap.sections,
          venue: venueMap.venue,
        });
      } catch (e) {
        if (!cancelled)
          setError(
            e instanceof ApiRequestError
              ? e.message
              : "Could not load the venue.",
          );
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [scheduleId]);

  return (
    <main className="mx-auto max-w-6xl px-4 py-10">
      <Link href="/events" className="text-sm text-muted hover:text-ivory">
        ← Back to events
      </Link>

      {error && <p className="mt-6 text-danger">{error}</p>}
      {!error && !data && <p className="mt-6 text-muted">Loading venue…</p>}

      {data && (
        <>
          <div className="mb-6 mt-4">
            <h1 className="font-display text-3xl text-ivory">
              {data.venue.name}
            </h1>
            <p className="mt-1 text-muted">
              {data.venue.city} · {data.seats.length} seats · Explore in 3D and
              pick your view.
            </p>
          </div>
          <VenueViewer
            seats={data.seats}
            targets={data.targets}
            obstacles={data.obstacles}
            sections={data.sections}
            tier={data.venue.geometry_tier}
            scheduleId={scheduleId}
          />
        </>
      )}
    </main>
  );
}
