package bridge

import (
 "testing"
 "time"

 "github.com/ANVF-Postal/StarKing/internal/sim"
 "github.com/ANVF-Postal/StarKing/internal/terminal"
)

func TestNavigationPanAddEditRemove(t *testing.T) {
 w:=sim.NewWorld()
 u:=New()
 u.Seat=Navigation
 u.PathMode=true
 u.Selected=1
 width,height:=100,70
 u.Center=w.Destinations[1].Position
 now:=time.Unix(100,0)
 send:=func(e terminal.MouseEvent,at time.Time) bool {
  return u.mouseAt(e,width,height,w.Snapshot(),at)
 }
 x,y:=50,25
 original:=u.Center
 send(terminal.MouseEvent{X:x,Y:y,Button:0,Press:true},now)
 send(terminal.MouseEvent{X:x+8,Y:y+3,Button:0,Motion:true,Press:true},now.Add(50*time.Millisecond))
 send(terminal.MouseEvent{X:x+8,Y:y+3,Button:0,Press:false},now.Add(100*time.Millisecond))
 if len(u.Waypoints)!=0||u.Center==original {t.Fatal("left drag must pan without inserting a point")}
 x,y=48,20
 send(terminal.MouseEvent{X:x,Y:y,Button:0,Press:true},now.Add(time.Second))
 send(terminal.MouseEvent{X:x,Y:y,Button:0,Press:false},now.Add(time.Second+20*time.Millisecond))
 send(terminal.MouseEvent{X:x,Y:y,Button:0,Press:true},now.Add(time.Second+150*time.Millisecond))
 if len(u.Waypoints)!=1 {t.Fatalf("double click should add point, got %d",len(u.Waypoints))}
 send(terminal.MouseEvent{X:x,Y:y,Button:0,Press:false},now.Add(time.Second+160*time.Millisecond))
 px,py:=u.screenPoint(u.Waypoints[0],width,height)
 send(terminal.MouseEvent{X:px,Y:py,Button:0,Press:true},now.Add(2*time.Second))
 send(terminal.MouseEvent{X:px+6,Y:py+3,Button:0,Press:true,Motion:true},now.Add(2*time.Second+50*time.Millisecond))
 send(terminal.MouseEvent{X:px+6,Y:py+3,Button:0,Press:false},now.Add(2*time.Second+70*time.Millisecond))
 if len(u.Waypoints)!=1 {t.Fatal("dragging a waypoint must not delete it")}
 px,py=u.screenPoint(u.Waypoints[0],width,height)
 send(terminal.MouseEvent{X:px,Y:py,Button:2,Press:true},now.Add(3*time.Second))
 if len(u.Waypoints)!=0 {t.Fatal("right click must delete a waypoint")}
 send(terminal.MouseEvent{X:x,Y:y,Button:2,Press:true},now.Add(4*time.Second))
 if len(u.Waypoints)!=1 {t.Fatal("right click must add a waypoint")}
 px,py=u.screenPoint(u.Waypoints[0],width,height)
 send(terminal.MouseEvent{X:px,Y:py,Button:0,Press:true},now.Add(5*time.Second))
 send(terminal.MouseEvent{X:px,Y:py,Button:0,Press:false},now.Add(5*time.Second+20*time.Millisecond))
 send(terminal.MouseEvent{X:px,Y:py,Button:0,Press:true},now.Add(5*time.Second+100*time.Millisecond))
 if len(u.Waypoints)!=0 {t.Fatal("double click must delete a waypoint")}
}

func TestNavigationReplansActiveCourseAndClearStops(t *testing.T) {
 w:=sim.NewWorld()
 u:=New()
 u.Seat=Navigation
 u.PathMode=true
 u.Selected=1
 u.Center=w.Destinations[1].Position
 if !u.Click(50,65,100,70,w.Snapshot()) {t.Fatal("finalize click not handled")}
 if !u.Finalized||u.PathMode {t.Fatal("finalize should return to view")}
 if !u.Click(40,65,100,70,w.Snapshot()) {t.Fatal("launch click not handled")}
 u.SyncFlight(w)
 if !w.Flight.Active {t.Fatal("launch did not engage autopilot")}
 old:=append([]sim.Vec2(nil),w.Flight.Points...)
 if !u.Click(16,65,100,70,w.Snapshot()) {t.Fatal("path mode missing")}
 if !u.Mouse(terminal.MouseEvent{X:45,Y:23,Button:2,Press:true},100,70,w.Snapshot()) {t.Fatal("right-click insertion failed")}
 u.SyncFlight(w)
 if !w.Flight.Active {t.Fatal("editing must preserve active autopilot")}
 if len(w.Flight.Points)<=len(old) {t.Fatal("active course was not replanned")}
 if !u.Click(27,65,100,70,w.Snapshot()) {t.Fatal("clear not handled")}
 u.SyncFlight(w)
 if w.Flight.Active||len(w.Flight.Points)!=0||len(u.Route)!=0||len(u.Waypoints)!=0 {t.Fatal("CLEAR must erase the route and stop the autopilot")}
}

func TestFreeWaypointsAndExplicitDestinationBrackets(t *testing.T) {
 w:=sim.NewWorld()
 u:=New()
 u.Seat=Navigation
 u.PathMode=true
 u.Center=w.Destinations[2].Position
 width,height:=100,70
 // Right-clicking near the planet is a point, not an accidental target.
 if !u.Mouse(terminal.MouseEvent{X:54,Y:28,Button:2,Press:true},width,height,w.Snapshot()) {
  t.Fatal("arbitrary waypoint was not accepted")
 }
 if u.Selected!=-1||len(u.Waypoints)!=1||len(u.Route)<2 {
  t.Fatalf("point unexpectedly targeted a planet: target %d, waypoints %d",u.Selected,len(u.Waypoints))
 }
 x,y:=u.screenPoint(w.Destinations[2].Position,width,height)
 if !u.Click(x,y,width,height,w.Snapshot())||u.Selected!=2 {
  t.Fatal("explicit single-click planet selection failed")
 }
 screen:=u.Render(width,height,w.Snapshot(),nil,0)
 if screen.Cells[y*width+x-1].Ch!='['||screen.Cells[y*width+x+1].Ch!=']' {
  t.Fatal("selected destination is not bracketed on chart")
 }
}
