package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The player works at the door of an air lock from its menu: Open is the third place of its ring,
// Close the fourth, and Override the last, and each is chosen by letting go of the key over it.
func TestInteractionSystemOpensAndClosesTheDoorOfAnAirLockFromTheMenu(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	ctx := client.NewGameContext(clienttest.EngineContext(), tileMap, navmesh.Construct(tileMap))
	level.Populate(ctx.World, level.Level{
		TileMap:  tileMap,
		Player:   maps.TileCenter(2, 3),
		AirLocks: []maps.Tile{maps.AirLockTestChamber},
		Switches: []maps.Tile{{Row: 1, Col: 3}},
	})

	door := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}

	s := newInteractionSystem(ctx)
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, world.InteractableDoorway, ctx.InteractionMenu.Target.Kind)
	assert.Equal(t, []world.Choice{
		{Action: world.ActionLockDoor, Enabled: true},
		{Action: world.ActionUnlockDoor, Enabled: false},
		{Action: world.ActionOpenDoor, Enabled: true},
		{Action: world.ActionCloseDoor, Enabled: false},
		{Action: world.ActionOverrideDoor, Enabled: false},
	}, ctx.InteractionMenu.Choices)

	// Open is below and to the right of the middle of the doorway: a ring of five has its places
	// at 72 degrees from one another, clockwise from the top
	center := ctx.InteractionMenu.Target.Position
	choose(ctx, s, center.X+24, center.Y+32)
	assert.True(t, ctx.World.DoorHeld(door))

	s.Process(ctx.Tuning.Body.InteractionCooldownMs)
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, world.Choice{Action: world.ActionCloseDoor, Enabled: true}, ctx.InteractionMenu.Choices[3])

	// Close is below and to the left of it
	choose(ctx, s, center.X-24, center.Y+32)
	assert.False(t, ctx.World.DoorHeld(door))
}

// Letting go on a choice that is grey is asked of the world, which announces a door of an air lock
// refusing it, and does nothing else.
func TestInteractionSystemAnnouncesAnAirLockDoorRefusingAGreyChoice(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	ctx := client.NewGameContext(clienttest.EngineContext(), tileMap, navmesh.Construct(tileMap))
	level.Populate(ctx.World, level.Level{
		TileMap:  tileMap,
		Player:   maps.TileCenter(2, 3),
		AirLocks: []maps.Tile{maps.AirLockTestChamber},
	})

	var refused []world.DoorRefusedEvent
	ctx.DoorRefused.Subscribe(func(e world.DoorRefusedEvent) { refused = append(refused, e) })

	inner := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
	outer := maps.EdgeRef{Row: 2, Col: 5, Edge: maps.EastEdge}
	require.True(t, world.SetDoorHeld(ctx.World, outer, true))

	s := newInteractionSystem(ctx)
	require.True(t, openMenu(ctx, s))
	require.False(t, ctx.InteractionMenu.Choices[2].Enabled, "Open is grey while the other doorway is asked for")

	center := ctx.InteractionMenu.Target.Position
	choose(ctx, s, center.X+24, center.Y+32)

	assert.Equal(t, []world.DoorRefusedEvent{{EdgeRef: inner, By: ctx.PlayerCollection.Entities()[0]}}, refused)
	assert.False(t, ctx.World.DoorHeld(inner))
}
