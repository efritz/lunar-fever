# Layering

**Kind:** reference

Which package may import which. The directory tree is the architecture: every Go package
under `assets`, `cmd`, and `internal` belongs to exactly one layer below, and a layer may
import only the layers its section names.

The reason for most of it is one property: **the world runs without a window.** The headless
simulator (`cmd/simulate`) builds the same update loop as the game, without cgo, and the
tests of the world run it, and their output is how a change to npc movement is checked. One
import of a render package
from the world would take that away, and the build would keep working until someone ran the
simulator.

## How it is enforced

- Each layer names a depguard rule in `.golangci.yml`. `./scripts/lint.sh` fails on an
  import the rule does not allow, and the message says which layer was crossed.
- `./scripts/harness-lint.sh --check layering` fails when this document, the tree, and the
  rules disagree: a package in no layer, a rule that does not cover a package of its layer,
  a rule no layer names. It reads the `**Packages:**` and `**Rule:**` lines below, so keep
  their form.
- The same check fails when one entry of a rule's `allow` or `deny` list is a prefix of
  another. depguard tests an import against a single entry of a list, the nearest that
  sorts before it, so a list holding both `maps` and `maps/navmesh` does not match
  `maps/zebra` against `maps`. The layers of the game each have a directory to themselves
  (`internal/game/maps`, `internal/game/world`, `internal/game/client`), so a rule allows
  a layer by the one prefix that is its directory.

- A layer marked `**Headless:** yes` compiles without cgo. `./scripts/check.sh` vets every
  package of those layers, test files included, with `CGO_ENABLED=0`, and links
  `cmd/simulate` the same way. Vet is what reaches the tests: they are compiled without
  cgo there, and run once, by `go test` with cgo on.
- A `**Deterministic:**` line names the packages of a layer that the
  `simulation_determinism` linter covers (`yes` for all of them). The linter reads these
  lines and the `**Packages:**` lines when it runs, from the nearest `docs/reference/layering.md`
  above the package it is looking at, so a package marked here is covered with no change to
  `dev/linters` and no rebuild of `./custom-gcl`. It reports a finding on every package
  it analyzes, and does not pass quietly, when it cannot find or read the document or finds
  no deterministic package (golangci-lint drops an error returned by an analyzer, so a
  finding is the only way to be loud).
  `./scripts/lint.sh` keeps a separate golangci-lint cache for each version of those lines,
  so findings cached before an edit are not served after it.

Adding a package means adding it to a `**Packages:**` line and, if the layer's rule lists
directories, to the `files` of the rule. If its layer is deterministic and does not say
`yes`, it also goes on the `**Deterministic:**` line. The checks say which is missing.

```
cmd ──▶ game ──▶ world ──▶ maps ──▶ common
 │        │         │
 │        │         └────▶ engine core ──▶ common
 │        └──▶ engine window ──▶ engine core
 └──▶ assets

cmd, game, world, maps ──▶ constants
game ──▶ updates
```

An arrow goes to the nearest layers only. What a layer may import is everything its section
below names, and the upper layers use that: the game and `cmd` import the engine core,
`maps`, and `common` directly, and the world and the engine's window import `common`.

## The layers

### constants

The fixed facts of the game that more than one package reads: the size of the window, the
step of the simulator, the sizes of tiles and bodies, shared speeds, and the names entities
are found by. A value is here so that it is defined once; a value that only one package
reads stays beside the code it tunes. Imports nothing. The game's layers (`maps`, `world`,
the game, `cmd`) may import it. The engine may not: what it needs of these, such as the size
of the window, it is handed.

**Packages:** `internal/constants`.
**Rule:** `constants-import-nothing`
**Headless:** yes
**Deterministic:** yes

### common

Helpers that know nothing of the game: vectors and matrices, geometry over points and
paths, a few containers. May import only itself.

**Packages:** `internal/common/datastructures`, `internal/common/math`, `internal/common/math/mathtest`.
**Rule:** `common-is-pure`
**Headless:** yes
**Deterministic:** yes

### assets

The game's embedded textures and fonts. Imports nothing. `cmd/lunar-fever` hands the engine
an `assets.Source` to load them from; the engine does not import this package.

**Packages:** `assets`.
**Rule:** none. It is one file with an embed directive.

### updates

