package render

import (
 "math"
 "math/rand"
)

// voxelRock is generated once per seed. The dense 24^3 occupancy grid is
// compact, deterministic and intentionally independent of world physics.
const voxelSize=24
type voxelRock struct { solid []bool; surfaces [][3]int }

func makeVoxelRock(seed uint32) voxelRock {
 n:=voxelSize
 v:=voxelRock{solid:make([]bool,n*n*n)}
 rng:=rand.New(rand.NewSource(int64(seed)))
 // Low-frequency directional deformation and several excavated pockets.
 phase:=[3]float64{rng.Float64()*6.28,rng.Float64()*6.28,rng.Float64()*6.28}
 for z:=0;z<n;z++ {for y:=0;y<n;y++ {for x:=0;x<n;x++ {
  fx:=(float64(x)+.5-float64(n)/2)/(float64(n)*.5)
  fy:=(float64(y)+.5-float64(n)/2)/(float64(n)*.5)
  fz:=(float64(z)+.5-float64(n)/2)/(float64(n)*.5)
  distortion:=.12*math.Sin(fx*5+phase[0])*math.Sin(fz*4+phase[1])+
   .09*math.Cos(fy*7+phase[2])*math.Sin(fx*6+phase[1])
  radius:=math.Sqrt(fx*fx+fy*fy+fz*fz)
  v.solid[(z*n+y)*n+x]=radius<.79+distortion
 }}}
 for z:=0;z<n;z++ {for y:=0;y<n;y++ {for x:=0;x<n;x++ {
  idx:=(z*n+y)*n+x
  if !v.solid[idx] {continue}
  if x==0||x==n-1||y==0||y==n-1||z==0||z==n-1||
   !v.solid[idx-1]||!v.solid[idx+1]||!v.solid[idx-n]||!v.solid[idx+n]||
   !v.solid[idx-n*n]||!v.solid[idx+n*n] {
    v.surfaces=append(v.surfaces,[3]int{x,y,z})
  }
 }}}
 return v
}

// drawVoxelRock renders exposed cubic voxels as projected, depth-tested
// surface points. At small projected sizes it automatically groups samples,
// avoiding invisible subpixel geometry. Large rocks keep a distinctly
// stair-stepped, material-colored silhouette.
func drawVoxelRock(f *Frame,rock voxelRock,center v3,rotation,radius,focal,tint float64,albedo RGB) {
 if center.z<=1 {return}
 apparent:=radius*focal/center.z
 if apparent<1.6 {return}
 stride:=1
 if apparent<9 {stride=3} else if apparent<18 {stride=2}
 sn,cs:=math.Sin(rotation),math.Cos(rotation)
 sy,cy:=math.Sin(rotation*.37),math.Cos(rotation*.37)
 // Draw coarse samples first, then finer samples through the depth buffer.
 // Projected cubes are solid squares, not disconnected dots.
 cubePixels:=int(math.Ceil((2*radius/voxelSize)*focal/math.Max(center.z-radius,1)))
 if cubePixels<1 {cubePixels=1}
 if cubePixels>18 {cubePixels=18}
 half:=cubePixels/2
 for i:=0;i<len(rock.surfaces);i+=stride {
  p:=rock.surfaces[i]
  x:=(float64(p[0])+.5-voxelSize/2)*2/voxelSize
  y:=(float64(p[1])+.5-voxelSize/2)*2/voxelSize
  z:=(float64(p[2])+.5-voxelSize/2)*2/voxelSize
  rx,rz:=x*cs+z*sn,-x*sn+z*cs
  ry:=y*cy-rz*sy
  rz=y*sy+rz*cy
  px,py,pz:=center.x+rx*radius,center.y+ry*radius,center.z+rz*radius
  if pz<=1.5 {continue}
  sx:=int(float64(f.W)/2+px*focal/pz)
  screenY:=int(float64(f.H)/2-py*focal/pz)
  if sx+half<0||sx-half>=f.W||screenY+half<0||screenY-half>=f.H {continue}
  // A small fixed palette of face-level tones reads well in ANSI.
  shade:=.52+.24*(float64(p[1])/voxelSize)+.12*math.Sin(float64(p[0]*7+p[2]*11))
  shade=clamp(shade*tint,.24,1)
  color:=RGB{uint8(clamp(float64(albedo.R)*shade,0,255)),uint8(clamp(float64(albedo.G)*shade,0,255)),uint8(clamp(float64(albedo.B)*shade,0,255))}
  for yy:=screenY-half;yy<=screenY+half;yy++ {
   if yy<0||yy>=f.H {continue}
   for xx:=sx-half;xx<=sx+half;xx++ {
    if xx<0||xx>=f.W {continue}
    idx:=yy*f.W+xx
    if pz<f.Depth[idx] {f.Depth[idx]=pz;f.Pixels[idx]=color}
   }
  }
 }
}
