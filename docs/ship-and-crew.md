# The Ship, Its Crew, and Its Control Stations

## Permanent beloved ship (agreed)

The player's ship is a durable place and a central character in the game. It accumulates wear, upgrades, quirks, repairs, and a history. The physical arrangement is not swapped out when someone clicks an upgrade.

For a future room-scale configuration, **physical display and input locations remain stable**. Software can unlock new functionality at the existing station without relocating a monitor or requiring new hardware.

Represent separately:

1. **Ship specification** — immutable or carefully versioned compartment floorplan, physical station/window mounts, placements, and local orientation.
2. **Equipment configuration** — installed equipment, upgrades, capabilities, reliability, diagnostic features, and performance.
3. **Ship runtime state** — hull condition, component health, fuel, mass, power, heat, cargo, thrust, alerts, faults, and crew commands.
4. **Station bindings** — which local or future remote client is presenting which ship window/interface/crew role.

Do not confuse an upgraded sensor array with a change to the sensor station's physical placement.

## Windows

Each window is a ship-local camera pose (offset, direction, orientation) with an outward field of view. A single physical object can cross multiple windows in a consistent way as either ship moves.

The terminal cockpit initially needs just one window; additional camera configurations will be valuable for testing even before multiple connected displays exist.

## Interfaces and roles (candidate station duties)

- **Navigation:** heading, route planning, destination choice, hazard detection/avoidance, instrument interpretation, sensors.
- **Engineering:** reactor, power distribution, cooling, faults, repair tasks, energy management.
- **Cargo/resource officer:** manifests, capacity, transfers, inventory, suspicious cargo, port loading/unloading.
- **Communications:** incoming messages, inspection requests, port contacts, distress traffic.
- **Weapons/defense:** systems armed/safe state, target tracking, shields, ammunition, procedures.
- **Life support:** air quality, environmental control, emergency recovery and isolation.

Roles are *areas of responsibility*, not an immediate requirement for a six-player game. A solo operator can access these stations sequentially in the terminal version.

## Reusable controls

Control UI should be built from reusable components rather than bespoke command menus everywhere: switches, buttons, gauges, indicator lights, status displays, dial/slider controls, alerts, and confirmation mechanisms.

Controls need focus, keyboard interaction, layout sizing, state-dependent glyph/art appearance, disabled and fault states, and clear links to validated simulation commands.

Minigames and procedural puzzles should correspond to in-world systems: restarting life support, rerouting coolant, cargo-handling procedures, and weapons arming. They should be designed to reward understanding rather than create constant busywork.

## System relationships (proposed)

- Greater cargo mass may affect acceleration, fuel cost, or handling.
- Reactor power is shared among propulsion, life support, sensors, and defense.
- Increased power may increase temperature or wear.
- Sensor damage and environmental interference change instrument readings.
- Impacts can generate audible events even when integrity remains unchanged.
- Repair actions and upgrades change equipment capability and health, not the ship's fixed window geometry.

## Outstanding gameplay decisions

Exact hull/floorplan, names and locations of stations, ship dimensions, initial equipment, limitations on cargo/crew, how much ship operating detail players manage, failure recovery paths, and concrete upgrade tree remain to be designed.

Start with a **single ship**, a **single cockpit view**, and **one useful navigation instrumentation panel**. Create a durable ship-specification abstraction only as complexity requires.
