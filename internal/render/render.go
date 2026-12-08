// Package render is a small CPU-only perspective renderer, independent of ANSI.
package render

import (
	"github.com/ANVF-Postal/StarKing/internal/sim"
	"math"
	"math/rand"
)

type RGB struct{ R, G, B uint8 }
type Frame struct {
	W, H   int
	Pixels []RGB
	Depth  []float64
}

func NewFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, Pixels: make([]RGB, w*h), Depth: make([]float64, w*h)}
}
func (f *Frame) At(x, y int) RGB     { return f.Pixels[y*f.W+x] }
func (f *Frame) Set(x, y int, c RGB) { f.Pixels[y*f.W+x] = c }
func (f *Frame) Resize(w, h int) {
	if f.W == w && f.H == h {
		return
	}
	*f = *NewFrame(w, h)
}
func blend(a, b RGB, t float64) RGB {
	t = clamp(t, 0, 1)
	u := 1 - t
	return RGB{uint8(float64(a.R)*u + float64(b.R)*t), uint8(float64(a.G)*u + float64(b.G)*t), uint8(float64(a.B)*u + float64(b.B)*t)}
}
func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

type v3 struct{ x, y, z float64 }

func (v v3) sub(b v3) v3   { return v3{v.x - b.x, v.y - b.y, v.z - b.z} }
func (v v3) cross(b v3) v3 { return v3{v.y*b.z - v.z*b.y, v.z*b.x - v.x*b.z, v.x*b.y - v.y*b.x} }
func (v v3) norm() v3 {
	l := math.Sqrt(v.x*v.x + v.y*v.y + v.z*v.z)
	if l < 1e-8 {
		return v3{0, 1, 0}
	}
	return v3{v.x / l, v.y / l, v.z / l}
}
func (v v3) dot(b v3) float64 { return v.x*b.x + v.y*b.y + v.z*b.z }

type face [3]int
type mesh struct {
	vertices []v3
	faces    []face
}
type star struct {
	x, y, z float64
	bright  float64
}
type Renderer struct {
	objects map[int]mesh
 voxels map[uint32]voxelRock
 VoxelMode bool
	stars   []star
}

func NewRenderer(asteroids []sim.Asteroid) *Renderer {
	r := &Renderer{objects: make(map[int]mesh),voxels:make(map[uint32]voxelRock),VoxelMode:true}
	for _, a := range asteroids {
		r.objects[a.ID] = asteroidMesh(a.Seed)
  if _,ok:=r.voxels[a.Seed];!ok {r.voxels[a.Seed]=makeVoxelRock(a.Seed)}
	}
	rng := rand.New(rand.NewSource(5142))
	// Sample directions uniformly on the entire celestial sphere. The old
	// positive-Z box left the sky empty when the ship faced backward.
	// Distant stars are directions, not objects that move as the ship translates.
	for i := 0; i < 1800; i++ {
		azimuth := rng.Float64() * 2 * math.Pi
		y := rng.Float64()*2 - 1
		radial := math.Sqrt(1 - y*y)
		r.stars = append(r.stars, star{
			x: radial * math.Sin(azimuth),
			y: y,
			z: radial * math.Cos(azimuth),
			bright: .4 + rng.Float64()*.6,
		})
	}
	return r
}

// projectStar maps a fixed world-space sky direction to the ship's camera.
// Unlike nearby asteroids, the starfield has no positional parallax.
func projectStar(st star, heading, focal float64, width, height int) (int, int, bool) {
	sn, cs := math.Sin(heading), math.Cos(heading)
	x := st.x*cs - st.z*sn
	z := st.x*sn + st.z*cs
	if z <= 0 {
		return 0, 0, false
	}
	px := int(float64(width)/2 + x*focal/z)
	py := int(float64(height)/2 - st.y*focal/z)
	return px, py, px >= 0 && px < width && py >= 0 && py < height
}

