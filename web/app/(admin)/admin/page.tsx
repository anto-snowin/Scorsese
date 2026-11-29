"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, ApiRequestError } from "@/lib/api";

type Stats = Record<string, number>;
type Venue = { id: string; name: string; type: string; status: string };
type AdminUser = { id: string; email: string; status: string };

export default function AdminPage() {
  const router = useRouter();
  const [stats, setStats] = useState<Stats | null>(null);
  const [venues, setVenues] = useState<Venue[]>([]);
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [denied, setDenied] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [s, v, u] = await Promise.all([
          api.adminStats(),
          api.adminVenues(),
          api.adminUsers(),
        ]);
        if (cancelled) return;
        setStats(s.stats);
        setVenues(v.venues);
        setUsers(u.users);
      } catch (e) {
        if (cancelled) return;
        if (e instanceof ApiRequestError && e.status === 401) {
          router.push("/login");
          return;
        }
        if (e instanceof ApiRequestError && e.status === 403) {
          setDenied(true);
          return;
        }
        setError("Could not load the admin dashboard.");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [router]);

  if (denied) {
    return (
      <main className="mx-auto max-w-2xl px-4 py-24 text-center">
        <h1 className="font-display text-3xl text-ivory">Access restricted</h1>
        <p className="mt-3 text-muted">
          This area is for administrators only.
        </p>
        <Link href="/" className="mt-6 inline-block text-gold hover:underline">
          Return home
        </Link>
      </main>
    );
  }

  return (
    <main className="mx-auto max-w-6xl px-4 py-12">
      <h1 className="font-display text-4xl text-ivory">Admin dashboard</h1>
      {error && <p className="mt-6 text-danger">{error}</p>}

      {/* Stats */}
      <div className="mt-8 grid gap-4 sm:grid-cols-3">
        {stats
          ? Object.entries(stats).map(([k, v]) => (
              <div
                key={k}
                className="rounded-[--radius] border border-line bg-elevated/50 p-6"
              >
                <p className="text-sm capitalize text-muted">{k}</p>
                <p className="mt-2 font-display text-3xl text-gold">{v}</p>
              </div>
            ))
          : !error && <p className="text-muted">Loading…</p>}
      </div>

      {/* Venues */}
      <section className="mt-12">
        <h2 className="font-display text-2xl text-ivory">Venues</h2>
        <div className="mt-4 overflow-hidden rounded-[--radius] border border-line">
          <table className="w-full text-left text-sm">
            <thead className="bg-charcoal/60 text-muted">
              <tr>
                <th className="px-4 py-3">Name</th>
                <th className="px-4 py-3">Type</th>
                <th className="px-4 py-3">Status</th>
              </tr>
            </thead>
            <tbody>
              {venues.map((v) => (
                <tr key={v.id} className="border-t border-line">
                  <td className="px-4 py-3 text-ivory">{v.name}</td>
                  <td className="px-4 py-3 text-muted">{v.type}</td>
                  <td className="px-4 py-3 text-muted">{v.status}</td>
                </tr>
              ))}
              {venues.length === 0 && (
                <tr>
                  <td className="px-4 py-3 text-muted" colSpan={3}>
                    No venues yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>

      {/* Users */}
      <section className="mt-12">
        <h2 className="font-display text-2xl text-ivory">Users</h2>
        <div className="mt-4 overflow-hidden rounded-[--radius] border border-line">
          <table className="w-full text-left text-sm">
            <thead className="bg-charcoal/60 text-muted">
              <tr>
                <th className="px-4 py-3">Email</th>
                <th className="px-4 py-3">Status</th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id} className="border-t border-line">
                  <td className="px-4 py-3 text-ivory">{u.email}</td>
                  <td className="px-4 py-3 text-muted">{u.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </main>
  );
}
