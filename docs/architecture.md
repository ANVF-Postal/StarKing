# Software Architecture — Go Core, Multiple Presentations

## Architecture rules (agreed)

- **Simulation is authoritative.** Terminal, future Godot views, remote monitors, and audio observe and command the same world, never maintain their own competing physics.
- **No dependency from core simulation to Bubble Tea/Lip Gloss, terminal ANSI, audio playback, or network transport.**
- **Windows** render outside scenes from specified physical camera positions/orientations; **Interfaces** display instrument data and accept operator input.
- All system interactions are expressed as validated, structured **commands** rather than direct UI mutations.
- Simulation publishes **read-only snapshots** plus a stream of meaningful **events**.
- Presentation frame rate is independent of fixed simulation time.

## Conceptual data path

```text
keyboard / mouse / future physical controls
       -> input routing / widgets
       -> ship commands (validated)
       -> authoritative simulation clock and systems
       -> snapshots + events
          |          |             |
          v          v             v
       Windows    Interfaces    Audio / logs
```

Commands have a target subsystem, arguments, operator/station context when relevant, and success/failure outcome. A failed operation is not silently accepted. Avoid allowing rendering logic or widget actions to directly change ship state.

Snapshots should expose exactly the information a presentation needs. **Important distinction:** a renderer may receive physical scene data through a visibility/rendering interface while ordinary instrument panels receive sensor-derived observations, potentially imperfect. Do not accidentally leak omniscient world truth through player instruments.

## Suggested module boundaries (proposed, create lazily)

```text
cmd/starking/        executable and command-line flags
internal/sim/        time, scheduler, events, command processing
internal/world/      deterministic generation, systems, economy, factions
internal/physics/    2D navigation, local collision, contacts
internal/ship/       equipment, configuration, state, station commands
internal/render3d/   3D scene, camera, projection, shading, framebuffer
internal/terminal/   glyph encoders, color mapping, ANSI cell output
internal/tui/        screens, panels, widgets, focus and input
internal/audio/      sound-event mapping (playback backend later)
internal/save/       save/load and versioned state (later)
internal/network/    authoritative server and clients (later)
```

These are **conceptual package ownerships**, not an instruction to create empty packages immediately.

## First implementation shape

A single Go process runs simulation and terminal client. Organize it as if the simulation could later run remotely. Snapshot-driven rendering and command submission should initially be in-process interfaces, **not an unnecessary network RPC layer**.

Use a fixed world tick (candidate 40 Hz), allow subsystem schedulers to run at integer divisors, and accumulate real elapsed time into steps. Render from the latest completed state/snapshot; smooth presentation may interpolate positions if required. Establish a clear rule for pause/suspend and catching up after terminal stalls.

For reproducible tests, use explicit seeded PRNG state where stochastic simulation decisions matter. The game loop should support headless testing, including deterministic step advancement.

## Terminal deployment (agreed initial target)

- Server: Debian host accessed over SSH.
- Client: PuTTY with the user's PX-Plus IBM 12y font.
- Pure terminal client; no X11, desktop graphics, or GPU requirement.
- Terminal feature probing/fallbacks for truecolor, Unicode widths, alternate screen, resize, and input. Prefer Go portability and avoid requiring CGO for the core.
- Audio transport/playback is **not constrained to local-terminal beeps**; the user has previous experience with network audio and will handle the audio setup when it becomes relevant.

## Possible dependencies (not locked)

- Bubble Tea v2 for terminal event loop and input.
- Lip Gloss v2 and possibly Ultraviolet for styled layout and low-level cell buffers.
- MathGL or minimal in-house vector/matrix utilities for geometric math.
- OpenSimplex/FastNoise implementation for coherent procedural density fields.
- An optional Go audio backend later; keep audio events backend-independent.

Verify current APIs and packaging when implementation begins rather than enshrining exact versions here.

## Future network and room-scale requirements

Ship specification contains local transforms for compartments, windows, control stations, and optional speaker positions. An individual client attaches to one or more display or station identities. Server authority manages state and command arbitration; permissions/concurrency and state replication need explicit design at that stage.

Do not assume the eventual Godot version must reuse Go *language bindings* directly. Preserving a headless, transport-neutral simulation protocol provides multiple viable porting/integration strategies.
