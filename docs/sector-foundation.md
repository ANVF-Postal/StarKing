# Sector foundation — provisional design

This branch establishes the world and visual language **before** a dedicated Navigation workstation is designed.

## World model

Star King uses static destination coordinates in a large, continuous 2D navigation plane. The forward camera projects nearby objects into 3D. There are no simulated orbits, eclipses or relativity.

- **Meridian Exchange** — (0, 0), starting harbor, protected radius 145 world units.
- **Kestrel Outpost** — (-950, 2100), frontier trading station, protected radius 125.
- **Verdant** — (1750, 3800), inhabited green world, protected radius 350.

These coordinates, names and distances are provisional. Security radii define geographic protection; **they do not yet spawn patrols, suppress combat, or enforce docking rules**. The first voyage is intentionally long; current manual controls are temporary until route-based autopilot exists.

Asteroids now have explicit material flavors (clay-grey, brown, charcoal and ice) that affect their shaded appearance and can later inform scanners and mining. The three starter rocks use the first three materials; ice bodies are supported but not yet placed. The starting sector also includes named charted regions: **Meridian Shoals** (mixed clay/brown/charcoal asteroid field), **Kestrel Rubble** (charcoal/brown debris), **Violet Drift** (gas hazard), and **Pale Reach** (ice/charcoal/clay field). Asteroid locations and their per-body shade variations are deterministic, with material mixtures defined per region. The original three asteroids and gas cloud remain near the origin as a local visual test field.

The starting ship holds a point-in-time chart issued by Meridian Exchange. Chart copies include named destinations, hazard centers, radii, density and material mix; they are separate from live world data. A dedicated chart UI, chart aging, scanners, traffic routes, collision mechanics, and dynamically drifting fields are **not implemented yet**. Later, the sector will contain multiple charted hazard fields and dynamically changing traffic.

## Visual language

Universe: nearly achromatic charcoal, warm grey stars, neutral stone asteroids, restrained violet-grey gas. Bright colors belong to notable worlds, stations, signals and discoveries.

Instruments: warm-neutral text and panels, restrained mint and amber signals. The palette is temporary and should evolve through player tests. Color does not imply hostility or faction identity.

## Next: Navigation role (design before implementation)

- Large sector chart with fixed destinations and known static features.
- Separately timestamped chart intelligence, updated at stations and cooperative merchant vessels.
- Environmental scanner overlay for local hazards; separate from Radar's fine-detail contact investigation.
- Editable route waypoints/splines, course-risk and fuel estimates.
- Real-time travel with burns for acceleration, corrections and deceleration; coasting consumes no maneuvering fuel.
- Timewarp postponed until interruptions and warnings are safe to handle.
- Distant merchants persist through coarse-grained simulation, with detailed interactions only nearby.

The existing N target-cycle overlay is a temporary debug aid, **not** the final Navigation UI.

## Testing

From the repository on Debian: `git fetch`, `git switch feature/sector-foundation`, `go test ./...`, `go run ./cmd/starking`. Press N to cycle destinations, M to compare braille/half-block/ASCII, C to compare RGB/256-color. Starting position is inside Meridian's protected zone. Expect distant targets to be hard to reach manually until autopilot is built.

## Bridge interface prototype

The game now starts in the **Captain** seat: a clean forward observation window with compact system summaries. The **Navigation** seat has a dark digital sector chart with known destinations, protected perimeters and hazard-region outlines.

In PuTTY, click the top CAPTAIN / NAVIGATION tabs, or the Captain's NAVIGATION summary, to change seats. TAB also switches seats. At Navigation, left-click a destination marker to inspect it, drag empty chart space to pan, and scroll the wheel to zoom around the pointer. Q quits. Terminal SGR 1006 mouse reporting is enabled while running and disabled on exit. Keyboard controls remain available for the cockpit laboratory's existing simulation, but route plotting and autopilot are not yet implemented.

This is an instrument UI prototype, not a fully playable navigation system. It intentionally does not include fuel estimates, waypoint editing or autopilot yet. Some terminals may reserve Shift+mouse for text selection while mouse reporting is enabled.

## Navigation path prototype

Navigation has two clickable modes below the map: **VIEW** (inspect and pan) and **PATH** (plot). In both modes, **hold the left mouse button and drag empty chart space to pan**; use the wheel to zoom. In PATH, first click a destination, then **double-left-click or right-click** empty chart space to add spline control points. **Left-drag** an existing circular waypoint to move it; **double-left-click or right-click** a waypoint to remove it. UNDO removes the last point, and **CLEAR is always visible** in both modes and erases the entire course. FINALIZE returns to VIEW and reveals LAUNCH; STOP disengages the autopilot.

While a voyage is underway, switching to PATH and changing the destination or control points **replans the active autopilot immediately**, from the ship's current position. It does not disengage unless STOP or CLEAR is clicked. Any edited route must be FINALIZEd again before a new launch after stopping.

This is an early flight-controller prototype without obstacle clearance or fuel budgets; navigation and braking still need playtesting.

## Sector scale and planetary navigation

The first large planet, **Verdant**, is now rendered as a depth-tested sphere rather than a flat destination disc. Its physical radius is 240 sector units. Planetary routing maintains a 550-unit charted exclusion radius for normal traffic. The smaller 350-unit landing approach is only permitted when the planet is explicitly selected as the destination, allowing an intentional approach without flying through the rendered surface. These radii are provisional and gameplay scale is not physically astronomical.

