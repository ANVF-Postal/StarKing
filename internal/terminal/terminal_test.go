package terminal

import (
	"bytes"
	"github.com/ANVF-Postal/StarKing/internal/render"
	"testing"
)

func TestDiffOnlyWritesChangedCells(t *testing.T) {
	s := NewScreen(5, 2)
	s.Clear(DefaultBG)
	d := &DiffWriter{}
	var b bytes.Buffer
	n, err := d.Flush(&b, s, TrueColor)
	if err != nil || n == 0 {
		t.Fatal("first draw")
	}
	b.Reset()
	n, err = d.Flush(&b, s, TrueColor)
	if err != nil || n != 0 {
		t.Fatalf("unchanged frame wrote %d bytes", n)
	}
	s.Put(2, 0, 'X', render.RGB{R: 255, G: 0, B: 0}, DefaultBG)
	b.Reset()
	n, err = d.Flush(&b, s, TrueColor)
	if err != nil || n == 0 || n > 100 {
		t.Fatalf("single changed cell: %d bytes", n)
	}
	b.Reset()
	n, err = d.Flush(&b, s, Indexed256)
	if err != nil || n == 0 {
		t.Fatal("mode switch must redraw")
	}
}
