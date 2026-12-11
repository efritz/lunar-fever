package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInteractableInReachIsTheNearestDoorway(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	target, ok := InteractableInReach(ctx, maps.TileCenter(3, 5))
	require.True(t, ok)
	assert.Equal(t, Interactable{Position: v(384, 224), Edge: doorAB}, target)

	// The same doorway from its other side
	target, ok = InteractableInReach(ctx, maps.TileCenter(3, 6))
	require.True(t, ok)
	assert.Equal(t, doorAB, target.Edge)

	_, ok = InteractableInReach(ctx, maps.TileCenter(3, 2))
	assert.False(t, ok, "out of reach")

	// Between the door into room B and the door down to its corridor, nearer the second
	target, ok = InteractableInReach(ctx, v(8*64+32, 5*64+20))
	require.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, target.Edge)
}

// TestAKindsRingKeepsItsLength holds, for each entry of the table of kinds, that it offers the
// same number of choices (Choices) whatever its state and whoever asks. It does not hold which
// action is in a place: that may follow the state. What the menu shows of them is MenuChoices,
// which is shorter, and is tested in menu_test.go.
func TestAKindsRingKeepsItsLength(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)
	other := patient(t, ctx)
	fallen := fallenCarrier(t, ctx, 1)
	bystander := otherScientist(ctx)

	charge := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	carriedObject, _ := CreateCarriedObject(ctx, ObjectSuit, player)
	rover := CreateRover(ctx, maps.TileCenter(5, 3))
	require.NoError(t, ctx.AddSwitch(maps.Tile{Row: 4, Col: 5}))
	breachEdge(t, ctx, wallAB)

	lockerTile, terminalTile := maps.Tile{Row: 4, Col: 7}, maps.Tile{Row: 4, Col: 8}
	require.NoError(t, ctx.AddLocker(lockerTile))
	require.NoError(t, ctx.AddTerminal(terminalTile))
	alarmTile := maps.Tile{Row: 4, Col: 10}
	require.NoError(t, ctx.AddAlarm(alarmTile))

	targets := map[InteractableKind]Interactable{
		InteractableDoorway:   {Kind: InteractableDoorway, Edge: doorAB},
		InteractableRover:     {Kind: InteractableRover, Entity: rover},
		InteractableBreach:    {Kind: InteractableBreach, Edge: wallAB},
		InteractableObject:    {Kind: InteractableObject, Entity: charge},
		InteractableFallen:    {Kind: InteractableFallen, Entity: fallen},
		InteractableInfected:  {Kind: InteractableInfected, Entity: other},
		InteractableScientist: {Kind: InteractableScientist, Entity: bystander},
		InteractableSwitch:    {Kind: InteractableSwitch, Tile: ctx.Switches()[0].Tile},
		InteractableLocker:    {Kind: InteractableLocker, Tile: lockerTile},
		InteractableTerminal:  {Kind: InteractableTerminal, Tile: terminalTile},
		InteractableCarried:   {Kind: InteractableCarried, Entity: carriedObject},
		InteractableAlarm:     {Kind: InteractableAlarm, Tile: alarmTile},
	}

	lengths := func() map[InteractableKind][]int {
		all := map[InteractableKind][]int{}
		for _, entry := range interactableKinds {
			target, ok := targets[entry.kind]
			require.True(t, ok, "a kind of the table with no target in this test: add one")

			for _, asker := range []entity.Entity{{}, player, other, fallen} {
				all[entry.kind] = append(all[entry.kind], len(Choices(ctx, asker, target)))
			}
		}

		return all
	}

	before := lengths()
	for kind, each := range before {
		assert.NotZero(t, each[0], "kind %d offers something", kind)
		for _, length := range each {
			assert.Equal(t, each[0], length, "kind %d, whoever asks", kind)
		}
	}

	// Each change of state that touches what a kind offers
	changes := []struct {
		name   string
		change func()
	}{
		{"a charge is armed", func() { Arm(ctx, charge) }},
		{"a doorway is locked", func() { SetDoorLocked(ctx, doorAB, true) }},
		{"the doorway is held", func() { SetDoorHeld(ctx, ctx.Switches()[0].Door, true) }},
		{"the player drives", func() { EnterRover(ctx, player, rover) }},
		{"the player is down", func() { Damage(ctx, player, 1000) }},
		{"the breach is sealed", func() { Seal(ctx, wallAB) }},
		{"the charge is carried", func() { PickUp(ctx, other, charge) }},
		{"the locker is stocked", func() { ctx.Stock(lockerTile, ObjectCase) }},
		{"the locker is full", func() {
			for ctx.Stock(lockerTile, ObjectCase) {
			}
		}},
		{"a terminal is read", func() { LookUp(ctx, other, terminalTile) }},
		{"an alarm is raised", func() { RaiseAlarm(ctx, other, alarmTile) }},
	}

	for _, c := range changes {
		c.change()
		assert.Equal(t, before, lengths(), c.name)
	}
}

func TestInteractableForAsksWhetherTheScientistIsFree(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	player := CreatePlayer(ctx, maps.TileCenter(3, 5))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, doorAB, target.Edge)

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)
	interaction.CooldownTimer = 100
	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "still getting over the last time")

	interaction.CooldownTimer = 0
	Damage(ctx, player, 1000)
	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "dead")

	_, ok = InteractableFor(ctx, ctx.EntityManager.Create())
	assert.False(t, ok, "not a scientist")
}

// rest lets a scientist get over the cooldown of what it did, so that the next thing it asks
// is checked on its own merits.
func rest(ctx *World, scientist entity.Entity) {
	if interaction, ok := ctx.InteractionComponentManager.GetComponent(scientist); ok {
		interaction.CooldownTimer = 0
	}
}

func TestInteractLocksAndUnlocksADoor(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	player := CreatePlayer(ctx, maps.TileCenter(3, 5))
	target, ok := InteractableInReach(ctx, maps.TileCenter(3, 5))
	require.True(t, ok)

	unlocked := []Choice{{ActionLockDoor, true}, {ActionUnlockDoor, false}, {ActionOpenDoor, false}, {ActionCloseDoor, false}, {ActionOverrideDoor, false}}
	locked := []Choice{{ActionLockDoor, false}, {ActionUnlockDoor, true}, {ActionOpenDoor, false}, {ActionCloseDoor, false}, {ActionOverrideDoor, false}}
	assert.Equal(t, unlocked, Choices(ctx, entity.Entity{}, target))

	assert.False(t, Interact(ctx, player, target, ActionUnlockDoor), "it is not locked")
	assert.True(t, Interact(ctx, player, target, ActionLockDoor))
	assert.True(t, ctx.DoorLocked(doorAB))
	assert.Equal(t, locked, Choices(ctx, entity.Entity{}, target), "the same actions in the same places")

	rest(ctx, player)
	assert.False(t, Interact(ctx, player, target, ActionLockDoor), "it is locked already")
	assert.True(t, Interact(ctx, player, target, ActionUnlockDoor))
	assert.False(t, ctx.DoorLocked(doorAB))

	assert.Equal(t, "Lock", ActionLockDoor.Label())
	assert.Equal(t, "Unlock", ActionUnlockDoor.Label())
}
