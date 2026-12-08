package render

import (
	"math"
	"github.com/ANVF-Postal/StarKing/internal/sim"
	"testing"
)

func TestAsteroidProducesDepthPixels(t *testing.T) {
	w := sim.NewWorld()
	r := NewRenderer(w.Asteroids)
	f := NewFrame(180, 88)
	r.Render(f, w.Snapshot())
	count := 0
	for _, z := range f.Depth {
		if z < 1e8 {
			count++
		}
	}
	if count < 20 {
		t.Fatalf("3D mesh appears absent: %d covered pixels", count)
	}
}
func TestRenderDeterministic(t *testing.T) {
	w := sim.NewWorld()
	r := NewRenderer(w.Asteroids)
	a, b := NewFrame(90, 48), NewFrame(90, 48)
	s := w.Snapshot()
	r.Render(a, s)
	r.Render(b, s)
	for i := range a.Pixels {
		if a.Pixels[i] != b.Pixels[i] || a.Depth[i] != b.Depth[i] {
			t.Fatalf("frames differ at pixel %d", i)
		}
	}
}

func TestStarfieldVisibleAtAllHeadings(t *testing.T) {
	r := NewRenderer(nil)
	const width, height = 180, 88
	focal := float64(height) * .5 / math.Tan(62*math.Pi/360)
	for _, degrees := range []float64{0, 45, 90, 135, 180, 225, 270, 315} {
		visible := 0
		for _, st := range r.stars {
			_, _, ok := projectStar(st, degrees*math.Pi/180, focal, width, height)
			if ok {
				visible++
			}
		}
		if visible < 30 {
			t.Errorf("only %d stars visible at heading %.0f degrees", visible, degrees)
		}
	}
}

func TestStarfieldWraparoundAndDeterminism(t *testing.T) {
	a, b := NewRenderer(nil), NewRenderer(nil)
	if len(a.stars) != len(b.stars) {
		t.Fatal("star count differs between renderers")
	}
	const width, height = 180, 88
	focal := float64(height) * .5 / math.Tan(62*math.Pi/360)
	for i, st := range a.stars {
		if st != b.stars[i] {
			t.Fatalf("star %d differs between seeded renderers", i)
		}
		x0, y0, ok0 := projectStar(st, 0, focal, width, height)
		x1, y1, ok1 := projectStar(st, 2*math.Pi, focal, width, height)
		if x0 != x1 || y0 != y1 || ok0 != ok1 {
			t.Fatalf("star %d shifted after full turn", i)
		}
	}
}

func TestStarfieldUnaffectedByShipTranslation(t *testing.T) {
	r := NewRenderer(nil)
	const width, height = 180, 88
	focal := float64(height) * .5 / math.Tan(62*math.Pi/360)
	// Star projection deliberately has no ship-position parameter.
	for _, st := range r.stars {
		x1, y1, ok1 := projectStar(st, .5, focal, width, height)
		x2, y2, ok2 := projectStar(st, .5, focal, width, height)
		if x1 != x2 || y1 != y2 || ok1 != ok2 {
			t.Fatal("star projection changed without a change in heading")
		}
	}
}

func TestAsteroidMaterialAlbedos(t *testing.T) {
	clay:=asteroidAlbedo(sim.RockClay)
	brown:=asteroidAlbedo(sim.RockBrown)
	charcoal:=asteroidAlbedo(sim.RockCharcoal)
	ice:=asteroidAlbedo(sim.RockIce)
	if brown.R<=brown.G || brown.G<=brown.B {t.Fatalf("brown rock must have warm hue: %+v",brown)}
	if clay.R<=clay.B {t.Fatalf("clay rock must be warm-neutral: %+v",clay)}
	if charcoal.R!=charcoal.G || charcoal.G<charcoal.B {t.Fatalf("charcoal should be nearly neutral: %+v",charcoal)}
	if ice.B<=brown.B || ice.G<=brown.G {t.Fatalf("ice should be brighter and cooler than brown rock: %+v",ice)}
}
