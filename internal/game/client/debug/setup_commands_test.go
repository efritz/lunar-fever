package debug

import (
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cheating returns the commands' context with the cheats display up and the mouse at a point.
func cheating(t *testing.T, x, y float32) *commandContext {
	t.Helper()

	c := commandsOver(t, x, y)
	c.Overlay.Show(client.DebugCheats)

	return c
}

func say(t *testing.T, c *commandContext, line string) string {
	t.Helper()

	reply, ok := runCommand(c, line)
	require.True(t, ok, line)

	return reply
}

func TestInfectInfectsTheScientistAtTheMouse(t *testing.T) {
	c := cheating(t, 200, 40)
	other := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	far := &commandContext{World: c.World, Overlay: c.Overlay, Mouse: math.Vector{X: 500, Y: 500}}
	assert.Equal(t, "no scientist near the mouse", say(t, far, "infect"))
	assert.False(t, c.World.Infected(other))

	assert.Equal(t, "infected", say(t, c, "infect"))
	assert.True(t, c.World.Infected(other))
	assert.Contains(t, say(t, c, "infect"), "cannot be infected")
}

func TestControlMovesThePlayerIntoAnInfectedScientistAnywhere(t *testing.T) {
	c := cheating(t, 200, 40)
	player, _ := c.World.Controlled()
	other := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	assert.Contains(t, say(t, c, "control"), "cannot take control")

	require.Equal(t, "infected", say(t, c, "infect"))
	assert.Equal(t, "you hold that body now", say(t, c, "control"))

	held, _ := c.World.Controlled()
	assert.Equal(t, other, held)
	assert.NotEqual(t, player, held)
	assert.Contains(t, say(t, c, "control"), "cannot take control", "it is the body held now")
}

func TestGiveTakesEveryKindOfObject(t *testing.T) {
	c := cheating(t, 0, 0)
	player, _ := c.World.Controlled()

	for _, kind := range world.ObjectKinds() {
		inventory, _ := c.World.InventoryComponentManager.GetComponent(player)
		*inventory = world.InventoryComponent{}

		name := strings.ToLower(kind.Name())
		if kind.Size() != world.SizeSmall {
			assert.Equal(t, "a "+name+" is too big for a body to carry", say(t, c, "give "+name))
			assert.Empty(t, inventory.Items())
			continue
		}

		assert.Equal(t, "gave "+name, say(t, c, "give "+name))
		require.Len(t, inventory.Items(), 1)

		object, _ := c.World.ObjectComponentManager.GetComponent(inventory.Items()[0])
		assert.Equal(t, kind, object.Kind)
	}

	assert.Contains(t, say(t, c, "give nothing"), "no kind of object is called")
	assert.Contains(t, say(t, c, "give"), "give takes a kind")
}

func TestGiveSaysWhenTheInventoryIsFull(t *testing.T) {
	c := cheating(t, 0, 0)

	for range 100 {
		if say(t, c, "give charge") != "gave charge" {
			assert.Equal(t, "the body you hold has no room for it", say(t, c, "give charge"))
			return
		}
	}

	t.Fatal("the inventory never filled")
}

func TestEmptyAndFillSetTheAirOfTheRoomAtTheMouse(t *testing.T) {
	c := cheating(t, 96, 96)
	pressure := func() float32 { return c.World.RoomState(c.World.Rooms.AtPoint(c.Mouse)).Pressure }

	assert.Equal(t, "emptied room 1", say(t, c, "empty"))
	assert.Zero(t, pressure())
	assert.Equal(t, "filled room 1", say(t, c, "fill"))
	assert.Equal(t, float32(1), pressure())

	c.Mouse = math.Vector{X: 600, Y: 600}
	assert.Equal(t, "no room at the mouse", say(t, c, "empty"))
	assert.Equal(t, "no room at the mouse", say(t, c, "fill"))
}

func TestNpcPutsAnNpcAtTheMouse(t *testing.T) {
	c := cheating(t, 40, 40)
	count := func() int { return len(c.World.ScientistCollection.Entities()) }
	infected := func() int {
		n := 0
		for _, scientist := range c.World.ScientistCollection.Entities() {
			if c.World.Infected(scientist) {
				n++
			}
		}

		return n
	}
	before, infectedBefore := count(), infected()

	assert.Equal(t, "an npc", say(t, c, "npc"))
	assert.Equal(t, before+1, count())
	assert.Equal(t, infectedBefore, infected())

	assert.Equal(t, "an infected npc", say(t, c, "npc infected"))
	assert.Equal(t, before+2, count())
	assert.Equal(t, infectedBefore+1, infected())

	assert.Equal(t, "npc takes nothing, infected, or a role: freight handler", say(t, c, "npc other"))

	c.Mouse = math.Vector{X: 600, Y: 600}
	assert.Contains(t, say(t, c, "npc"), "no room")
	assert.Equal(t, before+2, count())
}

func TestEachCommandThatChangesTheGameRefusesWithoutTheCheats(t *testing.T) {
	c := commandsOver(t, 40, 40)

	for _, line := range []string{"infect", "control", "give charge", "stock case", "load crate", "unload", "empty", "fill", "npc"} {
		assert.Contains(t, say(t, c, line), "needs the cheats display", line)
	}
}

func TestStockPutsAnObjectInTheLockerAtTheMouse(t *testing.T) {
	c := cheating(t, 32, 32)
	tile := maps.Tile{Row: 0, Col: 0}
	require.NoError(t, c.World.AddLocker(tile))

	assert.Equal(t, "stocked case", say(t, c, "stock case"))
	assert.Len(t, c.World.LockerHolds(tile), 1)
	assert.Contains(t, say(t, c, "what"), "receiving locker: slot 1 case (7 of 8 empty)")

	assert.Equal(t, "stocked charge in slot 4", say(t, c, "stock charge 4"))
	assert.Contains(t, say(t, c, "what"), "receiving locker: slot 1 case, slot 4 charge (6 of 8 empty)")
	assert.Contains(t, say(t, c, "stock case 4"), "slot 4 of that receiving locker is filled")
	assert.Contains(t, say(t, c, "stock case 9"), "is not one of its slots")
	assert.Contains(t, say(t, c, "stock case 0"), "a slot is a number from 1")
	assert.Contains(t, say(t, c, "stock case two"), "a slot is a number from 1")
	assert.Equal(t, "stocked case", say(t, c, "stock case"), "the first empty slot")
	assert.Contains(t, say(t, c, "what"), "slot 1 case, slot 2 case, slot 4 charge")

	assert.Contains(t, say(t, c, "stock nothing"), "no kind of object is called")
	assert.Contains(t, say(t, c, "stock"), "stock takes a kind")

	c.World.Tuning.Fixtures.LockerCapacity = 1
	assert.Contains(t, say(t, c, "stock case"), "that receiving locker is full")

	c.Mouse = math.Vector{X: 600, Y: 600}
	assert.Contains(t, say(t, c, "stock case"), "no receiving locker or rack near the mouse")
}

func TestWhatSaysATerminalAndAnEmptyLocker(t *testing.T) {
	c := cheating(t, 32, 32)
	require.NoError(t, c.World.AddTerminal(maps.Tile{Row: 0, Col: 0}))
	assert.Contains(t, say(t, c, "what"), "terminal: lists the roles of the base")
}

func TestLoadAndUnloadPutACrateInTheRoverAtTheMouseAndSetItDown(t *testing.T) {
	c := cheating(t, 600, 600)
	assert.Equal(t, "no rover near the mouse", say(t, c, "load crate"))

	rover := world.CreateRover(c.World, math.Vector{X: 600, Y: 600})
	c.World.BodyIndex.Refresh()

	assert.Contains(t, say(t, c, "load case"), "too small")
	assert.Contains(t, say(t, c, "load nothing"), "no kind of object is called")
	assert.Contains(t, say(t, c, "load"), "load takes a kind")

	assert.Equal(t, "loaded crate", say(t, c, "load crate"))
	assert.Equal(t, "loaded crate", say(t, c, "load crate"))
	assert.Contains(t, say(t, c, "load crate"), "full")
	assert.Len(t, world.Cargo(c.World, rover), 2)
	assert.Contains(t, say(t, c, "what"), "rover: carrying crate, crate in its cargo")

	assert.Equal(t, "unloaded", say(t, c, "unload"))
	assert.Len(t, world.Cargo(c.World, rover), 1)
	assert.Equal(t, "unloaded", say(t, c, "unload"))
	assert.Contains(t, say(t, c, "unload"), "carries nothing")
	assert.Contains(t, say(t, c, "what"), "rover: carrying nothing in its cargo")
}

func TestSuitPutsOnSealsOpensAndTakesOffTheSuitOfTheBodyYouHold(t *testing.T) {
	c := cheating(t, 40, 40)

	assert.Equal(t, "no suit is on", say(t, c, "suit"))
	assert.Contains(t, say(t, c, "suit put"), "cannot")

	require.Equal(t, "gave suit", say(t, c, "give suit"))
	assert.Equal(t, "a suit is on, helmet open", say(t, c, "suit put"))
	assert.Equal(t, "a suit is on, helmet open", say(t, c, "suit"))
	assert.Contains(t, say(t, c, "suit nonsense"), "suit takes")

	c.World.SetRoomPressure(c.Mouse, 1)
	assert.Equal(t, "a suit is on, helmet sealed", say(t, c, "suit seal"))
	assert.Equal(t, "a suit is on, helmet open", say(t, c, "suit open"))
	assert.Equal(t, "no suit is on", say(t, c, "suit off"))
}

func TestWhatNamesTheStateOfASuit(t *testing.T) {
	c := cheating(t, 40, 40)
	c.World.SetRoomPressure(c.Mouse, 1)

	holder, _ := c.World.Controlled()
	body, ok := c.World.PhysicsComponentManager.GetComponent(holder)
	require.True(t, ok)
	c.Mouse = body.Body.Position
	c.World.SetRoomPressure(c.Mouse, 1)

	require.Equal(t, "gave suit", say(t, c, "give suit"))
	require.Equal(t, "a suit is on, helmet open", say(t, c, "suit put"))
	assert.Contains(t, say(t, c, "what"), "suit open")

	require.Equal(t, "a suit is on, helmet sealed", say(t, c, "suit seal"))
	assert.Contains(t, say(t, c, "what"), "suit sealed")
}

func TestSuspectSetsTheSuspicionOfTheScientistAtTheMouse(t *testing.T) {
	c := cheating(t, 200, 40)
	other := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	assert.Equal(t, "suspicion 400", say(t, c, "suspect 400"))
	assert.Equal(t, int64(400), world.Suspicion(c.World, other))
	assert.Equal(t, "suspicion 1000", say(t, c, "suspect 5000"))
	assert.Contains(t, say(t, c, "suspect"), "takes the points")
	assert.Contains(t, say(t, c, "suspect lots"), "takes the points")

	assert.Contains(t, say(t, c, "what"), "suspicion 1000")

	far := &commandContext{World: c.World, Overlay: c.Overlay, Mouse: math.Vector{X: 500, Y: 500}}
	assert.Equal(t, "no scientist near the mouse", say(t, far, "suspect 100"))
}

func TestSuspectIsRefusedWithoutTheCheats(t *testing.T) {
	c := commandsOver(t, 200, 40)
	npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	reply, ok := runCommand(c, "suspect 400")
	require.True(t, ok)
	assert.Contains(t, reply, "cheats")
}

func TestAnswerSendsTheScientistAtTheMouseToTheRaisedAlarm(t *testing.T) {
	c := cheating(t, 200, 40)
	tile := maps.Tile{Row: 0, Col: 2}
	require.NoError(t, c.World.AddAlarm(tile))
	assert.Equal(t, "no alarm is raised", say(t, c, "answer"))

	player, ok := c.World.Controlled()
	require.True(t, ok)
	require.True(t, world.RaiseAlarm(c.World, player, tile))
	other := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	assert.Equal(t, "answering the alarm at row 0, column 2", say(t, c, "answer"))
	answer, ok := world.Answering(c.World, other)
	require.True(t, ok)
	assert.Equal(t, tile, answer.Tile)
	assert.Contains(t, say(t, c, "what"), "answering the alarm at row 0, column 2, walking, 30000ms left")

	assert.Contains(t, say(t, c, "answer"), "cannot answer", "it answers already")
}

func TestAnswerIsRefusedWithoutTheCheats(t *testing.T) {
	c := commandsOver(t, 200, 40)

	reply, ok := runCommand(c, "answer")
	require.True(t, ok)
	assert.Contains(t, reply, "cheats")
}

func TestSendSendsEveryNpcToTheMouse(t *testing.T) {
	c := cheating(t, 200, 40)
	human := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 100, Y: 100}})
	host := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 120, Y: 100}, Infected: true})

	assert.Equal(t, "sent every npc to the mouse", say(t, c, "send"))

	for _, e := range []entity.Entity{human, host} {
		path, ok := npc.NewComponents(c.World).GetComponent(e)
		require.True(t, ok)
		require.NotNil(t, path.Target)
		assert.Equal(t, c.Mouse, *path.Target)
	}
}

