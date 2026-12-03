# Universe, Navigation, and Simulation

## World coordinate model (agreed)

**Navigation is 2D.** Ships move across a navigational plane in X/Y with a heading; locations are left/right/ahead/behind rather than requiring arbitrary Z-course management. Distances and headings should remain consistent across navigation charts, ship movement, and sensors.

**Visual presentation is 3D.** Planets are spherical; vessels and asteroids have mesh volume; windows have a defined 3D position and orientation on the ship. Map 2D navigation entities onto a reference plane in visual space while allowing their *visual* geometry to extend above and below that plane.

Keep conversion between navigation-space and visual-space explicit. Use a world scale and camera-relative transforms to avoid floating-point issues over enormous distances. Large distances and local precision may warrant separate coordinate frames as the world grows.

**Collision in prototype:** simple 2D volumes/shapes matching gameplay navigation. The visible mesh may be more detailed. Do not promise full 3D collision as part of Milestone 0.

## Galaxy and economy (direction agreed; mechanics proposed)

- Deterministically seed the generated universe to make systems, ports, trade routes, resource types, and market parameters reproducible.
- Give world economies legible reasons for supply and demand: agricultural worlds export food, industrial centers machinery, mining outposts ore, and so on.
- Markets and routes may change in response to stock levels, danger, production, demand, politics, and intercepted supply.
- Near the player, simulate encounters and physical objects at detail appropriate to their relevance. Far away, summarize or analytically compute state rather than maintaining fine-grained physics.
- Make the universe feel persistent, not an arbitrary sequence of random encounter menus.

A specific number of stars, factions, planets, or resource commodities is **not decided**.

## Simulation scheduling (agreed technique, numbers proposed)

Use one fixed authoritative clock with a base tick and integer-divisor schedules for subsystems. An initial **40 Hz base clock** is a useful candidate, not an eternal guarantee.

| Workload | Candidate frequency | Scheduling |
| --- | ---: | --- |
| Local ship movement/collisions | 40 Hz | every base tick |
| Propulsion/reactor/life support | 10 Hz | every 4 ticks |
| Nearby AI and sensor sweeps | 5 Hz | every 8 ticks |
| Distant summarized activities | 1 Hz | every 40 ticks |
| Markets | once/minute | every 2,400 ticks |
| Orbits and slow-moving body positions | on demand | position as a function of simulated time |

Subsystem steps should receive correct elapsed simulated time. Avoid using the render frame delta to drive game physics. Decide later how pausing, accumulated time, extreme lag, and possible interpolation work, especially in multiplayer.

## Analytical motion and observation

For planets, stations on orbits, or drifting clouds, calculate positions from time when relevant, rather than issuing tiny movement updates across the entire galaxy. Simple parameterized circular orbits are sufficient to start; orbital mechanics need not be realistic.

An entity can be rendered at a newly observed position without having received thousands of simulation ticks. Eventful entities require persistent state and appropriate updates; **purely analytical motion** is not a substitute for tracking damage, transactions, or other history.

## Gas cloud fields (agreed behavior; representation proposed)

A cloud is a deterministic environmental region with nonuniform spatial density. Think of a **function** such as `DensityAt(x, y, t)`, potentially defined by a broad spatial envelope and multi-octave coherent noise (Perlin/OpenSimplex), with domain warping for wisps.

- Navigation/physics queries a **2D density field**.
- A visual renderer creates an approximate **3D volumetric appearance** (height profile, additional noise, low-resolution ray marching / blending, atmospheric scattering-inspired shading).
- Density drives lower visibility, degraded sensor quality, power/thrust demands or fantasy-physics drag, and changes to sound/atmosphere.
- Fixed-in-place cloud bodies are a useful initial default; slow analytical drift may be an optional later feature.
- Ships may intentionally traverse clouds to evade detection; both pursuer and pursued are affected by reduced perception.
- Clouds must look like clouds rather than single-radius circles with a flat density scalar.

**Optimization progression:** direct deterministic sampling -> cached 2D density tiles / coarse-to-fine sampling -> quadtree or other spatial LOD only if profiling warrants it. A sparse voxel octree is not a default requirement, particularly given the navigational 2D model. Low-resolution volumetric rendering and partial ray sampling should be explored before complex data structures.

Note: dense clouds imparting substantial drag is deliberate fantasy physics, not a realistic portrayal of ordinary interstellar nebulae.

## Debris and encounters

- Generate localized fragments/rocks/metal with trajectories and collision representations when relevant to the ship; approximate distant or tiny debris.
- Light collisions can cause an audible hull ping without significant damage. Larger impacts may require slower travel, rerouting, or repairs.
- Sensor conditions affect knowledge and confidence, not necessarily actual world positions.
- Nearby ships have real trajectories. Encounters must make sense relative to local movement, visibility, and line of sight.

## Testing expectations

Seeded generation is reproducible. Fixed-step simulation advances deterministically in headless tests where possible. Test heading/course conversions, collisions, tick schedules, time-derived orbital locations, sensor degradation, and cloud density boundaries.
