// Package sim holds the authoritative, terminal-independent ship simulation.
package sim

import "math"

type Vec2 struct{ X, Y float64 }

// Vec3 uses X/Y for the navigational chart and Z for height above/below
// the flight sheet. World objects may occupy any Z even while the ship
// follows a two-dimensional course.
type Vec3 struct { X,Y,Z float64 }

func (p Vec3) XY() Vec2 { return Vec2{X:p.X,Y:p.Y} }
func (p Vec3) Add(q Vec3) Vec3 { return Vec3{X:p.X+q.X,Y:p.Y+q.Y,Z:p.Z+q.Z} }
func (p Vec3) Sub(q Vec3) Vec3 { return Vec3{X:p.X-q.X,Y:p.Y-q.Y,Z:p.Z-q.Z} }
func (p Vec3) Len() float64 { return math.Sqrt(p.X*p.X+p.Y*p.Y+p.Z*p.Z) }


func (v Vec2) Add(w Vec2) Vec2      { return Vec2{v.X + w.X, v.Y + w.Y} }
func (v Vec2) Sub(w Vec2) Vec2      { return Vec2{v.X - w.X, v.Y - w.Y} }
func (v Vec2) Scale(s float64) Vec2 { return Vec2{v.X * s, v.Y * s} }
func (v Vec2) Len() float64         { return math.Hypot(v.X, v.Y) }

type Ship struct {
	Position Vec2
	Velocity Vec2
	Heading  float64 // radians, 0 points toward positive world Y
 YawRate float64 // smoothed angular velocity, radians per second
	Throttle float64 // 0..1
}

// RockMaterial determines asteroid albedo and color; it is world data,
// so later scanners and mining systems can inspect it without rendering.
type RockMaterial uint8

const (
	RockClay RockMaterial = iota
	RockBrown
	RockCharcoal
	RockIce
)

// WorldPosition is the asteroid's true 3D position. The 2D chart footprint
// and elevation are stored separately until free-flight gains a Z axis.
func (a Asteroid) WorldPosition() Vec3 {
 return Vec3{X:a.Position.X,Y:a.Position.Y,Z:a.Altitude}
}

func (s Ship) WorldPosition() Vec3 {
 return Vec3{X:s.Position.X,Y:s.Position.Y,Z:0}
}

type Asteroid struct {
	ID                     int
	Position               Vec2
	Radius, Rotation, Spin float64
	Seed                   uint32
 Altitude float64 // elevation above or below the navigation plane
 Velocity Vec3 // low-cost rigid-body drift; zero means stationary
 Fragment bool // small shattered debris is visual only, never collides
	Material RockMaterial
	Tint float64 // deterministic per-body variation in albedo
}
type DestinationKind uint8

const (
 DestinationStation DestinationKind = iota
 DestinationPlanet
)

type Destination struct {
 Kind DestinationKind
	Name string
	Position Vec2
	Color [3]uint8
	Radius float64
	SafeRadius float64 // defended perimeter; zero for unprotected destinations
 AvoidRadius float64 // no-fly clearance for navigation routing; zero for stations
 LandingRadius float64 // planetary approach distance when deliberately targeted
}

type Navigation struct {
	Target int
	Distance float64
	Bearing float64
	Arrival bool
	InProtectedSpace bool
}

type HazardKind uint8
const (
	HazardAsteroids HazardKind = iota
	HazardDebris
	HazardGas
)
type HazardRegion struct {
	Name string
	Kind HazardKind
	Center Vec2
	Radius float64
	Density float64
	Materials []RockMaterial // dominant mix, may contain multiple materials
}
type SectorChart struct {
	IssuedAt float64
	Source string
	Destinations []Destination
	Hazards []HazardRegion
}
type Cloud struct {
	Center Vec2
	Radius float64
	Seed   uint32
}
type World struct {
	Ship      Ship
	Asteroids []Asteroid
	Cloud     Cloud
	Destinations []Destination
	Hazards []HazardRegion
	Chart SectorChart
	Target int
	Time      float64
	Paused    bool
 Flight FlightPlan
}

