# Project Vision — Scorsese

## 1. One-line
A luxury-grade, independent 3D ticketing platform where customers **preview the simulated view from a seat before booking it**.

## 2. Problem
Conventional ticketing (BookMyShow, District, Ticketmaster, etc.) sells seats as flat 2D maps. Customers pick a seat blind and discover the real experience only on arrival — obstructed views, bad angles, too close/too far. There is no trustworthy way to answer *"what will I actually see from seat H14?"*

## 3. Product philosophy
> **"See your seat before you book it."**

Scorsese renders the venue in 3D, lets a customer stand (virtually) at a specific seat's eye height, look toward the screen/stage/pitch, and judge the view — supported by an explainable seat-quality score and side-by-side comparison.

## 4. Target venues
- Cinemas / movie theatres
- Cricket stadiums
- Football stadiums
- Other sports venues
- Concert arenas / event venues

## 5. Primary user journeys
1. **Discover** an event (movie, match, concert) → pick a showing.
2. **Explore** the venue in 3D (overview → section → seat).
3. **Preview** the first-person simulated view from a candidate seat.
4. **Evaluate & compare** seats via quality scores (visibility, angle, distance, elevation, obstruction) and Best View / Best Value recommendations.
5. **Book** — hold → pay (mock in dev) → confirm → QR ticket.
6. **Manage** — booking history, favorites, profile.

Plus an **Admin** journey: provision venues, upload/calibrate 3D models, define sections/seats/geometry, create events & schedules, manage inventory/pricing, review bookings, users, and audit logs.

## 6. Design ambition
A **premium, luxury** feel — deep charcoal/midnight surfaces, warm ivory type, champagne-gold accents, restrained motion. Not a generic ticket-booking clone. (See [SYSTEM_ARCHITECTURE](SYSTEM_ARCHITECTURE.md) §Frontend and the design-token section.)

## 7. Scope honesty — what is real vs. simulated
Scorsese makes a strong but **honest** claim. We must never present an approximate simulated view as a verified real-world photograph.

| Geometry tier | Meaning | UI label |
|---------------|---------|----------|
| `approximate` | Parametric/generated model, uncalibrated | "Approximate preview" |
| `calibrated` | Model dimensions matched to venue blueprints/survey | "Calibrated model" |
| `verified` | Calibrated **and** cross-checked against on-site reference photos | "Verified geometry" |

Every seat preview surfaces its tier. Scores are **deterministic geometry calculations**, not ML predictions — we will not claim an ML model exists where none does.

## 8. Non-goals (initial)
- Real commercial ticket inventory partnerships (BookMyShow/District integration). We reproduce *legitimate, publicly observable* UX independently; we do **not** use their private/unauthorized APIs.
- Real payment capture. Dev uses a mock provider behind a stable interface; a real provider is a documented, server-side-only swap.
- Native mobile apps (responsive web only for now).
- Social features, resale/secondary market, dynamic surge pricing.

## 9. Success criteria
See [DEVELOPMENT_ROADMAP](DEVELOPMENT_ROADMAP.md) acceptance criteria and the Definition of Done. In short: full user journey works end-to-end, double-booking is provably prevented, admin APIs enforce server-side authz, 3D preview is distinct per seat, scores are deterministic & testable, no secrets exposed, docs accurate.

## 10. Ethics & legal guardrails
- No scraping of proprietary assets or private APIs.
- No reverse-engineering to bypass auth, payments, or copy assets.
- PII treated as sensitive from day one even while using mock data.
- Honest labeling of simulated vs. verified views.