// A subdivided icosahedron makes a low-poly solid with a genuinely irregular silhouette.
func asteroidMesh(seed uint32) mesh {
	p := (1 + math.Sqrt(5)) / 2
	vs := []v3{{-1, p, 0}, {1, p, 0}, {-1, -p, 0}, {1, -p, 0}, {0, -1, p}, {0, 1, p}, {0, -1, -p}, {0, 1, -p}, {p, 0, -1}, {p, 0, 1}, {-p, 0, -1}, {-p, 0, 1}}
	fs := []face{{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11}, {1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8}, {3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9}, {4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1}}
	// Subdivision produces 80 triangles; midpoints are shared to avoid cracks.
	mids := map[[2]int]int{}
	getmid := func(a, b int) int {
		if a > b {
			a, b = b, a
		}
		key := [2]int{a, b}
		if id, ok := mids[key]; ok {
			return id
		}
		v := v3{(vs[a].x + vs[b].x) / 2, (vs[a].y + vs[b].y) / 2, (vs[a].z + vs[b].z) / 2}
		vs = append(vs, v)
		id := len(vs) - 1
		mids[key] = id
		return id
	}
	sub := make([]face, 0, len(fs)*4)
	for _, f := range fs {
		a, b, c := f[0], f[1], f[2]
		ab, bc, ca := getmid(a, b), getmid(b, c), getmid(c, a)
		sub = append(sub, face{a, ab, ca}, face{b, bc, ab}, face{c, ca, bc}, face{ab, bc, ca})
	}
	rng := rand.New(rand.NewSource(int64(seed)))
	for i := range vs {
		v := vs[i].norm()
		scale := .78 + rng.Float64()*.48
		vs[i] = v3{v.x * scale, v.y * scale, v.z * scale}
	}
	return mesh{vertices: vs, faces: sub}
}

func (r *Renderer) Render(f *Frame, s sim.Snapshot) {
	if f.W < 1 || f.H < 1 {
		return
	}
	for i := range f.Pixels {
		y := i / f.W
		k := float64(y) / float64(f.H)
		f.Pixels[i] = RGB{uint8(8 + 5*k), uint8(8 + 5*k), uint8(8 + 4*k)}
		f.Depth[i] = 1e8
	}
	focal := float64(f.H) * .5 / math.Tan(62*math.Pi/360)
	// Static celestial field rotates with camera orientation, not with ship translation.
	for _, st := range r.stars {
		px, py, visible := projectStar(st, s.Ship.Heading, focal, f.W, f.H)
		if visible {
			c := uint8(75 + st.bright*160)
			f.Set(px, py, RGB{c, uint8(float64(c)*.99), uint8(float64(c)*.96)})
		}
	}
	for _, d := range s.Destinations {
		r.drawDestination(f,s.Ship,d,focal)
	}
	for _, a := range s.Asteroids {
		r.drawAsteroid(f, s.Ship, a, focal)
	}
	r.applyCloud(f, s, focal)
	// A small crosshair at the center represents a camera-fixed windshield reticle.
	cx, cy := f.W/2, f.H/2
	for j := -3; j <= 3; j++ {
		if j == 0 {
			continue
		}
		if cx+j >= 0 && cx+j < f.W {
			idx := cy*f.W + cx + j
			f.Pixels[idx] = blend(f.Pixels[idx], RGB{104, 200, 172}, .48)
		}
	}
	for j := -3; j <= 3; j++ {
		if j == 0 {
			continue
		}
		if cy+j >= 0 && cy+j < f.H {
			idx := (cy+j)*f.W + cx
			f.Pixels[idx] = blend(f.Pixels[idx], RGB{75, 183, 154}, .48)
		}
	}
}
// drawDestination paints simple pixel-art beacons and a colored planet.
// Destinations share the navigation plane and the same perspective as asteroids.
func (r *Renderer) drawDestination(f *Frame, ship sim.Ship, d sim.Destination, focal float64) {
 if d.AvoidRadius>0 {r.drawPlanet(f,ship,d,focal);return}
	dx:=d.Position.X-ship.Position.X
	dz:=d.Position.Y-ship.Position.Y
	sn,cs:=math.Sin(ship.Heading),math.Cos(ship.Heading)
	x,z:=dx*cs-dz*sn,dx*sn+dz*cs
	if z<=1 {return}
	px:=int(float64(f.W)/2+x*focal/z)
	py:=f.H/2
 maxScale:=.40
 if d.AvoidRadius>0 {maxScale=.72}
 radius:=int(clamp(d.Radius*focal/z,2,math.Min(float64(f.W),float64(f.H))*maxScale))
	if px+radius<0||px-radius>=f.W {return}
	color:=RGB{d.Color[0],d.Color[1],d.Color[2]}
	for yy:=int(math.Max(0,float64(py-radius)));yy<=int(math.Min(float64(f.H-1),float64(py+radius)));yy++ {
		for xx:=int(math.Max(0,float64(px-radius)));xx<=int(math.Min(float64(f.W-1),float64(px+radius)));xx++ {
			rx,ry:=float64(xx-px)/float64(radius),float64(yy-py)/float64(radius)
			d2:=rx*rx+ry*ry
			if d2>1 {continue}
			i:=yy*f.W+xx
			if z>=f.Depth[i] {continue}
			f.Depth[i]=z
			normalZ:=math.Sqrt(math.Max(0,1-d2))
   shade:=clamp(.19+.91*math.Max(0,(-rx*.40-ry*.32+normalZ*.84)),.13,1)
			if d.Radius<80 {
				// Angular struts make stations read differently from planets.
				if math.Abs(rx)>.72||math.Abs(ry)>.72 {shade*=.55}
			} else {
    // Broad bands and broken patches curve with the sphere instead of
    // drawing flat stripes across a circular sprite.
    latitude:=math.Asin(clamp(-ry,-1,1))
    longitude:=math.Atan2(rx,normalZ)
    terrain:=math.Sin(latitude*11+math.Sin(longitude*5)*.8)+.5*math.Sin(longitude*17+latitude*8)
    if terrain>.38 {shade*=.68}
    if math.Abs(latitude)>.95 {shade=math.Min(1,shade*1.17)}
    shade*=.64+.36*math.Pow(normalZ,.35)
   }
			f.Pixels[i]=RGB{uint8(float64(color.R)*shade),uint8(float64(color.G)*shade),uint8(float64(color.B)*shade)}
		}
	}
}

