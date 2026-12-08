package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cargoScene is a world with a parked rover at (400, 400), a scientist by it, and a crate on
// the floor against its left side.
func cargoScene(t *testing.T) (ctx *World, scientist, rover, crate entity.Entity) {
	t.Helper()

	ctx, scientist = testWorld(t)
	rover = CreateRover(ctx, v(400, 400))
	crate = CreateObject(ctx, ObjectCrate, v(400-roverHalfWidth-CrateHalfSize-2, 400))
	ctx.BodyIndex.Refresh()

	return ctx, scientist, rover, crate
}

// placesOf counts the places that hold an entity: the floor (a body), an inventory, and a
// cargo area.
func placesOf(ctx *World, object entity.Entity) int {
	places := 0
	if ctx.PhysicsComponentManager.HasComponent(object) {
		places++
	}

	holders := append(ctx.PlayerCollection.Entities(), ctx.ScientistCollection.Entities()...)
	for _, holder := range holders {
		inventory, ok := ctx.InventoryComponentManager.GetComponent(holder)
		if !ok {
			continue
		}

		for _, item := range inventory.Items {
			if item == object {
				places++
			}
		}
	}

	for _, rover := range ctx.RoverCollection.Entities() {
		for _, loaded := range Cargo(ctx, rover) {
			if loaded == object {
				places++
			}
		}
	}

	return places
}

func TestACrateByAStoppedRoverIsLoaded(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	require.Equal(t, 1, placesOf(ctx, crate))

	assert.True(t, CanLoad(ctx, scientist, crate, rover))
	require.True(t, Load(ctx, scientist, crate, rover))

	assert.Equal(t, []entity.Entity{crate}, Cargo(ctx, rover))
	assert.Equal(t, 1, placesOf(ctx, crate), "in the cargo area and nowhere else")
	component, _ := ctx.ObjectComponentManager.GetComponent(crate)
	assert.True(t, component.Carried)
}

func TestACrateIsRefusedWhenItCannotBeLoaded(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	roverComponent, _ := ctx.RoverComponentManager.GetComponent(rover)
	roverPhysics, _ := ctx.PhysicsComponentManager.GetComponent(rover)

	roverPhysics.Body.LinearVelocity = math.Vector{Y: -0.5}
	assert.False(t, Load(ctx, scientist, crate, rover), "the rover moves")
	roverPhysics.Body.LinearVelocity = math.Vector{}

	small := CreateObject(ctx, ObjectCase, v(400-roverHalfWidth-ObjectHalfSize-2, 400))
	assert.False(t, Load(ctx, scientist, small, rover), "a case is small")

	far := CreateObject(ctx, ObjectCrate, v(400-roverHalfWidth-CrateHalfSize-ctx.Tuning.Rover.LoadReach-10, 400))
	assert.False(t, Load(ctx, scientist, far, rover), "too far from the hull")

	Damage(ctx, scientist, 1000)
	assert.False(t, Load(ctx, scientist, crate, rover), "the fallen load nothing")

	assert.Empty(t, roverComponent.Cargo)
	assert.Equal(t, 1, placesOf(ctx, crate))
}

func TestTheCargoAreaFills(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	ctx.Tuning.Rover.CargoSlots = 1

	require.True(t, Load(ctx, scientist, crate, rover))
	second := CreateObject(ctx, ObjectCrate, v(400+roverHalfWidth+CrateHalfSize+2, 400))
	assert.False(t, Load(ctx, scientist, second, rover), "the slots are full")
	assert.False(t, Load(ctx, scientist, crate, rover), "it is loaded already")
}

func TestACrateIsUnloadedBesideTheRoverWhereItHasMoved(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	roverPhysics, _ := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, Load(ctx, scientist, crate, rover))

	// It moves, and then stops somewhere else (nothing integrates a velocity here)
	roverPhysics.Body.LinearVelocity = math.Vector{Y: -0.5}
	assert.False(t, Unload(ctx, scientist, rover), "the rover moves")
	assert.Equal(t, []entity.Entity{crate}, Cargo(ctx, rover))

	roverPhysics.Body.LinearVelocity = math.Vector{}
	roverPhysics.Body.Position = v(400, 100)
	ctx.BodyIndex.Refresh()
	require.True(t, CanUnload(ctx, scientist, rover))
	require.True(t, Unload(ctx, scientist, rover))

	assert.Empty(t, Cargo(ctx, rover))
	assert.Equal(t, 1, placesOf(ctx, crate))
	cratePhysics, ok := ctx.PhysicsComponentManager.GetComponent(crate)
	require.True(t, ok)
	assert.InDelta(t, roverPhysics.Body.Position.X-roverHalfWidth-roverExitGap-CrateHalfSize, cratePhysics.Body.Position.X, 0.01, "on its left")
	assert.InDelta(t, roverPhysics.Body.Position.Y, cratePhysics.Body.Position.Y, 0.01)

	assert.False(t, Unload(ctx, scientist, rover), "nothing is left")
}

