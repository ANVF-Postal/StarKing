package render

import (
 "math"
 "testing"

 "github.com/ANVF-Postal/StarKing/internal/sim"
)

func TestPlanetRenderedAsDepthTestedSphere(t *testing.T) {
 w:=sim.NewWorld()
 planet:=w.Destinations[2]
 w.Ship.Position=sim.Vec2{X:planet.Position.X,Y:planet.Position.Y-planet.LandingRadius}
 w.Ship.Heading=0
 r:=NewRenderer(w.Asteroids)
 f:=NewFrame(180,100)
 r.Render(f,w.Snapshot())
 covered:=0
 varyingDepth:=false
 firstDepth:=0.0
 for _,d:=range f.Depth {
  if d>=1e8 {continue}
  covered++
  if firstDepth==0 {firstDepth=d}else if math.Abs(firstDepth-d)>1 {varyingDepth=true}
 }
 if covered<1000 {t.Fatalf("expected a giant sphere near its approach standoff, got %d pixels",covered)}
 if !varyingDepth {t.Fatal("planet must have a curved, depth-tested surface")}
}
