"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, ApiRequestError, type Me } from "@/lib/api";

export default function ProfilePage() {
  const router = useRouter();
  const [me, setMe] = useState<Me | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api
      .me()
      .then((u) => !cancelled && setMe(u))
      .catch((e) => {
        if (cancelled) return;
        if (e instanceof ApiRequestError && e.status === 401) {
          router.push("/login");
          return;
        }
        setError("Could not load your profile.");
      });
    return () => {
      cancelled = true;
    };
  }, [router]);

  return (
    <main className="mx-auto max-w-2xl px-4 py-16">
      <h1 className="font-display text-4xl text-ivory">Your profile</h1>
      {error && <p className="mt-6 text-danger">{error}</p>}
      {!error && !me && <p className="mt-6 text-muted">Loading…</p>}
      {me && (
        <div className="mt-8 space-y-6">
          <div className="rounded-[--radius] border border-line bg-elevated/50 p-6">
            <dl className="space-y-3 text-sm">
              <div className="flex justify-between">
                <dt className="text-muted">Email</dt>
                <dd className="text-ivory">{me.email}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-muted">Roles</dt>
                <dd className="text-ivory">{me.roles.join(", ") || "customer"}</dd>
              </div>
            </dl>
          </div>
          <div className="flex gap-3">
            <Link
              href="/bookings"
              className="rounded-[--radius] bg-gold px-5 py-2.5 text-sm font-medium text-midnight"
            >
              My bookings
            </Link>
            <Link
              href="/events"
              className="rounded-[--radius] border border-line px-5 py-2.5 text-sm text-ivory hover:border-gold/50"
            >
              Browse events
            </Link>
          </div>
        </div>
      )}
    </main>
  );
}
