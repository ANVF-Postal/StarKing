package render

import (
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
