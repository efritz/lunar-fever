# Shared constants

**Kind:** reference

What `internal/constants` defines. A number or name that two packages share is defined there
once and nowhere else; a value that only one package reads stays beside the code it tunes
([conventions](./conventions.md)). The package imports nothing and anything may import it.
Units are in [units and coordinates](./units-and-coordinates.md). The comments on the
constants in `internal/constants/constants.go` are the authority for what each means.

| Constant              | Value                | Is                                                                                       |
| --------------------- | -------------------- | ---------------------------------------------------------------------------------------- |
| `WindowTitle`         | `"Lunar Fever"`      | the title of the window                                                                  |
| `DisplayWidth`        | 1024                 | the width of the window in pixels, and of what a camera shows at a zoom of one           |
| `DisplayHeight`       | 576                  | the height of the same                                                                   |
| `StepMs`              | 8                    | the step, in milliseconds, of the simulator and the tests; the windowed game has none    |
| `TileSize`            | 64                   | the width and height of a tile in world units                                            |
| `AgentApothem`        | 24                   | from the center of a scientist's octagonal collider to the middle of each side           |
| `AgentRadius`         | 26                   | the furthest the collider reaches from its center, rounded up to the mesh's grid         |
| `WallHalfThickness`   | 2                    | half the thickness of the body of a wall or door                                         |
| `WallInset`           | 1                    | how far the middle of a wall's body sits inside the tile that owns it                    |
| `WalkSpeed`           | 0.35                 | units per millisecond a walking body is steered toward, and the fastest an npc goes      |
| `RestingSpeed`        | 0.02                 | the speed below which a body has come to rest                                            |
| `WalkableTolerance`   | 0.5                  | how far outside the navigation mesh a point may be and still count as on it              |

## Names entities are found by

| Constant               | Value            | Is                                                                      |
| ---------------------- | ---------------- | ----------------------------------------------------------------------- |
| `TagPlayer`            | `"player"`       | the tag of the player                                                   |
| `KindScientist`        | `"scientist"`    | a kind: the group of its entities and the name of their bodies          |
| `KindWall`             | `"wall"`         | likewise                                                                |
| `KindDoor`             | `"door"`         | likewise                                                                |
| `KindBench`            | `"bench"`        | likewise                                                                |
| `KindObject`           | `"object"`       | likewise                                                                |
| `KindBoundary`         | `"boundary"`     | likewise                                                                |
| `GroupNpc`             | `"npc"`          | the scientists that walk by themselves                                  |
| `GroupRover`           | `"rover"`        | the rovers                                                              |
| `BodyFallenScientist`  | `"scientist-dead"` | the name of the body of a scientist that has fallen, which has no group |
| `BodyRover`            | `"rover"`        | the name of the body of a rover, which is in a group of its own name   |
