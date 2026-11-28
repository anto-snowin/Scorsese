import Link from "next/link";

const venueTypes = [
  { name: "Cinemas", detail: "Every raked row, every sightline to the screen." },
  { name: "Cricket Stadiums", detail: "From the boundary rope to the top tier." },
  { name: "Football Stadiums", detail: "Pitch-side intensity or the tactician's view." },
  { name: "Concert Arenas", detail: "Stage-front energy, judged before you buy." },
];

const steps = [
  {
    k: "01",
    title: "Explore in 3D",
    body: "Move through the venue in an interactive 3D model — overview, section, then the seat itself.",
  },
  {
    k: "02",
    title: "Preview the view",
    body: "Stand at the seat's eye height and look toward the screen, stage, or pitch. See what you'll actually see.",
  },
  {
    k: "03",
    title: "Compare & book",
    body: "Weigh visibility, angle, and distance with an explainable seat score, then book with confidence.",
  },
];

export default function Home() {
  return (
    <main className="flex-1">
      {/* Header */}
      <header className="border-b border-line/60">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-5">
          <span className="font-display text-xl tracking-wide text-ivory">
            Scorsese
          </span>
          <nav className="hidden gap-8 text-sm text-muted sm:flex">
            <Link className="transition-colors hover:text-ivory" href="#how">
              How it works
            </Link>
            <Link className="transition-colors hover:text-ivory" href="#venues">
              Venues
            </Link>
          </nav>
          <Link
            href="/login"
            className="rounded-[--radius] border border-gold/40 px-4 py-2 text-sm text-gold transition-colors hover:border-gold hover:bg-gold/10"
          >
            Sign in
          </Link>
        </div>
      </header>

      {/* Hero */}
      <section className="relative overflow-hidden">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 opacity-70"
          style={{
            background:
              "radial-gradient(60% 50% at 50% -10%, rgba(201,162,75,0.14), transparent 70%)",
          }}
        />
        <div className="mx-auto max-w-6xl px-4 py-28 text-center">
          <p className="mb-5 text-xs uppercase tracking-[0.3em] text-gold">
            3D Event Ticketing
          </p>
          <h1 className="font-display text-5xl leading-[1.05] text-ivory sm:text-7xl">
            See your seat
            <br />
            before you book it.
          </h1>
          <p className="mx-auto mt-7 max-w-xl text-lg text-muted">
            Scorsese renders every venue in 3D and simulates the real viewing
            perspective from any seat — so you book the experience, not a guess.
          </p>
          <div className="mt-10 flex items-center justify-center gap-4">
            <Link
              href="#venues"
              className="rounded-[--radius] bg-gold px-6 py-3 text-sm font-medium text-midnight transition-transform hover:-translate-y-0.5"
            >
              Explore venues
            </Link>
            <Link
              href="#how"
              className="rounded-[--radius] border border-line px-6 py-3 text-sm text-ivory transition-colors hover:border-gold/50"
            >
              How it works
            </Link>
          </div>
        </div>
      </section>

      {/* How it works */}
      <section id="how" className="border-t border-line/60 bg-charcoal/40">
        <div className="mx-auto max-w-6xl px-4 py-24">
          <h2 className="font-display text-3xl text-ivory">How it works</h2>
          <div className="mt-12 grid gap-6 md:grid-cols-3">
            {steps.map((s) => (
              <div
                key={s.k}
                className="rounded-[--radius] border border-line bg-elevated/60 p-7 transition-colors hover:border-gold/40"
              >
                <span className="font-display text-2xl text-gold">{s.k}</span>
                <h3 className="mt-4 text-lg text-ivory">{s.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-muted">
                  {s.body}
                </p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Venues */}
      <section id="venues" className="border-t border-line/60">
        <div className="mx-auto max-w-6xl px-4 py-24">
          <h2 className="font-display text-3xl text-ivory">Built for every venue</h2>
          <p className="mt-3 max-w-xl text-muted">
            One engine, honestly calibrated geometry, and clear labels for what
            is approximate versus verified.
          </p>
          <div className="mt-12 grid gap-6 sm:grid-cols-2">
            {venueTypes.map((v) => (
              <div
                key={v.name}
                className="group flex items-center justify-between rounded-[--radius] border border-line bg-elevated/40 p-7 transition-colors hover:border-gold/40"
              >
                <div>
                  <h3 className="font-display text-xl text-ivory">{v.name}</h3>
                  <p className="mt-1 text-sm text-muted">{v.detail}</p>
                </div>
                <span className="text-gold opacity-0 transition-opacity group-hover:opacity-100">
                  →
                </span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-line/60">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 py-10 text-sm text-muted sm:flex-row">
          <span className="font-display text-ivory">Scorsese</span>
          <span>Phase 1 · Foundation. Nothing here is a verified real-world view.</span>
        </div>
      </footer>
    </main>
  );
}
