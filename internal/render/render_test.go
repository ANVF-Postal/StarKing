package render

import (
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
