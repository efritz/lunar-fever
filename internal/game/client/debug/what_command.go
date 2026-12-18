package debug

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// pickDistance is how near the mouse has to be to the middle of a scientist, object, or
// doorway for a command to name it: a tile, which is what the body of a scientist spans.
const pickDistance = float32(constants.TileSize)

// runWhat answers what is at the mouse: the nearest thing of the world within pickDistance,
// and the room under it.
func runWhat(c *commandContext, _ []string) string {
	lines := []string{describeNearest(c.World, c.Mouse)}
	return strings.Join(append(lines, describeRoom(c.World, c.Mouse)), "\n")
}

// describeNearest describes the scientist, object, or door whose middle is nearest a point,
// or says there is none within pickDistance.
func describeNearest(w *world.World, point math.Vector) string {
	var (
		best     = pickDistance
		describe func() string
	)
	consider := func(position math.Vector, what func() string) {
		if distance := position.Sub(point).Len(); distance < best {
			best, describe = distance, what
		}
	}

	for _, scientist := range w.ScientistCollection.Entities() {
		if physics, ok := w.PhysicsComponentManager.GetComponent(scientist); ok {
			consider(physics.Body.Position, func() string { return describeScientist(w, scientist) })
		}
	}

	for _, object := range w.ObjectCollection.Entities() {
		objectComponent, ok := w.ObjectComponentManager.GetComponent(object)
		if !ok || objectComponent.Carried {
			continue
		}
		if physics, ok := w.PhysicsComponentManager.GetComponent(object); ok {
			consider(physics.Body.Position, func() string { return describeObject(objectComponent) })
		}
	}

	for _, door := range w.DoorCollection.Entities() {
		doorComponent, ok := w.DoorComponentManager.GetComponent(door)
		if !ok {
			continue
		}
		if center, ok := w.DoorwayCenter(doorComponent.Edge); ok {
			consider(center, func() string { return describeDoor(doorComponent) })
		}
	}

	for _, rover := range w.RoverCollection.Entities() {
		if physics, ok := w.PhysicsComponentManager.GetComponent(rover); ok {
			consider(physics.Body.Position, func() string { return describeRover(w, rover) })
		}
	}

	for _, locker := range w.Lockers() {
		consider(locker.Position, func() string { return describeLocker(w, locker) })
	}

	for _, terminal := range w.Terminals() {
		consider(terminal.Position, func() string { return "terminal: lists the roles of the base and where each goes" })
	}

	for _, alarm := range w.Alarms() {
		consider(alarm.Position, func() string {
			if alarm.Raised {
				return "alarm: raised"
			}

			return "alarm: not raised"
		})
	}

	if describe == nil {
		return "nothing near the mouse"
	}

	return describe()
}

// describeScientist says whether a scientist is the player, is alive, is infected, and what it
// carries.
func describeScientist(w *world.World, scientist entity.Entity) string {
	var facts []string
	if name, ok := world.TitledName(w, scientist); ok {
		facts = append(facts, name)
	}

	if w.TagManager.HasTag(scientist, constants.TagPlayer) {
		facts = append(facts, "the body you hold")
	}

	if w.Fallen(scientist) {
		facts = append(facts, "fallen")
	} else {
		facts = append(facts, "alive")
	}

	if w.Infected(scientist) {
		facts = append(facts, "infected")
	}

	if w.Infected(scientist) && !w.TagManager.HasTag(scientist, constants.TagPlayer) && w.StrangeComponentManager.HasComponent(scientist) {
		if world.IsStrange(w, scientist) {
			facts = append(facts, fmt.Sprintf("strange, strangeness %d", world.Strangeness(w, scientist)))
		} else {
			facts = append(facts, fmt.Sprintf("strangeness %d", world.Strangeness(w, scientist)))
		}
	}

	if w.SuspicionComponentManager.HasComponent(scientist) && !w.Infected(scientist) {
		if _, watching := world.Watching(w, scientist); watching {
			facts = append(facts, fmt.Sprintf("watching you, suspicion %d", world.Suspicion(w, scientist)))
		} else {
			facts = append(facts, fmt.Sprintf("suspicion %d", world.Suspicion(w, scientist)))
		}
	}

	if answer, ok := world.Answering(w, scientist); ok {
		facts = append(facts, fmt.Sprintf("answering the alarm at row %d, column %d, %s, %dms left", answer.Tile.Row, answer.Tile.Col, answer.Phase.Name(), max(answer.RemainingMs, 0)))
	}

	if role, ok := world.RoleOf(w, scientist); ok {
		if expected, ok := world.Expectation(w, scientist); ok {
			facts = append(facts, fmt.Sprintf("%s, at %s, then %s", strings.ToLower(role.Name()), expected.Stop.Name, expected.Next.Name))
		} else if role != world.RoleScientist {
			facts = append(facts, strings.ToLower(role.Name()))
		}
	}

	if _, worn := world.WearsSuit(w, scientist); worn {
		if world.Sealed(w, scientist) {
			facts = append(facts, "suit sealed")
		} else {
			facts = append(facts, "suit open")
		}
	}

	facts = append(facts, "carrying "+carried(w, scientist))
	return "scientist: " + strings.Join(facts, ", ")
}

