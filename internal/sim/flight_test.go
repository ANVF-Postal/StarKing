package sim

import "testing"

func TestSplineEndpointsAndFlight(t *testing.T) {
 points:=[]Vec2{{0,0},{120,80},{200,400}}
 curve:=CatmullRom(points,10)
 if len(curve)!=21||curve[0]!=points[0]||curve[len(curve)-1]!=points[2] {t.Fatalf("bad spline endpoints: %+v",curve)}
 w:=NewWorld()
 if w.LaunchFlight() {t.Fatal("launched without route")}
 if !w.SetFlightPlan(curve)||!w.LaunchFlight() {t.Fatal("flight launch failed")}
 start:=w.Ship.Position
 for i:=0;i<200;i++ {w.Step(.025)}
 if w.Ship.Position==start {t.Fatal("autopilot did not move ship")}
 snapshot:=w.Snapshot()
 snapshot.Flight.Points[0].X=999
 if w.Flight.Points[0].X==999 {t.Fatal("flight snapshot aliases world")}
 w.CancelFlight()
 if w.Flight.Active {t.Fatal("cancel failed")}
}
