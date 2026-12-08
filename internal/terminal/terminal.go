// Package terminal owns terminal cells, ANSI diffing and Linux raw TTY control.
package terminal

import (
	"bytes"
	"fmt"
	"github.com/ANVF-Postal/StarKing/internal/render"
	"io"
	"os"
	"syscall"
	"unsafe"
)

type Cell struct {
	Ch     rune
	FG, BG render.RGB
}
type Screen struct {
	W, H  int
	Cells []Cell
}

func NewScreen(w, h int) *Screen { return &Screen{W: w, H: h, Cells: make([]Cell, w*h)} }

var DefaultFG = render.RGB{R: 188, G: 185, B: 174}
var DefaultBG = render.RGB{R: 21, G: 21, B: 21}

func (s *Screen) Clear(bg render.RGB) {
	for i := range s.Cells {
		s.Cells[i] = Cell{' ', DefaultFG, bg}
	}
}
func (s *Screen) Set(x, y int, c Cell) {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return
	}
	if c.Ch == 0 {
		c.Ch = ' '
	}
	s.Cells[y*s.W+x] = c
}
func (s *Screen) Put(x, y int, ch rune, fg, bg render.RGB) { s.Set(x, y, Cell{ch, fg, bg}) }
func (s *Screen) Text(x, y int, str string, fg, bg render.RGB) {
	for _, c := range str {
		if x >= s.W {
			break
		}
		s.Put(x, y, c, fg, bg)
		x++
	}
}
func (s *Screen) HLine(x, y, w int, ch rune, fg, bg render.RGB) {
	for i := 0; i < w; i++ {
		s.Put(x+i, y, ch, fg, bg)
	}
}
func (s *Screen) Box(x, y, w, h int, title string, fg, bg render.RGB) {
	if w < 2 || h < 2 {
		return
	}
	s.Put(x, y, '┌', fg, bg)
	s.Put(x+w-1, y, '┐', fg, bg)
	s.Put(x, y+h-1, '└', fg, bg)
	s.Put(x+w-1, y+h-1, '┘', fg, bg)
	s.HLine(x+1, y, w-2, '─', fg, bg)
	s.HLine(x+1, y+h-1, w-2, '─', fg, bg)
	for j := 1; j < h-1; j++ {
		s.Put(x, y+j, '│', fg, bg)
		s.Put(x+w-1, y+j, '│', fg, bg)
	}
	if title != "" {
		s.Text(x+2, y, " "+title+" ", fg, bg)
	}
}

type ColorMode int

const (
	TrueColor ColorMode = iota
	Indexed256
)

func (m ColorMode) Name() string {
	if m == Indexed256 {
		return "ANSI256"
	}
	return "RGB24"
}
func colorIndex(c render.RGB) int {
	r, g, b := int(c.R), int(c.G), int(c.B)
	// True grayscale colors are typically better represented by ANSI grayscale.
	if abs(r-g) < 9 && abs(g-b) < 9 && r >= 8 && r <= 248 {
		return 232 + ((r-8)*23+120)/240
	}
	to6 := func(v int) int { return (v*5 + 127) / 255 }
	return 16 + 36*to6(r) + 6*to6(g) + to6(b)
}
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
func sgr(buf *bytes.Buffer, fg, bg render.RGB, mode ColorMode) {
	if mode == Indexed256 {
		fmt.Fprintf(buf, "\x1b[38;5;%d;48;5;%dm", colorIndex(fg), colorIndex(bg))
	} else {
		fmt.Fprintf(buf, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm", fg.R, fg.G, fg.B, bg.R, bg.G, bg.B)
	}
}

type DiffWriter struct {
	previous *Screen
	lastMode ColorMode
	Force    bool
}

func (d *DiffWriter) Invalidate() { d.previous = nil; d.Force = true }

// Flush performs a row-wise, changed-cell-only ANSI update and returns bytes sent.
func (d *DiffWriter) Flush(out io.Writer, screen *Screen, mode ColorMode) (int, error) {
	if screen.W < 1 || screen.H < 1 {
		return 0, nil
	}
	full := d.Force || d.previous == nil || d.previous.W != screen.W || d.previous.H != screen.H || d.lastMode != mode
	var buf bytes.Buffer
	var lastFG, lastBG render.RGB
	haveStyle := false
	for y := 0; y < screen.H; y++ {
		for x := 0; x < screen.W; {
			i := y*screen.W + x
			if !full && screen.Cells[i] == d.previous.Cells[i] {
				x++
				continue
			}
			fmt.Fprintf(&buf, "\x1b[%d;%dH", y+1, x+1)
			for x < screen.W {
				i = y*screen.W + x
				c := screen.Cells[i]
				if !full && c == d.previous.Cells[i] {
					break
				}
				if !haveStyle || c.FG != lastFG || c.BG != lastBG {
					sgr(&buf, c.FG, c.BG, mode)
					lastFG, lastBG = c.FG, c.BG
					haveStyle = true
				}
				buf.WriteRune(c.Ch)
				x++
			}
		}
	}
	n, err := out.Write(buf.Bytes())
	if err == nil {
		d.previous = &Screen{W: screen.W, H: screen.H, Cells: append([]Cell(nil), screen.Cells...)}
		d.lastMode = mode
		d.Force = false
	}
	return n, err
}

// The Cockpit Laboratory's interactive terminal backend targets Linux/Debian.
// All simulation and rendering packages remain platform-independent.
type RawTerminal struct {
	saved  syscall.Termios
	active bool
}

func ioctl(fd uintptr, request uintptr, data unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(data))
	if e != 0 {
		return e
	}
	return nil
}
func Size() (int, int, error) {
	var ws struct{ Rows, Cols, Xpixel, Ypixel uint16 }
	if err := ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, err
	}
	return int(ws.Cols), int(ws.Rows), nil
}
func MakeRaw() (*RawTerminal, error) {
	var old syscall.Termios
	if err := ioctl(os.Stdin.Fd(), syscall.TCGETS, unsafe.Pointer(&old)); err != nil {
		return nil, fmt.Errorf("raw mode requires an interactive TTY: %w", err)
	}
	newState := old
	newState.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	newState.Oflag &^= syscall.OPOST
	newState.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	newState.Cflag &^= syscall.CSIZE | syscall.PARENB
	newState.Cflag |= syscall.CS8
	newState.Cc[syscall.VMIN] = 1
	newState.Cc[syscall.VTIME] = 0
	if err := ioctl(os.Stdin.Fd(), syscall.TCSETS, unsafe.Pointer(&newState)); err != nil {
		return nil, err
	}
	return &RawTerminal{saved: old, active: true}, nil
}
func (r *RawTerminal) Restore() {
	if r != nil && r.active {
		_ = ioctl(os.Stdin.Fd(), syscall.TCSETS, unsafe.Pointer(&r.saved))
		r.active = false
	}
}
func EnterScreen() { fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1002h\x1b[?1006h\x1b[2J\x1b[H") }
func LeaveScreen() { fmt.Fprint(os.Stdout, "\x1b[?1006l\x1b[?1002l\x1b[?1000l\x1b[0m\x1b[?25h\x1b[?1049l") }
