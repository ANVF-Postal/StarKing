# Earlier Milestone Checklist and Open Decisions

> **Historical planning checklist:** The first Cockpit Laboratory has been implemented and user-tested. Several criteria still need verification on the actual terminal. For the current sequence of work and acceptance criteria, see **[the active roadmap](roadmap.md)**. For the proposed GitHub/Codex workflow, see [development-workflow.md](development-workflow.md).

## Milestone 0 — Cockpit Laboratory

**Purpose:** Prove that a terminal over Debian + SSH + PuTTY can convincingly present a ship cockpit with genuine perspective-rendered objects, responsive ship navigation, and terminal instruments.

This is a technical prototype, not yet a full commercial campaign.

### Acceptance criteria

- [ ] Runs as a Go executable on Debian via SSH/PuTTY, with graceful terminal restoration on exit.
- [ ] Handles terminal resize and displays a coherent retro-styled cockpit with a **Window** and an **Interface**.
- [ ] Uses an independent authoritative simulation clock and configurable frame cap.
- [ ] Allows heading/steering and acceleration on a 2D navigational plane.
- [ ] Renders at least one actual low-poly 3D object (suggested: shaded asteroid) with camera perspective, depth, and apparent size changing with distance.
- [ ] Displays instruments (heading, speed, target distance) consistent with simulated motion.
- [ ] Offers at least two encoder modes; target ASCII, half-block truecolor, and braille support as the terminal allows.
- [ ] Draws only changed terminal cells/runs and logs basic timing, payload sizes, and realized frame rate for profiling.
- [ ] Demonstrates a reproducible irregular gas cloud/density field with some visual occlusion and navigational effect.
- [ ] Demonstrates terminal capability/fallback testing on PX-Plus IBM 12y under PuTTY.
- [ ] Has headless tests for core mathematics/simulation operations.

### Implementation sequence (proposed)

1. Establish Go module, minimal executable, continuous integration/test command, and headless simulation harness.
2. Build terminal cell buffers/compositor and a compatibility diagnostics screen.
3. Implement geometry/camera math and initial triangle renderer to an RGB framebuffer.
4. Implement ASCII and half-block encoders; add braille after validating font and cell behavior.
5. Compose viewport + instrument panel in the TUI with input routing.
6. Connect the 2D ship motion simulation to its 3D camera, and observe a low-poly asteroid.
7. Add nonuniform cloud density, simple field visualization, and a minor speed/sensor effect.
8. Profile SSH throughput and frame pacing, including truecolor versus 256-color quantization.
9. Refine rendering and responsiveness until it feels convincing.

Do not build packages solely because they appear in a future directory sketch.

## Milestone 1 — A Ship That Works (proposed)

Implement reactor, propulsion, fuel, navigation sensors, ship wear and damage, cargo status, and a small set of reusable control widgets; establish meaningful failures, commands, and event messages.

## Milestone 2 — A Voyage (proposed)

Two or more ports, navigation toward a destination, docking, cargo purchase/sale, simple fuel economy, and a repeatable trading loop.

## Milestone 3 — A Living Route (proposed)

Procedural star systems and economies, hazards, another physical ship, encounters, repairs, and trading progression.

## Later milestones (deferred)

More crew station controls and role-driven puzzles; combat depth; scripted/procedural events; audio delivery and spatial speaker mapping; multiple simultaneous monitors/clients; fully configurable room-scale hardware arrangements; a complete victory objective and campaign; graphical engine presentation.

## Measurements to collect early

- Simulation step time and worst-case spikes.
- Frame composition and RGB-to-glyph encoding times.
- Full-redraw vs differential ANSI byte size.
- PuTTY actual rendering FPS, latency and responsiveness.
- Truecolor vs indexed-color bandwidth/quality tradeoff.
- Appearance of ▀, ▄, box drawing and braille in PX-Plus IBM 12y.
- Glyph flicker between neighboring frames and quantization noise.

## Open design questions — do not silently decide these

1. Concrete ship floorplan, camera mounting and initial system station layout.
2. Camera field of view, relative object scale and ship size relative to nearby traffic.
3. Which terminal glyph encoder produces the strongest DOS-era style without sacrificing readability?
4. Which terminal emulator/SSH combination and color mode performs best in practice?
5. How the player commands the ship: direct steering, autopilot, typed commands, or a mixture.
6. Exact trade economy and final victory condition (including optional trading charter concept).
7. Rates for local physics/AI/sensors and policy for pause/lag/time acceleration.
8. Whether clouds ever drift or stay stationary in navigation space, beyond their static local density.
9. Future multi-crew command arbitration and station permission model.
10. Audio transport/backend when it is time to implement actual sound.

## Immediate next work

**Next:** close the all-direction starfield bug in `internal/render/render.go`; then stabilize TUI controls and build the first complete trading voyage. Follow [roadmap.md](roadmap.md) for the current ordered backlog. Do not modify the root README.md without explicit approval.
