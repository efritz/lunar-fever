package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lockerTile and terminalTile are tiles of the far corner of room B of the test map, clear of
// every door, so that each is what a scientist standing on it is nearest to.
var (
	lockerTile   = maps.Tile{Row: 1, Col: 9}
	terminalTile = maps.Tile{Row: 1, Col: 10}
)

// casesAccountedFor counts the cases that are on the floor, in an inventory, or in a locker,
// and fails if any is in more than one of them or in none.
func casesAccountedFor(t *testing.T, ctx *World, scientists ...entity.Entity) int {
	t.Helper()

	seen := map[entity.Entity]string{}
	note := func(object entity.Entity, where string) {
		_, again := seen[object]
		require.False(t, again, "a case is in two places: %s and %s", seen[object], where)
		seen[object] = where
	}

	for _, scientist := range scientists {
		inventory, _ := ctx.InventoryComponentManager.GetComponent(scientist)
		for _, object := range inventory.Items {
			note(object, "an inventory")
		}
	}
	for _, locker := range ctx.lockers {
		for _, slot := range locker.slots {
			if slot.Filled {
				note(slot.Object, "a locker")
			}
		}
	}
	for _, object := range ctx.ObjectCollection.Entities() {
		if _, ok := ctx.PhysicsComponentManager.GetComponent(object); ok {
			note(object, "the floor")
		}
	}

	for _, object := range ctx.ObjectCollection.Entities() {
		component, _ := ctx.ObjectComponentManager.GetComponent(object)
		_, placed := seen[object]
		require.True(t, placed || component.Kind != ObjectCase, "a case is nowhere")
	}

	return len(seen)
}

func TestACaseIsPutInALockerAndTakenOutAgain(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	other := otherScientist(ctx)
	moveTo(t, ctx, other, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))

	floor := CreateObject(ctx, ObjectCase, maps.TileCenter(4, 9))
	require.True(t, PickUp(ctx, player, floor))
	require.Equal(t, 1, casesAccountedFor(t, ctx, player, other))

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableLocker, target.Kind)
	assert.Equal(t, []Choice{{ActionOpenLocker, true}}, Choices(ctx, player, target), "the ring is one place, the panel")
	assert.Equal(t, []Choice{{ActionStow, true}, {ActionRetrieve, false}}, lockerWork(nil, ctx, player, target))

	assert.False(t, Interact(ctx, player, target, ActionOpenLocker), "the world has nothing to do for Open: the client shows the panel")
	require.True(t, Interact(ctx, player, target, ActionStow))
	assert.Equal(t, []entity.Entity{floor}, ctx.LockerHolds(lockerTile))
	assert.Equal(t, 1, casesAccountedFor(t, ctx, player, other), "one case, now in the locker")
	assert.Equal(t, []Choice{{ActionStow, false}, {ActionRetrieve, true}}, lockerWork(nil, ctx, player, target), "nothing is left to put in")

	// Someone who did not do it can say where it went, and can take it
	component, _ := ctx.ObjectComponentManager.GetComponent(floor)
	assert.True(t, component.Carried)
	interaction, _ := ctx.InteractionComponentManager.GetComponent(other)
	assert.Zero(t, interaction.CooldownTimer)
	otherTarget, ok := InteractableInReachOf(ctx, other)
	require.True(t, ok)
	require.True(t, Interact(ctx, other, otherTarget, ActionRetrieve))
	assert.Empty(t, ctx.LockerHolds(lockerTile))
	inventory, _ := ctx.InventoryComponentManager.GetComponent(other)
	assert.Equal(t, []entity.Entity{floor}, inventory.Items)
	assert.Equal(t, 1, casesAccountedFor(t, ctx, player, other))
}

