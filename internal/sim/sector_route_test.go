package sim

import (
 "math"
 "testing"
)

func TestPlanetHasPhysicalScaleAndVerticalRockDistribution(t *testing.T) {
 w:=NewWorld()
 planet:=w.Destinations[2]
 if planet.Radius<200||planet.AvoidRadius<=planet.Radius||planet.LandingRadius<=planet.Radius||planet.LandingRadius>=planet.AvoidRadius {
  t.Fatalf("planet radii should represent a giant solid world and standoff: %+v",planet)
 }
 above,below:=0,0
 for _,a:=range w.Asteroids {
  if a.Altitude>1 {above++}
  if a.Altitude< -1 {below++}
 }
 if above<10||below<10 {t.Fatalf("expected vertical field distribution: above=%d below=%d",above,below)}
 w2:=NewWorld()
 for i,a:=range w.Asteroids {
  if a.Altitude!=w2.Asteroids[i].Altitude {t.Fatal("vertical offsets not deterministic")}
 }
}

func TestPlanetAvoidanceBulgesFreeformSpline(t *testing.T) {
 w:=NewWorld()
 planet:=w.Destinations[2]
 start:=Vec2{X:planet.Position.X,Y:planet.Position.Y-1300}
 finish:=Vec2{X:planet.Position.X,Y:planet.Position.Y+1300}
 route:=BuildSectorRoute(start,[]Vec2{finish},-1,w.Destinations)
 if len(route)<10 {t.Fatalf("expected a detailed route, got %d",len(route))}
 if !RouteClearsPlanet(route,planet) {t.Fatal("freeform route crossed planet exclusion ring")}
 if route[0]!=start||route[len(route)-1]!=finish {t.Fatal("bulge changed route endpoints")}
 varied:=false
 for _,p:=range route {if math.Abs(p.X-start.X)>planet.AvoidRadius*.6 {varied=true}}
 if !varied {t.Fatal("expected spline to bulge around planet")}
}

func TestPlanetTargetAllowsDeliberateLandingApproach(t *testing.T) {
 w:=NewWorld()
 planet:=w.Destinations[2]
 start:=Vec2{X:planet.Position.X,Y:planet.Position.Y-1200}
 route:=BuildSectorRoute(start,nil,2,w.Destinations)
 if len(route)<2 {t.Fatal("target route missing")}
 end:=route[len(route)-1]
 if math.Abs(end.Sub(planet.Position).Len()-planet.LandingRadius)>1e-6 {
  t.Fatalf("target should stop at planetary approach distance: %v",end.Sub(planet.Position).Len())
 }
 if end.Sub(planet.Position).Len()<=planet.Radius {t.Fatal("landing approach intersects visible surface")}
 if route[0]!=start {t.Fatal("planet target moved launch position")}
 if !RouteClearsPlanet(route,w.Destinations[1]) {t.Fatal("target route passed through another restricted body")}
}

func TestArbitraryWaypointRouteWithoutDestination(t *testing.T) {
 w:=NewWorld()
 start:=w.Ship.Position
 goal:=Vec2{X:-340,Y:550}
 route:=BuildSectorRoute(start,[]Vec2{{X:-180,Y:230},goal},-1,w.Destinations)
 if len(route)<2||route[0]!=start||route[len(route)-1]!=goal {t.Fatal("cannot create an arbitrary route with no target")}
}

func TestManualFlightRespectsPlanetaryStandOff(t *testing.T) {
 w:=NewWorld()
 planet:=w.Destinations[2]
 w.Ship.Position=Vec2{X:planet.Position.X,Y:planet.Position.Y-planet.AvoidRadius-2}
 w.Ship.Heading=0 // towards the planet
 w.ChangeThrottle(1)
 for i:=0;i<1000;i++ {
  w.Step(.025)
  if w.Ship.Position.Sub(planet.Position).Len()<planet.AvoidRadius-1e-6 {
   t.Fatalf("manual flight entered planetary no-fly perimeter at tick %d",i)
  }
 }
 // After an intentional approach, a ship is permitted within the traffic
 // exclusion ring but still cannot fly through the planet.
 w.Flight=FlightPlan{Arrived:true}
 w.Ship.Position=Vec2{X:planet.Position.X,Y:planet.Position.Y-planet.LandingRadius}
 w.Ship.Velocity=Vec2{}
 w.ChangeThrottle(1)
 for i:=0;i<1000;i++ {
  w.Step(.025)
  if w.Ship.Position.Sub(planet.Position).Len()<planet.LandingRadius-1e-6 {
   t.Fatalf("manual flight crossed planetary landing shell at tick %d",i)
  }
 }
}

func TestStandardPlanetRulesApplyToEveryPlanet(t *testing.T) {
 w:=NewWorld()
 w.Destinations=append(w.Destinations,Destination{
  Name:"SECOND PLANET",Kind:DestinationPlanet,
  Position:Vec2{X:4000,Y:8000},Radius:50,
 })
 w.standardizePlanetRadii()
 planets:=0
 for _,d:=range w.Destinations {
  if d.Kind==DestinationPlanet {
   planets++
   if d.Radius<200||d.LandingRadius<=d.Radius||d.AvoidRadius<=d.LandingRadius||d.SafeRadius<d.AvoidRadius {
    t.Fatalf("planet %s is missing standard standoff: %+v",d.Name,d)
   }
  } else if d.AvoidRadius!=0||d.LandingRadius!=0 {
   t.Fatalf("station %s should not acquire a planetary exclusion ring",d.Name)
  }
 }
 if planets!=2 {t.Fatalf("expected two classified planets, got %d",planets)}
 route:=BuildSectorRoute(Vec2{X:4000,Y:6800},[]Vec2{{X:4000,Y:9200}},-1,w.Destinations)
 if !RouteClearsPlanet(route,w.Destinations[len(w.Destinations)-1]) {
  t.Fatal("second planet must also repel freeform routes")
 }
}

func TestAsteroidFieldsAreThickWithVariedBodySizes(t *testing.T) {
 w:=NewWorld()
 for _,h:=range w.Hazards {
  if h.Kind==HazardGas {continue}
  count,upper,lower,small,large:=0,0,0,0,0
  for _,rock:=range w.Asteroids {
   if rock.ID<100||rock.Position.Sub(h.Center).Len()>h.Radius {continue}
   count++
   if rock.Altitude>h.Radius*.4 {upper++}
   if rock.Altitude< -h.Radius*.4 {lower++}
   if rock.Radius<10 {small++}
   if rock.Radius>20 {large++}
  }
  if count<30||upper<5||lower<5||small<5||large<1 {
   t.Fatalf("field %s lacks thick, varied rocks: total=%d above=%d below=%d small=%d large=%d",h.Name,count,upper,lower,small,large)
  }
 }
}
