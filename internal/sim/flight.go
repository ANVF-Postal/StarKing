package sim

import "math"

// FlightPlan stores the ordered points the autopilot will follow.
// Points are a sampled Catmull-Rom curve, ending at the destination.
type FlightPlan struct {
 Points []Vec2
 Next int
 Active bool
 Arrived bool
 Distance float64 // cumulative distance traveled along the sampled spline
 Speed float64 // cruise speed along the spline (world units/second)
}

const railCruiseSpeed = 40.0
const railAcceleration = 10.0

func (w *World) SetFlightPlan(points []Vec2) bool {
 if len(points)<2 {return false}
 // A replan begins at the ship's actual current position. This avoids
 // teleportation when the navigator edits a course during travel.
 course:=append([]Vec2(nil),points...)
 course[0]=w.Ship.Position
 speed:=0.0
 if w.Flight.Active {speed=w.Flight.Speed}
 w.Flight=FlightPlan{Points:course,Next:1,Speed:speed}
 return true
}
func (w *World) LaunchFlight() bool {
 if len(w.Flight.Points)<2||w.Flight.Arrived {return false}
 w.Flight.Active=true
 return true
}
func (w *World) CancelFlight() {
 w.Flight.Active=false
 w.Flight.Speed=0
 w.Ship.Throttle=0
 w.Ship.Velocity=Vec2{}
 w.Ship.YawRate=0
}

// pointOnCourse evaluates the sampled spline using arc length. The ship
// position comes directly from this curve: no waypoint-chasing, drag, or
// corrective acceleration can cause it to drift away from the plotted line.
func pointOnCourse(points []Vec2, distance float64) (Vec2,int) {
 if len(points)==0{return Vec2{},0}
 if len(points)==1{return points[0],0}
 if distance<=0{return points[0],1}
 for i:=1;i<len(points);i++ {
  segment:=points[i].Sub(points[i-1])
  length:=segment.Len()
  if length==0 {continue}
  if distance<=length {
   return points[i-1].Add(segment.Scale(distance/length)),i
  }
  distance-=length
 }
 return points[len(points)-1],len(points)-1
}

func courseLength(points []Vec2) float64 {
 distance:=0.0
 for i:=1;i<len(points);i++ {distance+=points[i].Sub(points[i-1]).Len()}
 return distance
}

func (w *World) autopilot(dt float64) {
 if !w.Flight.Active||len(w.Flight.Points)<2{return}
 route:=w.Flight.Points
 total:=courseLength(route)
 if total<1e-8 {
  w.Ship.Position=route[len(route)-1]
  w.Ship.Velocity=Vec2{}
  w.Ship.Throttle=0
  w.Ship.YawRate=0
  w.Flight.Active=false
  w.Flight.Arrived=true
  return
 }
 oldHeading:=w.Ship.Heading
 oldPosition:=w.Ship.Position
 // Speed changes smoothly but is not limited by imagined braking forces.
 // In this simplified rail model the ship stops exactly at the station.
 w.Flight.Speed=math.Min(railCruiseSpeed,w.Flight.Speed+railAcceleration*dt)
 nextDistance:=math.Min(total,w.Flight.Distance+w.Flight.Speed*dt)
 newPosition,nextIndex:=pointOnCourse(route,nextDistance)
 w.Flight.Distance=nextDistance
 w.Flight.Next=nextIndex
 w.Ship.Position=newPosition
 if nextDistance>=total {
  w.Ship.Velocity=Vec2{}
  w.Ship.Throttle=0
  w.Ship.YawRate=0
  w.Flight.Speed=0
  w.Flight.Active=false
  w.Flight.Arrived=true
  return
 }
 // Face the continuous forward tangent, not the next individual polyline
 // vertex. A symmetric sample suppresses tiny polygon-junction jitters.
 tangentSpan:=math.Min(5.0,math.Max(0.5,w.Flight.Speed*.12))
 behind,_:=pointOnCourse(route,math.Max(0,nextDistance-tangentSpan))
 ahead,_:=pointOnCourse(route,math.Min(total,nextDistance+tangentSpan))
 forward:=ahead.Sub(behind)
 if forward.Len()>1e-9 {
  w.Ship.Heading=math.Atan2(forward.X,forward.Y)
 }
 w.Ship.YawRate=math.Remainder(w.Ship.Heading-oldHeading,2*math.Pi)/dt
 w.Ship.Velocity=newPosition.Sub(oldPosition).Scale(1/dt)
 w.Ship.Throttle=w.Flight.Speed/railCruiseSpeed
}
func CatmullRom(points []Vec2,steps int) []Vec2 {
 if len(points)<2{return nil}
 if steps<2 {steps=2}
 out:=[]Vec2{points[0]}
 for i:=0;i<len(points)-1;i++ {
  p0:=points[maxIndex(i-1)]
  p1,p2:=points[i],points[i+1]
  p3:=points[minIndex(i+2,len(points)-1)]
  for j:=1;j<=steps;j++ {
   t:=float64(j)/float64(steps);t2:=t*t;t3:=t2*t
   f:=func(a,b,c,d float64)float64{return .5*((2*b)+(-a+c)*t+(2*a-5*b+4*c-d)*t2+(-a+3*b-3*c+d)*t3)}
   out=append(out,Vec2{f(p0.X,p1.X,p2.X,p3.X),f(p0.Y,p1.Y,p2.Y,p3.Y)})
  }
 }
 return out
}
func maxIndex(i int)int {if i<0{return 0};return i}
func minIndex(i,n int)int {if i>n{return n};return i}