func TestClockSaysTheTimeAndSetsItOnlyWithCheats(t *testing.T) {
	c := commandsOver(t, 0, 0)
	assert.Equal(t, "clock 0 ms", say(t, c, "clock"))
	assert.Contains(t, say(t, c, "clock 5000"), "needs the cheats display")
	assert.Equal(t, int64(0), c.World.Clock())

	c = cheating(t, 0, 0)
	assert.Equal(t, "clock 5000 ms", say(t, c, "clock 5000"))
	assert.Equal(t, int64(5000), c.World.Clock())
	assert.Contains(t, say(t, c, "clock soon"), "takes a time")
	assert.Contains(t, say(t, c, "clock -4"), "takes a time")
	assert.Equal(t, int64(5000), c.World.Clock())
}

// handlerRoutine gives the freight handler two stops of the test map.
func handlerRoutine(t *testing.T, c *commandContext) {
	t.Helper()

	require.NoError(t, c.World.AddRoutine(world.Routine{Role: world.RoleFreightHandler, Steps: []world.Step{
		{Stop: world.Stop{Name: "stores", Tile: maps.Tile{Row: 1, Col: 2}, DwellMs: 1000}},
		{Stop: world.Stop{Name: "the bay", Tile: maps.Tile{Row: 1, Col: 3}, DwellMs: 1000}},
	}}))
}

