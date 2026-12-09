package render

import (
 "math"
 "math/rand"
)

// voxelRock is generated once per seed. The dense 24^3 occupancy grid is
// compact, deterministic and intentionally independent of world physics.
const voxelSize=24
type voxelRock struct { solid []bool; surfaces [][3]int; lighting []float64 }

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
    // Precompute a cheap local cavity shadow once, not every frame.
    occupied:=0
    for dz:=-1;dz<=1;dz++ {for dy:=-1;dy<=1;dy++ {for dx:=-1;dx<=1;dx++ {
     xx,yy,zz:=x+dx,y+dy,z+dz
     if xx>=0&&xx<n&&yy>=0&&yy<n&&zz>=0&&zz<n&&v.solid[(zz*n+yy)*n+xx] {occupied++}
    }}}
    // An exposed point surrounded by rock is darker than a protruding tip.
    v.lighting=append(v.lighting,1-.42*float64(occupied)/27)
  }
 }}}
 return v
}

// drawVoxelRock retains the original cheap point-sprite asteroid style.
// Each voxel now uses its OWN projected depth for its footprint, avoiding
// the previous global (center.z-radius) square-size inflation. Fractional
// coverage makes pixel-size transitions gradual rather than abrupt.
func drawVoxelRock(f *Frame,rock voxelRock,center v3,rotation,radius,focal,tint float64,albedo RGB) {
 if center.z<=1 {return}
 apparent:=radius*focal/center.z
 if apparent<1.6 {return}
 sn,cs:=math.Sin(rotation),math.Cos(rotation)
 sy,cy:=math.Sin(rotation*.37),math.Cos(rotation*.37)
 // Fixed world-space illumination, rotated into the asteroid's local axes.
 // Light from upper-left and toward the camera. No per-face triangles.
 lx,lz:=-.45*cs+(-.8)*(-sn),-.45*sn+(-.8)*cs
 ly:=.65*cy+lz*sy
 lz=-.65*sy+lz*cy
 lightLength:=math.Sqrt(lx*lx+ly*ly+lz*lz)
 lx/=lightLength;ly/=lightLength;lz/=lightLength
 n:=voxelSize
 voxelWidth:=2*radius/float64(n)
 for i,p:=range rock.surfaces {
  x:=(float64(p[0])+.5-float64(n)/2)*2/float64(n)
  y:=(float64(p[1])+.5-float64(n)/2)*2/float64(n)
  z:=(float64(p[2])+.5-float64(n)/2)*2/float64(n)
  rx,rz:=x*cs+z*sn,-x*sn+z*cs
  ry:=y*cy-rz*sy
  rz=y*sy+rz*cy
  px,py,pz:=center.x+rx*radius,center.y+ry*radius,center.z+rz*radius
  if pz<=1.5 {continue}
  sx:=float64(f.W)/2+px*focal/pz
  screenY:=float64(f.H)/2-py*focal/pz
  // Use the voxel's actual perspective, never the asteroid's nearest
  // bounding-sphere depth. Limit splat size for cheap near-field rendering.
  // Adjacent surface voxels are not guaranteed to project edge-to-edge:
  // rotation and curvature leave diagonal gaps. A modest overlap covers
  // them without the geometry cost of cube faces.
  projectedWidth:=voxelWidth*focal/pz
  overlap:=1+.32*clamp((projectedWidth-1.5)/3.5,0,1)
  width:=clamp(projectedWidth*overlap, .9, 12)
  half:=width*.5
  // At close range the old square footprint exposes obvious flat tiles.
  // Round only the corners of large splats. A generous flat center and
  // overlapping silhouettes retain coverage without costly cube geometry.
  soften:=clamp((width-3)/4,0,.45)
  minX:=int(math.Floor(sx-half))
  maxX:=int(math.Ceil(sx+half))
  minY:=int(math.Floor(screenY-half))
  maxY:=int(math.Ceil(screenY+half))
  if maxX<0||minX>=f.W||maxY<0||minY>=f.H {continue}
  // Radial surface normals create directional shading without cube faces.
  // Cavity occlusion is precomputed per voxel, preserving dark crevices.
  length:=math.Sqrt(x*x+y*y+z*z)
  diffuse:=.0
  if length>1e-8 {diffuse=math.Max(0,(x*lx+y*ly+z*lz)/length)}
  shade:=clamp((.20+.73*diffuse)*rock.lighting[i]*tint,.12,1)
  color:=RGB{uint8(clamp(float64(albedo.R)*shade,0,255)),uint8(clamp(float64(albedo.G)*shade,0,255)),uint8(clamp(float64(albedo.B)*shade,0,255))}
  for yy:=minY;yy<=maxY;yy++ {
   if yy<0||yy>=f.H {continue}
   overlapY:=math.Max(0,math.Min(float64(yy+1),screenY+half)-math.Max(float64(yy),screenY-half))
   if overlapY<=0 {continue}
   for xx:=minX;xx<=maxX;xx++ {
    if xx<0||xx>=f.W {continue}
    overlapX:=math.Max(0,math.Min(float64(xx+1),sx+half)-math.Max(float64(xx),sx-half))
    if overlapX<=0 {continue}
    idx:=yy*f.W+xx
    if pz<f.Depth[idx] {
     coverage:=clamp(overlapX*overlapY,0,1)
     if soften>0 {
      // Superellipse-like corner attenuation: keep the central footprint
      // solid, fade only diagonal corners. Evaluated per covered pixel,
      // with no extra passes or geometry allocations.
      ux:=math.Abs((float64(xx)+.5-sx)/half)
      uy:=math.Abs((float64(yy)+.5-screenY)/half)
      corner:=math.Max(0,(ux-.55)/.45)*math.Max(0,(uy-.55)/.45)
      coverage*=1-.35*soften*clamp(corner,0,1)
     }
     // An occupied voxel is opaque. Alpha-blending its edge against the\n     // starfield leaves background stars visible through solid rock.\n     // Coverage is antialiasing, not physical transparency.\n     if coverage>=.5 {f.Pixels[idx]=color} else {f.Pixels[idx]=blend(f.Pixels[idx],color,coverage)}\n     f.Depth[idx]=pz
    }
   }
  }
 }
 // Fill only small screen-space holes enclosed by this rock's projected
 // surface. The original splats are sparse samples, not an opaque shell:
 // increasing their size cannot reliably close holes between samples.
 // This local pass is linear in the projected bounds, not voxel faces.
 fillVoxelSurfaceGaps(f,center,radius,focal)

}