// drawPlanet ray-traces a sphere in camera space. Unlike a billboarded disc,
// its illuminated surface and depth respond naturally to viewpoint and scale.
func (r *Renderer) drawPlanet(f *Frame,ship sim.Ship,d sim.Destination,focal float64) {
 dx:=d.Position.X-ship.Position.X
 dz:=d.Position.Y-ship.Position.Y
 sn,cs:=math.Sin(ship.Heading),math.Cos(ship.Heading)
 center:=v3{dx*cs-dz*sn,0,dx*sn+dz*cs}
 radius:=d.Radius
 if center.z < -radius||radius<=0 {return}
 centerSquared:=center.dot(center)
 // The apparent radius grows as the vessel approaches. At landing
 // standoff the sphere can occupy the majority of the forward window.
 bound:=float64(f.H)
 if center.z>radius+1 {
  bound=math.Min(float64(f.W),radius*focal/(center.z-radius))
 }
 px:=float64(f.W)/2
 if center.z>1 {px+=center.x*focal/center.z}
 py:=float64(f.H)/2
 x0:=int(math.Max(0,math.Floor(px-bound-2)))
 x1:=int(math.Min(float64(f.W-1),math.Ceil(px+bound+2)))
 y0:=int(math.Max(0,math.Floor(py-bound-2)))
 y1:=int(math.Min(float64(f.H-1),math.Ceil(py+bound+2)))
 light:=v3{-0.44,0.43,-0.79}.norm()
 for y:=y0;y<=y1;y++ {
  for x:=x0;x<=x1;x++ {
   ray:=v3{(float64(x)+.5-float64(f.W)/2)/focal,(float64(f.H)/2-float64(y)-.5)/focal,1}.norm()
   along:=ray.dot(center)
   disc:=along*along-(centerSquared-radius*radius)
   if disc<0 {continue}
   t:=along-math.Sqrt(disc)
   if t<=1 {continue}
   depth:=t*ray.z
   index:=y*f.W+x
   if depth>=f.Depth[index] {continue}
   surface:=v3{ray.x*t-center.x,ray.y*t-center.y,ray.z*t-center.z}
   normal:=v3{surface.x/radius,surface.y/radius,surface.z/radius}.norm()
   latitude:=math.Asin(clamp(normal.y,-1,1))
   longitude:=math.Atan2(normal.x,normal.z)
   // Large-scale surface patches mapped to spherical coordinates.
   geography:=math.Sin(latitude*10+math.Sin(longitude*5)*.8)+.53*math.Sin(longitude*12-latitude*7)
   clouds:=math.Sin(longitude*22+latitude*25+math.Sin(longitude*8)*2)
   land:=1.0
   if geography>.27 {land=.55}
   if clouds>.82 {land=math.Min(1,land+.18)}
   diffuse:=math.Max(0,normal.dot(light))
   illumination:=clamp(.17+.85*diffuse,.13,1)
   // Thin luminous limb helps very large planets read as volumetric.
   silhouette:=math.Pow(math.Max(0,1+normal.dot(ray)),1.6)
   illumination=clamp(illumination+silhouette*.07,0,1)
   f.Pixels[index]=RGB{
    R:uint8(clamp(float64(d.Color[0])*illumination*land,0,255)),
    G:uint8(clamp(float64(d.Color[1])*illumination*land,0,255)),
    B:uint8(clamp(float64(d.Color[2])*illumination*land,0,255)),
   }
   f.Depth[index]=depth
  }
 }
}