func TestNpcTakesARoleAndKeepsItsRoutine(t *testing.T) {
	c := cheating(t, 200, 100)
	handlerRoutine(t, c)

	assert.Contains(t, say(t, c, "npc nobody"), "takes nothing, infected, or a role: freight handler")
	assert.Equal(t, "a freight handler", say(t, c, "npc handler"))
	assert.Equal(t, "an infected freight handler", say(t, c, "npc infected freight"))

	handler := c.World.NpcCollection.Entities()[0]
	role, ok := world.RoleOf(c.World, handler)
	require.True(t, ok)
	assert.Equal(t, world.RoleFreightHandler, role)

	_, ok = world.Expectation(c.World, handler)
	assert.True(t, ok)
}

func TestRoutineSaysWhereTheLoopOfAScientistIs(t *testing.T) {
	c := commandsOver(t, 200, 100)
	handlerRoutine(t, c)

	plain := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 100}})
	assert.Equal(t, "that scientist keeps no routine", say(t, c, "routine"))
	c.World.EntityManager.Remove(plain)

	handler := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 100}, Role: world.RoleFreightHandler})
	assert.Contains(t, say(t, c, "routine"), "at stores")
	assert.Contains(t, say(t, c, "routine"), "then the bay")
	assert.Contains(t, say(t, c, "what"), "freight handler, at stores, then the bay")

	body, _ := c.World.PhysicsComponentManager.GetComponent(handler)
	body.Body.Position = math.Vector{X: 200, Y: 600}
	away := &commandContext{World: c.World, Overlay: c.Overlay, Mouse: body.Body.Position}
	assert.Contains(t, say(t, away, "routine"), "going to stores (")
	assert.Contains(t, say(t, away, "routine"), "units away), then the bay; 0 steps done")
	body.Body.Position = math.Vector{X: 200, Y: 100}

	require.True(t, world.InterruptRoutine(c.World, handler, 5000))
	assert.Contains(t, say(t, c, "routine"), "held off for 5000 ms more")
	assert.Equal(t, "no scientist near the mouse", say(t, &commandContext{World: c.World, Overlay: c.Overlay, Mouse: math.Vector{X: 900, Y: 900}}, "routine"))
}

