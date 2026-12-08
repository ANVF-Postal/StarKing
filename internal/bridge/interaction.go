package bridge

import (
 "math"
 "time"

 "github.com/ANVF-Postal/StarKing/internal/sim"
 "github.com/ANVF-Postal/StarKing/internal/terminal"
)

const doubleClickInterval = 400 * time.Millisecond

func (u *UI) onChart(x,y,w,h int) bool {
 cx,cy,cw,ch:=u.chartRect(w,h)
 return x>=cx&&x<cx+cw&&y>=cy&&y<cy+ch
}

func (u *UI) waypointAt(x,y,w,h int) int {
 for i:=len(u.Waypoints)-1;i>=0;i-- {
  px,py:=u.screenPoint(u.Waypoints[i],w,h)
  if math.Hypot(float64(px-x),float64(py-y))<=2 {return i}
 }
 return -1
}

func (u *UI) destinationAt(x,y,w,h int,snap sim.Snapshot) int {
 nearest:=-1
 best:=5.0
 for i,d:=range snap.Destinations {
  px,py:=u.screenPoint(d.Position,w,h)
  distance:=math.Hypot(float64(px-x),float64(py-y))
  if distance<best {best=distance;nearest=i}
 }
 return nearest
}

func (u *UI) refreshRoute(snap sim.Snapshot) {
 if u.Selected<0||u.Selected>=len(snap.Destinations) {return}
 controls:=append([]sim.Vec2{snap.Ship.Position},u.Waypoints...)
 controls=append(controls,snap.Destinations[u.Selected].Position)
 u.Route=sim.CatmullRom(controls,12)
 u.Finalized=false
 u.RouteRevision++
}

func (u *UI) removeWaypoint(i int,snap sim.Snapshot) {
 if i<0||i>=len(u.Waypoints) {return}
 u.Waypoints=append(u.Waypoints[:i],u.Waypoints[i+1:]...)
 u.refreshRoute(snap)
}

// Click handles fixed controls and destination selection. Empty chart clicks
// deliberately do not create waypoints; that requires right/double click.
func (u *UI) Click(x,y,w,h int,snap sim.Snapshot) bool {
 if y==1 {
  if x>=2&&x<=12 {u.Seat=Captain;u.Dragging=false;return true}
  if x>=17&&x<=32 {u.Seat=Navigation;u.Dragging=false;return true}
 }
 if u.Seat==Captain {
  if y==h-5&&x>=3&&x<=18 {u.Seat=Navigation;return true}
  return false
 }
 if y==h-5 {
  if x>=2&&x<=9 {u.PathMode=false;return true}
  if x>=14&&x<=21 {u.PathMode=true;return true}
  if x>=26&&x<=34 {
   u.Waypoints=nil
   u.Route=nil
   u.Selected=-1
   u.Finalized=false
   u.ClearRequested=true
   u.RouteRevision++
   return true
  }
  if u.PathMode {
   if x>=36&&x<=43 {
    u.removeWaypoint(len(u.Waypoints)-1,snap)
    return true
   }
   if x>=48&&x<=59&&u.Selected>=0&&u.Selected<len(snap.Destinations) {
    u.refreshRoute(snap)
    u.Finalized=true
    u.PathMode=false
    return true
   }
   if x>=65&&x<=72&&snap.Flight.Active {u.StopRequested=true;return true}
  } else if x>=36&&x<=46&&(u.Finalized||snap.Flight.Active) {
   if snap.Flight.Active {u.StopRequested=true;return true}
   u.LaunchRequested=true
   return true
  }
  return false
 }
 if !u.onChart(x,y,w,h) {return false}
 target:=u.destinationAt(x,y,w,h,snap)
 if target>=0 {
  if u.Selected!=target {
   u.Selected=target
   if u.PathMode {u.refreshRoute(snap)}
  }
  return true
 }
 return false
}

// SyncFlight copies an edited course into the authoritative simulation.
// Replanning keeps an already-engaged autopilot engaged; only STOP or CLEAR
// disengages it. The route is reconstructed from the ship's live position.
func (u *UI) SyncFlight(world *sim.World) {
 if u.ClearRequested {
  world.CancelFlight()
  world.Flight=sim.FlightPlan{}
  u.ClearRequested=false
  u.LaunchRequested=false
  u.StopRequested=false
  u.appliedRevision=u.RouteRevision
  return
 }
 if u.StopRequested {
  world.CancelFlight()
  u.StopRequested=false
  u.LaunchRequested=false
  return
 }
 if u.LaunchRequested {
  u.LaunchRequested=false
  if u.Finalized {
   u.refreshRoute(world.Snapshot())
   u.Finalized=true
   if world.SetFlightPlan(u.Route) {world.LaunchFlight()}
   u.appliedRevision=u.RouteRevision
  }
  return
 }
 if world.Flight.Active&&u.RouteRevision!=u.appliedRevision&&len(u.Route)>=2 {
  if world.SetFlightPlan(u.Route) {world.LaunchFlight()}
  u.appliedRevision=u.RouteRevision
 }
}

