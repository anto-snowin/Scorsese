"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, type Me } from "@/lib/api";

export function SiteHeader() {
  const router = useRouter();
  const [me, setMe] = useState<Me | null>(null);
  const [checked, setChecked] = useState(false);

  useEffect(() => {
    let cancelled = false;
    api
      .me()
      .then((u) => !cancelled && setMe(u))
      .catch(() => !cancelled && setMe(null))
      .finally(() => !cancelled && setChecked(true));
    return () => {
      cancelled = true;
    };
  }, []);

  const isAdmin =
    me?.roles?.some((r) => r === "venue_admin" || r === "super_admin") ?? false;

  async function logout() {
    try {
      await api.logout();
    } catch {
      /* ignore */
    }
    setMe(null);
    router.push("/");
    router.refresh();
  }

  return (
    <header className="sticky top-0 z-50 border-b border-line/60 bg-midnight/80 backdrop-blur">
      <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4">
        <Link href="/" className="font-display text-xl tracking-wide text-ivory">
          Scorsese
        </Link>
        <nav className="flex items-center gap-5 text-sm">
          <Link className="text-muted transition-colors hover:text-ivory" href="/events">
            Events
          </Link>
          {me && (
            <Link className="text-muted transition-colors hover:text-ivory" href="/bookings">
              Bookings
            </Link>
          )}
          {isAdmin && (
            <Link className="text-muted transition-colors hover:text-ivory" href="/admin">
              Admin
            </Link>
          )}
          {/* Auth actions (render only once we've checked, to avoid a flash) */}
          {checked &&
            (me ? (
              <>
                <Link className="text-muted transition-colors hover:text-ivory" href="/profile">
                  {me.email.split("@")[0]}
                </Link>
                <button
                  onClick={logout}
                  className="rounded-[--radius] border border-line px-3 py-1.5 text-ivory transition-colors hover:border-gold/50"
                >
                  Sign out
                </button>
              </>
            ) : (
              <Link
                href="/login"
                className="rounded-[--radius] border border-gold/40 px-4 py-1.5 text-gold transition-colors hover:border-gold hover:bg-gold/10"
              >
                Sign in
              </Link>
            ))}
        </nav>
      </div>
    </header>
  );
}