func TestSmashWrecksTheRobotAtTheMouse(t *testing.T) {
	c := cheating(t, 200, 40)
	robot := npc.CreateRobot(c.World, math.Vector{X: 200, Y: 40})

	far := &commandContext{World: c.World, Overlay: c.Overlay, Mouse: math.Vector{X: 500, Y: 500}}
	assert.Equal(t, "no robot near the mouse", say(t, far, "smash"))
	assert.False(t, c.World.Wrecked(robot))

	assert.Equal(t, "wrecked", say(t, c, "smash"))
	assert.True(t, c.World.Wrecked(robot))
	assert.Equal(t, "that robot is a wreck already", say(t, c, "smash"))
}

func TestStrangeSetsTheStrangenessOfTheHostAtTheMouse(t *testing.T) {
	c := cheating(t, 200, 40)
	host := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}, Infected: true})

	assert.Equal(t, "strangeness 400", say(t, c, "strange 400"))
	assert.Equal(t, int64(400), world.Strangeness(c.World, host))
	assert.Contains(t, say(t, c, "what"), "strangeness 400")
	assert.Equal(t, "strangeness 1000", say(t, c, "strange 5000"))
	assert.Contains(t, say(t, c, "what"), "strange, strangeness 1000")
	assert.Contains(t, say(t, c, "strange"), "takes the points")
	assert.Contains(t, say(t, c, "strange lots"), "takes the points")
}