func (u *UI) Mouse(ev terminal.MouseEvent,w,h int,snap sim.Snapshot) bool {
 return u.mouseAt(ev,w,h,snap,time.Now())
}

// mouseAt permits deterministic timing in gesture tests.
func (u *UI) mouseAt(ev terminal.MouseEvent,w,h int,snap sim.Snapshot,now time.Time) bool {
 if ev.Wheel!=0 {
  if u.Seat!=Navigation||!u.onChart(ev.X,ev.Y,w,h) {return false}
  before:=u.worldPoint(ev.X,ev.Y,w,h)
  if ev.Wheel>0 {u.Zoom=math.Min(.5,u.Zoom*1.25)}else{u.Zoom=math.Max(.004,u.Zoom/1.25)}
  after:=u.worldPoint(ev.X,ev.Y,w,h)
  u.Center=u.Center.Add(before.Sub(after))
  return true
 }
 if ev.Motion {
  if u.Seat!=Navigation {return false}
  if u.DragPoint>=0&&u.PathMode {
   if ev.X!=u.LastX||ev.Y!=u.LastY {
    u.Waypoints[u.DragPoint]=u.worldPoint(ev.X,ev.Y,w,h)
    u.refreshRoute(snap)
    u.LastX,u.LastY=ev.X,ev.Y
    u.DragMoved=true
   }
   return true
  }
  if u.Dragging {
   if ev.X!=u.LastX||ev.Y!=u.LastY {
    u.Center.X-=float64(ev.X-u.LastX)/u.Zoom
    u.Center.Y+=float64(ev.Y-u.LastY)/u.Zoom
    u.LastX,u.LastY=ev.X,ev.Y
    u.DragMoved=true
   }
   return true
  }
  return false
 }
 if !ev.Press {
  // A click is recorded on release so panning/dragging can't turn into
  // a double click. Only one left click may be pending.
  if ev.Button==0&&!u.DragMoved&&(u.Dragging||u.DragPoint>=0)&&u.onChart(ev.X,ev.Y,w,h) {
   u.LastClickAt=now
   u.LastClickX,u.LastClickY=ev.X,ev.Y
  } else if u.DragMoved {
   u.LastClickAt=time.Time{}
  }
  u.Dragging=false
  u.DragPoint=-1
  u.DragMoved=false
  return false
 }
 if u.Seat!=Navigation||!u.onChart(ev.X,ev.Y,w,h) {
  if ev.Button==0 {return u.Click(ev.X,ev.Y,w,h,snap)}
  return false
 }
 // Right click always creates/removes a waypoint in PATH. Normal left
 // press starts panning or dragging existing waypoint handles.
 if ev.Button==2&&u.PathMode {
  if i:=u.waypointAt(ev.X,ev.Y,w,h);i>=0 {
   u.removeWaypoint(i,snap)
   return true
  }
  if u.destinationAt(ev.X,ev.Y,w,h,snap)>=0 {return u.Click(ev.X,ev.Y,w,h,snap)}
  if u.Selected>=0 {
   u.Waypoints=append(u.Waypoints,u.worldPoint(ev.X,ev.Y,w,h))
   u.refreshRoute(snap)
   return true
  }
  return false
 }
 if ev.Button!=0 {return false}
 if u.PathMode&&!u.LastClickAt.IsZero()&&now.Sub(u.LastClickAt)<=doubleClickInterval&&now.Sub(u.LastClickAt)>=0&&math.Abs(float64(ev.X-u.LastClickX))<=2&&math.Abs(float64(ev.Y-u.LastClickY))<=2 {
  u.LastClickAt=time.Time{}
  u.Dragging=false
  u.DragPoint=-1
  if i:=u.waypointAt(ev.X,ev.Y,w,h);i>=0 {
   u.removeWaypoint(i,snap)
   return true
  }
  if u.destinationAt(ev.X,ev.Y,w,h,snap)>=0 {return u.Click(ev.X,ev.Y,w,h,snap)}
  if u.Selected>=0 {
   u.Waypoints=append(u.Waypoints,u.worldPoint(ev.X,ev.Y,w,h))
   u.refreshRoute(snap)
   return true
  }
  return false
 }
 if u.PathMode {
  if i:=u.waypointAt(ev.X,ev.Y,w,h);i>=0 {
   u.DragPoint=i
   u.LastX,u.LastY=ev.X,ev.Y
   u.DragMoved=false
   return true
  }
 }
 if u.Click(ev.X,ev.Y,w,h,snap) {return true}
 u.Dragging=true
 u.LastX,u.LastY=ev.X,ev.Y
 u.PressX,u.PressY=ev.X,ev.Y
 u.DragMoved=false
 return true
}
