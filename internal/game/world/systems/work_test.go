package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	workSwitchTile = maps.Tile{Row: 1, Col: 3}
	workDoor       = maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
)

// workScene is the air lock test map with a switch beside its first doorway, and the
// interactable that the switch is.
func workScene(t *testing.T) (*worldtest.Scene, world.Interactable) {
	t.Helper()

	scene := worldtest.NewScene(maps.NewAirLockTestMap())
	require.NoError(t, scene.World.AddSwitch(workSwitchTile))

	target, ok := world.InteractableInReach(scene.World, maps.TileCenter(workSwitchTile.Row, workSwitchTile.Col))
	require.True(t, ok)
	require.Equal(t, world.InteractableSwitch, target.Kind)

	return scene, target
}

// settle runs the scene until the npc has answered its order, and fails if it takes longer
// than ten seconds.
func settle(t *testing.T, scene *worldtest.Scene, actor *worldtest.Actor) {
	t.Helper()

	for elapsed := 0; actor.Path.Work.State == npc.WorkWalking; elapsed++ {
		require.Less(t, elapsed, 600, "the npc never answered")
		scene.Run(16)
	}
}

func TestAnNpcWalksToASwitchAndOpensAndClosesItsDoorway(t *testing.T) {
	scene, target := workScene(t)
	actor := scene.AddNpc(maps.TileCenter(3, 1))

	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionOpenDoor))
	assert.Equal(t, npc.WorkWalking, actor.Path.Work.State)
	assert.False(t, scene.World.DoorHeld(workDoor), "it has not asked yet")

	scene.Run(160)
	assert.Equal(t, npc.WorkWalking, actor.Path.Work.State, "it is still on its way")
	assert.False(t, scene.World.DoorHeld(workDoor), "and a walking npc does not ask")

	settle(t, scene, actor)
	assert.Equal(t, npc.WorkDone, actor.Path.Work.State)
	assert.True(t, scene.World.DoorHeld(workDoor))

	scene.Run(600)
	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionCloseDoor))
	settle(t, scene, actor)
	assert.Equal(t, npc.WorkDone, actor.Path.Work.State)
	assert.False(t, scene.World.DoorHeld(workDoor))
}

func TestThePlayersBodyGetsTheSameAnswersAsAnNpc(t *testing.T) {
	scene, target := workScene(t)
	player := world.CreatePlayer(scene.World, maps.TileCenter(1, 2))

	require.True(t, world.Interact(scene.World, player, target, world.ActionOpenDoor))
	assert.True(t, scene.World.DoorHeld(workDoor))

	scene.Run(600)
	assert.False(t, world.Interact(scene.World, player, target, world.ActionOpenDoor), "it is open already")
	require.True(t, world.Interact(scene.World, player, target, world.ActionCloseDoor))
	assert.False(t, scene.World.DoorHeld(workDoor))
}

func TestAnNpcIsRefusedAtALockedDoorway(t *testing.T) {
	scene, target := workScene(t)
	actor := scene.AddNpc(maps.TileCenter(3, 1))
	require.True(t, world.SetDoorLocked(scene.World, workDoor, true))

	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionOpenDoor))
	settle(t, scene, actor)

	assert.Equal(t, npc.WorkRefused, actor.Path.Work.State)
	assert.False(t, scene.World.DoorHeld(workDoor))

	scene.Run(600)
	assert.Equal(t, npc.WorkRefused, actor.Path.Work.State, "it does not try again")
	assert.False(t, scene.World.DoorHeld(workDoor))
}

func TestAnNpcIsToldOnlyToOpenAndCloseAtASwitch(t *testing.T) {
	scene, target := workScene(t)
	actor := scene.AddNpc(maps.TileCenter(3, 1))

	assert.False(t, npc.Tell(scene.World, actor.Entity, target, world.ActionLockDoor))
	assert.False(t, npc.Tell(scene.World, actor.Entity, world.Interactable{Kind: world.InteractableDoorway, Edge: workDoor}, world.ActionOpenDoor))
	assert.Equal(t, npc.WorkNone, actor.Path.Work.State)
	assert.Nil(t, actor.Path.Target)

	player := world.CreatePlayer(scene.World, maps.TileCenter(1, 2))
	assert.False(t, npc.Tell(scene.World, player, target, world.ActionOpenDoor), "a body that is no npc has no order")
}

