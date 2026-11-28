import { describe, it, expect } from "vitest";
import { mergeSeats, formatPrice } from "./merge";
import type { VenueSeatMap, ScheduleInventory } from "./seatmap";

const venue: VenueSeatMap = {
  venue: {
    id: "v1",
    name: "Test",
    type: "cinema",
    city: "X",
    geometry_tier: "approximate",
    status: "published",
  },
  sections: [
    { id: "s1", name: "Stalls", tier: 0, kind: "seating", display_color: "#111" },
  ],
  seats: [
    {
      id: "seat1",
      section_id: "s1",
      row_label: "A",
      seat_number: 1,
      x: 1.5,
      y: 0.3,
      z: 6,
      yaw: 3.14,
      pitch: 0,
      eye_height: 1.2,
      geometry_tier: "approximate",
    },
  ],
  targets: [],
  obstacles: [],
};

const inventory: ScheduleInventory = {
  schedule: { id: "sc1", event_id: "e1", starts_at: "", status: "scheduled" },
  venue_id: "v1",
  seats: [
    {
      id: "es1",
      seat_id: "seat1",
      section_id: "s1",
      row_label: "A",
      seat_number: 1,
      price_cents: 45000,
      currency: "INR",
      status: "booked",
      x: 1.5,
      y: 0.3,
      z: 6,
    },
  ],
};

describe("mergeSeats", () => {
  it("merges geometry with inventory by seat_id", () => {
    const merged = mergeSeats(venue, inventory);
    expect(merged).toHaveLength(1);
    const s = merged[0];
    // Geometry preserved exactly (matches backend metadata).
    expect(s.x).toBe(1.5);
    expect(s.z).toBe(6);
    expect(s.yaw).toBe(3.14);
    // Section metadata resolved.
    expect(s.section_color).toBe("#111");
    expect(s.section_name).toBe("Stalls");
    // Inventory merged.
    expect(s.price_cents).toBe(45000);
    expect(s.status).toBe("booked");
  });

  it("works without inventory (geometry-only)", () => {
    const merged = mergeSeats(venue);
    expect(merged[0].status).toBeUndefined();
    expect(merged[0].price_cents).toBeUndefined();
    expect(merged[0].section_color).toBe("#111");
  });
});

describe("formatPrice", () => {
  it("formats cents to currency", () => {
    expect(formatPrice(45000, "INR")).toContain("450");
  });
  it("handles missing price", () => {
    expect(formatPrice(undefined)).toBe("—");
  });
});
