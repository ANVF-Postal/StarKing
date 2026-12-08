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

func TestBrailleStarPreservesCloudBackgroundAndForeground(t *testing.T) {
	f := render.NewFrame(2, 4)
	cloud := render.RGB{R: 55, G: 88, B: 107}
	star := render.RGB{R: 240, G: 205, B: 160}
	for i := range f.Pixels {
		f.Pixels[i] = cloud
	}
	f.Set(0, 0, star)
	s := terminal.NewScreen(1, 1)
	Encode(f, s, 0, 0, Braille)
	got := s.Cells[0]
	if got.Ch != 0x2801 {
		t.Fatalf("expected single top-left braille dot, got %U", got.Ch)
	}
	if got.FG != star {
		t.Fatalf("star color lost: got %+v want %+v", got.FG, star)
	}
	if got.BG != cloud {
		t.Fatalf("cloud background lost: got %+v want %+v", got.BG, cloud)
	}
}

func TestBrailleDarkSkyStarAndUniformCloud(t *testing.T) {
	for _, background := range []render.RGB{{R: 4, G: 10, B: 19}, {R: 60, G: 92, B: 118}} {
		f := render.NewFrame(2, 4)
		for i := range f.Pixels {
			f.Pixels[i] = background
		}
		s := terminal.NewScreen(1, 1)
		Encode(f, s, 0, 0, Braille)
		if s.Cells[0].Ch != ' ' || s.Cells[0].BG != background {
			t.Fatalf("uniform background should stay clear: %+v", s.Cells[0])
		}
		star := render.RGB{R: 225, G: 220, B: 210}
		f.Set(1, 3, star)
		Encode(f, s, 0, 0, Braille)
		if s.Cells[0].Ch != 0x2880 || s.Cells[0].FG != star || s.Cells[0].BG != background {
			t.Fatalf("star must retain its color over background: %+v", s.Cells[0])
		}
	}
}
