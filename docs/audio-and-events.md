# Events, Spatial Audio, and Ship Atmosphere

## Desired experience (agreed)

Star King is not permanently loud. The ship is a location with a rich acoustic atmosphere: engines, cooling, mechanical clicks, cargo movement, sudden impacts, unexpected pings, intermittent communications, and possibly a life form moving in the wall cavities.

Sounds are not always alarms, damage indicators, or scripted objectives. A high metallic ping may have no mechanical consequence; the player may still decide to investigate. Ambiguity is part of the atmosphere.

Examples:
- Faint pallet-jack rumble and forklift beeps while cargo is moved at a port.
- Quiet metallic contraction/expansion sounds during otherwise routine flight.
- Hollow impacts when drifting debris contacts the hull; impact intensity and location affect sound.
- A skittering source moving through spaces behind walls, potentially an alien stowaway.
- Mechanical vibration, propulsion tone, and ventilation noise tied to actual systems.
- Alarm conditions communicated visually and sonically without conflating every noise with a fault.

## Event-driven architecture

Simulation produces **structured events**, never direct calls to `PlaySound()`.

Example conceptual shape (not a fixed Go API):

```go
type WorldEvent struct {
    Kind       EventKind
    SimTime    float64
    SourceID   uint64
    LocalPos   Vec3
    Intensity  float64
    Material   MaterialType
}
```

Actual event types may be more strongly typed; choose the smallest useful schema when implementing. Events can independently feed console notifications, local monitoring, sound scenes, logs, gameplay procedures, and future multiplayer replication. Different consumers may interpret the same event differently.

## Spatial model

Define ship-local positions for compartments and sources. A future speaker layout maps *real hardware positions* onto this physical ship geometry. Audio playback can then express where the source is relative to the crew, accounting for distance and the ship's structure.

This is not required for Milestone 0: for now an event with an optional physical origin is sufficient.

Do not assume literal sound travels through open space. Impacts, machinery, and hull vibration can be conveyed as sound transmitted through the structure/interior, consistent with the fictional setting.

## Deployment and audio backend

The initial application will run on Debian over SSH and display through PuTTY. Terminal output does not provide a general-purpose audio stream. The user has experience with a network/port-based audio server and will arrange transport/playback when sound implementation begins.

Keep the core sound system independent of output device and library. A Go mixer/synth/playback backend can be chosen later. Sound assets and procedural synthesis are both possible; preserve the ability to provide user-created material.

## Deferred decisions

Specific Go audio library, output transport, buffer sizes, spatialization algorithm, physical compartment occlusion, procedural synthesis API, audio mixing priorities, localization to actual speakers, and sound-file format are **not yet finalized**.
