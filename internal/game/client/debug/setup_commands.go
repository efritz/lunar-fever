package debug

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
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

func runSuspect(c *commandContext, args []string) string {
	if len(args) != 1 {
		return "suspect takes the points of suspicion, from 0 to 1000"
	}

	points, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return "suspect takes the points of suspicion, from 0 to 1000"
	}

	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	if !world.SetSuspicion(c.World, scientist, points) {
		return "that scientist keeps no suspicion: it is the body you hold, or was never an npc"
	}

	return fmt.Sprintf("suspicion %d", world.Suspicion(c.World, scientist))
}

func runStrange(c *commandContext, args []string) string {
	const usage = "strange takes the points of strangeness, from 0 to 1000"
	if len(args) != 1 {
		return usage
	}

	points, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return usage
	}

	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	if !c.World.Infected(scientist) || !world.SetStrangeness(c.World, scientist, points) {
		return "that scientist is no host: only an infected scientist grows strange"
	}

	return fmt.Sprintf("strangeness %d", world.Strangeness(c.World, scientist))
}

// runSend sends every npc to the mouse.
func runSend(c *commandContext, _ []string) string {
	npc.SendTo(c.World, c.Mouse)

	return "sent every npc to the mouse"
}

// errandDwellMs is how long an npc sent on an errand by the console stands at its tile, when the
// command is not given a time.
const errandDwellMs = 2000

// runErrand sends the scientist at the mouse on an errand to the middle of a tile.
func runErrand(c *commandContext, args []string) string {
	if len(args) < 2 || len(args) > 3 {
		return "errand takes a row and a column, and a time in milliseconds to stand there if you want one"
	}

	row, rowErr := strconv.Atoi(args[0])
	col, colErr := strconv.Atoi(args[1])
	if rowErr != nil || colErr != nil {
		return "a row and a column are whole numbers"
	}

	dwellMs := int64(errandDwellMs)
	if len(args) == 3 {
		var err error
		if dwellMs, err = strconv.ParseInt(args[2], 10, 64); err != nil || dwellMs < 0 {
			return fmt.Sprintf("a time is a number of milliseconds from 0, and not %q", args[2])
		}
	}

	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	if !npc.SendOnErrand(c.World, scientist, maps.TileCenter(row, col), dwellMs) {
		return "that scientist cannot go: it is fallen, infected, the body you hold, or cannot walk to that tile"
	}

	return fmt.Sprintf("on an errand to row %d, column %d, for %d ms", row, col, dwellMs)
}

// runClock says the clock of the world, and sets it when it is given a time and the cheats are up.
func runClock(c *commandContext, args []string) string {
	if len(args) == 0 {
		return fmt.Sprintf("clock %d ms", c.World.Clock())
	}

	if !c.Overlay.Shows(client.DebugCheats) {
		return "clock changes the game when given a time, which needs the cheats display: on cheats"
	}

	ms, err := strconv.ParseInt(args[0], 10, 64)
	if len(args) != 1 || err != nil || !c.World.SetClock(ms) {
		return "clock takes a time in milliseconds, from 0"
	}

	return fmt.Sprintf("clock %d ms", c.World.Clock())
}

func runAlarm(c *commandContext, args []string) string {
	if len(args) == 0 {
		alarms := c.World.Alarms()
		if len(alarms) == 0 {
			return "the base has no alarm"
		}

		raised := 0
		for _, alarm := range alarms {
			if alarm.Raised {
				raised++
			}
		}

		return fmt.Sprintf("%d of %d alarms raised", raised, len(alarms))
	}

	if len(args) != 1 || args[0] != "reset" {
		return "alarm takes nothing, or reset"
	}

	if !c.Overlay.Shows(client.DebugCheats) {
		return "alarm reset changes the game, which needs the cheats display: on cheats"
	}

	return fmt.Sprintf("reset %d alarms", world.ResetAlarms(c.World))
}

