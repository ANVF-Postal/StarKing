package sim

import "math"

// This is intentionally coarse rigid-body physics: spherical contacts,
// mass proportional to volume, and no per-voxel collision tests.
func (w *World) stepAsteroidBodies(dt float64) {
 if dt<=0 {return}
 for i:=range w.Asteroids {
  a:=&w.Asteroids[i]
  if a.Velocity.Len()<.0001 {continue}
  next:=a.WorldPosition().Add(Vec3{X:a.Velocity.X*dt,Y:a.Velocity.Y*dt,Z:a.Velocity.Z*dt})
  a.Position=next.XY()
  a.Altitude=next.Z
  decay:=math.Exp(-.025*dt)
  a.Velocity=Vec3{X:a.Velocity.X*decay,Y:a.Velocity.Y*decay,Z:a.Velocity.Z*decay}
 }
 // Only objects near the ship are active for contact calculations.
 ship:=w.Ship.WorldPosition()
 shipSpeed:=Vec3{X:w.Ship.Velocity.X,Y:w.Ship.Velocity.Y}
 for i:=range w.Asteroids {
  a:=&w.Asteroids[i]
  if a.Fragment {continue}
  delta:=a.WorldPosition().Sub(ship)
  distance:=delta.Len()
  limit:=a.Radius+6
  if distance>=limit {continue}
  normal:=unit3(delta)
  relative:=shipSpeed.Sub(a.Velocity)
  approaching:=dot3(relative,normal)
  if approaching<=0 {continue}
  impulse:=approaching*.65
  a.Velocity=a.Velocity.Add(scale3(normal,impulse))
  // Separate intersecting spheres to prevent repeated explosive impulses.
  displacement:=scale3(normal,limit-distance+.01)
  pos:=a.WorldPosition().Add(displacement)
  a.Position=pos.XY();a.Altitude=pos.Z
  if impulse>32 {w.shatterAsteroid(i)}
 }
 // Active rock-rock contacts transfer momentum; fragments are non-colliding.
 // Spatial proximity filtering keeps the common static-field case inexpensive.
 for i:=0;i<len(w.Asteroids);i++ {
  a:=&w.Asteroids[i]
  if a.Fragment||a.Velocity.Len()<.01 {continue}
  for j:=0;j<len(w.Asteroids);j++ {
   if i==j {continue}
   b:=&w.Asteroids[j]
   if b.Fragment {continue}
   delta:=b.WorldPosition().Sub(a.WorldPosition())
   dist:=delta.Len()
   limit:=a.Radius+b.Radius
   if dist>=limit {continue}
   normal:=unit3(delta)
   approach:=dot3(a.Velocity.Sub(b.Velocity),normal)
   if approach<=0 {continue}
   massA:=math.Pow(math.Max(a.Radius,1),3)
   massB:=math.Pow(math.Max(b.Radius,1),3)
   impulse:=approach*.8
   a.Velocity=a.Velocity.Sub(scale3(normal,impulse*massB/(massA+massB)))
   b.Velocity=b.Velocity.Add(scale3(normal,impulse*massA/(massA+massB)))
   if impulse>30 {w.shatterAsteroid(j)}
  }
 }
}

func unit3(v Vec3) Vec3 {
 length:=v.Len()
 if length<1e-8 {return Vec3{X:1}}
 return scale3(v,1/length)
}
func scale3(v Vec3,k float64) Vec3 {return Vec3{X:v.X*k,Y:v.Y*k,Z:v.Z*k}}
func dot3(a,b Vec3) float64 {return a.X*b.X+a.Y*b.Y+a.Z*b.Z}

// Replace a destroyed body with a few non-colliding visible chunks. The
// fragments have deterministic velocities and no recursive collision cost.
func (w *World) shatterAsteroid(index int) {
 a:=&w.Asteroids[index]
 if a.Fragment||a.Radius<7 {return}
 a.Fragment=true
 a.Radius*=.42
 for j:=0;j<3;j++ {
  seed:=a.Seed+uint32(j+1)*7919
  angle:=float64(j)*2*math.Pi/3
  speed:=3+float64(j)*1.5
  w.Asteroids=append(w.Asteroids,Asteroid{
   ID:1000000+a.ID*4+j,Seed:seed,Position:a.Position,Altitude:a.Altitude,
   Radius:a.Radius*(.48+.12*float64(j)),Material:a.Material,Tint:a.Tint,
   Velocity:a.Velocity.Add(Vec3{X:math.Cos(angle)*speed,Y:math.Sin(angle)*speed,Z:float64(j-1)*2}),
   Spin:a.Spin+float64(j-1)*.1,Fragment:true,
  })
 }
}
