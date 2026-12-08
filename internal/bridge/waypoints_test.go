package bridge

import (
 "testing"

 "github.com/ANVF-Postal/StarKing/internal/sim"
)

func TestWaypointsInsertInSplineTravelOrder(t *testing.T) {
 u:=New()
 snap:=sim.Snapshot{}
 u.insertWaypoint(sim.Vec2{X:100,Y:0},snap)
 u.insertWaypoint(sim.Vec2{X:300,Y:0},snap)
 u.insertWaypoint(sim.Vec2{X:200,Y:0},snap)
 u.insertWaypoint(sim.Vec2{X:40,Y:0},snap)
 expected:=[]float64{40,100,200,300}
 if len(u.Waypoints)!=len(expected) {t.Fatalf("got %d waypoints",len(u.Waypoints))}
 for i,p:=range u.Waypoints {
  if p.X!=expected[i] {t.Fatalf("waypoint %d is %.1f instead of %.1f",i+1,p.X,expected[i])}
 }
}

func TestWaypointInsertionBetweenExistingControls(t *testing.T) {
 u:=New()
 snap:=sim.Snapshot{}
 u.insertWaypoint(sim.Vec2{X:0,Y:200},snap)
 u.insertWaypoint(sim.Vec2{X:150,Y:360},snap)
 // Projecting an arbitrary click near the existing interpolated path must
 // put the new handle between the two controls rather than at the end.
 u.insertWaypoint(sim.Vec2{X:75,Y:270},snap)
 if len(u.Waypoints)!=3||u.Waypoints[1].X!=75 {
  t.Fatalf("point was appended instead of inserted between controls: %+v",u.Waypoints)
 }
}

func TestNavigationShowsCompletedCourseInGrey(t *testing.T) {
 u:=New()
 u.Seat=Navigation
 u.Center=sim.Vec2{X:0,Y:0}
 u.Zoom=.08
 line:=[]sim.Vec2{{X:-100,Y:0},{X:0,Y:0},{X:100,Y:0}}
 snap:=sim.Snapshot{Flight:sim.FlightPlan{Points:line,Distance:100,Active:true}}
 s:=u.Render(100,70,snap,nil,0)
 y:=33
 past:=s.Cells[y*100+46]
 future:=s.Cells[y*100+54]
 if past.FG!=travelledGrey {t.Fatalf("flown part should be grey, got %+v",past.FG)}
 if future.FG!=violet {t.Fatalf("unflown part should stay violet, got %+v",future.FG)}
 snap.Flight.Active=false
 snap.Flight.Arrived=true
 snap.Flight.Distance=200
 s=u.Render(100,70,snap,nil,0)
 if s.Cells[y*100+54].FG!=travelledGrey {t.Fatal("completed voyage should be entirely grey")}
}

func TestReplanRetainsTraversedHistory(t *testing.T) {
 world:=sim.NewWorld()
 u:=New()
 u.Selected=1
 u.refreshRoute(world.Snapshot())
 if !world.SetFlightPlan(u.Route)||!world.LaunchFlight() {t.Fatal("launch failed")}
 u.appliedRevision=u.RouteRevision
 for i:=0;i<200;i++ {world.Step(.025)}
 alreadyFlown:=world.Flight.Distance
 if alreadyFlown<=0 {t.Fatal("ship did not move")}
 u.Waypoints=append(u.Waypoints,sim.Vec2{X:-150,Y:600})
 u.refreshRoute(world.Snapshot())
 u.SyncFlight(world)
 if len(u.History)<2 {t.Fatal("replan lost previously flown portion")}
 if !world.Flight.Active||world.Flight.Distance!=0 {t.Fatal("replanned flight should start a new progress count")}
 if last:=u.History[len(u.History)-1];last.Sub(world.Ship.Position).Len()>1e-5 {
  t.Fatalf("grey history should terminate at the replan position: %+v",last)
 }
}