func TestAnNpcSentElsewhereForgetsItsOrder(t *testing.T) {
	scene, target := workScene(t)
	actor := scene.AddNpc(maps.TileCenter(3, 1))

	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionOpenDoor))
	scene.Run(80)
	npc.SendTo(scene.World, maps.TileCenter(3, 3))
	scene.Run(160)

	assert.Equal(t, npc.WorkNone, actor.Path.Work.State)
	assert.False(t, scene.World.DoorHeld(workDoor))
}

// An npc carries a case to a receiving locker and puts it in, and another takes it out, as the
// player's body would be handed it: each is told what to do through the same Tell and Interact.
func TestAnNpcPutsACaseInALockerAndAnotherTakesItOut(t *testing.T) {
	scene := worldtest.NewScene(maps.NewAirLockTestMap())
	lockerTile := maps.Tile{Row: 3, Col: 8}
	require.NoError(t, scene.World.AddLocker(lockerTile))

	target, ok := world.InteractableInReach(scene.World, maps.TileCenter(lockerTile.Row, lockerTile.Col))
	require.True(t, ok)
	require.Equal(t, world.InteractableLocker, target.Kind)

	depositor := scene.AddNpc(maps.TileCenter(3, 6))
	_, ok = world.CreateCarriedObject(scene.World, world.ObjectCase, depositor.Entity)
	require.True(t, ok)

	require.True(t, npc.Tell(scene.World, depositor.Entity, target, world.ActionStow))
	settle(t, scene, depositor)
	assert.Equal(t, npc.WorkDone, depositor.Path.Work.State)
	assert.Len(t, scene.World.LockerHolds(lockerTile), 1)

	// The depositor leaves the place at the locker to the one who comes for the case
	npc.SendTo(scene.World, maps.TileCenter(3, 6))
	scene.Run(1500)

	collector := scene.AddNpc(maps.TileCenter(1, 6))
	require.True(t, npc.Tell(scene.World, collector.Entity, target, world.ActionRetrieve))
	settle(t, scene, collector)
	assert.Equal(t, npc.WorkDone, collector.Path.Work.State)
	assert.Empty(t, scene.World.LockerHolds(lockerTile))

	inventory, _ := scene.World.InventoryComponentManager.GetComponent(collector.Entity)
	require.Len(t, inventory.Items(), 2, "its badge, and the case")
	held, _ := scene.World.ObjectComponentManager.GetComponent(inventory.Items()[1])
	assert.Equal(t, world.ObjectCase, held.Kind)

	// Nothing is left to take out, and the order is refused by the world
	require.True(t, npc.Tell(scene.World, collector.Entity, target, world.ActionRetrieve))
	settle(t, scene, collector)
	assert.Equal(t, npc.WorkRefused, collector.Path.Work.State)
}

// An npc is told which slot to put a case in, and another which slot to take out of: the slots
// between are left as they were, and a slot that is filled or empty by the time the npc asks
// refuses the order.
func TestAnNpcPutsACaseInTheSlotItWasToldAndAnotherTakesOutThatOne(t *testing.T) {
	scene := worldtest.NewScene(maps.NewAirLockTestMap())
	lockerTile := maps.Tile{Row: 3, Col: 8}
	require.NoError(t, scene.World.AddLocker(lockerTile))
	require.True(t, scene.World.StockAt(lockerTile, world.ObjectCharge, 0))

	target, ok := world.InteractableInReach(scene.World, maps.TileCenter(lockerTile.Row, lockerTile.Col))
	require.True(t, ok)
	require.Equal(t, world.InteractableLocker, target.Kind)

	depositor := scene.AddNpc(maps.TileCenter(3, 6))
	object, ok := world.CreateCarriedObject(scene.World, world.ObjectCase, depositor.Entity)
	require.True(t, ok)

	assert.False(t, npc.TellAtSlot(scene.World, depositor.Entity, world.Interactable{Kind: world.InteractableSwitch}, world.ActionOpenDoor, 0, object), "only a locker has slots")
	assert.Equal(t, npc.WorkNone, depositor.Path.Work.State)

	// Slot 0 is filled by the time it asks, and the order is refused
	require.True(t, npc.TellAtSlot(scene.World, depositor.Entity, target, world.ActionStow, 0, object))
	settle(t, scene, depositor)
	assert.Equal(t, npc.WorkRefused, depositor.Path.Work.State)

	require.True(t, npc.TellAtSlot(scene.World, depositor.Entity, target, world.ActionStow, 5, object))
	settle(t, scene, depositor)
	assert.Equal(t, npc.WorkDone, depositor.Path.Work.State)

	slots := scene.World.LockerSlots(lockerTile)
	assert.True(t, slots[0].Filled, "the charge is where it was")
	assert.Equal(t, object, slots[5].Object)
	assert.Len(t, scene.World.LockerHolds(lockerTile), 2)

	npc.SendTo(scene.World, maps.TileCenter(3, 6))
	scene.Run(1500)

	collector := scene.AddNpc(maps.TileCenter(1, 6))
	require.True(t, npc.TellAtSlot(scene.World, collector.Entity, target, world.ActionRetrieve, 5, object))
	settle(t, scene, collector)
	assert.Equal(t, npc.WorkDone, collector.Path.Work.State)

	slots = scene.World.LockerSlots(lockerTile)
	assert.True(t, slots[0].Filled)
	assert.False(t, slots[5].Filled)
	inventory, _ := scene.World.InventoryComponentManager.GetComponent(collector.Entity)
	assert.Contains(t, inventory.Items(), object)
}

