"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  api,
  ApiRequestError,
  type EventSummary,
  type ScheduleRef,
} from "@/lib/api";

export function EventDetailClient({ id }: { id: string }) {
  const [event, setEvent] = useState<EventSummary | null>(null);
  const [schedules, setSchedules] = useState<ScheduleRef[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api
      .getEvent(id)
      .then((r) => {
        setEvent(r.event);
        setSchedules(r.schedules);
      })
      .catch((e) =>
        setError(
          e instanceof ApiRequestError ? e.message : "Could not load event.",
        ),
      );
  }, [id]);

  return (
    <main className="mx-auto max-w-4xl px-4 py-12">
      <Link href="/events" className="text-sm text-muted hover:text-ivory">
        ← Events
      </Link>
      {error && <p className="mt-6 text-danger">{error}</p>}
      {!error && !event && <p className="mt-6 text-muted">Loading…</p>}
      {event && (
        <>
          <span className="mt-6 block text-xs uppercase tracking-[0.2em] text-gold">
            {event.category}
          </span>
          <h1 className="mt-2 font-display text-4xl text-ivory">
            {event.title}
          </h1>
          {event.venue_name && (
            <p className="mt-2 text-muted">
              {event.venue_name}
              {event.city ? ` · ${event.city}` : ""}
            </p>
          )}
          {event.description && (
            <p className="mt-6 max-w-2xl leading-relaxed text-muted">
              {event.description}
            </p>
          )}

          <h2 className="mt-12 font-display text-2xl text-ivory">Showings</h2>
          <div className="mt-4 space-y-3">
            {schedules.length === 0 && (
              <p className="text-muted">No showings scheduled yet.</p>
            )}
            {schedules.map((s) => (
              <div
                key={s.id}
                className="flex items-center justify-between rounded-[--radius] border border-line bg-elevated/50 p-5"
              >
                <div>
                  <p className="text-ivory">
                    {new Date(s.starts_at).toLocaleString()}
                  </p>
                  <p className="text-sm text-muted">{s.status}</p>
                </div>
                <Link
                  href={`/explore/${s.id}`}
                  className="rounded-[--radius] bg-gold px-5 py-2.5 text-sm font-medium text-midnight transition-transform hover:-translate-y-0.5"
                >
                  Explore seats in 3D
                </Link>
              </div>
            ))}
          </div>
        </>
      )}
    </main>
  );
}
