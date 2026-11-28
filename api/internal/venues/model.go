package venues

import "time"

type Venue struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Type         string    `json:"type"`
	City         string    `json:"city"`
	Timezone     string    `json:"timezone"`
	GeometryTier string    `json:"geometry_tier"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Section struct {
	ID           string `json:"id"`
	VenueID      string `json:"venue_id"`
	Name         string `json:"name"`
	Tier         int    `json:"tier"`
	Kind         string `json:"kind"`
	DisplayColor string `json:"display_color"`
}

// Seat with its geometry, as returned in a seatmap for the 3D engine.
type Seat struct {
	ID         string  `json:"id"`
	SectionID  string  `json:"section_id"`
	RowLabel   string  `json:"row_label"`
	SeatNumber int     `json:"seat_number"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Z          float64 `json:"z"`
	Yaw        float64 `json:"yaw"`
	Pitch      float64 `json:"pitch"`
	EyeHeight  float64 `json:"eye_height"`
	Tier       string  `json:"geometry_tier"`
}

type Target struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Obstacle struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	MinX    float64 `json:"min_x"`
	MinY    float64 `json:"min_y"`
	MinZ    float64 `json:"min_z"`
	MaxX    float64 `json:"max_x"`
	MaxY    float64 `json:"max_y"`
	MaxZ    float64 `json:"max_z"`
	Opacity float64 `json:"opacity"`
}

// SeatMap is the full geometric description a client needs to render a venue.
type SeatMap struct {
	Venue     Venue      `json:"venue"`
	Sections  []Section  `json:"sections"`
	Seats     []Seat     `json:"seats"`
	Targets   []Target   `json:"targets"`
	Obstacles []Obstacle `json:"obstacles"`
}

// Inputs for creation.

type NewVenue struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	City     string `json:"city"`
	Timezone string `json:"timezone"`
}

type NewSection struct {
	Name         string `json:"name"`
	Tier         int    `json:"tier"`
	Kind         string `json:"kind"`
	DisplayColor string `json:"display_color"`
}

type NewSeat struct {
	RowLabel   string  `json:"row_label"`
	SeatNumber int     `json:"seat_number"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Z          float64 `json:"z"`
	Yaw        float64 `json:"yaw"`
	Pitch      float64 `json:"pitch"`
	EyeHeight  float64 `json:"eye_height"`
}

type NewTarget struct {
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type NewObstacle struct {
	Label   string  `json:"label"`
	MinX    float64 `json:"min_x"`
	MinY    float64 `json:"min_y"`
	MinZ    float64 `json:"min_z"`
	MaxX    float64 `json:"max_x"`
	MaxY    float64 `json:"max_y"`
	MaxZ    float64 `json:"max_z"`
	Opacity float64 `json:"opacity"`
}