type Snapshot struct {
 Flight FlightPlan
	Ship                        Ship
	Asteroids                   []Asteroid
	Cloud                       Cloud
	Destinations []Destination
	Hazards []HazardRegion
	Navigation Navigation
	Time                        float64
	Paused                      bool
	CloudDensity, SensorQuality float64
}

func NewWorld() *World {
	w := &World{
		Asteroids: []Asteroid{
			{ID: 1, Position: Vec2{-8, 77}, Radius: 11, Spin: .11, Seed: 1001, Material: RockClay, Tint:.94, Altitude:-24},
			{ID: 2, Position: Vec2{34, 145}, Radius: 17, Spin: -.075, Seed: 4401, Material: RockBrown, Tint:1.07, Altitude:43},
			{ID: 3, Position: Vec2{-50, 180}, Radius: 14, Spin: .06, Seed: 3013, Material: RockCharcoal, Tint:.88, Altitude:-52},
            // Near-field visual landmarks deliberately occupy generous
            // screen space above and below the horizon at the starting ship.
            {ID: 4, Position: Vec2{X:-44,Y:105}, Radius: 40, Spin: -.055, Seed: 7011, Material: RockClay, Tint:1.04, Altitude:45},
            {ID: 5, Position: Vec2{X:48,Y:118}, Radius: 43, Spin: .045, Seed: 8213, Material: RockIce, Tint:1.08, Altitude:-48},
		},
		Cloud: Cloud{Center: Vec2{30, 138}, Radius: 125, Seed: 819},
		Destinations: []Destination{
			{Name:"MERIDIAN EXCHANGE", Kind:DestinationStation, Position:Vec2{X:0,Y:0}, Color:[3]uint8{231,187,104}, Radius:22, SafeRadius:145},
			{Name:"KESTREL OUTPOST", Kind:DestinationStation, Position:Vec2{X:-950,Y:2100}, Color:[3]uint8{104,200,172}, Radius:20, SafeRadius:125},
			{Name:"VERDANT", Kind:DestinationPlanet, Position:Vec2{X:1750,Y:3800}, Color:[3]uint8{120,199,91}, Radius:240, SafeRadius:520, AvoidRadius:550, LandingRadius:350},
		},
	}
 w.standardizePlanetRadii()
	w.Hazards=[]HazardRegion{
		{Name:"Meridian Shoals",Kind:HazardAsteroids,Center:Vec2{X:-280,Y:610},Radius:260,Density:.65,Materials:[]RockMaterial{RockClay,RockBrown,RockCharcoal}},
		{Name:"Kestrel Rubble",Kind:HazardDebris,Center:Vec2{X:-710,Y:1580},Radius:180,Density:.45,Materials:[]RockMaterial{RockCharcoal,RockBrown}},
		{Name:"Violet Drift",Kind:HazardGas,Center:Vec2{X:500,Y:1800},Radius:420,Density:.72},
		{Name:"Pale Reach",Kind:HazardAsteroids,Center:Vec2{X:1260,Y:3120},Radius:310,Density:.4,Materials:[]RockMaterial{RockIce,RockCharcoal,RockClay}},
	}
	w.Asteroids=append(w.Asteroids,generateHazardRocks(w.Hazards)...)
	w.Chart=w.ExportChart("MERIDIAN EXCHANGE")
	return w
}

