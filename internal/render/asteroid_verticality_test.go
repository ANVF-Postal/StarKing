package render

import (
 "math"
 "testing"

 "github.com/ANVF-Postal/StarKing/internal/sim"
)

func TestElevatedAsteroidsOccupyUpperAndLowerView(t *testing.T) {
 asteroids:=[]sim.Asteroid{
  {ID:7001,Seed:21,Position:sim.Vec2{X:-32,Y:140},Altitude:70,Radius:24,Tint:1,Material:sim.RockClay},
  {ID:7002,Seed:22,Position:sim.Vec2{X:32,Y:140},Altitude:-70,Radius:24,Tint:1,Material:sim.RockIce},
 }
 r:=NewRenderer(asteroids)
 f:=NewFrame(180,100)
 snapshot:=sim.Snapshot{Asteroids:asteroids}
 r.Render(f,snapshot)
 above,below:=0,0
 for y:=0;y<f.H;y++ {
  for x:=0;x<f.W;x++ {
   if f.Depth[y*f.W+x]>=1e8 {continue}
   if y<f.H/2 {above++}else{below++}
  }
 }
 if above<10||below<10 {
  t.Fatalf("elevated rocks should bracket the camera horizon: above %d below %d",above,below)
 }
}

func TestDistantPebblesHaveDepth(t *testing.T) {
 asteroid:=sim.Asteroid{
  ID:7111,Seed:33,Position:sim.Vec2{X:0,Y:2200},
  Altitude:400,Radius:8,Tint:1,Material:sim.RockBrown,
 }
 f:=NewFrame(180,100)
 NewRenderer([]sim.Asteroid{asteroid}).Render(f,sim.Snapshot{Asteroids:[]sim.Asteroid{asteroid}})
 covered:=0
 for _,d:=range f.Depth {if d<1e8 {covered++}}
 if covered==0 {t.Fatal("distant pebble lost from view despite being in front of camera")}
}


// Test the *generated* field, not just hand-constructed rocks. An elevated
// large boulder must render as an actual multi-pixel mesh when approached;
// counting a single depth-tested glint is not enough.
func TestGeneratedElevatedBouldersHaveVisibleSilhouettes(t *testing.T) {
 w:=sim.NewWorld()
 var upper,lower *sim.Asteroid
 for i:=range w.Asteroids {
  a:=&w.Asteroids[i]
  if a.ID<100||a.Radius<27 {continue}
  if a.Altitude>35&&upper==nil {upper=a}
  if a.Altitude< -35&&lower==nil {lower=a}
 }
 if upper==nil||lower==nil {t.Fatal("generated fields lack elevated full-size boulders")}
 for _,tc:=range []struct{name string;rock *sim.Asteroid;wantUpper bool}{
  {"upper",upper,true},{"lower",lower,false},
 } {
  t.Run(tc.name,func(t *testing.T) {
   a:=*tc.rock
   // Look toward an ordinary field boulder from the 2D flight sheet.
   // Its center must be within the forward camera's vertical FOV.
   behind:=math.Max(125,math.Abs(a.Altitude)*3.2)
   ship:=sim.Ship{Position:sim.Vec2{X:a.Position.X,Y:a.Position.Y-behind}}
   frame:=NewFrame(200,120)
   NewRenderer([]sim.Asteroid{a}).Render(frame,sim.Snapshot{
    Ship:ship,Asteroids:[]sim.Asteroid{a},
   })
   covered:=0
   for y:=0;y<frame.H;y++ {
    for x:=0;x<frame.W;x++ {
     if frame.Depth[y*frame.W+x]>=1e8 {continue}
     if tc.wantUpper&&y<frame.H/2||!tc.wantUpper&&y>=frame.H/2 {covered++}
    }
   }
   if covered<35 {
    t.Fatalf("%s boulder only covers %d pixels (radius %.1f altitude %.1f distance %.1f); expected a real silhouette, not a speck",tc.name,covered,a.Radius,a.Altitude,behind)
   }
  })
 }
}

func TestWorldCoordinatesSupportThreeDimensionalDebris(t *testing.T) {
 w:=sim.NewWorld()
 for _,a:=range w.Asteroids {
  world:=a.WorldPosition()
  if world.X!=a.Position.X||world.Y!=a.Position.Y||world.Z!=a.Altitude {
   t.Fatalf("inconsistent XYZ coordinate for asteroid %d",a.ID)
  }
 }
 if w.Ship.WorldPosition().Z!=0 {t.Fatal("ship is expected on navigation sheet")}
}


