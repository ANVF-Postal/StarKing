package sim

import "math"

// BuildSectorRoute creates the world-space path shown on the chart AND used
// by the flight controller. A waypoint is valid without a destination;
// selecting a planet instead ends at its designated landing standoff.
func BuildSectorRoute(start Vec2, waypoints []Vec2, target int, destinations []Destination) []Vec2 {
 controls:=make([]Vec2,0,len(waypoints)+2)
 controls=append(controls,start)
 controls=append(controls,waypoints...)
 if target>=0&&target<len(destinations) {
  d:=destinations[target]
  endpoint:=d.Position
  if d.LandingRadius>0 {
   from:=start
   if len(waypoints)>0 {from=waypoints[len(waypoints)-1]}
   approach:=from.Sub(d.Position)
   length:=approach.Len()
   if length<1e-8 {approach=start.Sub(d.Position);length=approach.Len()}
   if length<1e-8 {approach=Vec2{X:0,Y:-1};length=1}
   endpoint=d.Position.Add(approach.Scale(d.LandingRadius/length))
  }
  controls=append(controls,endpoint)
 }
 if len(controls)<2 {return nil}
 path:=CatmullRom(controls,24)
 // Extra points ensure the circular bulges are smooth even when the map
 // has very large gaps between spline control points.
 path=densifyRoute(path,18)
 for i,d:=range destinations {
  if d.AvoidRadius<=0||i==target {continue}
  path=bulgeAroundPlanet(path,d.Position,d.AvoidRadius)
 }
 return path
}

func densifyRoute(path []Vec2,maxSegment float64) []Vec2 {
 if len(path)<2{return append([]Vec2(nil),path...)}
 out:=make([]Vec2,0,len(path))
 out=append(out,path[0])
 for i:=1;i<len(path);i++ {
  segment:=path[i].Sub(path[i-1])
  pieces:=int(math.Ceil(segment.Len()/maxSegment))
  if pieces<1 {pieces=1}
  for j:=1;j<=pieces;j++ {
   out=append(out,path[i-1].Add(segment.Scale(float64(j)/float64(pieces))))
  }
 }
 return out
}

// bulgeAroundPlanet bends a sampled spline around a planetary exclusion
// circle. Every affected point lies on (or beyond) an inflated half-circle,
// leaving a margin for the straight subsegments that compose the rail path.
func bulgeAroundPlanet(path []Vec2,center Vec2,radius float64) []Vec2 {
 if len(path)<2||radius<=0{return path}
 direction:=path[len(path)-1].Sub(path[0])
 length:=direction.Len()
 if length<1e-8{return path}
 forward:=direction.Scale(1/length)
 normal:=Vec2{X:-forward.Y,Y:forward.X}
 // The existing route's closest approach chooses a consistent detour side.
 closest:=math.MaxFloat64
 side:=1.0
 for _,p:=range path {
  offset:=p.Sub(center)
  dist:=offset.Len()
  if dist<closest {
   closest=dist
   if offset.X*normal.X+offset.Y*normal.Y< -1e-6 {side=-1} else {side=1}
  }
 }
 normal=normal.Scale(side)
 clearance:=radius*1.10+20
 out:=append([]Vec2(nil),path...)
 for i,p:=range path {
  offset:=p.Sub(center)
  axial:=offset.X*forward.X+offset.Y*forward.Y
  if math.Abs(axial)>=clearance {continue}
  lateral:=offset.X*normal.X+offset.Y*normal.Y
  required:=math.Sqrt(math.Max(0,clearance*clearance-axial*axial))
  if lateral<required {
   out[i]=p.Add(normal.Scale(required-lateral))
  }
 }
 return out
}

// RouteClearsPlanet checks the actual line segments, not just vertices.
// It is used by tests and can later support route-validation warnings.
func RouteClearsPlanet(points []Vec2, planet Destination) bool {
 if planet.AvoidRadius<=0 {return true}
 for i:=1;i<len(points);i++ {
  a,b:=points[i-1],points[i]
  delta:=b.Sub(a)
  lenSquared:=delta.X*delta.X+delta.Y*delta.Y
  fraction:=0.0
  if lenSquared>0 {
   relative:=planet.Position.Sub(a)
   fraction=clamp((relative.X*delta.X+relative.Y*delta.Y)/lenSquared,0,1)
  }
  closest:=a.Add(delta.Scale(fraction))
  if closest.Sub(planet.Position).Len()<planet.AvoidRadius-1e-6{return false}
 }
 return true
}