// carried names what a scientist carries, or says nothing.
func carried(w *world.World, scientist entity.Entity) string {
	inventory, ok := w.InventoryComponentManager.GetComponent(scientist)
	if !ok || inventory.Count() == 0 {
		return "nothing"
	}

	var names []string
	for _, item := range inventory.Carried() {
		if object, ok := w.ObjectComponentManager.GetComponent(item); ok {
			names = append(names, strings.ToLower(object.Kind.Name()))
		}
	}

	return strings.Join(names, ", ")
}

// describeRover says what a rover carries in its cargo area.
func describeRover(w *world.World, rover entity.Entity) string {
	cargo := world.Cargo(w, rover)
	if len(cargo) == 0 {
		return "rover: carrying nothing in its cargo"
	}

	var names []string
	for _, crate := range cargo {
		if object, ok := w.ObjectComponentManager.GetComponent(crate); ok {
			names = append(names, strings.ToLower(object.Kind.Name()))
		}
	}

	return fmt.Sprintf("rover: carrying %s in its cargo", strings.Join(names, ", "))
}

func describeObject(object *world.ObjectComponent) string {
	line := "object: " + strings.ToLower(object.Kind.Name())
	if object.Armed {
		line += fmt.Sprintf(", armed, %d ms of fuse", object.FuseMs)
	}

	return line
}

// describeLocker says which slots of a receiving locker or rack hold what, counted from 1, and how many
// are empty, which is how someone who did not hand something in finds where it went.
func describeLocker(w *world.World, locker world.Locker) string {
	slots := w.LockerSlots(locker.Tile)

	var names []string
	for i, slot := range slots {
		if !slot.Filled {
			continue
		}

		name := "?"
		if object, ok := w.ObjectComponentManager.GetComponent(slot.Object); ok {
			name = strings.ToLower(object.Kind.Name())
		}

		names = append(names, fmt.Sprintf("%d %s", i+1, name))
	}

	if len(names) == 0 {
		return fmt.Sprintf("%s: empty, %d slots", strings.ToLower(locker.Name()), len(slots))
	}

	return fmt.Sprintf("%s: slot %s (%d of %d empty)", strings.ToLower(locker.Name()), strings.Join(names, ", slot "), len(slots)-len(names), len(slots))
}

func describeDoor(door *world.DoorComponent) string {
	state := "unlocked"
	if door.Locked {
		state = "locked"
	}

	return fmt.Sprintf("door: %s, at row %d column %d", state, door.Edge.Row, door.Edge.Col)
}

// describeRoom says which room a point is in and the pressure of its air, or that it is outside.
func describeRoom(w *world.World, point math.Vector) string {
	id := w.Rooms.AtPoint(point)
	room, ok := w.Rooms.Room(id)
	if !ok {
		return "outside: no air"
	}

	return fmt.Sprintf("room %d: %d tiles, pressure %.2f", id, room.Tiles, w.RoomState(id).Pressure)
}
