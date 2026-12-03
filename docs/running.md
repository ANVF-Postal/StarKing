# Cockpit Laboratory — Run and Test

**Status:** Milestone 0, first interactive vertical slice. This is a technical demo, not yet a playable trading campaign.

## Requirements

- Debian/Linux with Go **1.21 or later** installed.
- An SSH terminal such as PuTTY; UTF-8/Unicode and 24-bit color recommended.
- Terminal size at least **75 columns × 23 rows**; 100 × 32 or larger works better.
- No third-party Go dependencies, CGO, X11, desktop session, GPU, or audio device required.

## Start

```sh
git clone https://github.com/ANVF-Postal/StarKing.git
cd StarKing
go test ./...
go run ./cmd/starking
```

If you already cloned the repository, run `git pull` inside it before starting.

Useful alternatives:

```sh
go run ./cmd/starking --mode=ascii --color=256 --fps=10
go run ./cmd/starking --mode=braille --fps=15
go run ./cmd/starking --snapshot  # one noninteractive ASCII scene
```

Build a native executable with `go build -o starking ./cmd/starking` and then run `./starking` if you prefer.

## Keyboard controls

| Key | Action |
| --- | --- |
| `W` / Up arrow | Increase forward throttle by 10% |
| `S` / Down arrow | Decrease throttle by 10% |
| `A` / Left arrow | Turn ship 7° port |
| `D` / Right arrow | Turn ship 7° starboard |
| `X` | Cut throttle (momentum remains) |
| `M` | Cycle half-block, braille, and ASCII output |
| `C` | Toggle 24-bit truecolor and standard ANSI 256-color output |
| `P` | Pause/resume simulation |
| `R` | Reset scenario |
| `Q` / Ctrl-C | Exit and restore terminal |

Throttle affects acceleration, not speed directly. The ship maintains its momentum as the universe moves relative to its camera. Dense gas clouds apply fictional drag and reduce sensor quality. A low-poly asteroid should rotate in perspective ahead; if you accelerate toward it, it will grow and eventually pass out of view. **Collision damage is not yet implemented.**

## Over SSH

Try the default `--mode=half --color=true --fps=15` first. If PuTTY struggles, try `--color=256 --fps=10`, or `--mode=ascii` for a simpler fallback. The prototype only outputs changed character cells/runs, and automatically lowers its refresh cap to 4 FPS at rest. Rendering and simulation rates remain independent.

**Important:** ANSI 256 color uses the terminal's existing palette; arbitrary 512/1024-entry programmable palettes are not implemented. Reprogramming a terminal palette is not assumed to be safe or portable.

For PX-Plus IBM 12y, check that `▀` and braille glyphs are present and cell-aligned. If glyphs appear blank, use another mode. Font compatibility must be tested on your actual terminal.

## Known limitations

- Interactive raw terminal handling is currently **Linux-specific**; simulation, geometry and encoders are plain Go.
- The 3D viewport is CPU-rasterized, initially using a single outward camera. Collision, docking, damage, markets, and audio are outside this first milestone.
- Environment fog is a simple low-resolution view-ray approximation, not a fully physically based volumetric renderer.
- The simulation's base clock is 40 Hz, with the window refresh capped independently. Full multi-rate subsystems are later work.
- Large terminals and fast-moving views can still produce substantial ANSI bandwidth; test performance on your connection.
- If a session is abruptly killed and the screen/cursor is not restored, run `reset` in the shell.

## Code map

- `internal/sim`: seeded 2D world and ship physics, sampled gas-cloud field.
- `internal/render`: actual low-poly 3D mesh, perspective projection, z-buffer, star field, atmospheric rendering.
- `internal/terminal`: cell buffer, 24-bit/256-color ANSI diff, Linux raw-terminal interface.
- `internal/cockpit`: separate window encoding and instrument-panel composition.
- `cmd/starking`: flag parsing, input controls, authoritative clock, and terminal lifecycle.

When you test, the most useful feedback is: terminal dimensions, font/glyph coverage, whether the asteroid has convincing volume, smoothness at 10/15/20 FPS, and how the different encoder/color modes compare.
