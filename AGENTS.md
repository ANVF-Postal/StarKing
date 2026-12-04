# Star King — Coding Agent Instructions

These are repository-local engineering guidelines. Always read `docs/INDEX.md`, `docs/roadmap.md`, and the relevant design document before nontrivial changes.

## Purpose

Star King is a Go fantasy spaceship simulator experienced **from inside** a permanent ship, initially as a terminal game on Debian through SSH/PuTTY. Simulation and presentation are intentionally separate. The first target is a **small playable trading voyage**, not a massive game engine.

## Scope and compatibility

- **Do not modify the root README.md** unless the human explicitly approves it.
- Do not require direct access to the Debian test server, SSH credentials, sudo, desktop graphics or audio. Do not deploy or configure that server.
- Preserve `go test ./...`, `go vet ./...`, and `go build ./cmd/starking`.
- Prefer small, reviewable, deterministic changes on a branch/PR over large speculative rewrites or direct feature pushes to `main`.
- The world navigates in **2D**; renderable solids and camera/window views are **3D**. Keep the transform between these coordinate spaces explicit.
- Simulation is authoritative and terminal-independent; terminal widgets issue validated commands and render snapshots. In-game instruments must not inadvertently expose omniscient state where sensors should be imperfect.
- A ship's layout and mounted Windows/Interfaces are physically fixed. Installed equipment and behavior may be upgraded.
- Render frame rate must be independent of simulation time. Support SSH terminal performance and Unicode/truecolor fallbacks.
- Build from current repository code; do not assume future packages or third-party dependencies have been installed. Avoid CGO/native dependencies without an explicit justification.

## Before completing a change

1. State intended player-facing effect and what is deliberately out of scope.
2. Format Go files, run tests, vet and build; report honestly if any step was not run.
3. Add tests for deterministic math, geometry, projection, simulation rules and regression cases as appropriate.
4. Include PuTTY manual-test instructions for anything visual or interactive.
5. Preserve existing settings, controls, and rendering modes unless the task calls for changing them.
6. Update design notes/roadmap when a technical or gameplay decision changes.
7. Ask for human approval before deploying, merging high-risk changes, introducing network permissions, or expanding scope.

## Current next issue

Fix the all-direction sky: `internal/render/render.go` currently seeds stars only with positive world Z. Generate a deterministic 360-degree celestial distribution; verify different headings and coherent wraparound without redesigning the renderer. See `docs/roadmap.md`.

## Game-design priorities

Make one good **Windows + Interfaces** cockpit; then make a **buy cargo → fly → dock → sell cargo** loop; then deepen operations/hazards and world simulation. Do not build room-scale networking, advanced voxel structures, audio hardware integration, or a full procedural economy before that loop is fun.
