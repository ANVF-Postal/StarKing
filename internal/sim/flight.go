package sim

import "math"

// FlightPlan stores the ordered points the autopilot will follow.
// Points are a sampled Catmull-Rom curve, ending at the destination.
type FlightPlan struct {
 Points []Vec2
 Next int
 Active bool
 Arrived bool
}
func (w *World) SetFlightPlan(points []Vec2) bool {
 if len(points)<2 {return false}
 w.Flight=FlightPlan{Points:append([]Vec2(nil),points...),Next:1}
 return true
}
func (w *World) LaunchFlight() bool {
 if len(w.Flight.Points)<2||w.Flight.Arrived {return false}
 w.Flight.Active=true
 return true
}
func (w *World) CancelFlight(){w.Flight.Active=false;w.Ship.Throttle=0}
func (w *World) autopilot(dt float64) {
 if !w.Flight.Active||w.Flight.Next>=len(w.Flight.Points){return}
 target:=w.Flight.Points[w.Flight.Next]
 delta:=target.Sub(w.Ship.Position)
 distance:=delta.Len()
 speed:=w.Ship.Velocity.Len()
 // Pass through intermediate samples at speed; stop at final destination.
 final:=w.Flight.Next==len(w.Flight.Points)-1
 reach:=math.Max(7,speed*dt*2)
 if !final&&distance<reach {
  w.Flight.Next++
  target=w.Flight.Points[w.Flight.Next]
  delta=target.Sub(w.Ship.Position)
  distance=delta.Len()
  final=w.Flight.Next==len(w.Flight.Points)-1
 }
 if final&&distance<25&&speed<2 {
  w.Flight.Active=false
  w.Flight.Arrived=true
  w.Ship.Throttle=0
  return
 }
 desired:=math.Atan2(delta.X,delta.Y)
 if speed>2 {
  // At speed, steer toward a velocity vector that corrects the trajectory.
  desired=math.Atan2(delta.X*.15-w.Ship.Velocity.X,delta.Y*.15-w.Ship.Velocity.Y)
 }
 turn:=math.Remainder(desired-w.Ship.Heading,2*math.Pi)
 limit:=2.5*dt
 w.Ship.Heading+=clamp(turn,-limit,limit)
 // Slow down near the destination so we can actually stop.
 braking:=speed*speed/(2*7.5)+30
 if final&&distance<braking {
  w.Ship.Throttle=0
  // Active braking: thrust opposite the current velocity.
  if speed>.2 {
   stopHeading:=math.Atan2(-w.Ship.Velocity.X,-w.Ship.Velocity.Y)
   turn=math.Remainder(stopHeading-w.Ship.Heading,2*math.Pi)
   w.Ship.Heading+=clamp(turn,-limit,limit)
   if math.Abs(turn)<.22 {w.Ship.Throttle=.9}
  }
 } else if math.Abs(turn)<.55 {w.Ship.Throttle=.65}else{w.Ship.Throttle=.15}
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
