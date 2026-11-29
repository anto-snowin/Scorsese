// Package seatintelligence computes deterministic, explainable seat-quality
// metrics from venue geometry: line-of-sight, viewing angle, distance,
// elevation, and obstruction detection. These are geometry calculations, not
// machine learning — the same inputs always yield the same outputs.
package seatintelligence

import "math"

// Vec3 is a point/vector in the shared metric, Y-up coordinate frame.
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}
func (a Vec3) Length() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Normalize() Vec3 {
	l := a.Length()
	if l == 0 {
		return Vec3{}
	}
	return Vec3{a.X / l, a.Y / l, a.Z / l}
}

// AABB is an axis-aligned bounding box (an obstruction).
type AABB struct {
	Min, Max Vec3
	Label    string
}

// ForwardFromYaw returns the seat's forward direction for a yaw about Y.
// Convention (shared with seed + 3D engine): forward = (sin yaw, 0, cos yaw).
func ForwardFromYaw(yaw float64) Vec3 {
	return Vec3{math.Sin(yaw), 0, math.Cos(yaw)}
}

// RayIntersectsAABB reports whether the segment from origin toward dir (a unit
// vector), up to length maxDist, intersects the box. Uses the slab method.
// A small epsilon avoids counting the exact endpoints (seat or target surface).
func RayIntersectsAABB(origin, dir Vec3, maxDist float64, box AABB) bool {
	const eps = 1e-6
	tmin := eps
	tmax := maxDist - eps

	for _, axis := range []struct {
		o, d, lo, hi float64
	}{
		{origin.X, dir.X, box.Min.X, box.Max.X},
		{origin.Y, dir.Y, box.Min.Y, box.Max.Y},
		{origin.Z, dir.Z, box.Min.Z, box.Max.Z},
	} {
		if math.Abs(axis.d) < 1e-12 {
			// Ray parallel to this slab: miss if origin outside the slab.
			if axis.o < axis.lo || axis.o > axis.hi {
				return false
			}
			continue
		}
		t1 := (axis.lo - axis.o) / axis.d
		t2 := (axis.hi - axis.o) / axis.d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tmin {
			tmin = t1
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return false
		}
	}
	return true
}

// AngleBetweenDeg returns the angle between two vectors in degrees.
func AngleBetweenDeg(a, b Vec3) float64 {
	na, nb := a.Normalize(), b.Normalize()
	d := na.Dot(nb)
	if d > 1 {
		d = 1
	} else if d < -1 {
		d = -1
	}
	return math.Acos(d) * 180 / math.Pi
}
