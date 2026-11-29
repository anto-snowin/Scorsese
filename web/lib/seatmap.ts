// Types mirroring the backend venue seatmap and schedule inventory responses.

export type Venue = {
  id: string;
  name: string;
  type: string;
  city: string;
  geometry_tier: "approximate" | "calibrated" | "verified";
  status: string;
};

export type Section = {
  id: string;
  name: string;
  tier: number;
  kind: string;
  display_color: string;
};

export type SeatGeometry = {
  id: string;
  section_id: string;
  row_label: string;
  seat_number: number;
  x: number;
  y: number;
  z: number;
  yaw: number;
  pitch: number;
  eye_height: number;
  geometry_tier: string;
};

export type Target = {
  id: string;
  kind: "screen" | "stage" | "pitch" | "goal";
  x: number;
  y: number;
  z: number;
  width: number;
  height: number;
};

export type Obstacle = {
  id: string;
  label: string;
  min_x: number;
  min_y: number;
  min_z: number;
  max_x: number;
  max_y: number;
  max_z: number;
  opacity: number;
};

export type VenueSeatMap = {
  venue: Venue;
  sections: Section[];
  seats: SeatGeometry[];
  targets: Target[];
  obstacles: Obstacle[];
};

export type EventSeat = {
  id: string;
  seat_id: string;
  section_id: string;
  row_label: string;
  seat_number: number;
  price_cents: number;
  currency: string;
  status: "available" | "held" | "booked" | "blocked";
  x: number;
  y: number;
  z: number;
};

export type ScheduleInventory = {
  schedule: { id: string; event_id: string; starts_at: string; status: string };
  venue_id: string;
  seats: EventSeat[];
};

export type ViewScore = {
  seat_id: string;
  distance_m: number;
  viewing_angle_deg: number;
  elevation_deg: number;
  obstructed: boolean;
  obstruction_label?: string;
  visibility: number;
  angle_score: number;
  distance_score: number;
  elevation_score: number;
  overall: number;
  geometry_tier: string;
  algo_version: string;
  explanation: string[];
};

// A seat merged from geometry + inventory, ready for the 3D scene.
export type RenderSeat = SeatGeometry & {
  section_color: string;
  section_name: string;
  event_seat_id?: string; // event_seats.id — needed to hold/book
  price_cents?: number;
  currency?: string;
  status?: EventSeat["status"];
};
