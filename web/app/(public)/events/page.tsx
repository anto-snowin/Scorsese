"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, type EventSummary, ApiRequestError } from "@/lib/api";

const categories = [
  { key: "", label: "All" },
  { key: "movie", label: "Movies" },
  { key: "cricket", label: "Cricket" },
  { key: "football", label: "Football" },
  { key: "concert", label: "Concerts" },
];

export default function EventsPage() {
  // Results are tagged with the category they belong to, so loading/current
  // state is derived rather than set synchronously inside the effect.
  const [result, setResult] = useState<{
    category: string;
    events: EventSummary[];
  } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [category, setCategory] = useState("");

  useEffect(() => {
    let cancelled = false;
    api
      .listEvents(category || undefined)
      .then((r) => !cancelled && setResult({ category, events: r.events }))
      .catch(
        (e) =>
          !cancelled &&
          setError(
            e instanceof ApiRequestError
              ? e.message
              : "Could not reach the server.",
          ),
      );
    return () => {
      cancelled = true;
    };
  }, [category]);

  function selectCategory(key: string) {
    setError(null);
    setCategory(key);
  }

  const events =
    result && result.category === category ? result.events : null;
  const loading = !error && events === null;

  return (
    <main className="mx-auto max-w-6xl px-4 py-16">
      <Link href="/" className="text-sm text-muted hover:text-ivory">
        ← Home
      </Link>
      <h1 className="mt-6 font-display text-4xl text-ivory">Discover events</h1>
      <p className="mt-2 text-muted">
        Browse what&apos;s on, then step inside the venue in 3D.
      </p>

      <div className="mt-8 flex flex-wrap gap-2">
        {categories.map((c) => (
          <button
            key={c.key}
            onClick={() => selectCategory(c.key)}
            className={`rounded-[--radius] border px-4 py-2 text-sm transition-colors ${
              category === c.key
                ? "border-gold bg-gold/10 text-gold"
                : "border-line text-muted hover:border-gold/40"
            }`}
          >
            {c.label}
          </button>
        ))}
      </div>

      <div className="mt-10">
        {error && <p className="text-danger">{error}</p>}
        {loading && <p className="text-muted">Loading events…</p>}
        {events && events.length === 0 && (
          <p className="text-muted">No events found in this category yet.</p>
        )}
        {events && events.length > 0 && (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {events.map((e) => (
              <Link
                key={e.id}
                href={`/events/${e.id}`}
                className="group flex flex-col rounded-[--radius] border border-line bg-elevated/50 p-6 transition-colors hover:border-gold/40"
              >
                <span className="text-xs uppercase tracking-[0.2em] text-gold">
                  {e.category}
                </span>
                <h2 className="mt-3 font-display text-xl text-ivory">
                  {e.title}
                </h2>
                {e.venue_name && (
                  <p className="mt-2 text-sm text-muted">
                    {e.venue_name}
                    {e.city ? ` · ${e.city}` : ""}
                  </p>
                )}
                <span className="mt-4 text-sm text-gold opacity-0 transition-opacity group-hover:opacity-100">
                  View & explore seats →
                </span>
              </Link>
            ))}
          </div>
        )}
      </div>
    </main>
  );
}
