# Star King — Design Documents

> Status: living design record, first prototype released 2026-12-04. See the [active roadmap](roadmap.md) for what is next.

**Star King** is an immersive fantasy spaceship simulator and trading game. The player experiences a persistent ship from within: through physical **Windows** onto the universe and interactive **Interfaces** that operate its systems. The first client is a retro-styled Go terminal application over Debian/SSH/PuTTY; the architecture should preserve a path to multiple monitors, independent crew stations, networked computers, and possibly a Godot presentation.

## Document map

- **[Active development roadmap](roadmap.md)** — prioritized playable releases, exit criteria, known starfield issue, next task.
- **[Development workflow](development-workflow.md)** — GitHub branches/PRs, CI, agentic coding, manual Debian/PuTTY deployment, security boundaries.
- **[Coding-agent instructions](../AGENTS.md)** — repository conventions for scoped changes and verification.

- [Run the Cockpit Laboratory](running.md) — Debian/PuTTY requirements, controls, flags, and known limitations.
- [Game design](game-design.md) — identity, player experience, commerce, objectives, danger, and progression.
- [Architecture](architecture.md) — simulation boundaries, commands, snapshots, clients, and deployment.
- [Terminal and rendering](terminal-and-rendering.md) — TUI components, 3D projection, glyph modes, color, and SSH performance.
- [World and simulation](world-and-simulation.md) — coordinate systems, generation, clocks, orbital positions, and hazards.
- [Ship and crew](ship-and-crew.md) — fixed geometry, upgradeable systems, stations, and interactions.
- [Audio and events](audio-and-events.md) — meaningful ship noises, ambient sounds, spatial sources, and sound-event integration.
- [Earlier milestone checklist and open questions](milestones.md) — first-prototype design notes and unresolved decisions (see active roadmap for ordering).

## Decision vocabulary

- **Agreed** — established in discussion; treat as the default until deliberately revised.
- **Proposed** — a direction to test, not yet committed.
- **Deferred** — expressly out of scope for the initial prototype.

## Established pillars

1. **Agreed:** The player is *on board* a spaceship. The normal experience is not a third-person spectator camera.
2. **Agreed:** One beloved ship has a durable physical layout; upgrades improve installed capabilities, not the physical positions of real-life TVs or keyboards.
3. **Agreed:** Windows and Interfaces are distinct presentation categories bound to one underlying simulation.
4. **Agreed:** Navigation/gameplay space is 2D, while visual objects and window views may be genuinely 3D.
5. **Agreed:** Terminal software must support truecolor and swappable rendering styles, including ASCII, blocks/half-blocks, and braille where supported.
6. **Agreed:** A portable Go-based core, with simulation independent from terminal rendering and sound output.
7. **Agreed:** Simulation ticks and presentation frame rates are independent; variable subsystem rates are desirable.
8. **Agreed:** First build the cockpit/rendering laboratory, then implement the trading campaign.

These documents intentionally **do not modify the repository root README.md**.
