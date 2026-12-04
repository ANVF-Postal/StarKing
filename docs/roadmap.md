# Star King — Development Roadmap

> Living plan, established 2026-12-04. This prioritizes **playable increments** over building every simulator subsystem first. The dates and version labels are organizational, not delivery promises.

## North star

A solo player inhabits one permanent, upgradeable spaceship, flies from port to port using real cockpit windows and instruments, buys and sells cargo, copes with hazards, and can eventually **win** the trading campaign. The game runs over Debian + SSH/PuTTY and is built in Go with a presentation-independent simulation. Future room-scale multiplayer remains possible but is **not the launch requirement**.

## Current baseline: Cockpit Laboratory v0.1 — prototype available

Already implemented: 2D motion and heading; real 3D low-poly asteroid projection and depth; seeded cloud-density effects; truecolor/256-color; half-block, braille, and ASCII output; independent render/simulation cadence; basic navigation instruments; and a Debian terminal executable.

**Player-tested on Debian/PuTTY:** the prototype launches and can be flown; asteroids are visible. **Known defect:** stars disappear when facing away from their initial direction. In `internal/render/render.go`, star generation restricts Z to positive values, so the sky distribution is not all-directional.

This is a technical demo, not a finished game. **Do not declare Milestone 0 fully complete solely because it builds.**

## Ordered release slices

### v0.1.1 — 360° sky and rendering reliability (NEXT)

**Goal:** Looking in any direction continues to feel like space.

**Scope:**
- Generate a deterministic star distribution over the *full celestial sphere*, with unbiased angular sampling and a test at headings across the full 360°.
- Preserve each star's fixed world direction as the ship turns; no visible discontinuity at heading wrap-around.
- Keep stars independent from ship translation (distant sky), while nearby meshes respond to actual relative position.
- Confirm perspective scaling, near-plane clipping, resize/terminal cleanup, and stable color/glyph modes.
- Add a repeatable visual smoke test/snapshot for representative headings; assess PuTTY flicker, byte output, FPS, and font compatibility.
- Patch obvious rendering crashes/regressions without expanding into new game mechanics.

**Done when:** turning 360° in PuTTY produces populated sky in every heading, asteroids still render correctly, and `go test ./...`, `go vet ./...`, and native build pass. Record actual user feedback.

### v0.2 — Interaction and simulation foundation

**Goal:** A reusable way to build ship instruments and issue actual commands.

**Scope:**
- Stabilize simulation commands, snapshots, event flow, deterministic tests and tick scheduling.
- Add reusable terminal controls (selectable buttons, switches, status indicators), keyboard focus/navigation, and clear fault/disabled states.
- Add a cockpit layout that remains usable after resize, with a window/instrument split.
- Decide whether to retain the minimal terminal backend or integrate Bubble Tea/Lip Gloss for higher-level TUI interaction based on real complexity.
- Add terminal diagnostics/performance flags for PuTTY, rendering modes, and frame budget.

**Done when:** a user can operate at least one ship subsystem from a reusable control panel; command validation, UI update, and simulation state are demonstrably separate; test coverage covers command outcomes and render-mode smoke tests.

### v0.3 — First complete trading voyage (FIRST GAMEPLAY VERTICAL SLICE)

**Goal:** Start at Port A, buy cargo, navigate to Port B, dock, sell cargo, and realize profit or loss.

**Scope:**
- Two fixed ports in one small navigable area; distance and arrival state are meaningful.
- Simplified charts/route planning, visible destination indicator, and docking procedure.
- A minimal deterministic economy with a small number of commodities and prices.
- Cargo capacity, credits, buy/sell confirmation, and a simple fuel constraint.
- On-screen transaction feedback and basic voyage summary.

**Done when:** a new player can complete a start-to-finish trading trip without developer commands, then immediately try another route. A scripted headless integration test checks the same loop. *This is the most important proof the game is fun.*

### v0.4 — The ship becomes a system

**Goal:** Cargo decisions and piloting have operational consequences.

