package debug

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/game/world"
)

// bayReach is how near the mouse has to be to the middle of a rover door for the command to name
// it: five tiles, as the doorway is as wide.
const bayReach = 5 * pickDistance

// runBay asks the rover door nearest the mouse to open or to shut, as its switch does, and says
// what state it is in. With nothing after it, it only says the state.
func runBay(c *commandContext, args []string) string {
	if len(args) > 1 || (len(args) == 1 && args[0] != "open" && args[0] != "close") {
		return "bay takes nothing, open, or close"
	}

	door, ok := c.World.RoverDoorNear(c.Mouse, bayReach)
	if !ok {
		return "no rover door near the mouse"
	}

	if len(args) == 1 {
		if !world.SetDoorHeld(c.World, door.Doors[0], args[0] == "open") {
			return fmt.Sprintf("the rover door cannot do that: it is %s, and locked or destroyed ones do not open", door.State)
		}
	}

	return fmt.Sprintf("rover door at row %d column %d: %s", door.Doors[0].Row, door.Doors[0].Col, door.State)
}