func runAnswer(c *commandContext, _ []string) string {
	raised := false
	for _, alarm := range c.World.Alarms() {
		raised = raised || alarm.Raised
	}

	if !raised {
		return "no alarm is raised"
	}

	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	tile, ok := npc.Answer(c.World, scientist)
	if !ok {
		return "that scientist cannot answer: it is fallen, infected, the body you hold, watching, answering already, on its way to raise an alarm, or cannot walk to one that is raised"
	}

	return fmt.Sprintf("answering the alarm at row %d, column %d", tile.Row, tile.Col)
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

// runStock puts a new object of a kind in the receiving locker or rack nearest the mouse, within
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
		return "no receiving locker or rack near the mouse"
	}

	if slot == 0 {
		if !c.World.Stock(found.Tile, kind) {
			return fmt.Sprintf("that %s is full, or does not take a %s", strings.ToLower(found.Name()), strings.ToLower(kind.Name()))
		}

		return "stocked " + strings.ToLower(kind.Name())
	}

	if !c.World.StockAt(found.Tile, kind, slot-1) {
		return fmt.Sprintf("slot %d of that %s is filled, or is not one of its slots, or does not take a %s", slot, strings.ToLower(found.Name()), strings.ToLower(kind.Name()))
	}

	return fmt.Sprintf("stocked %s in slot %d", strings.ToLower(kind.Name()), slot)
}

// roverAtMouse returns the rover nearest the mouse, within pickDistance of its middle.
func roverAtMouse(c *commandContext) (entity.Entity, bool) {
	var (
		best    = pickDistance
		nearest entity.Entity
		found   bool
	)

	for _, rover := range c.World.RoverCollection.Entities() {
		physicsComponent, ok := c.World.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(c.Mouse); distance < best {
			best, nearest, found = distance, rover, true
		}
	}

	return nearest, found
}

// runLoad puts a new object of a large kind in the cargo of the rover at the mouse.
func runLoad(c *commandContext, args []string) string {
	if len(args) != 1 {
		return "load takes a kind: " + objectKindNames()
	}

	kind, ok := world.ObjectKindNamed(args[0])
	if !ok {
		return fmt.Sprintf("no kind of object is called %q: %s", args[0], objectKindNames())
	}

	if kind.Size() != world.SizeLarge {
		return "a " + strings.ToLower(kind.Name()) + " is too small for the cargo of a rover"
	}

	rover, ok := roverAtMouse(c)
	if !ok {
		return "no rover near the mouse"
	}

	if !c.World.LoadNew(rover, kind) {
		return "the cargo of that rover is full"
	}

	return "loaded " + strings.ToLower(kind.Name())
}

// runUnload has the body the player holds set down the crate loaded last in the rover at the
// mouse.
func runUnload(c *commandContext, _ []string) string {
	rover, ok := roverAtMouse(c)
	if !ok {
		return "no rover near the mouse"
	}

	holder, ok := c.World.Controlled()
	if !ok || !world.Unload(c.World, holder, rover) {
		return "that rover carries nothing, is moving, or has no clear side"
	}

	return "unloaded"
}

// runSuit puts on, seals, opens, or takes off the suit of the body the player holds, and with no
// word says what state it is in.
func runSuit(c *commandContext, args []string) string {
	holder, ok := c.World.Controlled()
	if !ok {
		return "you hold no body"
	}

	if len(args) == 0 {
		return suitState(c.World, holder)
	}

	if len(args) > 1 {
		return "suit takes put, seal, open, or off"
	}

	done := false
	switch args[0] {
	case "put":
		if inventory, ok := c.World.InventoryComponentManager.GetComponent(holder); ok {
			for _, item := range inventory.Items() {
				if world.PutOn(c.World, holder, item) {
					done = true
					break
				}
			}
		}
	case "seal":
		done = world.SealHelmet(c.World, holder)
	case "open":
		done = world.OpenHelmet(c.World, holder)
	case "off":
		done = world.TakeOff(c.World, holder)
	default:
		return "suit takes put, seal, open, or off"
	}

	if !done {
		return "cannot: " + suitState(c.World, holder)
	}

	return suitState(c.World, holder)
}

