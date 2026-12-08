package bridge

import (
 "testing"
 "github.com/ANVF-Postal/StarKing/internal/sim"
 "github.com/ANVF-Postal/StarKing/internal/terminal"
)

func TestSeatAndChartInteraction(t *testing.T) {
 w:=sim.NewWorld()
 u:=New()
 if u.Seat!=Captain {t.Fatal("captain should be initial seat")}
 if !u.Click(5,70-5,100,70,w.Snapshot())||u.Seat!=Navigation {t.Fatal("captain navigation button failed")}
 u.Center=w.Destinations[1].Position
 px,py:=u.screenPoint(w.Destinations[1].Position,100,70)
 if !u.Click(px,py,100,70,w.Snapshot())||u.Selected!=1 {t.Fatal("destination selection failed")}
 before:=u.Zoom
 if !u.Mouse(terminal.MouseEvent{X:50,Y:30,Wheel:1,Press:true},100,70,w.Snapshot())||u.Zoom<=before {t.Fatal("wheel zoom failed")}
 if !u.Click(4,1,100,70,w.Snapshot())||u.Seat!=Captain {t.Fatal("captain tab failed")}
}
