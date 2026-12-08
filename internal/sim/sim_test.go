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

func TestNavigationTargetsAndBearing(t *testing.T) {
	w:=NewWorld()
	if len(w.Destinations)!=3 {t.Fatalf("want 3 destinations, got %d",len(w.Destinations))}
	for i,d:=range w.Destinations {
		nav:=w.Navigation()
		if nav.Target!=i {t.Fatalf("target index %d, want %d",nav.Target,i)}
		if math.Abs(nav.Distance-d.Position.Sub(w.Ship.Position).Len())>1e-8 {t.Fatalf("wrong range for %s",d.Name)}
		w.CycleTarget()
	}
	if w.Target!=0 {t.Fatal("target did not wrap")}
	w.Ship.Position=w.Destinations[0].Position
	if !w.Navigation().Arrival {t.Fatal("arrival not detected")}
}

func TestProtectedSpaceBoundaries(t *testing.T) {
	w:=NewWorld()
	if !w.InProtectedSpace() {t.Fatal("starting harbor must be protected")}
	w.Ship.Position=Vec2{X:145,Y:0}
	if !w.InProtectedSpace() {t.Fatal("protection boundary must be inclusive")}
	w.Ship.Position=Vec2{X:146,Y:0}
	if w.InProtectedSpace() {t.Fatal("outside harbor perimeter should be unprotected")}
	w.Ship.Position=w.Destinations[1].Position
	if !w.InProtectedSpace() {t.Fatal("outpost should have a protected perimeter")}
	w.Ship.Position=Vec2{X:900,Y:1200}
	if w.InProtectedSpace() {t.Fatal("open space should be unprotected")}
}

func TestSectorFieldsAndCharts(t *testing.T) {
	a,b:=NewWorld(),NewWorld()
	if len(a.Hazards)<3 || len(a.Asteroids)<50 {t.Fatal("expected named fields and generated rocks")}
	materials:=map[RockMaterial]bool{}
	var tinted bool
	for i,rock:=range a.Asteroids {
		if rock.Tint<.8 || rock.Tint>1.2 {t.Fatalf("invalid tint: %v",rock.Tint)}
		if rock.Tint!=1 {tinted=true}
		materials[rock.Material]=true
		if rock!=b.Asteroids[i] {t.Fatalf("asteroid %d is nondeterministic",i)}
	}
	if !tinted || len(materials)<4 {t.Fatalf("expected varied shades and mixed materials: %v",materials)}
	if len(a.Chart.Hazards)!=len(a.Hazards) {t.Fatal("starting chart incomplete")}
	a.Chart.Hazards[0].Materials[0]=RockIce
	if a.Hazards[0].Materials[0]==RockIce {t.Fatal("chart shares hazard material slice")}
	chart:=a.ExportChart("TEST")
	chart.Hazards[0].Materials[0]=RockIce
	if a.Hazards[0].Materials[0]==RockIce {t.Fatal("export shares hazard material slice")}
}