func fillVoxelSurfaceGaps(f *Frame,center v3,radius,focal float64) {
 if center.z<=radius+2 {return} // near-plane intersections need clipping
 projected:=radius*focal/(center.z-radius)
 if projected<5 {return}
 cx:=float64(f.W)/2+center.x*focal/center.z
 cy:=float64(f.H)/2-center.y*focal/center.z
 x0:=int(math.Max(1,math.Floor(cx-projected-3)))
 x1:=int(math.Min(float64(f.W-2),math.Ceil(cx+projected+3)))
 y0:=int(math.Max(1,math.Floor(cy-projected-3)))
 y1:=int(math.Min(float64(f.H-2),math.Ceil(cy+projected+3)))
 if x0>x1||y0>y1 {return}
 // Two conservative 3x3 closing passes handle gaps up to a few pixels.
 // Capture each pass's candidates before writing, avoiding order bias.
 type patch struct {idx int;depth float64;color RGB}
 for pass:=0;pass<2;pass++ {
  patches:=make([]patch,0,128)
  for y:=y0;y<=y1;y++ {for x:=x0;x<=x1;x++ {
   idx:=y*f.W+x
   if f.Depth[idx]<1e7 {continue}
   neighbors:=0
   var rr,gg,bb,depth float64
   minDepth,maxDepth:=math.MaxFloat64,0.
   for dy:=-1;dy<=1;dy++ {for dx:=-1;dx<=1;dx++ {
    if dx==0&&dy==0 {continue}
    ni:=(y+dy)*f.W+x+dx
    z:=f.Depth[ni]
    if z<center.z-radius||z>center.z+radius {continue}
    neighbors++
    rr+=float64(f.Pixels[ni].R);gg+=float64(f.Pixels[ni].G);bb+=float64(f.Pixels[ni].B)
    depth+=z
    if z<minDepth {minDepth=z};if z>maxDepth {maxDepth=z}
   }}
   // Require surrounding coverage on several sides, rather than
   // expanding the silhouette into empty space.
   if neighbors<5||maxDepth-minDepth>radius*.38 {continue}
   inv:=1/float64(neighbors)
   patches=append(patches,patch{idx,depth*inv,RGB{uint8(rr*inv),uint8(gg*inv),uint8(bb*inv)}})
  }}
  if len(patches)==0 {break}
  for _,p:=range patches {f.Depth[p.idx]=p.depth;f.Pixels[p.idx]=p.color}
 }
}
