package seatintelligence

import (
	"fmt"
	"math"
)

// AlgoVersion identifies the scoring algorithm; stored with results so a score
// can always be traced to the logic that produced it.
const AlgoVersion = "geom-v1"

// Seat is the geometric input for one seat.
type Seat struct {
	ID        string
	X, Y, Z   float64
	Yaw       float64
	EyeHeight float64
}

// ViewScore is the explainable result of scoring one seat.
type ViewScore struct {
	SeatID           string   `json:"seat_id"`
	DistanceM        float64  `json:"distance_m"`
	ViewingAngleDeg  float64  `json:"viewing_angle_deg"`
	ElevationDeg     float64  `json:"elevation_deg"`
	Obstructed       bool     `json:"obstructed"`
	ObstructionLabel string   `json:"obstruction_label,omitempty"`
	Visibility       int      `json:"visibility"`
	AngleScore       int      `json:"angle_score"`
	DistanceScore    int      `json:"distance_score"`
	ElevationScore   int      `json:"elevation_score"`
	Overall          int      `json:"overall"`
	GeometryTier     string   `json:"geometry_tier"`
	AlgoVersion      string   `json:"algo_version"`
	Explanation      []string `json:"explanation"`
}

type band struct{ idealLo, idealHi, hardLo, hardHi float64 }

// distanceBand returns venue-type-specific ideal/hard distance ranges (metres).
func distanceBand(venueType string) band {
	switch venueType {
	case "cricket", "football", "sports":
		return band{35, 95, 20, 170}
	case "concert":
		return band{8, 35, 3, 75}
	default: // cinema
		return band{9, 20, 3, 34}
	}
}

// elevationBand: a gentle upward/downward look is ideal.
var elevationBandDeg = band{-3, 22, -18, 48}

// scoreBand maps a value to 0..100: 100 inside [idealLo,idealHi], falling
// linearly to 0 at the hard limits.
func scoreBand(v float64, b band) int {
	switch {
	case v >= b.idealLo && v <= b.idealHi:
		return 100
	case v < b.idealLo:
		if v <= b.hardLo {
			return 0
		}
		return int(math.Round(100 * (v - b.hardLo) / (b.idealLo - b.hardLo)))
	default: // v > idealHi
		if v >= b.hardHi {
			return 0
		}
		return int(math.Round(100 * (b.hardHi - v) / (b.hardHi - b.idealHi)))
	}
}

func clampDeg(a float64) float64 { return math.Max(0, a) }

// ScoreSeat computes the full view score for a seat looking at target, given
// obstacles and venue type. Deterministic: same inputs -> same outputs.
func ScoreSeat(seat Seat, target Vec3, obstacles []AABB, venueType, geometryTier string) ViewScore {
	eye := Vec3{seat.X, seat.Y + seat.EyeHeight, seat.Z}
	toTarget := target.Sub(eye)
	dist := toTarget.Length()
	dir := toTarget.Normalize()

	forward := ForwardFromYaw(seat.Yaw)
	viewingAngle := AngleBetweenDeg(forward, toTarget)

	horiz := math.Sqrt(toTarget.X*toTarget.X + toTarget.Z*toTarget.Z)
	elevation := math.Atan2(toTarget.Y, horiz) * 180 / math.Pi

	// Obstruction: first obstacle the eye->target ray crosses.
	obstructed := false
	label := ""
	for _, o := range obstacles {
		if RayIntersectsAABB(eye, dir, dist, o) {
			obstructed = true
			label = o.Label
			break
		}
	}

	distanceScore := scoreBand(dist, distanceBand(venueType))
	// Angle falls off fully by 60 degrees off-axis.
	angleScore := int(math.Round(100 * (1 - math.Min(clampDeg(viewingAngle)/60.0, 1))))
	elevationScore := scoreBand(elevation, elevationBandDeg)
	visibility := 100
	if obstructed {
		visibility = 15
	}

	// Weighted overall. Visibility weighted heavily so an obstruction hurts.
	overall := int(math.Round(
		0.30*float64(distanceScore) +
			0.25*float64(angleScore) +
			0.20*float64(elevationScore) +
			0.25*float64(visibility),
	))

	exp := []string{
		fmt.Sprintf("Distance to target: %.1f m (score %d).", dist, distanceScore),
		fmt.Sprintf("Off-axis viewing angle: %.1f° (score %d).", viewingAngle, angleScore),
		fmt.Sprintf("Elevation to target: %.1f° (score %d).", elevation, elevationScore),
	}
	if obstructed {
		exp = append(exp, fmt.Sprintf("Line of sight is blocked by %q (visibility %d).", label, visibility))
	} else {
		exp = append(exp, "Clear line of sight to the target.")
	}

	return ViewScore{
		SeatID:           seat.ID,
		DistanceM:        round1(dist),
		ViewingAngleDeg:  round1(viewingAngle),
		ElevationDeg:     round1(elevation),
		Obstructed:       obstructed,
		ObstructionLabel: label,
		Visibility:       visibility,
		AngleScore:       angleScore,
		DistanceScore:    distanceScore,
		ElevationScore:   elevationScore,
		Overall:          overall,
		GeometryTier:     geometryTier,
		AlgoVersion:      AlgoVersion,
		Explanation:      exp,
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