// Every planetary destination receives the same physical-scale and standoff
// rules. Stations remain compact and do not acquire a planetary no-fly ring.
func (w *World) standardizePlanetRadii() {
 for i:=range w.Destinations {
  d:=&w.Destinations[i]
  if d.Kind!=DestinationPlanet {continue}
  if d.Radius<200 {d.Radius=200}
  if d.LandingRadius<=d.Radius {d.LandingRadius=d.Radius+110}
  if d.AvoidRadius<=d.LandingRadius {d.AvoidRadius=d.LandingRadius+200}
  if d.SafeRadius<d.AvoidRadius {d.SafeRadius=d.AvoidRadius}
 }
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// Turn and ChangeThrottle are validated ship commands, not presentation effects.
func (w *World) Turn(degrees float64) {
	w.Ship.Heading = math.Remainder(w.Ship.Heading+degrees*math.Pi/180, 2*math.Pi)
 w.Ship.YawRate=0
}
func (w *World) ChangeThrottle(delta float64) { w.Ship.Throttle = clamp(w.Ship.Throttle+delta, 0, 1) }
func (w *World) CycleTarget() {
	if len(w.Destinations)>0 { w.Target=(w.Target+1)%len(w.Destinations) }
}
func (w *World) Navigation() Navigation {
	if len(w.Destinations)==0 { return Navigation{} }
	index:=w.Target%len(w.Destinations)
	if index<0 { index=0 }
	d:=w.Destinations[index]
	delta:=d.Position.Sub(w.Ship.Position)
	bearing:=math.Atan2(delta.X,delta.Y)
	return Navigation{Target:index,Distance:delta.Len(),Bearing:bearing,Arrival:delta.Len()<=d.Radius+25,InProtectedSpace:w.InProtectedSpace()}
}
// InProtectedSpace is authoritative world geography, not a sensor inference.
// Future encounters can consult it to suppress hostile spawns near settlements.
func (w *World) InProtectedSpace() bool {
	for _, d := range w.Destinations {
		if d.SafeRadius > 0 && d.Position.Sub(w.Ship.Position).Len() <= d.SafeRadius {
			return true
		}
	}
	return false
}
func (w *World) CutThrottle()                 { w.Ship.Throttle = 0 }

// Step is called with a fixed dt; it has no dependency on terminal frame rate.
func (w *World) Step(dt float64) {
	if w.Paused || dt <= 0 {
		return
	}
	w.Time += dt
 wasOnRails:=w.Flight.Active
 if wasOnRails {
  w.autopilot(dt)
 } else {
  density := w.Cloud.DensityAt(w.Ship.Position)
  direction := Vec2{math.Sin(w.Ship.Heading), math.Cos(w.Ship.Heading)}
  // Free flight keeps the existing game-like thrust, inertia and cloud drag.
  acceleration := direction.Scale(7.5 * w.Ship.Throttle)
  drag := w.Ship.Velocity.Scale(.012 + density*.19)
  w.Ship.Velocity = w.Ship.Velocity.Add(acceleration.Sub(drag).Scale(dt))
  oldPosition:=w.Ship.Position
  w.Ship.Position = w.Ship.Position.Add(w.Ship.Velocity.Scale(dt))
  w.enforcePlanetStandoff(oldPosition)
 }
	w.stepAsteroidBodies(dt)
	for i := range w.Asteroids {
		w.Asteroids[i].Rotation += w.Asteroids[i].Spin * dt
	}
}

// Manual flight cannot intersect a planet's surface. Traffic arriving on
// an explicitly targeted route can remain inside the normal no-fly perimeter,
// but never cross the smaller landing standoff.
func (w *World) enforcePlanetStandoff(previous Vec2) {
 for _,d:=range w.Destinations {
  if d.AvoidRadius<=0 {continue}
  distanceBefore:=previous.Sub(d.Position).Len()
  limit:=d.AvoidRadius
  if distanceBefore<d.AvoidRadius&&d.LandingRadius>0 {limit=d.LandingRadius}
  offset:=w.Ship.Position.Sub(d.Position)
  distance:=offset.Len()
  if distance>=limit {continue}
  if distance<1e-8 {
   offset=previous.Sub(d.Position)
   distance=offset.Len()
   if distance<1e-8 {offset=Vec2{X:0,Y:-1};distance=1}
  }
  normal:=offset.Scale(1/distance)
  w.Ship.Position=d.Position.Add(normal.Scale(limit))
  radialSpeed:=w.Ship.Velocity.X*normal.X+w.Ship.Velocity.Y*normal.Y
  if radialSpeed<0 {w.Ship.Velocity=w.Ship.Velocity.Sub(normal.Scale(radialSpeed))}
 }
}

// ExportChart is a point-in-time copy of known static geography. It does not
// expose moving contacts, and subsequent world changes cannot mutate the chart.
func (w *World) ExportChart(source string) SectorChart {
	chart:=SectorChart{IssuedAt:w.Time,Source:source,Destinations:append([]Destination(nil),w.Destinations...)}
	for _,h:=range w.Hazards {
		h.Materials=append([]RockMaterial(nil),h.Materials...)
		chart.Hazards=append(chart.Hazards,h)
	}
	return chart
}

// generateHazardRocks places bodies throughout a thick, irregular volume.
// The navigation chart only records X/Y; elevation affects the perspective
// view, allowing rocks to appear above, below and alongside the ship.
// generateHazardRocks builds an honest three-dimensional field: small
// gravel and full-size boulders are independently distributed in height.
// Each belt includes several large, elevated landmarks that remain readable
// while traversing the field rather than reducing to distant pinpricks.
func generateHazardRocks(regions []HazardRegion) []Asteroid {
 var rocks []Asteroid
 id:=100
 for regionIndex,h:=range regions {
  if h.Kind==HazardGas||len(h.Materials)==0 {continue}
  count:=int(20+70*h.Density)
  for i:=0;i<count;i++ {
   seed:=uint32((regionIndex+1)*7919+i*1013)
   angle:=hash(int64(i),int64(regionIndex),seed)*2*math.Pi
   radial:=h.Radius*math.Sqrt(hash(int64(i+29),int64(regionIndex),seed))
   pos:=h.Center.Add(Vec2{X:math.Sin(angle)*radial,Y:math.Cos(angle)*radial})
   material:=h.Materials[int(hash(int64(i+71),int64(regionIndex),seed)*float64(len(h.Materials)))%len(h.Materials)]
   tint:=.84+.32*hash(int64(i+113),int64(regionIndex),seed)
   height:=h.Radius*.95*(2*hash(int64(i+191),int64(regionIndex),seed)-1)
   sizeRoll:=hash(int64(i+151),int64(regionIndex),seed)
   size:=3+15*sizeRoll*sizeRoll
   if hash(int64(i+227),int64(regionIndex),seed)>.78 {
    size=22+38*hash(int64(i+269),int64(regionIndex),seed)
   }
   rocks=append(rocks,Asteroid{
    ID:id,Position:pos,Altitude:height,Radius:size,
    Spin:(hash(int64(i+173),int64(regionIndex),seed)-.5)*.16,
    Seed:seed,Material:material,Tint:tint,
   })
   id++
  }
  // Strong silhouette anchors: large real meshes above and below the
  // centerline in the navigable interior of EVERY physical debris field.
  // Place them close enough to an approaching vessel to subtend many
  // pixels; sprinkling tiny rocks at altitude does not convey volume.
  for i:=0;i<12;i++ {
   seed:=uint32(0x71a1+regionIndex*411+i*193)
   angle:=2*math.Pi*hash(int64(i+501),int64(regionIndex),seed)
   radial:=h.Radius*(.12+.55*hash(int64(i+503),int64(regionIndex),seed))
   pos:=h.Center.Add(Vec2{X:radial*math.Cos(angle),Y:radial*math.Sin(angle)})
   sign:=1.0
   if i%2==1 {sign=-1}
   altitude:=sign*(35+.27*h.Radius*hash(int64(i+509),int64(regionIndex),seed))
   radius:=27+33*hash(int64(i+511),int64(regionIndex),seed)
   rocks=append(rocks,Asteroid{
    ID:id,Position:pos,Altitude:altitude,Radius:radius,
    Seed:seed,Material:h.Materials[i%len(h.Materials)],
    Spin:(hash(int64(i+513),int64(regionIndex),seed)-.5)*.12,
    Tint:.86+.28*hash(int64(i+517),int64(regionIndex),seed),
   })
   id++
  }
  // Two full-scale foreground rocks flank a central approach to each belt.
  // Very high altitude alone produces off-screen objects until they shrink
  // to pinpoints; these occupy a useful elevation-to-depth ratio, allowing
  // an ordinary XY-sheet pilot to see large silhouettes above AND below.
  for side:=0;side<2;side++ {
   sign:=1.0
   if side==1 {sign=-1}
   seed:=uint32(0xb07d+regionIndex*151+side*47)
   rockX:=h.Center.X+sign*h.Radius*.14
   rockY:=h.Center.Y-h.Radius*.16
   altitude:=sign*(41+13*hash(int64(side+601),int64(regionIndex),seed))
   rocks=append(rocks,Asteroid{
    ID:id,Seed:seed,Position:Vec2{X:rockX,Y:rockY},Altitude:altitude,
    Radius:40+10*hash(int64(side+607),int64(regionIndex),seed),
    Material:h.Materials[(side+1)%len(h.Materials)],
    Spin:(hash(int64(side+613),int64(regionIndex),seed)-.5)*.11,
    Tint:.94+hash(int64(side+619),int64(regionIndex),seed)*.15,
   })
   id++
  }
 }
 return rocks
}

func (w *World) Snapshot() Snapshot {
	hazards:=make([]HazardRegion,len(w.Hazards))
	for i,h:=range w.Hazards {
		h.Materials=append([]RockMaterial(nil),h.Materials...)
		hazards[i]=h
	}
	density := w.Cloud.DensityAt(w.Ship.Position)
	return Snapshot{
		Ship: w.Ship, Cloud: w.Cloud, Destinations: append([]Destination(nil), w.Destinations...), Navigation:w.Navigation(), Hazards:hazards, Asteroids: append([]Asteroid(nil), w.Asteroids...),
		Time: w.Time, Paused: w.Paused, Flight:FlightPlan{Points:append([]Vec2(nil),w.Flight.Points...),Next:w.Flight.Next,Active:w.Flight.Active,Arrived:w.Flight.Arrived,Distance:w.Flight.Distance,Speed:w.Flight.Speed}, CloudDensity: density,
		SensorQuality: clamp(1-.8*density, .18, 1),
	}
}

// DensityAt uses a soft envelope and multi-octave coherent 2D value noise.
// This field drives physical effects and is also queried by the renderer.
func (c Cloud) DensityAt(p Vec2) float64 {
	d := p.Sub(c.Center).Len() / c.Radius
	if d >= 1 {
		return 0
	}
	envelope := 1 - d*d
	envelope *= envelope
	n := .56*noise(p.X*.025, p.Y*.025, c.Seed) + .29*noise(p.X*.057, p.Y*.057, c.Seed+41) + .15*noise(p.X*.13, p.Y*.13, c.Seed+79)
	return clamp(envelope*(.3+.95*n), 0, 1)
}
func fade(x float64) float64 { return x * x * (3 - 2*x) }
func hash(x, y int64, seed uint32) float64 {
	n := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77 ^ seed
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	n *= 0x846ca68b
	n ^= n >> 16
	return float64(n&0x00ffffff) / 16777215
}
func noise(x, y float64, seed uint32) float64 {
	ix, iy := int64(math.Floor(x)), int64(math.Floor(y))
	fx, fy := fade(x-math.Floor(x)), fade(y-math.Floor(y))
	a := hash(ix, iy, seed)
	b := hash(ix+1, iy, seed)
	c := hash(ix, iy+1, seed)
	d := hash(ix+1, iy+1, seed)
	return (a+(b-a)*fx)*(1-fy) + (c+(d-c)*fx)*fy
}
