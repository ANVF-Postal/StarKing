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

// drawVoxelRock draws actual exposed cube faces. The earlier point-sprite
// renderer enlarged every square using (center.z-radius), so the entire
// asteroid visibly inflated as the camera approached it. Projecting each
// face's four corners eliminates that scale discontinuity and gives cubes
// real perspective and depth.
func drawVoxelRock(f *Frame,rock voxelRock,center v3,rotation,radius,focal,tint float64,albedo RGB) {
 if center.z<=1 {return}
 apparent:=radius*focal/center.z
 if apparent<1.6 {return}
 // Reject entire offscreen bodies before visiting their cube surfaces.
 bound:=radius*focal/math.Max(center.z-radius,1.5)
 screenX:=float64(f.W)/2+center.x*focal/center.z
 screenY:=float64(f.H)/2-center.y*focal/center.z
 if screenX+bound<0||screenX-bound>=float64(f.W)||screenY+bound<0||screenY-bound>=float64(f.H) {return}
 sn,cs:=math.Sin(rotation),math.Cos(rotation)
 sy,cy:=math.Sin(rotation*.37),math.Cos(rotation*.37)
 transform:=func(x,y,z float64) v3 {
  rx,rz:=x*cs+z*sn,-x*sn+z*cs
  ry:=y*cy-rz*sy
  rz=y*sy+rz*cy
  return v3{center.x+rx*radius,center.y+ry*radius,center.z+rz*radius}
 }
 // At subpixel sizes the existing distant glint handles the object.
 // Full geometry is only needed when the rock occupies meaningful pixels.
 // All visible faces are projected in world space; no sprite inflation.
 n:=voxelSize
 scale:=2/float64(n)
 light:=v3{-0.5,.75,-.9}.norm()
 directions:=[6][3]int{{1,0,0},{-1,0,0},{0,1,0},{0,-1,0},{0,0,1},{0,0,-1}}
 for _,p:=range rock.surfaces {
  x,y,z:=p[0],p[1],p[2]
  for side,d:=range directions {
   nx,ny,nz:=x+d[0],y+d[1],z+d[2]
   if nx>=0&&nx<n&&ny>=0&&ny<n&&nz>=0&&nz<n&&rock.solid[(nz*n+ny)*n+nx] {continue}
   // Cube face vertices in the asteroid's own coordinate system.
   loX:=(float64(x)-float64(n)/2)*scale
   loY:=(float64(y)-float64(n)/2)*scale
   loZ:=(float64(z)-float64(n)/2)*scale
   hiX,hiY,hiZ:=loX+scale,loY+scale,loZ+scale
   var corners [4]v3
   switch side {
   case 0: corners=[4]v3{{hiX,loY,loZ},{hiX,hiY,loZ},{hiX,hiY,hiZ},{hiX,loY,hiZ}}
   case 1: corners=[4]v3{{loX,loY,hiZ},{loX,hiY,hiZ},{loX,hiY,loZ},{loX,loY,loZ}}
   case 2: corners=[4]v3{{loX,hiY,loZ},{loX,hiY,hiZ},{hiX,hiY,hiZ},{hiX,hiY,loZ}}
   case 3: corners=[4]v3{{loX,loY,hiZ},{loX,loY,loZ},{hiX,loY,loZ},{hiX,loY,hiZ}}
   case 4: corners=[4]v3{{hiX,loY,hiZ},{hiX,hiY,hiZ},{loX,hiY,hiZ},{loX,loY,hiZ}}
   case 5: corners=[4]v3{{loX,loY,loZ},{loX,hiY,loZ},{hiX,hiY,loZ},{hiX,loY,loZ}}
   }
   for k,v:=range corners {corners[k]=transform(v.x,v.y,v.z)}
   // Do not project faces crossing the near plane; a future near-plane
   // clipper can handle those when interior asteroid views are supported.
   valid:=true
   for _,v:=range corners {if v.z<=1.5 {valid=false;break}}
   if !valid {continue}
   normal:=corners[1].sub(corners[0]).cross(corners[2].sub(corners[0])).norm()
   midpoint:=v3{(corners[0].x+corners[2].x)/2,(corners[0].y+corners[2].y)/2,(corners[0].z+corners[2].z)/2}
   // Back-face culling prevents the opposite wall from showing through.
   if normal.dot(midpoint)>=0 {continue}
   shade:=clamp((.42+.5*math.Max(0,normal.dot(light)))*tint,.24,1)
   shade*=.93+.07*math.Sin(float64(x*7+y*13+z*11))
   color:=RGB{uint8(clamp(float64(albedo.R)*shade,0,255)),uint8(clamp(float64(albedo.G)*shade,0,255)),uint8(clamp(float64(albedo.B)*shade,0,255))}
   rasterTriangle(f,corners[0],corners[1],corners[2],focal,color)
   rasterTriangle(f,corners[0],corners[2],corners[3],focal,color)
  }
 }
}
