package cockpit

import (
	"github.com/ANVF-Postal/StarKing/internal/render"
	"github.com/ANVF-Postal/StarKing/internal/terminal"
	"testing"
)

func TestEncodersFillCells(t *testing.T) {
	f := render.NewFrame(8, 12)
	for i := range f.Pixels {
		f.Pixels[i] = render.RGB{R: 255, G: 220, B: 180}
	}
	for _, mode := range []ViewMode{HalfBlock, Braille, ASCII} {
		s := terminal.NewScreen(4, 3)
		Encode(f, s, 0, 0, mode)
		for _, c := range s.Cells {
			if c.Ch == 0 {
				t.Fatalf("mode %v did not fill cell", mode)
			}
		}
	}
}
func TestViewSize(t *testing.T) {
	w, h := ViewSize(90, 30)
	if w != 172 || h != 60 {
		t.Fatalf("unexpected view size %d,%d", w, h)
	}
}
