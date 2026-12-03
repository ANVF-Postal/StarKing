// Package cockpit composes ship instruments and the window into terminal cells.
package cockpit

import (
	"fmt"
	"github.com/ANVF-Postal/StarKing/internal/render"
	"github.com/ANVF-Postal/StarKing/internal/sim"
	"github.com/ANVF-Postal/StarKing/internal/terminal"
	"math"
	"strings"
)

type ViewMode int

const (
	HalfBlock ViewMode = iota
	Braille
	ASCII
)

func (v ViewMode) Name() string {
	switch v {
	case Braille:
		return "BRAILLE"
	case ASCII:
		return "ASCII"
	default:
		return "HALF-BLOCK"
	}
}
func (v ViewMode) Next() ViewMode { return (v + 1) % 3 }

var bg = terminal.DefaultBG
var green = render.RGB{R: 111, G: 229, B: 182}
var muted = render.RGB{R: 80, G: 140, B: 147}
var cream = render.RGB{R: 201, G: 223, B: 213}
var amber = render.RGB{R: 241, G: 180, B: 92}
var red = render.RGB{R: 238, G: 105, B: 90}

func ViewSize(w, h int) (int, int) {
	if w < 75 || h < 23 {
		return 0, 0
	}
	return (w - 4) * 2, (h - 15) * 4
}
func light(c render.RGB) float64 { return .2126*float64(c.R) + .7152*float64(c.G) + .0722*float64(c.B) }
func avg(f *render.Frame, x0, y0, x1, y1 int) render.RGB {
	var r, g, b, n int
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := f.At(x, y)
			r += int(c.R)
			g += int(c.G)
			b += int(c.B)
			n++
		}
	}
	if n == 0 {
		return bg
	}
	return render.RGB{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n)}
}
func Encode(f *render.Frame, screen *terminal.Screen, x0, y0 int, mode ViewMode) {
	if f == nil {
		return
	}
	for cy := 0; cy < f.H/4; cy++ {
		for cx := 0; cx < f.W/2; cx++ {
			x, y := cx*2, cy*4
			var ch rune
			var fg, bgCell render.RGB
			switch mode {
			case HalfBlock:
				top := avg(f, x, y, x+2, y+2)
				bottom := avg(f, x, y+2, x+2, y+4)
				ch = '▀'
				fg = top
				bgCell = bottom
			case Braille:
				// Unicode braille maps a 2x4 pixel mask to one cell.
				bits := [2][4]uint{{0, 1, 2, 6}, {3, 4, 5, 7}}
				var mask rune
				var sumR, sumG, sumB, n int
				base := avg(f, x, y, x+2, y+4)
				for xx := 0; xx < 2; xx++ {
					for yy := 0; yy < 4; yy++ {
						c := f.At(x+xx, y+yy)
						if light(c) > 37 || (light(c) > 28 && light(c) > light(base)*1.5) {
							mask |= 1 << bits[xx][yy]
							sumR += int(c.R)
							sumG += int(c.G)
							sumB += int(c.B)
							n++
						}
					}
				}
				if n == 0 {
					ch = ' '
					fg = base
					bgCell = base
				} else {
					ch = 0x2800 + mask
					fg = render.RGB{R: uint8(sumR / n), G: uint8(sumG / n), B: uint8(sumB / n)}
					bgCell = render.RGB{R: 4, G: 10, B: 19}
				}
			default:
				a := avg(f, x, y, x+2, y+4)
				lum := light(a)
				ramp := []rune(" .:-=+*#%@")
				idx := int(math.Min(9, lum/18))
				if idx == 0 {
					for yy := y; yy < y+4; yy++ {
						for xx := x; xx < x+2; xx++ {
							if light(f.At(xx, yy)) > 115 {
								idx = 1
							}
						}
					}
				}
				ch = ramp[idx]
				fg = a
				bgCell = render.RGB{R: 4, G: 11, B: 21}
			}
			screen.Put(x0+cx, y0+cy, ch, fg, bgCell)
		}
	}
}
func WritePanel(s *terminal.Screen, x, y, w int, title string, rows []string) {
	s.Box(x, y, w, 6, title, muted, bg)
	for i := 0; i < len(rows) && i < 4; i++ {
		line := []rune(rows[i])
		if len(line) > w-4 {
			line = line[:w-4]
		}
		s.Text(x+2, y+1+i, string(line), cream, bg)
	}
}
func Render(w, h int, snap sim.Snapshot, frame *render.Frame, view ViewMode, color terminal.ColorMode, fps float64, bytesLast int, message string) *terminal.Screen {
	s := terminal.NewScreen(w, h)
	s.Clear(bg)
	if w < 75 || h < 23 {
		s.Text(1, 1, "STAR KING // COCKPIT LAB", green, bg)
		s.Text(1, 3, "Enlarge terminal to at least 75 x 23 cells.", amber, bg)
		s.Text(1, 5, fmt.Sprintf("Current size: %d x %d", w, h), cream, bg)
		s.Text(1, 7, "Press Q to quit.", muted, bg)
		return s
	}
	label := fmt.Sprintf("STAR KING  /  COCKPIT LAB     VIEW:%s  COLOR:%s", view.Name(), color.Name())
	s.Text(2, 0, clip(label, w-3), green, bg)
	s.HLine(1, 1, w-2, '─', muted, bg)
	viewportHeight := h - 13
	s.Box(1, 2, w-2, viewportHeight, "FORWARD WINDOW / CAMERA 01", muted, bg)
	Encode(frame, s, 2, 3, view)
	panelY := viewportHeight + 3
	gap := 1
	colWidth := (w - 2 - 2*gap) / 3
	x1 := 1
	x2 := x1 + colWidth + gap
	x3 := x2 + colWidth + gap
	lastW := w - 1 - x3
	heading := math.Mod(snap.Ship.Heading*180/math.Pi+360, 360)
	speed := snap.Ship.Velocity.Len()
	WritePanel(s, x1, panelY, colWidth, "NAVIGATION", []string{
		fmt.Sprintf("HDG %06.2f DEG", heading),
		fmt.Sprintf("VEL %07.2f U/S", speed),
		fmt.Sprintf("X %7.1f   Y %7.1f", snap.Ship.Position.X, snap.Ship.Position.Y),
		"NAV PLANE: X / Y",
	})
	WritePanel(s, x2, panelY, colWidth, "PROPULSION", []string{
		fmt.Sprintf("THROTTLE %3.0f%%", snap.Ship.Throttle*100),
		fmt.Sprintf("VECTOR    %06.1f DEG", heading),
		"ENGINE: ONLINE",
		"W/S ADJUST  X CUT",
	})
	density := int(snap.CloudDensity * 100)
	quality := int(snap.SensorQuality * 100)
	condition := "CLEAR"
	if density > 12 {
		condition = "LIGHT GAS"
	}
	if density > 38 {
		condition = "DENSE CLOUD"
	}
	WritePanel(s, x3, panelY, lastW, "ENVIRONMENT", []string{
		fmt.Sprintf("GAS: %-11s", condition),
		fmt.Sprintf("DENSITY: %3d%%", density),
		fmt.Sprintf("SENSORS: %3d%%", quality),
		fmt.Sprintf("SIM T+ %07.1f SEC", snap.Time),
	})
	footY := panelY + 7
	state := "RUNNING"
	if snap.Paused {
		state = "PAUSED"
	}
	s.Text(2, footY, clip(fmt.Sprintf("%s  |  REFRESH %.0f FPS  |  LAST WRITE %d B  |  %s", state, fps, bytesLast, message), w-4), amber, bg)
	s.Text(2, footY+1, clip("A/D or LEFT/RIGHT: TURN   W/S or UP/DOWN: THROTTLE   X: CUT   P: PAUSE   R: RESET", w-4), green, bg)
	s.Text(2, footY+2, clip("M: RENDER MODE   C: COLOR MODE   Q / CTRL-C: QUIT", w-4), muted, bg)
	return s
}
func clip(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > max {
		return string(r[:max])
	}
	return strings.TrimRight(string(r), " ")
}