// suitState says whether a scientist wears a suit, and whether its helmet is shut.
func suitState(w *world.World, scientist entity.Entity) string {
	switch {
	case world.Sealed(w, scientist):
		return "a suit is on, helmet sealed"
	default:
		if _, worn := world.WearsSuit(w, scientist); worn {
			return "a suit is on, helmet open"
		}

		return "no suit is on"
	}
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
	role := world.RoleScientist

	for _, arg := range args {
		if arg == "infected" {
			infected = true
			continue
		}

		named, ok := roleNamed(arg)
		if !ok {
			return "npc takes nothing, infected, or a role: " + roleNames()
		}

		role = named
	}

	if c.World.Rooms.AtPoint(c.Mouse) == rooms.Outside {
		return "no room at the mouse to stand an npc in"
	}

	npc.Create(c.World, npc.Spawn{Position: c.Mouse, Infected: infected, Role: role})

	name := "an npc"
	if role != world.RoleScientist {
		name = "a " + strings.ToLower(role.Name())
	}

	if infected {
		name = "an infected " + strings.TrimPrefix(strings.TrimPrefix(name, "an "), "a ")
	}

	return name
}

// roleNamed returns the role that a word names: the whole name of a role, or a word of it, in any
// case, other than the scientist's, which is what an npc is with no word.
func roleNamed(word string) (world.Role, bool) {
	for _, role := range world.Roles() {
		if role == world.RoleScientist {
			continue
		}

		for _, part := range strings.Fields(strings.ToLower(role.Name())) {
			if part == strings.ToLower(word) || strings.HasPrefix(part, strings.ToLower(word)) && len(word) >= 3 {
				return role, true
			}
		}
	}

	return 0, false
}

// roleNames lists the words that npc takes for a role.
func roleNames() string {
	var names []string
	for _, role := range world.Roles() {
		if role != world.RoleScientist {
			names = append(names, strings.ToLower(role.Name()))
		}
	}

	return strings.Join(names, ", ")
}

// runRoutine says where the routine of the scientist at the mouse is.
func runRoutine(c *commandContext, _ []string) string {
	scientist, ok := nearestScientist(c)
	if !ok {
		return "no scientist near the mouse"
	}

	expected, ok := world.Expectation(c.World, scientist)
	if !ok {
		return "that scientist keeps no routine"
	}

	component, _ := c.World.RoutineComponentManager.GetComponent(scientist) //nolint:component_lookup // Expectation found it
	// A body that is not at its stop is on its way to it
	reply := fmt.Sprintf("at %s, then %s; %d steps done", expected.Stop.Name, expected.Next.Name, component.Taken)
	if expected.Distance > c.World.Tuning.Routines.AtStopRadius {
		reply = fmt.Sprintf("going to %s (%.0f units away), then %s; %d steps done", expected.Stop.Name, expected.Distance, expected.Next.Name, component.Taken)
	}

	switch {
	case component.InterruptedMs > 0:
		reply += fmt.Sprintf("; held off for %d ms more", component.InterruptedMs)
	case component.Broken:
		reply += "; broken off by an order, and resets when it has none for a while"
	}

	return reply
}

// nearestRobot returns the robot whose middle is nearest the mouse, within pickDistance.
func nearestRobot(c *commandContext) (entity.Entity, bool) {
	var (
		best  = pickDistance
		found entity.Entity
		ok    bool
	)

	for _, robot := range c.World.RobotCollection.Entities() {
		physics, has := c.World.PhysicsComponentManager.GetComponent(robot)
		if !has {
			continue
		}

		if distance := physics.Body.Position.Sub(c.Mouse).Len(); distance < best {
			best, found, ok = distance, robot, true
		}
	}

	return found, ok
}

// runSmash wrecks the robot at the mouse, as the rover would, by taking all the health it has left.
func runSmash(c *commandContext, _ []string) string {
	robot, ok := nearestRobot(c)
	if !ok {
		return "no robot near the mouse"
	}

	if c.World.Wrecked(robot) {
		return "that robot is a wreck already"
	}

	health, ok := c.World.HealthComponentManager.GetComponent(robot)
	if !ok {
		return "that robot cannot be hurt"
	}

	world.Damage(c.World, robot, health.Health)

	return "wrecked"
}
