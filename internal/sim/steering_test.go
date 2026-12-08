package sim

import (
 "math"
 "testing"
)

// Rail mode must never deviate from the displayed sampled curve, even across
// tight corners or when the free-flight momentum points the wrong way.
func TestAutopilotFollowsSplineExactly(t *testing.T) {
 w:=NewWorld()
 curve:=CatmullRom([]Vec2{{0,0},{-180,400},{-300,900},{-900,1700}},18)
 if !w.SetFlightPlan(curve)||!w.LaunchFlight(){t.Fatal("unable to launch")}
 w.Ship.Velocity=Vec2{X:90,Y:-60}
 previousDistance:=0.0
 for i:=0;i<3200&&w.Flight.Active;i++ {
  w.Step(.025)
  if w.Flight.Distance<previousDistance {t.Fatalf("course distance reversed at %d",i)}
  expected,_:=pointOnCourse(w.Flight.Points,w.Flight.Distance)
  if w.Ship.Position.Sub(expected).Len()>1e-7 {t.Fatalf("off spline at tick %d: %+v instead of %+v",i,w.Ship.Position,expected)}
  if math.IsNaN(w.Ship.Heading)||math.IsNaN(w.Ship.Position.X) {t.Fatalf("invalid state at tick %d",i)}
  previousDistance=w.Flight.Distance
 }
 if previousDistance<500 {t.Fatalf("ship did not advance along spline: %.1f",previousDistance)}
}

// The next sampled vertex should not cause a sudden correction or an overshoot.
func TestAutopilotTraversesTightCurveWithoutOvershoot(t *testing.T) {
 w:=NewWorld()
 curve:=CatmullRom([]Vec2{{0,0},{0,120},{50,210},{140,290},{210,450}},24)
 if !w.SetFlightPlan(curve)||!w.LaunchFlight(){t.Fatal("unable to launch")}
 for i:=0;i<3000&&w.Flight.Active;i++ {
  w.Step(.025)
  expected,_:=pointOnCourse(w.Flight.Points,w.Flight.Distance)
  if w.Ship.Position.Sub(expected).Len()>1e-7 {t.Fatalf("curve overshoot at tick %d",i)}
 }
 if !w.Flight.Arrived {t.Fatal("rail course never reached destination")}
 if w.Ship.Position.Sub(curve[len(curve)-1]).Len()>1e-6 {t.Fatal("did not end exactly at destination")}
 if w.Ship.Velocity.Len()!=0 {t.Fatal("ship should stop at completed destination")}
 for i:=0;i<20;i++ {w.Step(.025)}
 if w.Ship.Position.Sub(curve[len(curve)-1]).Len()>1e-6 {t.Fatal("ship drifted after arrival")}
}

func TestAutopilotReplanStartsAtCurrentPosition(t *testing.T) {
 w:=NewWorld()
 a:=CatmullRom([]Vec2{{0,0},{-200,600}},12)
 w.SetFlightPlan(a);w.LaunchFlight()
 for i:=0;i<600;i++{w.Step(.025)}
 previous:=w.Ship.Position
 speed:=w.Flight.Speed
 b:=CatmullRom([]Vec2{w.Ship.Position,{400,500},{800,1000}},12)
 if !w.SetFlightPlan(b)||!w.LaunchFlight(){t.Fatal("unable to replan")}
 if w.Ship.Position!=previous||w.Flight.Points[0]!=previous {t.Fatal("replan teleported ship")}
 if w.Flight.Speed!=speed {t.Fatal("replan unexpectedly reset cruise speed")}
 w.Step(.025)
 expected,_:=pointOnCourse(w.Flight.Points,w.Flight.Distance)
 if w.Ship.Position.Sub(expected).Len()>1e-7 {t.Fatal("replan drifted off revised spline")}
 if !w.Flight.Active {t.Fatal("replan must remain active")}
}

func TestRailAccelerationAndArrivalAreTimeStepIndependent(t *testing.T) {
 route:=[]Vec2{{0,0},{0,200}}
 a,b:=NewWorld(),NewWorld()
 a.SetFlightPlan(route);a.LaunchFlight()
 b.SetFlightPlan(route);b.LaunchFlight()
 for i:=0;i<400;i++ {a.Step(.025)}
 for i:=0;i<200;i++ {b.Step(.05)}
 if a.Ship.Position.Sub(b.Ship.Position).Len()>3 {t.Fatalf("different step size diverged: %+v %+v",a.Ship.Position,b.Ship.Position)}
 if !a.Flight.Arrived||!b.Flight.Arrived {t.Fatal("both paths should arrive")}
}
