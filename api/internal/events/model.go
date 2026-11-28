package events

import "time"

type Event struct {
	ID          string    `json:"id"`
	VenueID     string    `json:"venue_id"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	PosterKey   string    `json:"poster_key"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	// Joined read fields (optional).
	VenueName string `json:"venue_name,omitempty"`
	City      string `json:"city,omitempty"`
}

type Schedule struct {
	ID        string     `json:"id"`
	EventID   string     `json:"event_id"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    *time.Time `json:"ends_at,omitempty"`
	Status    string     `json:"status"`
}

// EventSeat is an inventory row for a schedule, with seat geometry for the map.
type EventSeat struct {
	ID         string  `json:"id"`
	SeatID     string  `json:"seat_id"`
	SectionID  string  `json:"section_id"`
	RowLabel   string  `json:"row_label"`
	SeatNumber int     `json:"seat_number"`
	PriceCents int     `json:"price_cents"`
	Currency   string  `json:"currency"`
	Status     string  `json:"status"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Z          float64 `json:"z"`
}

type ScheduleInventory struct {
	Schedule Schedule    `json:"schedule"`
	VenueID  string      `json:"venue_id"`
	Seats    []EventSeat `json:"seats"`
}

type NewEvent struct {
	VenueID     string `json:"venue_id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	PosterKey   string `json:"poster_key"`
}

type NewSchedule struct {
	StartsAt time.Time  `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

// GenerateInventory seeds event_seats for every seat in the event's venue.
// Optional per-section overrides let different tiers carry different prices.
type GenerateInventory struct {
	PriceCents     int            `json:"price_cents"`
	Currency       string         `json:"currency"`
	SectionPrices  map[string]int `json:"section_prices"` // sectionID -> price_cents
}