func TestOpeningViewContainsLargeAsteroidsAboveAndBelow(t *testing.T) {
 w:=sim.NewWorld()
 f:=NewFrame(180,100)
 NewRenderer(w.Asteroids).Render(f,w.Snapshot())
 upper,lower:=0,0
 for y:=0;y<f.H;y++ {
  for x:=0;x<f.W;x++ {
   if f.Depth[y*f.W+x]>=1e8 {continue}
   if y<f.H/2 {upper++}else{lower++}
  }
 }
 if upper<60||lower<60 {
  t.Fatalf("opening cockpit must show substantive asteroid meshes above AND below horizon, got upper=%d lower=%d",upper,lower)
 }
}


// A pilot following the 2D sheet into a *generated* belt should encounter
// large rocks on both sides of the horizon, not just distant glints.
func TestEachFieldApproachHasLargeVisibleRocksAtBothElevations(t *testing.T) {
 w:=sim.NewWorld()
 for _,h:=range w.Hazards {
  if h.Kind==sim.HazardGas {continue}
  ship:=sim.Ship{Position:sim.Vec2{X:h.Center.X,Y:h.Center.Y-h.Radius*.68}}
  for side:=0;side<2;side++ {
   sign:=1.0
   if side==1 {sign=-1}
   target:=sim.Vec2{X:h.Center.X+sign*h.Radius*.14,Y:h.Center.Y-h.Radius*.16}
   var candidate *sim.Asteroid
   for i:=range w.Asteroids {
    a:=&w.Asteroids[i]
    if a.Position==target&&a.Radius>=40&&a.Altitude*sign>40 {candidate=a;break}
   }
   if candidate==nil {t.Fatalf("missing elevated full-size approach rock for %s side %d",h.Name,side)}
   f:=NewFrame(180,100)
   NewRenderer([]sim.Asteroid{*candidate}).Render(f,sim.Snapshot{
    Ship:ship,Asteroids:[]sim.Asteroid{*candidate},
   })
   covered:=0
   for y:=0;y<f.H;y++ {
    for x:=0;x<f.W;x++ {
     if f.Depth[y*f.W+x]>=1e8 {continue}
     if sign>0&&y<50||sign<0&&y>=50 {covered++}
    }
   }
   if covered<100 {
    t.Fatalf("%s elevated rock looks like a speck: side=%d pixels=%d radius=%.1f elevation=%.1f",h.Name,side,covered,candidate.Radius,candidate.Altitude)
   }
  }
 }
}


// Regression for the real bug: mesh vertices must include the body's world
// altitude. Previous tests only counted upper/lower pixels, allowing a mesh
// incorrectly centered on the horizon to pass because it spans both halves.
func TestFullSizeAsteroidMeshTracksWorldAltitude(t *testing.T) {
 for _,tc:=range []struct{name string; altitude float64; upper bool}{
  {"high",65,true},
  {"low",-65,false},
 } {
  t.Run(tc.name,func(t *testing.T) {
   a:=sim.Asteroid{
    ID:9821,Position:sim.Vec2{X:0,Y:200},Altitude:tc.altitude,
    Radius:32,Seed:314159,Tint:1,Material:sim.RockClay,
   }
   f:=NewFrame(200,120)
   NewRenderer([]sim.Asteroid{a}).Render(f,sim.Snapshot{
    Asteroids:[]sim.Asteroid{a},
   })
   count:=0
   sumY:=0
   top,bottom:=0,0
   for y:=0;y<f.H;y++ {
    for x:=0;x<f.W;x++ {
     if f.Depth[y*f.W+x]>=1e8 {continue}
     count++
     sumY+=y
     if y<f.H/2 {top++} else {bottom++}
    }
   }
   if count<100 {t.Fatalf("expected a full-size mesh, got %d pixels",count)}
   centroid:=float64(sumY)/float64(count)
   if tc.upper {
    if centroid>=float64(f.H)*.38||top<bottom*4 {
     t.Fatalf("elevated mesh is stuck on horizon: centroid %.1f upper=%d lower=%d",centroid,top,bottom)
    }
   } else if centroid<=float64(f.H)*.62||bottom<top*4 {
    t.Fatalf("negative-altitude mesh is stuck on horizon: centroid %.1f upper=%d lower=%d",centroid,top,bottom)
   }
  })
 }
}
