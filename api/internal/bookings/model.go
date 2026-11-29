package bookings

import "time"

type Hold struct {
	ID          string    `json:"id"`
	EventSeatID string    `json:"event_seat_id"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type Booking struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Status     string     `json:"status"`
	TotalCents int        `json:"total_cents"`
	Currency   string     `json:"currency"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Items      []Item     `json:"items,omitempty"`
	Tickets    []Ticket   `json:"tickets,omitempty"`
}

type Item struct {
	ID          string `json:"id"`
	EventSeatID string `json:"event_seat_id"`
	RowLabel    string `json:"row_label"`
	SeatNumber  int    `json:"seat_number"`
	PriceCents  int    `json:"price_cents"`
}

type Ticket struct {
	ID            string     `json:"id"`
	BookingItemID string     `json:"booking_item_id"`
	QRToken       string     `json:"qr_token"`
	IssuedAt      time.Time  `json:"issued_at"`
	CheckedInAt   *time.Time `json:"checked_in_at,omitempty"`
}