func TestUnloadTakesTheLastCrateLoaded(t *testing.T) {
	ctx, scientist, rover, first := cargoScene(t)
	second := CreateObject(ctx, ObjectCrate, v(400+roverHalfWidth+CrateHalfSize+2, 400))
	require.True(t, Load(ctx, scientist, first, rover))
	require.True(t, Load(ctx, scientist, second, rover))

	require.True(t, Unload(ctx, scientist, rover))
	assert.Equal(t, []entity.Entity{first}, Cargo(ctx, rover))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(second))
}

func TestACrateIsUnloadedOnAnotherSideWhenOneIsTaken(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	require.True(t, Load(ctx, scientist, crate, rover))

	// A scientist stands where the left side is
	blocker := createScientist(ctx, v(400-roverHalfWidth-roverExitGap-CrateHalfSize, 400))
	ctx.BodyIndex.Refresh()
	require.True(t, Unload(ctx, scientist, rover))

	cratePhysics, _ := ctx.PhysicsComponentManager.GetComponent(crate)
	blockerPhysics, _ := ctx.PhysicsComponentManager.GetComponent(blocker)
	assert.Greater(t, cratePhysics.Body.Position.X, 400.0-roverHalfWidth, "not on the left")
	assert.False(t, cratePhysics.Body.CoverBound().Intersects(blockerPhysics.Body.CoverBound()))
}

func TestACrateStaysWithARoverThatIsDriven(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	require.True(t, Load(ctx, scientist, crate, rover))

	roverComponent, _ := ctx.RoverComponentManager.GetComponent(rover)
	require.True(t, EnterRover(ctx, scientist, rover))
	roverComponent.Throttle = 1
	drive(ctx, 1000)

	assert.Equal(t, []entity.Entity{crate}, Cargo(ctx, rover))
	assert.Equal(t, 1, placesOf(ctx, crate))
}

func TestCargoIsLoadedTheSameEveryTime(t *testing.T) {
	run := func() math.Vector {
		ctx, scientist, rover, crate := cargoScene(t)
		require.True(t, Load(ctx, scientist, crate, rover))
		require.True(t, Unload(ctx, scientist, rover))
		cratePhysics, _ := ctx.PhysicsComponentManager.GetComponent(crate)

		return cratePhysics.Body.Position
	}

	assert.Equal(t, run(), run())
}

func TestTheMenuOffersLoadOnACrateAndUnloadOnARover(t *testing.T) {
	ctx, player := testWorld(t)
	crate := CreateObject(ctx, ObjectCrate, v(150, 100))
	rover := CreateRover(ctx, v(150+CrateHalfSize+2+roverHalfWidth, 100))
	ctx.BodyIndex.Refresh()

	target, ok := InteractableInReachOf(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableObject, target.Kind)
	require.Equal(t, crate, target.Entity)

	assert.Equal(t, []Choice{
		{Action: ActionPickUp, Enabled: false},
		{Action: ActionArm, Enabled: false},
		{Action: ActionLoad, Enabled: true},
	}, Choices(ctx, player, target))

	require.True(t, Interact(ctx, player, target, ActionLoad))
	assert.Equal(t, []entity.Entity{crate}, Cargo(ctx, rover))

	// With the crate gone, the rover is what is in reach
	rest(ctx, player)
	target, ok = InteractableInReachOf(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableRover, target.Kind)

	choices := Choices(ctx, player, target)
	require.Len(t, choices, 5)
	assert.Equal(t, Choice{Action: ActionUnload, Enabled: true}, choices[4])

	require.True(t, Interact(ctx, player, target, ActionUnload))
	assert.Empty(t, Cargo(ctx, rover))
	assert.Equal(t, "Load", ActionLoad.Label())
	assert.Equal(t, "Unload", ActionUnload.Label())
}

func TestLoadIsGreyForAnObjectThatIsNotACrateAndForARoverThatMoves(t *testing.T) {
	ctx, player := testWorld(t)
	small := CreateObject(ctx, ObjectCase, v(150, 100))
	rover := CreateRover(ctx, v(150+ObjectHalfSize+2+roverHalfWidth, 100))
	ctx.BodyIndex.Refresh()

	choices := Choices(ctx, player, Interactable{Kind: InteractableObject, Entity: small})
	assert.False(t, choices[2].Enabled, "a case is small")

	crate := CreateObject(ctx, ObjectCrate, v(150, 200))
	roverPhysics, _ := ctx.PhysicsComponentManager.GetComponent(rover)
	roverPhysics.Body.Position = v(150+CrateHalfSize+2+roverHalfWidth, 200)
	roverPhysics.Body.LinearVelocity = math.Vector{Y: -1}
	choices = Choices(ctx, player, Interactable{Kind: InteractableObject, Entity: crate})
	assert.False(t, choices[2].Enabled, "the rover moves")
}
