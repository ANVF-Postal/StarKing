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
// sampleCourse follows distance along the physical world-space curve, rather
// than pointing at one map sample and abruptly switching to the next.
func (w *World) sampleCourse(lookAhead float64) (Vec2, float64) {
 points := w.Flight.Points
 if len(points)<2 {return w.Ship.Position,0}
 // Find the closest position on any remaining segment. Progress can advance,
 // never jump backwards to a previously passed point.
 first := w.Flight.Next-1
 if first<0 {first=0}
 if first>=len(points)-1 {first=len(points)-2}
 bestSeg,bestT,bestDistance:=first,0.0,math.MaxFloat64
 for i:=first;i<len(points)-1;i++ {
  segment:=points[i+1].Sub(points[i])
  lengthSquared:=segment.X*segment.X+segment.Y*segment.Y
  if lengthSquared<1e-8 {continue}
  relative:=w.Ship.Position.Sub(points[i])
  t:=clamp((relative.X*segment.X+relative.Y*segment.Y)/lengthSquared,0,1)
  projected:=points[i].Add(segment.Scale(t))
  distance:=projected.Sub(w.Ship.Position).Len()
  if distance<bestDistance {bestDistance=distance;bestSeg=i;bestT=t}
 }
 w.Flight.Next=bestSeg+1
 segment:=points[bestSeg+1].Sub(points[bestSeg])
 remaining:=segment.Len()*(1-bestT)
 if remaining>=lookAhead&&segment.Len()>0 {
  return points[bestSeg].Add(segment.Scale(bestT+lookAhead/segment.Len())), bestDistance
 }
 lookAhead-=remaining
 for i:=bestSeg+1;i<len(points)-1;i++ {
  segment=points[i+1].Sub(points[i])
  length:=segment.Len()
  if length>=lookAhead&&length>0 {
   return points[i].Add(segment.Scale(lookAhead/length)),bestDistance
  }
  lookAhead-=length
 }
 return points[len(points)-1],bestDistance
}

// steerToward is a damped yaw controller: rate and angular acceleration are
// bounded, including at the seam between spline samples and during braking.
func (w *World) steerToward(desired,dt float64) float64 {
 errorAngle:=math.Remainder(desired-w.Ship.Heading,2*math.Pi)
 targetRate:=clamp(errorAngle*1.4,-.48,.48)
 w.Ship.YawRate+=clamp(targetRate-w.Ship.YawRate,-.85*dt,.85*dt)
 w.Ship.Heading=math.Remainder(w.Ship.Heading+w.Ship.YawRate*dt,2*math.Pi)
 return errorAngle
}
func (w *World) autopilot(dt float64) {
 if !w.Flight.Active||len(w.Flight.Points)<2 {return}
 destination:=w.Flight.Points[len(w.Flight.Points)-1]
 delta:=destination.Sub(w.Ship.Position)
 distance:=delta.Len()
 speed:=w.Ship.Velocity.Len()
 if distance<25&&speed<2 {
  w.Flight.Active=false
  w.Flight.Arrived=true
  w.Ship.Throttle=0
  w.Ship.YawRate=0
  return
 }
 lookAhead:=clamp(35+speed*2.0,35,160)
 aim,crossTrack:=w.sampleCourse(lookAhead)
 direction:=aim.Sub(w.Ship.Position)
 // No chase of individual rasterized chart cells or densely sampled knots.
 // Curve-following lookahead changes continuously as the vessel moves.
 desired:=math.Atan2(direction.X,direction.Y)
 brakeDistance:=speed*speed/(2*6.5)+55
 braking:=distance<brakeDistance
 if braking&&speed>.35 {
  // Choose ONE steering target per tick, instead of the old double-turn.
  desired=math.Atan2(-w.Ship.Velocity.X,-w.Ship.Velocity.Y)
 }
 errorAngle:=w.steerToward(desired,dt)
 switch {
 case braking:
  if speed<.35 {
   w.Ship.Throttle=0
  }else if math.Abs(errorAngle)<.28 {
   w.Ship.Throttle=.85
  }else {
   w.Ship.Throttle=0
  }
 case speed>46:
  // Coast rather than continuously accelerating without a speed budget.
  w.Ship.Throttle=0
 case math.Abs(errorAngle)>.65:
  w.Ship.Throttle=.1
 case crossTrack>100:
  w.Ship.Throttle=.35
 default:
  w.Ship.Throttle=.6
 }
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
