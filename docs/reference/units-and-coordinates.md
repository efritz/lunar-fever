# Units and coordinates

**Kind:** reference

The one statement of each. Other documents and comments point here and do not restate them.

| What              | Is                                                                                                        |
| ----------------- | --------------------------------------------------------------------------------------------------------- |
| a position        | world units, `float32`. A unit is a pixel of the window at a zoom of one                                  |
| the axes          | the origin is the top left, x goes right and **y goes down**, in the world and in the window              |
| a tile            | 64 units (`constants.TileSize`), named by row and then column; a point is x and then y                    |
| an edge of a map  | the south or the east edge of a tile (`maps.EdgeRef`), which need not be on the map                       |
| time              | whole milliseconds, `int64`, in a name that ends in `Ms`                                                  |
| the step          | `constants.StepMs`, 8 ms, in the simulator and the tests only. The game has none ([engine.md](../explanation/engine.md)) |
| a speed           | units per millisecond. `constants.WalkSpeed` is 0.35: 350 units, about five tiles, a second               |
| a rate of change  | per second, where a comment says so (`LinearDamping`, `walkBlend`): the code divides by 1000              |
| an angle          | radians, `float32`. With y down, **a positive angle turns clockwise** on screen                           |
| an orientation    | zero faces up the screen. A body facing `d` has `atan2(d.Y, d.X) + π/2` (`walking.Facing`)                  |
| the size of a box | its middle and its half-extents (`NewBasicFixture`). An octagon is given by its apothem                   |
| a color           | `rendering.Color`, red, green, blue, and alpha from 0 to 1, written by position                           |
| pressure          | 1 in a sealed room, 0 outside                                                                             |
| health            | 100 at the start, dead at 0 or less                                                                       |
| an id             | counted up in the order things are made. Entities from 1; nodes of the mesh from 0; room 0 is the outside |

- **A window pixel and a world unit are the same length at a zoom of one**, so the size of
  the window (`constants.DisplayWidth` by `DisplayHeight`, 1024 by 576) is also how much of
  the world a camera shows. The window cannot be resized.
- Numbers of the world are `float32` throughout. `internal/common/math` has the functions
  of the standard `math` for it (`Sin32`, `Atan232`), so that code does not convert at
  every call.
- A vector is a value: `math.Vector` is passed and returned by value and none of its
  methods changes it. A `*math.Vector` means one that may be absent, such as a target.
- A sprite is drawn facing up, which is why an orientation of zero does. Art that faces
  another way is turned where it is drawn, not in the world.

