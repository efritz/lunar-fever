package debug

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// The commands of this file set the running game up for a try. Each calls a function of the
// world (setup.go, infected.go, possession.go), and names a thing by the mouse.

// nearestScientist returns the scientist whose middle is nearest the mouse, within
// pickDistance.
func nearestScientist(c *commandContext) (entity.Entity, bool) {
	var (
		best  = pickDistance
		found entity.Entity
		ok    bool
	)

	for _, scientist := range c.World.ScientistCollection.Entities() {
		physics, has := c.World.PhysicsComponentManager.GetComponent(scientist)
		if !has {
			continue
		}

		if distance := physics.Body.Position.Sub(c.Mouse).Len(); distance < best {
			best, found, ok = distance, scientist, true
		}
	}

	return found, ok
}

func runInfect(c *commandContext, _ []string) string {
	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	if !world.Infect(c.World, scientist) {
		return "that scientist cannot be infected: it has fallen or is infected already"
	}

	return "infected"
}

func runControl(c *commandContext, _ []string) string {
	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	if !c.World.Control(scientist) {
		return "cannot take control of that scientist: it must be infected, not fallen, and not the body you hold"
	}

	return "you hold that body now"
}

func runGive(c *commandContext, args []string) string {
	if len(args) != 1 {
		return "give takes a kind: " + objectKindNames()
	}

	kind, ok := world.ObjectKindNamed(args[0])
	if !ok {
		return fmt.Sprintf("no kind of object is called %q: %s", args[0], objectKindNames())
	}

	if kind.Size() != world.SizeSmall {
		return "a " + strings.ToLower(kind.Name()) + " is too big for a body to carry"
	}

	if !c.World.Give(kind) {
		return "the body you hold has no room for it"
	}

	return "gave " + strings.ToLower(kind.Name())
}

// objectKindNames lists the kinds of object that give takes.
func objectKindNames() string {
	var names []string
	for _, kind := range world.ObjectKinds() {
		names = append(names, strings.ToLower(kind.Name()))
	}

	return strings.Join(names, ", ")
}

// runStock puts a new object of a kind in the receiving locker nearest the mouse, within
// pickDistance, as if it had been handed in: in the first empty slot, or in the slot that is
// named, counted from 1.
func runStock(c *commandContext, args []string) string {
	if len(args) < 1 || len(args) > 2 {
		return "stock takes a kind, and a slot if you want one: " + objectKindNames()
	}

	kind, ok := world.ObjectKindNamed(args[0])
	if !ok {
		return fmt.Sprintf("no kind of object is called %q: %s", args[0], objectKindNames())
	}

	if kind.Size() != world.SizeSmall {
		return "a " + strings.ToLower(kind.Name()) + " is too big for a locker"
	}

	slot := 0
	if len(args) == 2 {
		var err error
		if slot, err = strconv.Atoi(args[1]); err != nil || slot < 1 {
			return fmt.Sprintf("a slot is a number from 1, and not %q", args[1])
		}
	}

	var (
		best  = pickDistance
		found *world.Locker
	)

	lockers := c.World.Lockers()
	for i, locker := range lockers {
		if distance := locker.Position.Sub(c.Mouse).Len(); distance < best {
			best, found = distance, &lockers[i]
		}
	}

	if found == nil {
		return "no receiving locker near the mouse"
	}

	if slot == 0 {
		if !c.World.Stock(found.Tile, kind) {
			return "that locker is full"
		}

		return "stocked " + strings.ToLower(kind.Name())
	}

	if !c.World.StockAt(found.Tile, kind, slot-1) {
		return fmt.Sprintf("slot %d of that locker is filled, or is not one of its slots", slot)
	}

	return fmt.Sprintf("stocked %s in slot %d", strings.ToLower(kind.Name()), slot)
}

func runEmpty(c *commandContext, _ []string) string {
	return setPressure(c, 0, "emptied")
}

func runFill(c *commandContext, _ []string) string {
	return setPressure(c, 1, "filled")
}

func setPressure(c *commandContext, pressure float32, done string) string {
	if !c.World.SetRoomPressure(c.Mouse, pressure) {
		return "no room at the mouse"
	}

	return fmt.Sprintf("%s room %d", done, c.World.Rooms.AtPoint(c.Mouse))
}

func runNpc(c *commandContext, args []string) string {
	infected := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "infected":
		infected = true
	default:
		return "npc takes nothing, or infected"
	}

	if c.World.Rooms.AtPoint(c.Mouse) == rooms.Outside {
		return "no room at the mouse to stand an npc in"
	}

	npc.Create(c.World, npc.Spawn{Position: c.Mouse, Infected: infected})

	if infected {
		return "an infected npc"
	}

	return "an npc"
}
