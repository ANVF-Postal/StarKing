package sim

import (
 "math"
 "testing"
)

func TestAutopilotBoundedYawAlongCurvedCourse(t *testing.T) {
 w:=NewWorld()
 curve:=CatmullRom([]Vec2{{0,0},{-180,400},{-300,900},{-900,1700}},18)
 if !w.SetFlightPlan(curve)||!w.LaunchFlight(){t.Fatal("unable to launch")}
 previousHeading:=w.Ship.Heading
 previousRate:=w.Ship.YawRate
 var distanceMoved float64
 for i:=0;i<3200;i++ {
  before:=w.Ship.Position
  w.Step(.025)
  distanceMoved+=w.Ship.Position.Sub(before).Len()
  yawStep:=math.Abs(math.Remainder(w.Ship.Heading-previousHeading,2*math.Pi))
  if yawStep>.48*.025+1e-8 {t.Fatalf("abrupt yaw at step %d: %.5f radians",i,yawStep)}
  if math.Abs(w.Ship.YawRate-previousRate)>.85*.025+1e-8 {t.Fatalf("angular velocity jumped at step %d",i)}
  if math.IsNaN(w.Ship.Heading)||math.IsNaN(w.Ship.Position.X) {t.Fatalf("invalid physical state at %d",i)}
  previousHeading,previousRate=w.Ship.Heading,w.Ship.YawRate
 }
 if distanceMoved<100 {t.Fatalf("ship made little progress: %.1f",distanceMoved)}
}

func TestAutopilotContinuousBetweenSplineSamples(t *testing.T) {
 // Sparse points exaggerate the previous stop-and-turn behavior at knots.
 w:=NewWorld()
 curve:=[]Vec2{{0,0},{0,120},{50,210},{140,290},{210,450}}
 if !w.SetFlightPlan(curve)||!w.LaunchFlight(){t.Fatal("unable to launch")}
 for i:=0;i<2200;i++ {
  old:=w.Ship.Heading
  w.Step(.025)
  if math.Abs(math.Remainder(w.Ship.Heading-old,2*math.Pi))>.48*.025+1e-7 {
   t.Fatalf("snapped heading at tick %d",i)
  }
 }
 if w.Ship.Position.Len()<100 {t.Fatal("flight failed to progress along course")}
}

func TestAutopilotReplanKeepsDampedSteering(t *testing.T) {
 w:=NewWorld()
 a:=CatmullRom([]Vec2{{0,0},{-200,600}},12)
 w.SetFlightPlan(a);w.LaunchFlight()
 for i:=0;i<600;i++{w.Step(.025)}
 before:=w.Ship.YawRate
 heading:=w.Ship.Heading
 b:=CatmullRom([]Vec2{w.Ship.Position,{400,500},{800,1000}},12)
 if !w.SetFlightPlan(b)||!w.LaunchFlight(){t.Fatal("unable to replan")}
 w.Step(.025)
 if math.Abs(w.Ship.YawRate-before)>.85*.025+1e-7 {t.Fatal("replan snapped angular velocity")}
 if math.Abs(math.Remainder(w.Ship.Heading-heading,2*math.Pi))>.48*.025+1e-7 {t.Fatal("replan snapped heading")}
 if !w.Flight.Active {t.Fatal("replan must remain active")}
}
