"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, ApiRequestError, type Booking } from "@/lib/api";
import { formatPrice } from "@/lib/merge";

export default function BookingsPage() {
  const router = useRouter();
  const [bookings, setBookings] = useState<Booking[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api
      .myBookings()
      .then((r) => !cancelled && setBookings(r.bookings))
      .catch((e) => {
        if (cancelled) return;
        if (e instanceof ApiRequestError && e.status === 401) {
          router.push("/login");
          return;
        }
        setError("Could not load your bookings.");
      });
    return () => {
      cancelled = true;
    };
  }, [router]);

  return (
    <main className="mx-auto max-w-3xl px-4 py-16">
      <Link href="/events" className="text-sm text-muted hover:text-ivory">
        ← Events
      </Link>
      <h1 className="mt-6 font-display text-4xl text-ivory">Your bookings</h1>

      {error && <p className="mt-6 text-danger">{error}</p>}
      {!error && bookings === null && (
        <p className="mt-6 text-muted">Loading…</p>
      )}
      {bookings && bookings.length === 0 && (
        <p className="mt-6 text-muted">You have no bookings yet.</p>
      )}
      {bookings && bookings.length > 0 && (
        <div className="mt-8 space-y-3">
          {bookings.map((b) => (
            <div
              key={b.id}
              className="flex items-center justify-between rounded-[--radius] border border-line bg-elevated/50 p-5"
            >
              <div>
                <p className="text-ivory">
                  {formatPrice(b.total_cents, b.currency)}
                </p>
                <p className="text-sm text-muted">
                  {new Date(b.created_at).toLocaleString()}
                </p>
              </div>
              <span
                className={`rounded-full px-3 py-1 text-xs ${
                  b.status === "confirmed"
                    ? "bg-gold/15 text-gold"
                    : "bg-charcoal text-muted"
                }`}
              >
                {b.status}
              </span>
            </div>
          ))}
        </div>
      )}
    </main>
  );
}
