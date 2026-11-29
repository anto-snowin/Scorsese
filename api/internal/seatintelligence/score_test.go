package seatintelligence

import (
	"math"
	"testing"
)

// A pillar directly between the seat and the screen must be detected.
func TestObstruction_PillarBlocksView(t *testing.T) {
	seat := Seat{ID: "s1", X: 0, Y: 1, Z: 10, Yaw: math.Pi, EyeHeight: 1.2}
	target := Vec3{X: 0, Y: 3.5, Z: -1}
	// Box straddling the line of sight at z=5 (between seat z=10 and target z=-1).
	pillar := AABB{Min: Vec3{-0.3, 0, 4.7}, Max: Vec3{0.3, 5, 5.3}, Label: "pillar"}

	vs := ScoreSeat(seat, target, []AABB{pillar}, "cinema", "approximate")
	if !vs.Obstructed {
		t.Fatal("expected obstruction to be detected")
	}
	if vs.ObstructionLabel != "pillar" {
		t.Errorf("label = %q, want pillar", vs.ObstructionLabel)
	}
	if vs.Visibility >= 100 {
		t.Errorf("visibility should be reduced when obstructed, got %d", vs.Visibility)
	}
}

// A clear seat (no obstacles on the line) must not be obstructed.
func TestObstruction_ClearLineOfSight(t *testing.T) {
	seat := Seat{ID: "s2", X: 0, Y: 1, Z: 10, Yaw: math.Pi, EyeHeight: 1.2}
	target := Vec3{X: 0, Y: 3.5, Z: -1}
	// Pillar off to the side, not on the line.
	pillar := AABB{Min: Vec3{5, 0, 4.7}, Max: Vec3{5.6, 5, 5.3}, Label: "side pillar"}

	vs := ScoreSeat(seat, target, []AABB{pillar}, "cinema", "approximate")
	if vs.Obstructed {
		t.Fatalf("expected clear line of sight, but got obstruction by %q", vs.ObstructionLabel)
	}
	if vs.Visibility != 100 {
		t.Errorf("clear visibility should be 100, got %d", vs.Visibility)
	}
}

// Closer-to-ideal distance scores higher than a far seat (cinema).
func TestDistance_CloserScoresHigher(t *testing.T) {
	target := Vec3{X: 0, Y: 3.5, Z: -1}
	near := ScoreSeat(Seat{ID: "n", X: 0, Y: 1, Z: 12, Yaw: math.Pi, EyeHeight: 1.2}, target, nil, "cinema", "approximate")
	far := ScoreSeat(Seat{ID: "f", X: 0, Y: 1, Z: 33, Yaw: math.Pi, EyeHeight: 1.2}, target, nil, "cinema", "approximate")
	if near.DistanceScore <= far.DistanceScore {
		t.Errorf("near distance score (%d) should beat far (%d)", near.DistanceScore, far.DistanceScore)
	}
	if near.Overall <= far.Overall {
		t.Errorf("near overall (%d) should beat far (%d)", near.Overall, far.Overall)
	}
}

// A seat facing away from the target has a worse angle score.
func TestAngle_FacingAwayScoresLower(t *testing.T) {
	target := Vec3{X: 0, Y: 3.5, Z: -1}
	facing := ScoreSeat(Seat{ID: "a", X: 0, Y: 1, Z: 10, Yaw: math.Pi, EyeHeight: 1.2}, target, nil, "cinema", "approximate")
	away := ScoreSeat(Seat{ID: "b", X: 0, Y: 1, Z: 10, Yaw: 0, EyeHeight: 1.2}, target, nil, "cinema", "approximate")
	if facing.AngleScore <= away.AngleScore {
		t.Errorf("facing angle score (%d) should beat facing-away (%d)", facing.AngleScore, away.AngleScore)
	}
}

func TestDeterministic_SameInputsSameOutput(t *testing.T) {
	seat := Seat{ID: "d", X: 1, Y: 1, Z: 10, Yaw: math.Pi, EyeHeight: 1.2}
	target := Vec3{X: 0, Y: 3.5, Z: -1}
	a := ScoreSeat(seat, target, nil, "cinema", "approximate")
	b := ScoreSeat(seat, target, nil, "cinema", "approximate")
	if a.Overall != b.Overall || a.DistanceM != b.DistanceM {
		t.Error("scoring must be deterministic")
	}
	if a.AlgoVersion != AlgoVersion {
		t.Errorf("algo version = %q", a.AlgoVersion)
	}
}

func TestRayAABB_Basic(t *testing.T) {
	// Ray along +Z through a box at z in [4,6].
	origin := Vec3{0, 0, 0}
	dir := Vec3{0, 0, 1}
	box := AABB{Min: Vec3{-1, -1, 4}, Max: Vec3{1, 1, 6}}
	if !RayIntersectsAABB(origin, dir, 10, box) {
		t.Error("ray should intersect box within range")
	}
	// Too short to reach the box.
	if RayIntersectsAABB(origin, dir, 3, box) {
		t.Error("ray shorter than box distance should not intersect")
	}
	// Parallel ray outside the slab.
	if RayIntersectsAABB(Vec3{5, 0, 0}, Vec3{0, 0, 1}, 10, box) {
		t.Error("ray outside the box's x-range should not intersect")
	}
}