**Scope:**
- Reactor/power and propulsion, fuel, basic equipment condition, and ship status.
- Simple consumption, overuse, faults, repair/service at a port, and a first upgrade.
- Cargo mass influences at least one ship performance parameter.
- Ship layout is fixed; upgrades change *equipment* capabilities and reliability.
- Basic structured events drive warnings and enable later audio.

**Done when:** an operational choice meaningfully changes the cost/risk of a voyage, and a ship upgrade noticeably changes an existing station or subsystem.

### v0.5 — Navigation hazards and imperfect instruments

**Goal:** Travel involves informed risk and opportunity, not passive waiting.

**Scope:**
- Physical debris contact: near miss, harmless ping, or damage based on circumstances.
- Gas clouds: noisy 2D density fields, visual opacity, fantasy-physics drag and sensor quality penalties.
- Route choice: detour or traverse a hazard; readings reflect sensor quality rather than omniscient state.
- Alerts/events and basic repair or recovery pathways.

**Done when:** the player can choose a safer or more dangerous route for clear reasons, can perceive the consequences, and can recover from a typical incident without soft-locking.

### v0.6 — A living local sector

**Goal:** The player feels part of an independent world.

**Scope:**
- Seeded multi-system/port generation; simple persistent market supply/demand and trade routes.
- Other ships with physical trajectories, line-of-sight and sensor contacts.
- Limited encounter types (e.g. inspection, friendly traffic, piracy) with meaningful choices.
- Summary updates for distant markets/ships; analytical motion for simple orbiting bodies.

**Done when:** two voyages differ for understandable world reasons, and the player can observe/avoid/respond to at least one other vessel using ship instruments and windows.

### v0.7 — Campaign, persistence, and victory

**Goal:** Star King can be won.

**Scope:**
- Save/load with a versioned state format and deterministic world seed.
- Financial progression, ship upgrades, contracts/reputation as appropriate.
- Decide and implement a specific win condition (the sovereign trading charter is currently a *candidate*).
- Basic onboarding, balancing and a small set of legitimate failure/recovery cases.

**Done when:** a fresh player can start a campaign, make meaningful progress, save/restore a run, and achieve a clearly reported victory.

### Beyond the first game (deferred)

Role-specific consoles and minigames; deeper combat and boarding; spatial/event-driven audio playback with user-provided sound design; physically mapped multi-monitor windows; simultaneous crew networking and command arbitration; richer procedural worlds; possible Godot presentation.

**Design these as future-compatible seams, not features to implement before v0.3.** Audio event modeling can begin early, but choosing transport and producing assets need not block the first trading loop.

## Release rules

1. **One small issue, one branch, one reviewable PR.** Keep main runnable.
2. Every change includes **acceptance criteria** and tests appropriate to the change; the person using PuTTY performs experiential testing.
3. Add a screenshot/terminal recording or reproduction notes for rendering changes when practical.
4. Avoid speculative optimization: profile terminal bytes, FPS, and simulation costs before changing architecture.
5. Update these docs as design decisions change. Never silently turn proposals into commitments.
6. Maintain a **NEXT** task, a short backlog, and a list of deferred ideas. Do not equate tasks completed with player fun.
7. Periodically stop to **play the actual game** rather than only implementing modules.

## Immediate backlog (ranked)

1. **P0:** [Issue #1 — all-direction starfield bug](https://github.com/ANVF-Postal/StarKing/issues/1), visibility tests, and visual inspection in PuTTY.
2. **P0:** Confirm renderer/terminal handling for resize and near-camera objects; no crash or broken terminal.
3. **P1:** Command/event boundary and one reusable TUI control.
4. **P1:** Two-port, buy–navigate–dock–sell vertical slice.
5. **P2:** Richer gas visuals, additional glyph matching, advanced color compression, and decorative panel art *after* the gameplay loop is proven.

## Notes on scope

No engine rewrite, no voxel octree, no networking server, no fully simulated galaxy, and no global audio setup is required to close the next milestone. Those may be valuable later, but building them now would delay our first actual game.