Asteroid belts now scatter rocks above and below the 2D navigation plane using deterministic visual altitudes. The ship still navigates in 2D: the third dimension is atmospheric depth in the forward observation view, not a fully navigable flight axis yet.

Navigation shows the planet's exclusion ring and writes **[TARGET NAME]** around a deliberately selected target; unnamed/freeform waypoints can be placed even with no destination selected. The same world-space route is used for both map drawing and rail autopilot. Sampled routes that intersect a non-target planetary exclusion zone are bowed around the planet, with safety margin beyond its displayed radius. Normal right/double-click still adds waypoints; clicking a destination is the explicit targeting action.

## Navigation course readability and editing

The Navigation map now uses **slate grey for the already-traveled portion of the active or completed course**, leaving the remaining course violet. The progress split comes from the real autopilot's distance along the physical spline, not an estimate from the ship icon. A route revision in flight preserves the grey historical segment and begins a new active segment from the ship's current position.

In PATH mode, right-click or double-left-click to place control points in **spatial order along the current plotted route**, instead of blindly appending to the end. Clicking on a line between existing handles inserts a handle there; clicking before the first handle makes the new point #1. Existing left-drag panning, point dragging, removal, UNDO and CLEAR controls remain in place.

Destinations now distinguish stations from planets. **All objects classified as planets** receive standard minimum physical size, landing standoff, no-fly radius and protected radius, including future additional planets; stations are not inflated into planets. More ambitious planet scale and visible asteroid-field thickness will be refined later.

## Asteroid volume rendering pass

Asteroid fields are now *thick visual volumes*, rather than thin navigation-plane disks. Every generated field distributes deterministic rock altitudes across roughly 95% of its chart radius above and below the ship plane. Denser regions contain more rocks, and each region includes a weighted mix of small gravel, medium bodies and occasional prominent boulders. The perspective renderer retains distant pebble silhouettes with depth testing, so fields should read as overlapping foreground, midground and distant layers, especially while approaching or crossing them. The 2D chart coordinates remain unchanged.

**Planned obstacle mechanics, not yet implemented:** world-generation parameters should independently control field width, density and asteroid size distribution. Ships can travel through fields; autopilot/navigation sensors should dynamically reduce travel speed according to nearby obstacle size and crowding. Updated sensor information may reveal shifted or outdated chart hazards, flash an emergency warning, and offer rerouting or careful low-speed traversal. At controlled speeds, collisions can physically displace an asteroid without hull damage; high-speed impacts should be catastrophic and potentially exploitable in combat. These gameplay rules require moving rigid bodies, collision response, speed envelopes and warning UI, and should not be confused with the current cosmetic height scatter.


## Asteroid volume correction: December 2026

The original verticality pass scattered tiny rocks far above and below the chart plane, but large rocks remained visually near the plane. The correction distributes **full-size boulders** at substantial positive and negative elevations in every physical asteroid field, and includes explicit large elevated landmark rocks. The renderer projects their true world-space XYZ coordinates, rather than treating altitude as a purely cosmetic speck layer. Planet, station and ship navigation remain on the XY sheet; `sim.Vec3`, `Asteroid.WorldPosition()` and `Ship.WorldPosition()` provide an explicit three-dimensional coordinate model ready for future movement and collision work. The big-boulder distribution and deterministic height range are covered by generation and projection tests.

This pass still does not activate ship-asteroid collisions, slowdown, rigid-body pushing, or sensor warnings; these are separate gameplay features.


## Elevated boulder visibility verification

A follow-up playtest showed that positive/negative 3D coordinates alone did not guarantee large, readable rocks in the terminal view. At steep elevation angles, a rock can leave the camera's vertical field of view before it becomes visually large. Meanwhile, low ambient lighting caused broad rock faces to blend into the near-black sky.

Each physical asteroid field now includes large elevated approach rocks positioned at visible angles relative to an XY-sheet vessel, and the opening flight corridor includes substantial nearby elevated boulders. Full-size asteroid meshes have a stronger neutral diffuse-light floor, while distant small bodies retain their depth-tested single-pixel LOD. Tests check actual projected boulder coverage from typical field approaches, plus half-block terminal-cell size and brightness contrast at both 80×24 and 100×32. Field collision and sensor mechanics remain future work.


## Experimental voxel asteroid laboratory

The cockpit now defaults to seeded **24³ fine-cube asteroid volumes** with a cached exposed-surface list and screen-space sample stride LOD. Press **V** to compare voxel and original polygon asteroid rendering at runtime, or launch with `--voxels=false` for the polygon baseline. Both representations use the same material palettes and world-space 3D positions. Tiny distant rocks retain the existing single-pixel impostor. The first implementation uses a compact dense occupancy grid rather than an SVO; an octree or chunk representation should only be introduced after benchmarks show it helps.

A first low-accuracy 3D rigid-body prototype uses sphere contacts rather than individual voxel contacts. Slow ship contact pushes boulders; active rocks can transfer momentum to other rocks; sufficiently violent collisions replace a rock with a few non-colliding visual fragments. This is a **physics experiment**, not the final safety model: there is no ship destruction, sensor-based automatic slowdown, persistent fragment lifetime policy, or accurate voxel fracture yet. Manual and on-rails navigation remain available.

For comparison use `go run ./cmd/starking --voxels=true` or `--voxels=false`, then press V while in the cockpit. Observe both appearance and SSH responsiveness; server-specific frame times have not yet been benchmarked.
