// Package bridge renders the seat-based captain and navigation workstations.
package bridge

import (
 "fmt"
 "math"
 "time"
 "github.com/ANVF-Postal/StarKing/internal/cockpit"
 "github.com/ANVF-Postal/StarKing/internal/render"
 "github.com/ANVF-Postal/StarKing/internal/sim"
 "github.com/ANVF-Postal/StarKing/internal/terminal"
)

type Seat int
const (Captain Seat=iota; Navigation)
type UI struct {
 Seat Seat
 Zoom float64
 Center sim.Vec2
 Selected int
 Dragging bool
 LastX,LastY int
 PathMode bool
 Finalized bool
 Waypoints []sim.Vec2
 Route []sim.Vec2
 History []sim.Vec2 // completed segments retained across live replans
 DragPoint int
 RouteRevision uint64
 appliedRevision uint64
 ClearRequested bool
 LaunchRequested bool
 StopRequested bool
 LastClickAt time.Time
 LastClickX,LastClickY int
 PressX,PressY int
 DragMoved bool
}
func New() *UI {return &UI{Zoom:.065,Center:sim.Vec2{X:400,Y:1700},Selected:-1,DragPoint:-1}}
var bg=terminal.DefaultBG
var ink=render.RGB{R:188,G:185,B:174}
var mint=render.RGB{R:119,G:212,B:105}
var dim=render.RGB{R:113,G:105,B:135}
var amber=render.RGB{R:246,G:182,B:79}
var violet=render.RGB{R:189,G:119,B:243}
var travelledGrey=render.RGB{R:89,G:91,B:96}
func text(s *terminal.Screen,x,y int,v string,c render.RGB){s.Text(x,y,v,c,bg)}
func (u *UI) chartRect(w,h int)(int,int,int,int){return 2,4,w-4,h-11}
func (u *UI) screenPoint(p sim.Vec2,w,h int)(int,int) {
 x,y,cw,ch:=u.chartRect(w,h)
 return x+cw/2+int((p.X-u.Center.X)*u.Zoom),y+ch/2-int((p.Y-u.Center.Y)*u.Zoom)
}
func (u *UI) worldPoint(x,y,w,h int) sim.Vec2 {
 cx,cy,cw,ch:=u.chartRect(w,h)
 return sim.Vec2{X:u.Center.X+float64(x-(cx+cw/2))/u.Zoom,Y:u.Center.Y-float64(y-(cy+ch/2))/u.Zoom}
}
func (u *UI) Render(w,h int,snap sim.Snapshot,frame *render.Frame,mode cockpit.ViewMode)*terminal.Screen{
 s:=terminal.NewScreen(w,h);s.Clear(bg)
 if w<75||h<23 {text(s,2,2,"STAR KING / ENLARGE TERMINAL TO 75 x 23",amber);return s}
 text(s,2,0,"STAR KING   /   BRIDGE",mint)
 tabs:="[ CAPTAIN ]    [ NAVIGATION ]"
 text(s,2,1,tabs,ink)
 if u.Seat==Captain {
  text(s,2,2,"CAPTAIN / OBSERVATION ONLY",dim)
  s.Box(1,3,w-2,h-8,"FORWARD OBSERVATION",dim,bg)
  cockpit.Encode(frame,s,2,4,mode)
  y:=h-5
  text(s,3,y,"[ NAVIGATION ]",mint)
  text(s,27,y,"[ PROPULSION ]",amber)
  text(s,53,y,"[ RADAR / FUTURE ]",dim)
  status:="STANDBY"
  if snap.Ship.Throttle>0 {status="ACTIVE"}
  text(s,3,y+1,fmt.Sprintf("COURSE: %s",status),ink)
  text(s,27,y+1,fmt.Sprintf("ENGINE: %.0f%%",snap.Ship.Throttle*100),ink)
  text(s,53,y+1,"SENSORS: IDLE",ink)
  text(s,3,h-2,"CLICK NAVIGATION TO TAKE SEAT   |   TAB: SWITCH   Q: QUIT",dim)
  return s
 }
 text(s,2,2,"NAVIGATION / SECTOR CHART     WHEEL ZOOM  /  LEFT-DRAG PAN  /  CLICK SELECT",violet)
 x,y,cw,ch:=u.chartRect(w,h)
 s.Box(x-1,y-1,cw+2,ch+2,"CHART / MERIDIAN REGION",dim,bg)
 // Grid lines stay inside the chart.
 for gx:=x+4;gx<x+cw;gx+=8 {for gy:=y;gy<y+ch;gy+=2{s.Put(gx,gy,'·',dim,bg)}}
 for gy:=y+4;gy<y+ch;gy+=5 {for gx:=x;gx<x+cw;gx+=4{s.Put(gx,gy,'·',dim,bg)}}
 plot:=func(px,py int,glyph rune,c render.RGB){if px>=x&&px<x+cw&&py>=y&&py<y+ch{s.Put(px,py,glyph,c,bg)}}
 for _,haz:=range snap.Hazards {
  hx,hy:=u.screenPoint(haz.Center,w,h)
  radius:=int(haz.Radius*u.Zoom)
  color:=amber
  if haz.Kind==sim.HazardGas {color=render.RGB{R:174,G:125,B:216}}
  if haz.Kind==sim.HazardDebris {color=render.RGB{R:142,G:147,B:153}}
  if radius>0&&radius<3000 {
   for step:=0;step<80;step++ {
    a:=2*math.Pi*float64(step)/80
    plot(hx+int(float64(radius)*math.Cos(a)),hy+int(float64(radius)*.5*math.Sin(a)),'·',color)
   }
  }
  for i,r:=range []rune(haz.Name) {plot(hx+i-len([]rune(haz.Name))/2,hy,r,color)}
 }
 for i,d:=range snap.Destinations {
  dx,dy:=u.screenPoint(d.Position,w,h)
  color:=render.RGB{R:d.Color[0],G:d.Color[1],B:d.Color[2]}
  if d.AvoidRadius>0 {
   sr:=int(d.AvoidRadius*u.Zoom)
   if sr>0&&sr<3000 {
    for step:=0;step<128;step++ {
     theta:=2*math.Pi*float64(step)/128
     plot(dx+int(float64(sr)*math.Cos(theta)),dy+int(float64(sr)*math.Sin(theta)),'·',violet)
    }
   }
  } else if d.SafeRadius>0 {
   sr:=int(d.SafeRadius*u.Zoom)
   if sr>0&&sr<3000 {
    for step:=0;step<80;step++ {
     theta:=2*math.Pi*float64(step)/80
     plot(dx+int(float64(sr)*math.Cos(theta)),dy+int(float64(sr)*math.Sin(theta)),'·',dim)
    }
   }
  }
  plot(dx,dy,'◆',color)
  label:=d.Name
  if i==u.Selected {
   plot(dx-1,dy,'[',amber)
   plot(dx+1,dy,']',amber)
   label="["+d.Name+"]"
  }
  for j,r:=range []rune(label) {plot(dx+3+j,dy,r,color)}
 }
 // Draw past travel in slate grey, with the remaining course digital violet.
 // The authoritative rail-distance drives the fade, never screen-position
 // guesses or the closest waypoint.
 route:=u.Route
 fadedDistance:=-1.0
 if len(snap.Flight.Points)>1&&(snap.Flight.Active||(u.RouteRevision==u.appliedRevision&&(snap.Flight.Arrived||snap.Flight.Distance>0))) {
  route=snap.Flight.Points
  fadedDistance=snap.Flight.Distance
 } else if u.PathMode {
  route=sim.BuildSectorRoute(snap.Ship.Position,u.Waypoints,u.Selected,snap.Destinations)
 }
 drawCourse:=func(points []sim.Vec2,completed float64) {
  walked:=0.0
  for i:=1;i<len(points);i++ {
   start,end:=points[i-1],points[i]
   segmentLength:=end.Sub(start).Len()
   ax,ay:=u.screenPoint(start,w,h)
   bx,by:=u.screenPoint(end,w,h)
   count:=int(math.Max(math.Abs(float64(bx-ax)),math.Abs(float64(by-ay))))
   if count>0&&count<10000 {
    for j:=0;j<=count;j++ {
     t:=float64(j)/float64(count)
     color:=violet
     if completed>=0&&walked+segmentLength*t<=completed+1e-8 {color=travelledGrey}
     plot(ax+int(float64(bx-ax)*t),ay+int(float64(by-ay)*t),'•',color)
    }
   }
   walked+=segmentLength
  }
 }
 drawCourse(u.History,math.Inf(1))
 drawCourse(route,fadedDistance)
 for i,p:=range u.Waypoints {
  px,py:=u.screenPoint(p,w,h)
  plot(px,py,'◎',amber)
  plot(px+1,py,rune('1'+i%9),amber)
 }
 sx,sy:=u.screenPoint(snap.Ship.Position,w,h);plot(sx,sy,'▲',mint)
 // Targeting markers must be the topmost chart layer so a plotted course
 // or waypoint can never hide the deliberate [destination] indication.
 if u.Selected>=0&&u.Selected<len(snap.Destinations) {
  dx,dy:=u.screenPoint(snap.Destinations[u.Selected].Position,w,h)
  plot(dx-1,dy,'[',amber)
  plot(dx+1,dy,']',amber)
 }
 info:="NO PLANET TARGETED  /  FREE ROUTE"
 if u.Selected>=0&&u.Selected<len(snap.Destinations) {
  d:=snap.Destinations[u.Selected]
  info=fmt.Sprintf("TARGET [%s]  /  RANGE %.0f  /  EXCLUSION %.0f",d.Name,d.Position.Sub(snap.Ship.Position).Len(),d.AvoidRadius)
 }
 text(s,2,h-6,info,ink)
 modeTabs:="[ VIEW ]    [ PATH ]    [ CLEAR ]"
 text(s,2,h-5,modeTabs,ink)
 if u.PathMode {
  text(s,36,h-5,"[ UNDO ]    [ FINALIZE ]",amber)
  if snap.Flight.Active {text(s,65,h-5,"[ STOP ]",amber)}
  text(s,2,h-4,"PATH: ADD POINTS ANYWHERE / CLICK PLANET TO TARGET / DOUBLE-LEFT OR RIGHT ADD/REMOVE",violet)
 } else if u.Finalized||snap.Flight.Active {
  if snap.Flight.Active {text(s,36,h-5,"[ STOP ]  /  AUTOPILOT ACTIVE",amber)} else if snap.Flight.Arrived {text(s,36,h-5,"ARRIVED",mint)} else {text(s,36,h-5,"[ LAUNCH ]",mint)}
 }
 text(s,2,h-3,fmt.Sprintf("CHART: MERIDIAN EXCHANGE  /  ZOOM %.3f  /  %d HAZARDS",u.Zoom,len(snap.Hazards)),dim)
 text(s,2,h-2,"TAB: CAPTAIN   |   CLICK TABS TO SWITCH   |   Q: QUIT",mint)
 return s
}