// asteroidAlbedo gives each rock material a recognizable, restrained hue.
// Brightness still comes from face lighting, rather than a flat material color.
func asteroidAlbedo(material sim.RockMaterial) RGB {
	switch material {
	case sim.RockBrown:
		return RGB{150, 106, 72}
	case sim.RockCharcoal:
		return RGB{91, 91, 88}
	case sim.RockIce:
		return RGB{192, 201, 202}
	default:
		return RGB{143, 132, 117}
	}
}

func (r *Renderer) drawAsteroid(f *Frame, ship sim.Ship, a sim.Asteroid, focal float64) {
	m, ok := r.objects[a.ID]
 if !ok {
  m=asteroidMesh(a.Seed)
  r.objects[a.ID]=m
 }
 if _,ok:=r.voxels[a.Seed];!ok {r.voxels[a.Seed]=makeVoxelRock(a.Seed)}
	worldPosition:=a.WorldPosition()
 shipPosition:=ship.WorldPosition()
 dx := worldPosition.X - shipPosition.X
 dz := worldPosition.Y - shipPosition.Y
 sn, cs := math.Sin(ship.Heading), math.Cos(ship.Heading)
 center := v3{dx*cs - dz*sn, worldPosition.Z-shipPosition.Z, dx*sn + dz*cs}
 if center.z<=1.5 {return}
 // Pebble-sized distant bodies would otherwise vanish when every triangle
 // projects to less than one pixel. Render a tiny depth-tested glint so a
 // thick field stays visible at multiple scales and elevations.
 apparentRadius:=a.Radius*focal/center.z
 if apparentRadius<1.6 {
  px:=int(float64(f.W)/2+center.x*focal/center.z)
  py:=int(float64(f.H)/2-center.y*focal/center.z)
  if px>=0&&px<f.W&&py>=0&&py<f.H {
   idx:=py*f.W+px
   if center.z<f.Depth[idx] {
    albedo:=asteroidAlbedo(a.Material)
    brightness:=clamp(.24+.20*apparentRadius,.18,.55)*a.Tint
    f.Pixels[idx]=RGB{
     R:uint8(clamp(float64(albedo.R)*brightness,0,255)),
     G:uint8(clamp(float64(albedo.G)*brightness,0,255)),
     B:uint8(clamp(float64(albedo.B)*brightness,0,255)),
    }
    f.Depth[idx]=center.z
   }
  }
  return
 }
 if r.VoxelMode {
  if rock,ok:=r.voxels[a.Seed];ok {
   tint:=a.Tint
   if tint<=0 {tint=1}
   drawVoxelRock(f,rock,center,a.Rotation,a.Radius,focal,tint,asteroidAlbedo(a.Material))
   return
  }
 }
 transformed := make([]v3, len(m.vertices))
	for i, v := range m.vertices {
		sy, cy := math.Sin(a.Rotation), math.Cos(a.Rotation)
		x, z := v.x*cy+v.z*sy, -v.x*sy+v.z*cy
		y := v.y*math.Cos(a.Rotation*.37) - z*math.Sin(a.Rotation*.37)
		z = v.y*math.Sin(a.Rotation*.37) + z*math.Cos(a.Rotation*.37)
		transformed[i] = v3{center.x + x*a.Radius, center.y + y*a.Radius, center.z + z*a.Radius}
	}
	light := v3{-0.5, .75, -.9}.norm()
	for fi, tri := range m.faces {
		v0, v1, v2 := transformed[tri[0]], transformed[tri[1]], transformed[tri[2]]
		if v0.z <= 1.5 || v1.z <= 1.5 || v2.z <= 1.5 {
			continue
		}
		norm := v1.sub(v0).cross(v2.sub(v0)).norm()
		// A readable diffuse floor matters at terminal resolution: otherwise
  // broad faces of elevated boulders disappear into the black sky, while
  // the single-pixel distant LOD glints remain the only visible rocks.
  shade := clamp(.32+.62*math.Max(0, norm.dot(light)), .28, .96)
		if fi%7 == 0 {
			shade *= .84
		}
		albedo := asteroidAlbedo(a.Material)
		tint := a.Tint
		if tint <= 0 { tint = 1 }
		intensity := clamp(shade*tint, 0, 1)
		color := RGB{uint8(float64(albedo.R)*intensity), uint8(float64(albedo.G)*intensity), uint8(float64(albedo.B)*intensity)}
		rasterTriangle(f, v0, v1, v2, focal, color)
	}
}
func edge(ax, ay, bx, by, px, py float64) float64 { return (px-ax)*(by-ay) - (py-ay)*(bx-ax) }
func rasterTriangle(f *Frame, a, b, c v3, focal float64, color RGB) {
	ax, ay := float64(f.W)/2+a.x*focal/a.z, float64(f.H)/2-a.y*focal/a.z
	bx, by := float64(f.W)/2+b.x*focal/b.z, float64(f.H)/2-b.y*focal/b.z
	cx, cy := float64(f.W)/2+c.x*focal/c.z, float64(f.H)/2-c.y*focal/c.z
	area := edge(ax, ay, bx, by, cx, cy)
	if math.Abs(area) < 1e-6 {
		return
	}
	minx, maxx := int(clamp(math.Floor(math.Min(ax, math.Min(bx, cx))), 0, float64(f.W-1))), int(clamp(math.Ceil(math.Max(ax, math.Max(bx, cx))), 0, float64(f.W-1)))
	miny, maxy := int(clamp(math.Floor(math.Min(ay, math.Min(by, cy))), 0, float64(f.H-1))), int(clamp(math.Ceil(math.Max(ay, math.Max(by, cy))), 0, float64(f.H-1)))
	for y := miny; y <= maxy; y++ {
		for x := minx; x <= maxx; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			u := edge(bx, by, cx, cy, px, py) / area
			v := edge(cx, cy, ax, ay, px, py) / area
			w := 1 - u - v
			if u < 0 || v < 0 || w < 0 {
				continue
			}
			invDepth := u/a.z + v/b.z + w/c.z
			if invDepth <= 0 {
				continue
			}
			z := 1 / invDepth
			i := y*f.W + x
			if z >= f.Depth[i] {
				continue
			}
			f.Depth[i] = z
			if math.Min(u, math.Min(v, w)) < .035 {
				f.Pixels[i] = blend(color, RGB{18, 18, 17}, .32)
			} else {
				f.Pixels[i] = color
			}
		}
	}
}

