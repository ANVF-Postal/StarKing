package sim

import (
	"math"
	"testing"
)

func TestShipMovesOnNavigationPlane(t *testing.T) {
	w := NewWorld()
	w.ChangeThrottle(1)
	for i := 0; i < 80; i++ {
		w.Step(1.0 / 40)
	}
	if w.Ship.Position.Y <= 0 {
		t.Fatal("ship did not move forward")
	}
	if math.Abs(w.Ship.Position.X) > 1e-8 {
		t.Fatalf("unexpected lateral movement: %v", w.Ship.Position.X)
	}
	w.Turn(90)
	if math.Abs(w.Ship.Heading-math.Pi/2) > 1e-8 {
		t.Fatal("turn is incorrect")
	}
}
func TestCloudDeterminismAndBounds(t *testing.T) {
	c := NewWorld().Cloud
	p := Vec2{12, 120}
	if c.DensityAt(p) != c.DensityAt(p) {
		t.Fatal("nondeterministic density")
	}
	if c.DensityAt(c.Center) <= 0 || c.DensityAt(Vec2{1e6, 1e6}) != 0 {
		t.Fatal("bad envelope")
	}
	for x := -160; x <= 160; x += 9 {
		for y := -120; y <= 240; y += 11 {
			v := c.DensityAt(Vec2{float64(x), float64(y)})
			if v < 0 || v > 1 {
				t.Fatalf("bad density: %v", v)
			}
		}
	}
}
func TestSnapshotIsCopy(t *testing.T) {
	w := NewWorld()
	s := w.Snapshot()
	s.Asteroids[0].Radius = 999
	if w.Asteroids[0].Radius == 999 {
		t.Fatal("snapshot leaks state")
	}
}
func TestPause(t *testing.T) {
	w := NewWorld()
	w.Paused = true
	w.Step(1)
	if w.Time != 0 {
		t.Fatal("paused clock advanced")
	}
}