func TestAnNpcLooksUpATerminalAndIsToldOnlyWhatItCanDoThere(t *testing.T) {
	scene := worldtest.NewScene(maps.NewAirLockTestMap())
	terminalTile := maps.Tile{Row: 1, Col: 8}
	require.NoError(t, scene.World.AddTerminal(terminalTile))

	target, ok := world.InteractableInReach(scene.World, maps.TileCenter(terminalTile.Row, terminalTile.Col))
	require.True(t, ok)
	require.Equal(t, world.InteractableTerminal, target.Kind)

	actor := scene.AddNpc(maps.TileCenter(3, 6))
	assert.False(t, npc.Tell(scene.World, actor.Entity, target, world.ActionStow))

	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionLookUp))
	settle(t, scene, actor)
	assert.Equal(t, npc.WorkDone, actor.Path.Work.State)
}

// Two npcs are told to work at one locker at the same time. Both walk to the mesh point of it,
// and only one can stand there: the other waits beside, out of reach, until the first has
// worked and left, and then works too.
func TestTwoNpcsToldToWorkAtOneLockerBothGetToWork(t *testing.T) {
	scene, lockerTile, target := lockerScene(t)

	first := scene.AddNpc(maps.TileCenter(3, 6))
	second := scene.AddNpc(maps.TileCenter(2, 6))
	for _, actor := range []*worldtest.Actor{first, second} {
		_, ok := world.CreateCarriedObject(scene.World, world.ObjectCase, actor.Entity)
		require.True(t, ok)
		require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionStow))
	}

	settle(t, scene, first)
	assert.Equal(t, npc.WorkDone, first.Path.Work.State)
	assert.Equal(t, npc.WorkWalking, second.Path.Work.State, "the second waits for the place of the first")

	away := maps.TileCenter(3, 5)
	first.Path.Target = &away
	settle(t, scene, second)
	assert.Equal(t, npc.WorkDone, second.Path.Work.State)
	assert.Len(t, scene.World.LockerHolds(lockerTile), 2)
}

// An order that is not answered within the work timeout is refused, whatever kept the npc: here
// a walk that takes longer than that.
func TestAnOrderThatIsNotAnsweredInTimeIsRefused(t *testing.T) {
	scene, lockerTile, target := lockerScene(t)
	scene.World.Tuning.Patience.WorkTimeoutMs = 300

	actor := scene.AddNpc(maps.TileCenter(3, 6))
	_, ok := world.CreateCarriedObject(scene.World, world.ObjectCase, actor.Entity)
	require.True(t, ok)
	require.True(t, npc.Tell(scene.World, actor.Entity, target, world.ActionStow))

	scene.Run(200)
	assert.Equal(t, npc.WorkWalking, actor.Path.Work.State)

	settle(t, scene, actor)
	assert.Equal(t, npc.WorkRefused, actor.Path.Work.State)
	assert.Nil(t, actor.Path.Target, "and it stops where it is")
	assert.Empty(t, scene.World.LockerHolds(lockerTile))
}

// lockerScene is the air lock test map with a receiving locker, and the interactable it is.
func lockerScene(t *testing.T) (*worldtest.Scene, maps.Tile, world.Interactable) {
	t.Helper()

	scene := worldtest.NewScene(maps.NewAirLockTestMap())
	lockerTile := maps.Tile{Row: 3, Col: 8}
	require.NoError(t, scene.World.AddLocker(lockerTile))

	target, ok := world.InteractableInReach(scene.World, maps.TileCenter(lockerTile.Row, lockerTile.Col))
	require.True(t, ok)
	require.Equal(t, world.InteractableLocker, target.Kind)

	return scene, lockerTile, target
}
