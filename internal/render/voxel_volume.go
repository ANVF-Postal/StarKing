package render

import "math"

// fillVoxelVolumeGaps closes holes using the actual 24^3 solid occupancy,
// rather than guessing from neighboring splats. It traces only pixels that
// the cheap point renderer did not cover, so most of the rock remains cheap.
// This is NOT cube-face rasterization: each ray stops at its first solid cell.
func fillVoxelVolumeGaps(f *Frame, rock voxelRock, center v3, rotation, radius, focal, tint float64, albedo RGB) {
 if radius<=0 || center.z+radius<=1.5 {return}
 sn,cs:=math.Sin(rotation),math.Cos(rotation)
 sy,cy:=math.Sin(rotation*.37),math.Cos(rotation*.37)
 // Undo the exact yaw/pitch used for the point sprites.
 inverse:=func(v v3) v3 {
  yy:=v.y*cy+v.z*sy
  zz:=-v.y*sy+v.z*cy
  return v3{v.x*cs-zz*sn,yy,v.x*sn+zz*cs}
 }
 origin:=inverse(v3{-center.x,-center.y,-center.z})
 // Bound scan to the rock's possible perspective footprint.
 bound:=float64(f.W+f.H)
 if center.z>radius+2 {bound=radius*focal/(center.z-radius)*1.12+3}
 cx,cyScreen:=float64(f.W)/2,float64(f.H)/2
 if center.z>1 {cx+=center.x*focal/center.z;cyScreen-=center.y*focal/center.z}
 x0:=int(math.Max(0,math.Floor(cx-bound)))
 x1:=int(math.Min(float64(f.W-1),math.Ceil(cx+bound)))
 y0:=int(math.Max(0,math.Floor(cyScreen-bound)))
 y1:=int(math.Min(float64(f.H-1),math.Ceil(cyScreen+bound)))
 if x0>x1||y0>y1 {return}
 // The step is smaller than one voxel, so no occupied cell can be skipped.
 stepWorld:=2*radius/float64(voxelSize)*.48
 light:=inverse(v3{-.45,.65,-.8}).norm()
 for py:=y0;py<=y1;py++ {
  for px:=x0;px<=x1;px++ {
   idx:=py*f.W+px
   // Already covered by a surface splat of this body (or closer geometry).
   // Uncovered pixels usually have infinite depth (stars have no depth).
   if f.Depth[idx]>=center.z-radius && f.Depth[idx]<=center.z+radius {continue}
   u:=(float64(px)+.5-float64(f.W)/2)/focal
   v:=(float64(f.H)/2-float64(py)-.5)/focal
   direction:=inverse(v3{u, v, 1})
   // Slab intersection in asteroid-local coordinates [-radius,radius].
   entry,exit:=-math.MaxFloat64,math.MaxFloat64
   for axis:=0;axis<3;axis++ {
    var o,d float64
    switch axis {case 0:o,d=origin.x,direction.x;case 1:o,d=origin.y,direction.y;default:o,d=origin.z,direction.z}
    if math.Abs(d)<1e-10 {
     if o< -radius||o>radius {exit=-1;break}
     continue
    }
    lo,hi:=(-radius-o)/d,(radius-o)/d
    if lo>hi {lo,hi=hi,lo}
    if lo>entry {entry=lo}
    if hi<exit {exit=hi}
   }
   if exit<entry||exit<=1.5 {continue}
   if entry<1.5 {entry=1.5}
   step:=stepWorld/math.Sqrt(1+u*u+v*v)
   // The nearest occupied voxel wins; sample a half-step before entry
   // and every half-voxel afterwards to prevent ray-marching holes.
   for t:=entry;t<=exit+step*.5;t+=step {
    if t>=f.Depth[idx] {break}
    pos:=v3{origin.x+direction.x*t,origin.y+direction.y*t,origin.z+direction.z*t}
    ix:=int(math.Floor((pos.x/radius+1)*voxelSize/2))
    iy:=int(math.Floor((pos.y/radius+1)*voxelSize/2))
    iz:=int(math.Floor((pos.z/radius+1)*voxelSize/2))
    if ix<0||iy<0||iz<0||ix>=voxelSize||iy>=voxelSize||iz>=voxelSize {continue}
    if !rock.solid[(iz*voxelSize+iy)*voxelSize+ix] {continue}
    normal:=pos.norm()
    diffuse:=math.Max(0,normal.dot(light))
    shade:=clamp((.20+.73*diffuse)*.76*tint,.12,1)
    f.Pixels[idx]=RGB{
     uint8(clamp(float64(albedo.R)*shade,0,255)),
     uint8(clamp(float64(albedo.G)*shade,0,255)),
     uint8(clamp(float64(albedo.B)*shade,0,255)),
    }
    f.Depth[idx]=t
    break
   }
  }
 }
}
