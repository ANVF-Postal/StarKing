// Package bridge renders the seat-based captain and navigation workstations.
package bridge

import (
 "fmt"
 "math"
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
 DragPoint int
}
func New() *UI {return &UI{Zoom:.065,Center:sim.Vec2{X:400,Y:1700},Selected:-1,DragPoint:-1}}
var bg=terminal.DefaultBG
var ink=render.RGB{R:188,G:185,B:174}
var mint=render.RGB{R:119,G:212,B:105}
var dim=render.RGB{R:113,G:105,B:135}
var amber=render.RGB{R:246,G:182,B:79}
var violet=render.RGB{R:189,G:119,B:243}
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
 text(s,2,2,"NAVIGATION / SECTOR CHART     WHEEL ZOOM  /  DRAG PAN  /  CLICK SELECT",violet)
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
  sr:=int(d.SafeRadius*u.Zoom)
  if sr>0&&sr<3000 {for a:=0;a<64;a++ {theta:=float64(a)*math.Pi/32;plot(dx+int(float64(sr)*math.Cos(theta)),dy+int(float64(sr)*.5*math.Sin(theta)),'·',dim)}}
  marker:='◆'
  if i==u.Selected {marker='◉'}
  plot(dx,dy,marker,color)
  for j,r:=range []rune(d.Name) {plot(dx+2+j,dy,r,color)}
 }
 // Render the editable spline or the finalized course.
 route:=u.Route
 if u.PathMode&&!u.Finalized&&u.Selected>=0&&u.Selected<len(snap.Destinations) {
  controls:=append([]sim.Vec2{snap.Ship.Position},u.Waypoints...)
  controls=append(controls,snap.Destinations[u.Selected].Position)
  route=sim.CatmullRom(controls,12)
 }
 for i:=1;i<len(route);i++ {
  a,b:=u.screenPoint(route[i-1],w,h)
  bx,by:=u.screenPoint(route[i],w,h)
  count:=int(math.Max(math.Abs(float64(bx-a)),math.Abs(float64(by-b))))
  if count>0&&count<10000 {for j:=0;j<=count;j++ {t:=float64(j)/float64(count);plot(a+int(float64(bx-a)*t),b+int(float64(by-b)*t),'•',violet)}}
 }
 for i,p:=range u.Waypoints {
  px,py:=u.screenPoint(p,w,h)
  plot(px,py,'◎',amber)
  plot(px+1,py,rune('1'+i%9),amber)
 }
 sx,sy:=u.screenPoint(snap.Ship.Position,w,h);plot(sx,sy,'▲',mint)
 info:="CLICK A DESTINATION TO INSPECT"
 if u.Selected>=0&&u.Selected<len(snap.Destinations) {
  d:=snap.Destinations[u.Selected]
  info=fmt.Sprintf("%s  /  RANGE %.0f  /  SAFE RADIUS %.0f",d.Name,d.Position.Sub(snap.Ship.Position).Len(),d.SafeRadius)
 }
 text(s,2,h-6,info,ink)
 modeTabs:="[ VIEW ]    [ PATH ]"
 text(s,2,h-5,modeTabs,ink)
 if u.PathMode {
  text(s,24,h-5,"[ UNDO ]    [ CLEAR ]    [ FINALIZE ]",amber)
  text(s,2,h-4,"PATH: CLICK DESTINATION, CLICK EMPTY MAP TO ADD POINTS; DRAG POINTS TO MOVE",violet)
 } else if u.Finalized {
  if snap.Flight.Active {text(s,24,h-5,"[ STOP ]  /  AUTOPILOT ACTIVE",amber)} else if snap.Flight.Arrived {text(s,24,h-5,"ARRIVED",mint)} else {text(s,24,h-5,"[ LAUNCH ]",mint)}
 }
 text(s,2,h-3,fmt.Sprintf("CHART: MERIDIAN EXCHANGE  /  ZOOM %.3f  /  %d HAZARDS",u.Zoom,len(snap.Hazards)),dim)
 text(s,2,h-2,"TAB: CAPTAIN   |   CLICK TABS TO SWITCH   |   Q: QUIT",mint)
 return s
}
func (u *UI) Click(x,y,w,h int,snap sim.Snapshot)bool {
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
  if x>=14&&x<=21 {u.PathMode=true;u.Finalized=false;return true}
  if u.PathMode {
   if x>=24&&x<=31 {if len(u.Waypoints)>0 {u.Waypoints=u.Waypoints[:len(u.Waypoints)-1]};return true}
   if x>=36&&x<=44 {u.Waypoints=nil;u.Route=nil;u.Finalized=false;return true}
   if x>=49&&x<=60&&u.Selected>=0&&u.Selected<len(snap.Destinations) {
    points:=append([]sim.Vec2{snap.Ship.Position},u.Waypoints...)
    points=append(points,snap.Destinations[u.Selected].Position)
    u.Route=sim.CatmullRom(points,12)
    u.Finalized=true;u.PathMode=false
    return true
   }
  }
  return false
 }
 cx,cy,cw,ch:=u.chartRect(w,h)
 if x<cx||x>=cx+cw||y<cy||y>=cy+ch {return false}
 nearest:=-1;best:=5.0
 for i,d:=range snap.Destinations {
  px,py:=u.screenPoint(d.Position,w,h)
  dist:=math.Hypot(float64(px-x),float64(py-y))
  if dist<best {best=dist;nearest=i}
 }
 if nearest>=0 {u.Selected=nearest;u.Finalized=false;u.Route=nil;return true}
 if u.PathMode&&u.Selected>=0 {u.Waypoints=append(u.Waypoints,u.worldPoint(x,y,w,h));return true}
 return false
}
func (u *UI) Mouse(ev terminal.MouseEvent,w,h int,snap sim.Snapshot)bool {
 if ev.Wheel!=0&&u.Seat==Navigation {
  before:=u.worldPoint(ev.X,ev.Y,w,h)
  if ev.Wheel>0 {u.Zoom=math.Min(.5,u.Zoom*1.25)}else{u.Zoom=math.Max(.004,u.Zoom/1.25)}
  after:=u.worldPoint(ev.X,ev.Y,w,h)
  u.Center=u.Center.Add(before.Sub(after))
  return true
 }
 if ev.Motion&&u.DragPoint>=0&&u.Seat==Navigation {
  u.Waypoints[u.DragPoint]=u.worldPoint(ev.X,ev.Y,w,h);return true
 }
 if ev.Motion&&u.Dragging&&u.Seat==Navigation {
  u.Center.X-=float64(ev.X-u.LastX)/u.Zoom
  u.Center.Y+=float64(ev.Y-u.LastY)/u.Zoom
  u.LastX,u.LastY=ev.X,ev.Y
  return true
 }
 if !ev.Press {u.Dragging=false;u.DragPoint=-1;return false}
 if ev.Button!=0 {return false}
 if u.PathMode&&u.Seat==Navigation {for i,p:=range u.Waypoints {px,py:=u.screenPoint(p,w,h);if math.Hypot(float64(px-ev.X),float64(py-ev.Y))<=2 {u.DragPoint=i;u.Dragging=false;return true}}}
 if u.Click(ev.X,ev.Y,w,h,snap) {u.Dragging=false;return true}
 if u.Seat==Navigation {
  cx,cy,cw,ch:=u.chartRect(w,h)
  if ev.X>=cx&&ev.X<cx+cw&&ev.Y>=cy&&ev.Y<cy+ch {u.Dragging=true;u.LastX,u.LastY=ev.X,ev.Y}
 }
 return false
}
