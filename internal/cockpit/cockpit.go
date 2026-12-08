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
var green = render.RGB{R: 104, G: 200, B: 172}
var muted = render.RGB{R: 108, G: 110, B: 105}
var cream = render.RGB{R: 188, G: 185, B: 174}
var amber = render.RGB{R: 231, G: 187, B: 104}
var red = render.RGB{R: 237, G: 119, B: 98}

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
// encodeBrailleCell uses the unlit samples as the cell background instead of
// painting every occupied braille cell black. This preserves gas-cloud color
// behind sparse stars, while keeping the star's actual RGB as foreground.
// Contrast is measured locally: a bright cloud alone should not fill the cell
// with dots, but a star should remain visible against that cloud.
func encodeBrailleCell(f *render.Frame, x, y int) (rune, render.RGB, render.RGB) {
	bits := [2][4]uint{{0, 1, 2, 6}, {3, 4, 5, 7}}
	var pixels [2][4]render.RGB
	minLight, maxLight := math.MaxFloat64, 0.0
	for xx := 0; xx < 2; xx++ {
		for yy := 0; yy < 4; yy++ {
			c := f.At(x+xx, y+yy)
			pixels[xx][yy] = c
			v := light(c)
			minLight = math.Min(minLight, v)
			maxLight = math.Max(maxLight, v)
		}
	}
	// An isolated luminous pixel must exceed its neighbors by a meaningful
	// amount. Uniform backgrounds (including bright clouds) remain backgrounds.
	if maxLight-minLight < 24 {
		base := avg(f, x, y, x+2, y+4)
		return ' ', base, base
	}
	threshold := math.Max(minLight+24, maxLight*.58)
	var mask rune
	var fgR, fgG, fgB, fgN int
	var bgR, bgG, bgB, bgN int
	for xx := 0; xx < 2; xx++ {
		for yy := 0; yy < 4; yy++ {
			c := pixels[xx][yy]
			if light(c) >= threshold {
				mask |= 1 << bits[xx][yy]
				fgR += int(c.R)
				fgG += int(c.G)
				fgB += int(c.B)
				fgN++
			} else {
				bgR += int(c.R)
				bgG += int(c.G)
				bgB += int(c.B)
				bgN++
			}
		}
	}
	if fgN == 0 || bgN == 0 {
		base := avg(f, x, y, x+2, y+4)
		return ' ', base, base
	}
	return 0x2800 + mask,
		render.RGB{R: uint8(fgR / fgN), G: uint8(fgG / fgN), B: uint8(fgB / fgN)},
		render.RGB{R: uint8(bgR / bgN), G: uint8(bgG / bgN), B: uint8(bgB / bgN)}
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
				ch, fg, bgCell = encodeBrailleCell(f, x, y)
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
	label := fmt.Sprintf("STAR KING  /  NAVIGATION LAB     VIEW:%s  COLOR:%s", view.Name(), color.Name())
	s.Text(2, 0, clip(label, w-3), green, bg)
	s.HLine(1, 1, w-2, '─', muted, bg)
	viewportHeight := h - 13
	targetName:="NO TARGET"
	navColor:=amber
	if len(snap.Destinations)>0 {
		d:=snap.Destinations[snap.Navigation.Target]
		targetName=d.Name
		navColor=render.RGB{R:d.Color[0],G:d.Color[1],B:d.Color[2]}
	}
	s.Box(1, 2, w-2, viewportHeight, "FORWARD WINDOW / CAMERA 01", muted, bg)

	Encode(frame, s, 2, 3, view)
	if len(snap.Destinations)>0 {
		nav:=snap.Navigation
		bearing:=math.Mod(nav.Bearing*180/math.Pi+360,360)
		s.Text(4,4,clip(fmt.Sprintf("TARGET %s  /  RNG %06.0f  /  BRG %05.1f",targetName,nav.Distance,bearing),w-9),navColor,bg)
	}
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
		fmt.Sprintf("TGT: %s",clip(targetName,16)),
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
	s.Text(2, footY+2, clip("N: NEXT NAV TARGET   M: RENDER MODE   C: COLOR MODE   Q: QUIT", w-4), muted, bg)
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
