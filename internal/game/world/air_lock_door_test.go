package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestADoorMadeADoorOfAnAirLockIsAnAirLockDoor(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	assert.False(t, ctx.IsAirLockDoor(doorIn), "a door is an ordinary one before it is a door of an air lock")

	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	assert.True(t, ctx.IsAirLockDoor(doorIn))
	assert.True(t, ctx.IsAirLockDoor(doorOut))
	assert.False(t, ctx.IsAirLockDoor(maps.EdgeRef{Row: 1, Col: 3, Edge: maps.EastEdge}), "a wall is no door")

	// Every body of the door is in the group, so whoever holds a body asks the same question
	for _, body := range ctx.edgeBodies[doorOut] {
		assert.True(t, ctx.GroupManager.HasGroup(body, constants.GroupAirLockDoor))
		assert.True(t, ctx.GroupManager.HasGroup(body, constants.KindDoor), "and is a door still")
	}
}

func TestAnOrdinaryDoorAndASwitchDoorAreNoAirLockDoors(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))

	assert.True(t, ctx.doorOnComponent(t, doorIn).Operated)
	assert.False(t, ctx.IsAirLockDoor(doorIn), "a door with a switch is operated and is no air lock door")
	assert.False(t, ctx.IsAirLockDoor(doorOut))
}

func TestADoorOfAnAirLockStaysOneAfterItsAirLockIsGone(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	require.Empty(t, ctx.AirLocks())

	assert.True(t, ctx.IsAirLockDoor(doorOut))
	assert.True(t, ctx.doorOnComponent(t, doorOut).Operated)
	assert.False(t, ctx.IsAirLockDoor(doorIn), "a door that is gone is no door")
}

// One door of an air lock breached leaves the other operated: it does not open for a scientist
// at it, and opens when it is asked, with no chamber to refuse it.
func TestTheOtherDoorOfABreachedAirLockOpensOnlyWhenAsked(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	require.Empty(t, ctx.AirLocks())

	player := CreatePlayer(ctx, maps.TileCenter(2, 5))
	opener := NewDoorOpenerSystem(ctx)

	opener.Process(16)
	assert.False(t, doorOpen(t, ctx, doorOut), "a scientist at it does not open it")

	target, ok := InteractableInReachOf(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableDoorway, target.Kind)
	assert.Equal(t, "Air lock door", NameOf(ctx, target))
	assert.Contains(t, Choices(ctx, player, target), Choice{Action: ActionOpenDoor, Enabled: true})
	assert.Contains(t, Choices(ctx, player, target), Choice{Action: ActionOverrideDoor, Enabled: false}, "a keycard is not needed")

	require.True(t, Interact(ctx, player, target, ActionOpenDoor))
	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorOut), "it opens when asked")

	// It shuts when asked, once nobody is in it
	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.Position = maps.TileCenter(2, 8)
	require.True(t, SetDoorHeld(ctx, doorOut, false))
	opener.Process(16)
	assert.False(t, doorOpen(t, ctx, doorOut))

	// And can still be locked
	require.True(t, SetDoorLocked(ctx, doorOut, true))
	assert.False(t, SetDoorHeld(ctx, doorOut, true))
}

func TestALoneAirLockDoorKeepsItsHoldAndIsFoundByItsNode(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.True(t, SetDoorHeld(ctx, doorOut, true))

	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	assert.True(t, ctx.DoorHeld(doorOut), "what it was asked is what it was asked")

	var doorways []maps.EdgeRef
	for node := range ctx.Base.NavigationGraph.Nodes {
		if edge, ok := ctx.AirLockDoorwayAt(node); ok {
			doorways = append(doorways, edge)
		}
	}
	assert.Equal(t, []maps.EdgeRef{doorOut}, doorways, "an npc on its way opens it as it does a door of an air lock")
}