// Simple view-ray integration of the same 2D field that affects ship drag.
// Rays traverse a visual layer around the 2D navigation plane.
func (r *Renderer) applyCloud(f *Frame, s sim.Snapshot, focal float64) {
	dx := s.Cloud.Center.Sub(s.Ship.Position)
	if dx.Len() > s.Cloud.Radius+260 {
		return
	}
	sn, cs := math.Sin(s.Ship.Heading), math.Cos(s.Ship.Heading)
	depths := [4]float64{25, 65, 112, 175}
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.W + x
			rx := (float64(x) + .5 - float64(f.W)/2) / focal
			ry := (float64(f.H)/2 - float64(y) - .5) / focal
			maxDistance := math.Min(f.Depth[i], 205)
			sum := 0.0
			for _, depth := range depths {
				if depth >= maxDistance {
					continue
				}
				elevation := math.Abs(ry * depth)
				vertical := math.Exp(-math.Pow(elevation/70, 2))
				worldX := s.Ship.Position.X + (rx*cs+sn)*depth
				worldY := s.Ship.Position.Y + (-rx*sn+cs)*depth
				sum += s.Cloud.DensityAt(sim.Vec2{X: worldX, Y: worldY}) * vertical
			}
			if sum <= .01 {
				continue
			}
			opacity := clamp(sum*.20, 0, .68)
			swirl := .5 + .5*math.Sin(float64(x)*.037+float64(y)*.031+s.Time*.04)
			cloudColor := RGB{uint8(38 + 36*swirl), uint8(36 + 31*swirl), uint8(45 + 42*swirl)}
			f.Pixels[i] = blend(f.Pixels[i], cloudColor, opacity)
		}
	}
}