What the program says to the release server ([releases.md](../explanation/releases.md)): the check for
a newer release, the exchange of the running binary for it, and the feedback a player
sends. It knows the release server and the names of its files, and nothing of the game,
the engine, or a window: it imports nothing of this module. The menus (`client/menu`)
are what use it: the main menu asks it for an update, and the feedback box sends through it.

**Packages:** `internal/updates`.
**Rule:** `updates-import-nothing`
**Headless:** yes

### engine core

The parts of the engine that need no window: entities, components, and systems (`ecs`),
events, physics, the game loop (`loop`), telemetry, and profiling, and what a game asks
for a sound with (`audio`): the names, the placing of a sound between the speakers, the
loading and decoding of a file, and the player that mixes them, but no device. May import `common` and itself. No cgo.

**Packages:** `internal/engine/core/audio`, `internal/engine/core/ecs/component`, `internal/engine/core/ecs/entity`, `internal/engine/core/ecs/entity/group`, `internal/engine/core/ecs/entity/tag`, `internal/engine/core/ecs/system`, `internal/engine/core/event`, `internal/engine/core/loop`, `internal/engine/core/physics`, `internal/engine/core/profiling`, `internal/engine/core/telemetry`.
**Rule:** `engine-core-is-headless`
**Headless:** yes
**Deterministic:** `internal/engine/core/ecs/component`, `internal/engine/core/ecs/entity`, `internal/engine/core/ecs/entity/group`, `internal/engine/core/ecs/entity/tag`, `internal/engine/core/ecs/system`, `internal/engine/core/event`, `internal/engine/core/physics`. The game loop, telemetry, and profiling read the clock, and the mixer is read by the
thread of a sound device, so `audio` is not run inside an update.

### engine window

The window, input, drawing, the camera, the stack of views, and the sound device
(`window/audio`, the `Context` a game plays through, which feeds the engine core's mixed
sounds to the operating system). May import `common`,
and any of the engine. It knows nothing of the game: a second game could be built on it.
The title and size of the window, the font, and where the art is
are given to `window.Run` in a `window.Config`, and the sprite shaders are its own.

**Packages:** `internal/engine/window`, `internal/engine/window/audio`, `internal/engine/window/camera`, `internal/engine/window/input`, `internal/engine/window/rendering`, `internal/engine/window/rendering/gltest`, `internal/engine/window/view`.
**Rule:** `engine-window-is-not-the-game`

### maps

The tile map, the edits made to it, encoding and decoding it, and the navigation mesh
(`maps/navmesh`): building it from a tile map, and what can be asked of it without knowing
what walks on it (the way from one point to another, the closest point, which stretches
are too narrow to pass in). `maps/rooms` divides the floor into the rooms that walls and
doors close off. May import `common`, `constants`, and itself. The editor's commands
(`maps/edits`) are here and the editor is not: a command is a snapshot around a `TileMap`
method and needs no window. A map is read from and written to an `io.Reader` and
`io.Writer`: nothing here opens a file, and which file holds the saved map is the game's to
know (`client/savedmap`).

Where a tile or an edge of the map is in the world, and which tile a point is in, is
`maps/tile.go` (`TileAt`, `TileOrigin`, `TileCenter`, `TilesIn`, `EdgeRef`, `EdgeOnSide`).
Nothing else divides by the size of a tile to find one, or works out which tile an edge
belongs to: the rounding at the top and left of the map is decided there once.

**Packages:** `internal/game/maps`, `internal/game/maps/edits`, `internal/game/maps/navmesh`, `internal/game/maps/navmesh/navmeshtest`, `internal/game/maps/rooms`.
**Rule:** `maps-are-headless`
**Headless:** yes
**Deterministic:** yes

### world

Entities, components, and the systems that move bodies. May import `common`, `constants`,
the engine core, `maps`, and itself. It knows nothing of the window, the keyboard, or drawing.

`world` itself is the `World` and what is true of any base: its rooms and their air, breaches,
the bodies of the map, health, doors, and what a scientist can work at.

A concern that needs nothing of the `World` is a package beneath it that does not import
`world`:

- `world/walking` is how a body is walked: steered, braked, and turned to face its way.
- `world/air` is the air of the base: the pressure of each room and the bursts through
  holes. The `World` embeds an `air.Air`, and the decompression system, which needs the
  bodies of the world, stays in `world`.

- `world/crew` is who the people of a level are: the pools of first names, surnames, and colors
  of hair, and `Draw`, which makes the crew of a seed with a source of its own. It imports nothing
  of the world; the `World` holds what it draws as the identity of a scientist.