func TestALockerRefusesWhatItCannotHoldOrYouCannotCarry(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Fixtures.LockerCapacity = 1
	ctx.Tuning.Body.InventoryCapacity = 1

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	_, ok := CreateCarriedObject(ctx, ObjectCase, player)
	require.True(t, ok)

	require.True(t, Stow(ctx, player, lockerTile))
	_, ok = CreateCarriedObject(ctx, ObjectCase, player)
	require.True(t, ok)

	assert.False(t, Stow(ctx, player, lockerTile), "the locker is full: a deposit made twice")
	assert.Len(t, ctx.LockerHolds(lockerTile), 1)
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	assert.Len(t, inventory.Items, 1)

	assert.False(t, Retrieve(ctx, player, lockerTile), "no room to carry it")
	assert.Len(t, ctx.LockerHolds(lockerTile), 1)

	assert.False(t, Stow(ctx, player, maps.Tile{Row: 1, Col: 1}), "there is no locker there")

	// Nothing is taken from a fallen scientist's side of it either
	Damage(ctx, player, 1000)
	assert.False(t, Retrieve(ctx, player, lockerTile))
}

func TestStockPutsANewObjectInALocker(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Fixtures.LockerCapacity = 2

	assert.True(t, ctx.Stock(lockerTile, ObjectCase))
	assert.True(t, ctx.Stock(lockerTile, ObjectCharge))
	assert.False(t, ctx.Stock(lockerTile, ObjectCase), "full")
	assert.False(t, ctx.Stock(maps.Tile{Row: 1, Col: 1}, ObjectCase), "no locker")
	assert.Len(t, ctx.LockerHolds(lockerTile), 2)
}

func TestALockerOrTerminalGoesOnFreeFloorOnce(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	assert.ErrorAs(t, ctx.AddLocker(maps.Tile{Row: 0, Col: 0}), &FixtureProblem{}, "not floor")
	require.NoError(t, ctx.AddLocker(lockerTile))
	assert.Error(t, ctx.AddLocker(lockerTile), "twice")
	assert.Error(t, ctx.AddTerminal(lockerTile), "a terminal on a locker")
	require.NoError(t, ctx.AddTerminal(terminalTile))
	assert.Error(t, ctx.AddLocker(terminalTile), "a locker on a terminal")

	assert.Len(t, ctx.Lockers(), 1)
	assert.Len(t, ctx.Terminals(), 1)
}

func TestATerminalListsTheRolesOfTheBaseUntilTheReaderGoesAway(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddTerminal(terminalTile))

	player := CreatePlayer(ctx, maps.TileCenter(terminalTile.Row, terminalTile.Col-1))
	require.True(t, GiveBadge(ctx, player, RoleScientist))

	_, reading := ctx.TerminalReading()
	assert.False(t, reading, "nothing is shown before a look")

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableTerminal, target.Kind)
	assert.Equal(t, []Choice{{ActionLookUp, true}}, Choices(ctx, player, target))
	require.True(t, Interact(ctx, player, target, ActionLookUp))

	lines, reading := ctx.TerminalReading()
	require.True(t, reading)
	assert.Equal(t, []string{"Scientist: 1 in the base, goes anywhere"}, lines)

	cooldown := NewInteractionCooldownSystem(ctx)
	cooldown.Process(10)
	_, reading = ctx.TerminalReading()
	assert.True(t, reading, "while the player stays")

	moveTo(t, ctx, player, maps.TileCenter(9, 3))
	cooldown.Process(10)
	_, reading = ctx.TerminalReading()
	assert.False(t, reading, "put away when the player is out of reach")
}

func TestAnNpcLookingUpATerminalShowsThePlayerNothing(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddTerminal(terminalTile))

	CreatePlayer(ctx, maps.TileCenter(9, 3))
	other := otherScientist(ctx)

	assert.True(t, LookUp(ctx, other, terminalTile))
	_, reading := ctx.TerminalReading()
	assert.False(t, reading)
	assert.False(t, LookUp(ctx, other, maps.Tile{Row: 1, Col: 1}), "no terminal there")
}
