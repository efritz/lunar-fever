# Lunar Fever

A top-down game in which you are a virus in a base on the moon, in the spirit of *The Thing*:
you infect the scientists one by one, and they grow wary of you. It is written in Go on OpenGL
and GLFW. The base is one drawn by hand today; a generated one is planned. Download it from
[lunarfever.com](https://www.lunarfever.com), or run it from a checkout:

```
./scripts/run.sh
```

Enjoy :woozy-face:!

## Playing

| Key               | Does                                                                 |
| ----------------- | -------------------------------------------------------------------- |
| `w` `a` `s` `d`   | walk, faster with left shift; the scientist faces the mouse          |
| hold `e`          | open the menu of what can be done with the thing in reach            |
| `e` at the rover  | get into it, and `w` `a` `s` `d` then drive it; `e` again to get out |
| `q`               | set down the charge picked up last, ahead of the scientist           |
| left click        | send the others to that point                                        |
| arrows, the wheel | move and zoom the camera                                             |
| space             | bring the camera back to the scientist                               |
| tab, escape       | the objective while held, and the pause menu                         |
| `p`               | the debug overlay; there, `x` breaches the wall or door at the mouse |
| backtick          | the debug console: `on pressure`, `off pressure`, `list`, `help`     |
| `b`               | hurt the scientist, to try out a wound without finding a hazard      |

The tile editor is on the main menu. The map it saves is `map.dat` in the directory the game
is run from, and the game plays it in place of the built-in base.
`LUNAR_FEVER_MAP=default ./scripts/run.sh` plays the built-in one anyway.

## Working on it

Building needs Go and a C compiler, since GLFW is linked with cgo.

- `./scripts/check.sh` is everything a change has to pass, and what CI runs: the documents
  and configuration agree, everything builds, the world builds without a window, lint, and
  tests. `--short` leaves out the slow simulator scenarios.
- `./scripts/go.sh run ./cmd/simulate` runs the same world without a window, which is how a change to how
  the npcs move is measured and compared.
- [AGENTS.md](./AGENTS.md) holds the rules every change follows, and [docs](./docs/README.md)
  the rest: how the code is layered, the engine, the world, navigation, rooms, the client,
  the editor, profiling, releases, and the conventions of the code and its tests, with the
  units and coordinates everything is written in.

## Releasing

Pushing a tag that begins with `v` builds the game for macOS (Apple Silicon) and Windows and
publishes it to lunarfever.com, where the download page links it and running games offer it
as an update. [docs/explanation/releases.md](./docs/explanation/releases.md) has the details.
