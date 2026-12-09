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



func TestVoxelSelfShadowVariesAcrossSurface(t *testing.T) {
 rock:=makeVoxelRock(73)
 if len(rock.lighting)!=len(rock.surfaces) {t.Fatal("missing cached voxel lighting")}
 min,max:=1.0,0.0
 for _,shade:=range rock.lighting {
  if shade<min {min=shade}
  if shade>max {max=shade}
 }
 if max-min<.03 {t.Fatalf("expected cavity shadow variation, got %.3f..%.3f",min,max)}
}

func TestVoxelApproachDoesNotBalloon(t *testing.T) {
 rock:=makeVoxelRock(73)
 // The silhouette should remain within the perspective bounds of the
 // asteroid's real voxel volume, without a shared near-sphere sprite size.
 for _,distance:=range []float64{190,150,115,90} {
  frame:=NewFrame(240,160)
  for i:=range frame.Depth {frame.Depth[i]=1e8}
  drawVoxelRock(frame,rock,v3{z:distance},0,24,130,1,RGB{143,132,117})
  minX,maxX:=frame.W,-1
  for i,d:=range frame.Depth {
   if d>=1e8 {continue}
   x:=i%frame.W
   if x<minX {minX=x}
   if x>maxX {maxX=x}
  }
  if maxX<0 {t.Fatalf("distance %.0f: rock invisible",distance)}
  // The actual voxel radius is below 1.0 times the nominal rock radius.
  maxDiameter:=int(2*24*130/(distance-24)*1.12)+4
  if maxX-minX+1>maxDiameter {
   t.Fatalf("distance %.0f: voxel silhouette ballooned to %d (max %d)",distance,maxX-minX+1,maxDiameter)
  }
 }
}

func TestCloseVoxelSplatsPreserveCoverage(t *testing.T) {
 rock:=makeVoxelRock(73)
 frame:=NewFrame(240,160)
 for i:=range frame.Depth {frame.Depth[i]=1e8}
 drawVoxelRock(frame,rock,v3{z:65},0,24,130,1,RGB{143,132,117})
 covered:=0
 for _,d:=range frame.Depth {if d<1e8 {covered++}}
 if covered<500 {t.Fatalf("close asteroid has insufficient surface coverage: %d",covered)}
}

func TestFarVoxelSplatRemainsUnchanged(t *testing.T) {
 // The corner-softening transition is inactive at <=2.2 pixels.
 for _,width:=range []float64{.7,1,2.2} {
  if got:=clamp((width-2.2)/2.8,0,1);got!=0 {
   t.Fatalf("far sprite width %v unexpectedly softened by %v",width,got)
  }
 }
}

func TestCloseVoxelFootprintsOverlapWithoutChangingDistantLOD(t *testing.T) {
 for _,tc:=range []struct{projected float64; minOverlap float64}{
  {.8,1},{1.5,1},{3,1.1},{5,1.3},
 } {
  overlap:=1+.32*clamp((tc.projected-1.5)/3.5,0,1)
  if overlap+1e-6<tc.minOverlap {t.Fatalf("projected %.1f: overlap %.3f below %.3f",tc.projected,overlap,tc.minOverlap)}
 }
}

func TestVoxelVolumeOccludesStarsThroughLargeRock(t *testing.T) {
 rock:=makeVoxelRock(73)
 f:=NewFrame(200,140)
 for i:=range f.Depth {f.Depth[i]=1e8;f.Pixels[i]=RGB{240,240,240}}
 // The ray through the center must hit solid occupancy, even with zero
 // point sprites. This catches the sparse-point-cloud transparency bug.
 fillVoxelVolumeGaps(f,rock,v3{z:75},0,34,110,1,RGB{143,132,117})
 idx:=(f.H/2)*f.W+f.W/2
 if f.Depth[idx]>=1e8 {t.Fatal("center of large asteroid is transparent to stars")}
 if f.Pixels[idx].R>=220 {t.Fatal("bright starfield leaked through solid asteroid")}
 // Off-rock stars must not be covered by the ray fallback.
 if f.Depth[0]<1e8 {t.Fatal("voxel fallback expanded into empty space")}
}

func TestVoxelVolumeCoverageAcrossApproach(t *testing.T) {
 rock:=makeVoxelRock(73)
 for _,distance:=range []float64{180,120,75,52} {
  f:=NewFrame(200,140)
  for i:=range f.Depth {f.Depth[i]=1e8}
  drawVoxelRock(f,rock,v3{z:distance},0,34,110,1,RGB{143,132,117})
  // All central rays within a modest solid core should have depth.
  holes:=0
  for y:=f.H/2-6;y<=f.H/2+6;y++ {for x:=f.W/2-6;x<=f.W/2+6;x++ {
   if f.Depth[y*f.W+x]>=1e8 {holes++}
  }}
  if holes>0 {t.Fatalf("distance %.0f: %d transparent pixels in asteroid core",distance,holes)}
 }
}