func TestStrangeIsRefusedForAnUninfectedScientist(t *testing.T) {
	c := cheating(t, 200, 40)
	npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 40}})

	assert.Contains(t, say(t, c, "strange 400"), "no host")
}

func TestErrandSendsTheScientistAtTheMouseToATile(t *testing.T) {
	c := cheating(t, 200, 100)
	scientist := npc.Create(c.World, npc.Spawn{Position: math.Vector{X: 200, Y: 100}})

	assert.Contains(t, say(t, c, "errand 1"), "errand takes a row and a column")
	assert.Contains(t, say(t, c, "errand a b"), "whole numbers")
	assert.Contains(t, say(t, c, "errand 1 2 -5"), "a time is a number")
	assert.Equal(t, "no scientist near the mouse", say(t, &commandContext{World: c.World, Overlay: c.Overlay, Mouse: math.Vector{X: 900, Y: 900}}, "errand 1 2"))

	assert.Contains(t, say(t, c, "errand -40 -40"), "cannot walk to that tile")
	assert.Equal(t, npc.ErrandRefused, npc.ErrandOf(c.World, scientist))

	assert.Equal(t, "on an errand to row 0, column 2, for 2000 ms", say(t, c, "errand 0 2"))
	assert.Equal(t, npc.ErrandWalking, npc.ErrandOf(c.World, scientist))
}
