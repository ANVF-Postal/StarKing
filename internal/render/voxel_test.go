package render

import (
 "testing"
 "github.com/ANVF-Postal/StarKing/internal/sim"
)

func TestVoxelModelDeterministicAndSparseSurface(t *testing.T) {
 a,b:=makeVoxelRock(73),makeVoxelRock(73)
 if len(a.surfaces)==0||len(a.surfaces)>=voxelSize*voxelSize*voxelSize {t.Fatal("invalid exposed surface count")}
 if len(a.surfaces)!=len(b.surfaces) {t.Fatal("non-deterministic voxel surface")}
 for i:=range a.solid {if a.solid[i]!=b.solid[i] {t.Fatalf("voxel mismatch at %d",i)}}
}

func TestVoxelAndPolygonRenderingBothProduceVisibleAsteroids(t *testing.T) {
 a:=sim.Asteroid{ID:99,Position:sim.Vec2{X:0,Y:125},Altitude:30,Radius:36,Seed:73,Tint:1,Material:sim.RockClay}
 r:=NewRenderer([]sim.Asteroid{a})
 for _,voxel:=range []bool{true,false} {
  r.VoxelMode=voxel
  f:=NewFrame(180,100)
  r.Render(f,sim.Snapshot{Asteroids:[]sim.Asteroid{a}})
  count:=0
  for _,depth:=range f.Depth {if depth<1e8 {count++}}
  if count<60 {t.Fatalf("voxel=%v only %d covered pixels",voxel,count)}
 }
}


func BenchmarkAsteroidRenderer(b *testing.B) {
 w:=sim.NewWorld()
 r:=NewRenderer(w.Asteroids)
 frame:=NewFrame(152,56) // approximately 80x24 half-block cockpit
 snapshot:=w.Snapshot()
 for _,tc:=range []struct{name string;voxels bool}{{"voxels",true},{"polygons",false}} {
  b.Run(tc.name,func(b *testing.B){
   r.VoxelMode=tc.voxels
   b.ReportAllocs()
   b.ResetTimer()
   for i:=0;i<b.N;i++ {r.Render(frame,snapshot)}
  })
 }
}


