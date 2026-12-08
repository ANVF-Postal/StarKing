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

Navigation now has two clickable modes below the map: **VIEW** (inspect and pan) and **PATH** (plot). In PATH, click a destination, then click empty chart cells to append spline control points. Drag the circular waypoint handles to reposition them. Use UNDO to remove the last point, CLEAR to reset points, and FINALIZE to freeze the preview. Finalizing returns to VIEW and reveals LAUNCH. LAUNCH starts a real-time autopilot that follows sampled Catmull-Rom points; STOP disengages it. The route persists when changing seats. The Captain's observation window is taller and its system readouts are compact.

This is an early flight-controller prototype. It does **not** yet enforce obstacle clearance, fuel budgets or guaranteed arrival. The autopilot uses simplified thrust/turn/braking and may need tuning. Always test with a short course first.
