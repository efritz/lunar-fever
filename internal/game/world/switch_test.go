package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// switchTile is a tile of room A of the air lock test map, beside doorIn.
var switchTile = maps.Tile{Row: 1, Col: 3}

func doorOpen(t *testing.T, ctx *World, edge maps.EdgeRef) bool {
	t.Helper()

	bodies := ctx.edgeBodies[edge]
	require.NotEmpty(t, bodies)

	component, ok := ctx.PhysicsComponentManager.GetComponent(bodies[0])
	require.True(t, ok)

	return component.CollisionsDisabled
}

func TestASwitchIsPairedWithTheNearestDoorway(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())

	require.NoError(t, ctx.AddSwitch(switchTile))
	require.Len(t, ctx.Switches(), 1)
	assert.Equal(t, doorIn, ctx.Switches()[0].Door)

	// The far side of room B is nearer to the other door
	require.NoError(t, ctx.AddSwitch(maps.Tile{Row: 1, Col: 6}))
	assert.Equal(t, doorOut, ctx.Switches()[1].Door)

	assert.True(t, ctx.doorOnComponent(t, doorIn).Operated)
}

func (w *World) doorOnComponent(t *testing.T, edge maps.EdgeRef) *DoorComponent {
	t.Helper()

	component, ok := w.doorOn(edge)
	require.True(t, ok)

	return component
}

func TestASwitchWithNoDoorwayNearIsAProblem(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	tileMap.AddFloor(0, 0)
	ctx := newAirLockWorld(tileMap)

	// Corner of a map 10 tiles across, more than six tiles from either doorway
	far := maps.Tile{Row: 4, Col: 0}
	tileMap.AddFloor(far.Row, far.Col)
	assert.ErrorAs(t, ctx.AddSwitch(maps.Tile{Row: 40, Col: 40}), &SwitchProblem{})
	assert.Empty(t, ctx.Switches())
}

func TestAnOperatedDoorOpensForTheSwitchAndNotForSomeoneNear(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))
	require.NoError(t, ctx.AddSwitch(switchTile))
	opener := NewDoorOpenerSystem(ctx)

	opener.Process(16)
	assert.False(t, doorOpen(t, ctx, doorIn), "a scientist at an operated door does not open it")

	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorIn), "it opens when it is held")

	// Walk away: it stays open until it is let go of
	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.Position = maps.TileCenter(2, 8)
	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorIn))

	require.True(t, SetDoorHeld(ctx, doorIn, false))
	opener.Process(16)
	assert.False(t, doorOpen(t, ctx, doorIn), "and shuts when it is not")
}

func TestADoorThatIsNotOperatedStillOpensByBeingNear(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	CreatePlayer(ctx, maps.TileCenter(2, 5))
	require.NoError(t, ctx.AddSwitch(switchTile))

	NewDoorOpenerSystem(ctx).Process(16)
	assert.True(t, doorOpen(t, ctx, doorOut), "the door of no switch opens as it did")
	assert.False(t, SetDoorHeld(ctx, doorOut, true), "and is not held")
}

func TestALockedOperatedDoorDoesNotOpen(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))

	require.True(t, SetDoorLocked(ctx, doorIn, true))
	assert.False(t, SetDoorHeld(ctx, doorIn, true))

	// Asked to open and locked since
	require.True(t, SetDoorLocked(ctx, doorIn, false))
	require.True(t, SetDoorHeld(ctx, doorIn, true))
	require.True(t, SetDoorLocked(ctx, doorIn, true))
	NewDoorOpenerSystem(ctx).Process(16)
	assert.False(t, doorOpen(t, ctx, doorIn))
}

func TestARoverHoldsAnOpenDoorOpen(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))
	CreateRover(ctx, maps.TileCenter(2, 3).Add(math.Vector{X: 32}))
	opener := NewDoorOpenerSystem(ctx)

	SetDoorHeld(ctx, doorIn, true)
	opener.Process(16)
	require.True(t, doorOpen(t, ctx, doorIn))

	SetDoorHeld(ctx, doorIn, false)
	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorIn), "a door does not shut on a rover in it")
}

