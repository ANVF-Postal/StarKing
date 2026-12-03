# Terminal, TUI, and 3D Rendering

## Two rendering disciplines (agreed)

**Windows:** non-interactive outward-looking 3D viewpoints, anchored to a physical pose on the ship. They may show almost nothing for long periods; clouds, nearby hulls, debris, stars, and planets animate when there is a reason to do so.

**Interfaces:** composable, reactive, keyboard-operable controls and instruments (buttons, toggles, gauges, dials, displays, warning lights, forms, ASCII-art switches, puzzle widgets). Ship systems may add features or change state without requiring new physical stations.

One cockpit screen can mix the two. A future remote station can present either or both.

## Software rendering pipeline (proposed)

```text
scene geometry (world-space meshes, object transforms, materials)
 -> ship-mounted camera transform and perspective projection
 -> clipped primitives, visibility/depth test, simple shading
 -> low-resolution RGB framebuffer
 -> selectable cell encoder (ASCII / blocks / braille / future)
 -> styled terminal cell buffer and compositor
 -> differential ANSI output
```

3D geometry is *real*: primitive solids and eventually low-poly meshes have volume, surfaces and orientation. Start with a low-poly asteroid and simple vessel. Collision geometry may initially be a simplified separate 2D representation and must not be conflated with visual triangles.

Use a depth buffer for correct occlusion and relative coordinates for rendering to avoid large-world floating-point precision loss.

## Output modes (agreed in principle, quality to evaluate)

| Mode | Strategy | Notes |
| --- | --- | --- |
| ASCII shading | Map intensity/shape to a small ASCII ramp | Maximum compatibility, classic retro appearance |
| Unicode shaded/block | Use ░▒▓█ and related characters | Good low-res silhouettes |
| Half block | Use ▀/▄ and independent foreground/background RGB | ~2 vertical color samples per cell |
| Braille | Approximate up to a 2×4 dot mask per terminal cell | More geometric resolution, fewer independent colors within glyph |
| Future glyph matching | Choose glyph based on spatial pattern within cell, not brightness only | Inspired by Chafa; benchmark image quality and CPU cost |

Keep the **3D scene renderer independent** of the terminal cell encoders. A scene should be drawable with any encoder at a suitable sampling resolution.

[Chafa](https://github.com/hpjansson/chafa) is an **inspiration and comparison target**, not a required C/CGO runtime dependency. We can compare offline reference frames converted with Chafa against our encoder. Do not copy its LGPL implementation without licensing review.

## TUI component design (agreed goal)

- Composable and reusable widgets with stable layout, focus, keyboard bindings, and optional mouse hit areas.
- Explicit states: normal, focused, pressed/engaged, disabled/locked, damaged, alarmed.
- Text and ASCII/Unicode art may make controls look physically tangible. Interactions should be routed into ship commands.
- Layout adapts to terminal dimensions; oversized controls should not break all output on resize.
- Establish a cohesive IBM/DOS-inspired theme with truecolor and fallback palettes.
- Font design target: **PX-Plus IBM 12y**. Test character widths and shapes instead of assuming Unicode glyph rendering is uniform.

## SSH / PuTTY performance (agreed priority)

- Maintain front/back terminal buffers and transmit **only changed cells or runs**.
- Keep window refresh policy separate from instruments. A rapidly changing view may target 15–20 FPS initially; mostly static indicators can redraw only on change. Simulation continues independently.
- Allow user-controlled frame caps, quality/resolution, Unicode mode, color depth, and lower-refresh/power-saving modes.
- Batch ANSI control codes, minimize cursor moves and repeated SGR sequences, and measure **bytes transmitted per frame**, CPU time, actual displayed FPS, and input latency.
- Avoid full redraws for minor status changes; however, benchmark whether small diffs or large contiguous runs are cheaper for each case.

### Color compression / indexed palettes — experiment, not established design

The goal is to reduce terminal-output bandwidth for complex truecolor windows, especially over SSH.

- Standard ANSI **indexed color mode** can address a 256-color palette (0–255). Indexed sequences can often be shorter than emitting repeated 24-bit RGB color values.
- **Quantize** a truecolor framebuffer to a chosen restricted set of colors (e.g. 16, 64, 128, or 256 from the established terminal palette). Compare fixed, perceptual, and scene-adaptive quantization; also compare temporal stability and color banding.
- A custom palette whose entries are declared once and referenced later is conceptually appealing. However, **reprogramming terminal palette entries** (for example via OSC 4) is emulator-dependent, may alter unrelated UI colors, and cannot be assumed secure or portable. Test with actual PuTTY before adopting.
- 512/1024 colors **cannot be addressed by standard 256-color ANSI indices alone**. Arbitrary palette sizes would require a different protocol or an application-level scheme with compatible terminal support.
- Indexes do **not** go down an SSH stream as a naked one-byte number: terminal control sequences and style changes have overhead. SSH transport compression may already reduce redundancy. Profile real payloads.
- Dithering helps reduce banding but can increase cell churn/flicker; prefer temporal stability over visually noisy animation.

Default to reliable ANSI truecolor output for capable terminals, with 256-color/indexed mode as an **explicit optimization/compatibility option** once benchmarked.

## Terminal compatibility laboratory (first milestone)

Probe/report: terminal dimensions, Unicode and cell-width behavior, box drawing, braille, block/half-block appearance, truecolor gradients, 256-color palettes, resize, keyboard focus, and actual PuTTY refresh throughput. A fallback should remain attractive even with restricted capabilities.

## Out of scope for the initial renderer

GPU acceleration, Sixel/Kitty graphics requirements, animated high-poly cinematic scenes, fully textured mesh assets, and advanced collision on 3D visual triangles.
