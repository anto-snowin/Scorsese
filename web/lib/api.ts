// Typed client for the Scorsese API. Only the PUBLIC base URL is used here;
// no secrets ever reach the browser. Session auth rides on an HttpOnly cookie
// set by the backend, so requests include credentials.

const BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") ??
  "http://localhost:8080";

export type ApiError = { code: string; message: string };

export class ApiRequestError extends Error {
  code: string;
  status: number;
  constructor(status: number, err: ApiError) {
    super(err.message);
    this.code = err.code;
    this.status = status;
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const res = await fetch(`${BASE}/api/v1${path}`, {
    ...options,
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(options.headers ?? {}) },
  });

  const text = await res.text();
  const body = text ? JSON.parse(text) : null;

  if (!res.ok) {
    const err: ApiError = body?.error ?? {
      code: "unknown",
      message: "Something went wrong.",
    };
    throw new ApiRequestError(res.status, err);
  }
  return body as T;
}

export type User = { id: string; email: string };
export type Me = { id: string; email: string; roles: string[] };

export type EventSummary = {
  id: string;
  title: string;
  category: string;
  description: string;
  venue_name?: string;
  city?: string;
};

export const api = {
  listEvents: (category?: string, city?: string) => {
    const p = new URLSearchParams();
    if (category) p.set("category", category);
    if (city) p.set("city", city);
    const qs = p.toString();
    return request<{ events: EventSummary[] }>(`/events${qs ? `?${qs}` : ""}`);
  },
  register: (email: string, password: string) =>
    request<User>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  login: (email: string, password: string) =>
    request<User>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  logout: () => request<{ status: string }>("/auth/logout", { method: "POST" }),
  me: () => request<Me>("/me"),

  getEvent: (id: string) =>
    request<{ event: EventSummary; schedules: ScheduleRef[] }>(`/events/${id}`),
  getVenueSeatmap: (venueId: string) =>
    request<import("./seatmap").VenueSeatMap>(`/venues/${venueId}/seatmap`),
  getScheduleSeatmap: (scheduleId: string) =>
    request<import("./seatmap").ScheduleInventory>(
      `/schedules/${scheduleId}/seatmap`,
    ),
  getSeatView: (seatId: string) =>
    request<import("./seatmap").ViewScore>(`/seats/${seatId}/view`),

  // Booking flow (requires an authenticated session cookie).
  createHold: (scheduleId: string, eventSeatIds: string[]) =>
    request<{ holds: { id: string; event_seat_id: string }[] }>(
      `/schedules/${scheduleId}/holds`,
      { method: "POST", body: JSON.stringify({ seat_ids: eventSeatIds }) },
    ),
  createBooking: (holdIds: string[], idempotencyKey: string) =>
    request<Booking>("/bookings", {
      method: "POST",
      headers: { "Idempotency-Key": idempotencyKey },
      body: JSON.stringify({ hold_ids: holdIds }),
    }),
  payBooking: (bookingId: string, idempotencyKey: string) =>
    request<Booking>(`/bookings/${bookingId}/pay`, {
      method: "POST",
      headers: { "Idempotency-Key": idempotencyKey },
    }),
  myBookings: () => request<{ bookings: Booking[] }>("/me/bookings"),

  // Admin (server enforces RBAC; these 401/403 for non-admins).
  adminStats: () =>
    request<{ stats: Record<string, number> }>("/admin/stats"),
  adminVenues: () =>
    request<{ venues: { id: string; name: string; type: string; status: string }[] }>(
      "/admin/venues",
    ),
  adminUsers: () =>
    request<{ users: { id: string; email: string; status: string }[] }>(
      "/admin/users",
    ),

  getRecommendations: (
    scheduleId: string,
    mode: "best_view" | "best_value",
    budgetCents?: number,
    limit = 6,
  ) => {
    const p = new URLSearchParams({ mode, limit: String(limit) });
    if (budgetCents && budgetCents > 0) p.set("budget", String(budgetCents));
    return request<{ mode: string; recommendations: Recommendation[] }>(
      `/schedules/${scheduleId}/recommendations?${p.toString()}`,
    );
  },
};

export type Recommendation = {
  seat_id: string;
  event_seat_id: string;
  row_label: string;
  seat_number: number;
  price_cents: number;
  currency: string;
  overall: number;
  value_score: number;
  reasons: string[];
};

export type Ticket = { id: string; qr_token: string };
export type Booking = {
  id: string;
  status: string;
  total_cents: number;
  currency: string;
  created_at: string;
  tickets?: Ticket[];
};

export type ScheduleRef = {
  id: string;
  starts_at: string;
  status: string;
};
