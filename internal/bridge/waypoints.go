package bridge

import (
 "math"
 "github.com/ANVF-Postal/StarKing/internal/sim"
)

// progressOnRoute gives the arc distance of the closest point on a plotted
// polyline. It works in world coordinates, independently of chart zoom.
func progressOnRoute(path []sim.Vec2, p sim.Vec2) (float64,float64) {
 if len(path)<2 {return 0,math.Inf(1)}
 best:=math.Inf(1)
 bestProgress:=0.0
 walked:=0.0
 for i:=1;i<len(path);i++ {
  segment:=path[i].Sub(path[i-1])
  length:=segment.Len()
  if length<1e-8 {continue}
  relative:=p.Sub(path[i-1])
  fraction:=math.Max(0,math.Min(1,(relative.X*segment.X+relative.Y*segment.Y)/(length*length)))
  projected:=path[i-1].Add(segment.Scale(fraction))
  distance:=p.Sub(projected).Len()
  if distance<best {
   best=distance
   bestProgress=walked+length*fraction
  }
  walked+=length
 }
 return bestProgress,best
}

// insertWaypoint orders a new control point by where it lands along the
// existing spline. Placing between two displayed sections inserts between
// their controls; placing before waypoint #1 becomes the new waypoint #1.
func (u *UI) insertWaypoint(p sim.Vec2, snap sim.Snapshot) {
 route:=u.Route
 if len(route)<2 {
  route=sim.BuildSectorRoute(snap.Ship.Position,u.Waypoints,u.Selected,snap.Destinations)
 }
 insertAt:=len(u.Waypoints)
 if len(route)>=2 {
  progress,_:=progressOnRoute(route,p)
  for i,waypoint:=range u.Waypoints {
   position,_:=progressOnRoute(route,waypoint)
   if progress<position {
    insertAt=i
    break
   }
  }
 }
 u.Waypoints=append(u.Waypoints,sim.Vec2{})
 copy(u.Waypoints[insertAt+1:],u.Waypoints[insertAt:])
 u.Waypoints[insertAt]=p
 u.refreshRoute(snap)
}