func TestTheDriverOpensAndShutsADoorFromTheSwitch(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	player := CreatePlayer(ctx, maps.TileCenter(2, 2))
	rover := CreateRover(ctx, maps.TileCenter(2, 2))
	require.NoError(t, ctx.AddSwitch(switchTile))
	require.True(t, EnterRover(ctx, player, rover))

	target, ok := InteractableInReachOf(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableRover, target.Kind)

	assert.Equal(t, []Choice{
		{Action: ActionEnterRover, Enabled: false},
		{Action: ActionExitRover, Enabled: false},
		{Action: ActionOpenDoor, Enabled: true},
		{Action: ActionCloseDoor, Enabled: false},
		{Action: ActionLoad, Enabled: false},
		{Action: ActionUnload, Enabled: false},
	}, withoutExit(Choices(ctx, player, target)))

	require.True(t, Interact(ctx, player, target, ActionOpenDoor))
	assert.True(t, ctx.DoorHeld(doorIn))
	rest(ctx, player)
	assert.False(t, Interact(ctx, player, target, ActionOpenDoor), "a doorway that is held open cannot be asked again")

	require.True(t, Interact(ctx, player, target, ActionCloseDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
}

// withoutExit sets whether the rover can be exited to false: whether there is room beside it is
// not what these tests are about.
func withoutExit(choices []Choice) []Choice {
	for i := range choices {
		if choices[i].Action == ActionExitRover {
			choices[i].Enabled = false
		}
	}

	return choices
}

func TestARoverWithNoSwitchInReachCannotOperateADoor(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	player := CreatePlayer(ctx, maps.TileCenter(2, 8))
	rover := CreateRover(ctx, maps.TileCenter(2, 8))
	require.NoError(t, ctx.AddSwitch(switchTile))

	target := Interactable{Kind: InteractableRover, Entity: rover}
	choices := Choices(ctx, player, target)
	require.Len(t, choices, 6)
	assert.False(t, choices[2].Enabled)
	assert.False(t, choices[3].Enabled)
	assert.False(t, Interact(ctx, player, target, ActionOpenDoor))
}

func TestAScientistOnFootWorksAtTheSwitch(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	player := CreatePlayer(ctx, maps.TileCenter(1, 2))
	require.NoError(t, ctx.AddSwitch(switchTile))

	target, ok := InteractableInReachOf(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableSwitch, target.Kind)

	assert.Equal(t, []Choice{
		{Action: ActionOpenDoor, Enabled: true},
		{Action: ActionCloseDoor, Enabled: false},
	}, Choices(ctx, player, target))

	require.True(t, Interact(ctx, player, target, ActionOpenDoor))
	assert.True(t, ctx.DoorHeld(doorIn))
}

// newOperatedAirLock is the air lock test map with a switch on each doorway of its chamber.
func newOperatedAirLock(t *testing.T) *World {
	t.Helper()

	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	require.NoError(t, ctx.AddSwitch(switchTile))
	require.NoError(t, ctx.AddSwitch(maps.Tile{Row: 1, Col: 6}))

	return ctx
}

func TestOppositeRequestsInOneStepOpenOneSideAtMost(t *testing.T) {
	for _, order := range [][2]maps.EdgeRef{{doorIn, doorOut}, {doorOut, doorIn}} {
		ctx := newOperatedAirLock(t)
		opener := NewDoorOpenerSystem(ctx)

		first, second := order[0], order[1]
		assert.True(t, canHoldDoor(ctx, second, true))
		require.True(t, SetDoorHeld(ctx, first, true))
		assert.False(t, canHoldDoor(ctx, second, true), "Open is grey while the other doorway is held")
		assert.False(t, SetDoorHeld(ctx, second, true), "and is refused")

		for step := 0; step < 4; step++ {
			opener.Process(16)
			assert.True(t, doorOpen(t, ctx, first))
			assert.False(t, doorOpen(t, ctx, second), "step %d", step)
		}
	}
}

func TestTheOtherSideCanBeAskedOnceTheFirstIsLetGo(t *testing.T) {
	ctx := newOperatedAirLock(t)
	opener := NewDoorOpenerSystem(ctx)

	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)
	require.True(t, SetDoorHeld(ctx, doorIn, false))
	opener.Process(16)

	assert.True(t, SetDoorHeld(ctx, doorOut, true))
	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorOut))
	assert.False(t, doorOpen(t, ctx, doorIn))
}

func TestAHeldDoorOfAnAirLockCannotBeShutWithSomeoneInIt(t *testing.T) {
	ctx := newOperatedAirLock(t)
	player := CreatePlayer(ctx, maps.TileCenter(2, 1))
	opener := NewDoorOpenerSystem(ctx)

	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)
	require.True(t, doorOpen(t, ctx, doorIn))
	assert.True(t, canHoldDoor(ctx, doorIn, false), "Close is there while the doorway is clear")

	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.Position, _ = ctx.DoorwayCenter(doorIn)
	assert.False(t, canHoldDoor(ctx, doorIn, false), "and grey while a body straddles it")
	assert.False(t, SetDoorHeld(ctx, doorIn, false))
	assert.True(t, ctx.DoorHeld(doorIn))

	opener.Process(16)
	assert.True(t, doorOpen(t, ctx, doorIn))

	physicsComponent.Body.Position = maps.TileCenter(2, 8)
	assert.True(t, SetDoorHeld(ctx, doorIn, false))
	opener.Process(16)
	assert.False(t, doorOpen(t, ctx, doorIn))
}

func TestADoorOfNoAirLockOpensAndShutsWheneverItIsAsked(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))
	require.NoError(t, ctx.AddSwitch(maps.Tile{Row: 1, Col: 6}))
	player := CreatePlayer(ctx, maps.TileCenter(2, 1))

	require.True(t, SetDoorHeld(ctx, doorIn, true))
	assert.True(t, SetDoorHeld(ctx, doorOut, true), "no chamber keeps the other doorway shut")

	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.Position, _ = ctx.DoorwayCenter(doorIn)
	assert.True(t, canHoldDoor(ctx, doorIn, false))
	assert.True(t, SetDoorHeld(ctx, doorIn, false))
}