- `world/motes` is the specks in the air, dust and poison: how they come, are carried by the
  air, and are held by walls. It asks the air through an `Atmosphere` of functions and holds
  no entity. The `World` holds one, in `World.Motes`, and its motes system steps it.

A concern goes there only when its logic can be written against the tile map, the rooms,
or a body. Health, doors, interaction, and the making of entities are functions of the
whole `World` and systems that embed it, and stay in `world`
([world.md](../explanation/world.md#decisions)).

The rest imports `world` and is not imported by it:

- `world/npc` is the npcs: the pathfinding component and the system that walks them.
- `world/level` is somewhere to play: a map, who starts where on it, and the default one.
- `world/scene` runs the scenes of a world (`world.Scene`): it starts each when its trigger
  comes, casts it, and gives its steps to the world as npc orders, so it imports `world/npc`.
- `world/systems` adds the systems of the world to an update manager in the order they run.
  It is the one place that knows all of them, so the game and the simulator run the same ones.
  `systems.NewWorld` is a world over a map with its walls and all of them, initialized.
- `world/playstats` counts what a game is like as play stats: a `Counter` hears the world's
  topics and `Take` returns a `Sample` of the world's state with the counts since the last one.
  It reads the world and changes nothing of it, so the simulator samples what the game would.
- `world/worldtest` is that world for tests, with an npc to put in it and the loop that
  steps it. The tests of `world/systems`, and those of `world` in package `world_test`, run
  every system together on it. It imports `world/npc` and `world/systems`, so a test in
  the package of either cannot use it.

Nothing enforces the direction among these but the compiler, which refuses a cycle.

`world/simulation` is the headless simulator: it runs the world's systems over scripted
scenarios and measures what the npcs did. It uses only what `world` exports, and `world`
does not import it. `simulation/report` presents what was measured, as pictures written to
PNG files and as the lines of text that two runs are compared by; the simulator does not
import it. `cmd/simulate` is the command line of both.

`world/simulation/scale` builds a base of any number of rooms and a crowd of any number of npcs
on it, and steps them, so that the cost of the update can be measured as both grow. It is
built on `world/systems` and `world/npc` as the simulator is, reads no clock, and is not
imported by them. `cmd/scale` times it and prints the report.

**Packages:** `internal/game/world`, `internal/game/world/air`, `internal/game/world/crew`, `internal/game/world/level`, `internal/game/world/motes`, `internal/game/world/npc`, `internal/game/world/playstats`, `internal/game/world/scene`, `internal/game/world/simulation`, `internal/game/world/simulation/report`, `internal/game/world/simulation/scale`, `internal/game/world/systems`, `internal/game/world/tuning`, `internal/game/world/walking`, `internal/game/world/worldtest`.
**Rule:** `world-is-headless`
**Headless:** yes
**Deterministic:** yes

### game

The running game, in `internal/game/client`: the gameplay view, the systems that read input,
the render systems, the menus, the map editor, and drawing a map. May import anything below
it.

`client` itself is the `GameContext` that every system of the game embeds, the camera
director, and the state of the radial menu. The systems import it and are not imported by
it:

- `client/controls` turns the keyboard and mouse into what the player does.
- `client/render` draws what is always drawn: the ground, scientists, the rover, doors.
- `client/debug` is the debug overlay, and the keys that only work while it is up.
- `client/screenshot` plays the game by script and saves what it draws as images: the steps
  of a script, the views that do them, and the screens it begins at. `cmd/screenshot` runs it.
- `client/effects` changes the picture of the world as a picture: the pass that draws the
  world over the window moved by what the effects drew into the distortion buffer, and the
  effects, such as the wind and the ring that goes out from a breach.
- `client/sound` is what the game sounds like: it hears what the world announces and asks
  the player of the engine for a sound ([audio.md](../explanation/audio.md)).
- `client/gameplay` is the view of a game. It is the one place that knows every system of
  the game, and adds them to the update and render managers in the order they run.
- `client/savedmap` reads and writes `map.dat`, the map the editor saves and the game
  plays. It is the one place that touches that file, and that says what a file that cannot
  be read means.
- `client/playstats` sends play stats while they are on: the session of a run, the system
  that takes a game's samples, and the sender that posts them off the game's thread.
- `client/settings` reads and writes `settings.json`, the choices of the menus that outlive the
  run. It is the one place that touches that file, and that says what a file that cannot be
  read means: every default.
- `client/clienttest` builds a game context without a window for the tests of the others.
- `client/sprites` is what the game draws, found once in the atlas: the one place that knows a
  sprite's name and which frames make an animation.
- `client/maprender` draws a tile map, `client/editor` is the map editor, and `client/menu`
  the menus and the screens the game moves between. The check for a newer release that the
  main menu offers is not of the game: it is the `updates` layer.

**Packages:** `internal/game/client`, `internal/game/client/clienttest`, `internal/game/client/controls`, `internal/game/client/debug`, `internal/game/client/editor`, `internal/game/client/effects`, `internal/game/client/gameplay`, `internal/game/client/maprender`, `internal/game/client/menu`, `internal/game/client/playstats`, `internal/game/client/render`, `internal/game/client/savedmap`, `internal/game/client/screenshot`, `internal/game/client/settings`, `internal/game/client/sound`, `internal/game/client/sprites`.
**Rule:** none. It is the top of `internal`, and nothing below it may import it, which the rules of the other layers hold.

### cmd

The programs. `cmd/lunar-fever` is the game, `cmd/screenshot` plays it by script and saves
screenshots, `cmd/simulate` is the headless simulator and
`cmd/scale` measures it at scale, and both must build with `CGO_ENABLED=0`, and `cmd/relsign` makes the keys that sign a release and signs and verifies a manifest, and `cmd/server` serves release files and imports nothing
from `internal`.

**Packages:** `cmd/lunar-fever`, `cmd/relsign`, `cmd/scale`, `cmd/screenshot`, `cmd/server`, `cmd/simulate`.
**Rule:** none. Go does not let a main package be imported, and `go build` of `cmd/simulate` and of `cmd/scale` without cgo is what holds them to the headless layers. `./scripts/check.sh` links all six; `cmd/server` is deployed.

## Where new code goes

- It moves a body or changes what is on the map: `world`. It decides what an npc does:
  `world/npc`. Take what it needs from the `World`, never from a `GameContext`.
- It reads the keyboard or mouse and turns that into something the world does: a system in
  `client/controls` that calls into `world`.
- It draws: a render system in `client/render`, in `client/debug` if it is part of the
  overlay, or `client/maprender` for the map.
- It is geometry over tiles or the mesh and knows nothing of entities: `maps`, or
  `maps/navmesh` if it is about the mesh. Geometry that knows nothing of maps either
  (segments, triangles, angles, paths) is `internal/common/math`.
- It would make sense in another game: the engine, core if it needs no window.
- It is a number or a name that two packages have to agree on: `internal/constants`.

## Determinism

The world does the same thing on every run with the same input. The fixed scenarios, the
before-and-after comparison of `cmd/simulate` output, and profiles that can be compared all
rest on it. Three things break it in the packages marked `**Deterministic:**` above, which are
`constants`, `common`, `maps`, `world`, and the parts of the engine core that run inside an
update:

- **The wall clock.** Simulation time is the `elapsedMs` handed to `Process`.
- **The shared random source.** Take a `*rand.Rand` made from a seed.
- **Map iteration order.** Range over sorted keys or keep a slice. Entities are numbered in
  the order they are created, so creating them in map order gives them different ids on
  every run.

The `simulation_determinism` linter (`dev/linters`) reports the plain forms of each:
`time.Now`, `time.Since`, and `time.Until`, the package functions of `math/rand`, and a
`range` over a value that is a map. It does not see a timer, a goroutine, or a map ranged
through an iterator such as `maps.Keys`, and it does not read test files. The rule is the
three lines above and not only what the linter catches.

Two more things follow from the same property and no tool holds them:

- **The world is updated from one goroutine.** Nothing in it locks, and nothing in it may
  start a goroutine whose result an update waits for.
- **The same input means the same `elapsedMs` on every update.** The simulator and the
  tests always hand the systems `constants.StepMs`. The game hands them the time that
  passed, so a game is not a repeatable run and nothing compares one with another.

## State

State that belongs to one game lives on the `World` or the `GameContext`, and state that
belongs to one system lives on the system. The reason is that a process holds many worlds:
the tests and the simulator build one after another, and a package variable would be shared
by all of them. The `package_state` linter reports a package variable under `internal/game`
that its own package writes to outside of tests. Tables that are built in their declaration
and only read are fine.
