import type {
  VenueSeatMap,
  ScheduleInventory,
  RenderSeat,
} from "./seatmap";

// Merge venue geometry with optional schedule inventory (price/status) into the
// render-ready seat list used by the 3D scene. Inventory is matched by seat_id.
export function mergeSeats(
  venue: VenueSeatMap,
  inventory?: ScheduleInventory,
): RenderSeat[] {
  const colorBySection = new Map(
    venue.sections.map((s) => [s.id, s.display_color]),
  );
  const nameBySection = new Map(venue.sections.map((s) => [s.id, s.name]));
  const invBySeat = new Map(
    (inventory?.seats ?? []).map((es) => [es.seat_id, es]),
  );

  return venue.seats.map((g) => {
    const inv = invBySeat.get(g.id);
    return {
      ...g,
      section_color: colorBySection.get(g.section_id) ?? "#C9A24B",
      section_name: nameBySection.get(g.section_id) ?? "",
      event_seat_id: inv?.id,
      price_cents: inv?.price_cents,
      currency: inv?.currency,
      status: inv?.status,
    };
  });
}

export function formatPrice(cents?: number, currency = "INR"): string {
  if (cents == null) return "—";
  const amount = cents / 100;
  try {
    return new Intl.NumberFormat("en-IN", {
      style: "currency",
      currency,
      maximumFractionDigits: 0,
    }).format(amount);
  } catch {
    return `${amount}`;
  }
}
