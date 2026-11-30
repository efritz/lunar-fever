package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// deathScene is a world over one open room, updated by every system of the world in the
// order the game and the simulator run them. The tests of each system call its helpers; these
// follow a death through all of them: the damage, the health system that lays the body down,
// the physics that the body then takes part in, and the npcs that move around it.
type deathScene struct {
	*worldtest.Scene
	deaths *deathRecorder
}

func newDeathScene(t *testing.T) *deathScene {
	t.Helper()

	tileMap := maps.NewTileMap(14, 14)
	for row := 1; row <= 12; row++ {
		for col := 1; col <= 12; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	scene := worldtest.NewScene(tileMap)

	deaths := &deathRecorder{}
	scene.World.EntityDied.Subscribe(deaths.onEntityDeath)

	return &deathScene{Scene: scene, deaths: deaths}
}

func TestNpcThatDiesOnItsWayStaysWhereItFell(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.AddNpc(worldtest.V(150, 400))

	npc.SendTo(scene.World, worldtest.V(650, 400))
	scene.Run(1000)
	require.Greater(t, actor.Component.Body.Position.X, float32(200), "the npc set off")
	require.Greater(t, actor.Component.Body.LinearVelocity.Len(), float32(0))

	world.Damage(scene.World, actor.Entity, 60)
	scene.Run(500)
	assert.Empty(t, scene.deaths.deaths)
	assert.Equal(t, constants.KindScientist, actor.Component.Body.Name, "a hurt npc walks on")
	assert.NotNil(t, actor.Path.Target)

	world.Damage(scene.World, actor.Entity, 60)
	require.Equal(t, constants.BodyFallenScientist, actor.Component.Body.Name)
	fell := actor.Component.Body.Position

	scene.Run(3000)
	mathtest.AssertVectorNear(t, fell, actor.Component.Body.Position, 1e-3, "the body lies where it fell")
	assert.Equal(t, math.Vector{}, actor.Component.Body.LinearVelocity)
	assert.Nil(t, actor.Path.Target, "it has given up where it was going")
	assert.Empty(t, actor.Path.Waypoints)
	assert.Zero(t, actor.Path.StuckMs, "an npc that is going nowhere is not stuck")

	// It does not answer to being sent somewhere else, or to being hit again
	npc.SendTo(scene.World, worldtest.V(150, 700))
	world.Damage(scene.World, actor.Entity, 60)
	scene.Run(3000)
	mathtest.AssertVectorNear(t, fell, actor.Component.Body.Position, 1e-3)
	assert.Nil(t, actor.Path.Target)
	assert.Len(t, scene.deaths.deaths, 1, "the death is announced once")

	bounds, ok := scene.World.BodyIndex.Bounds(actor.Entity)
	require.True(t, ok)
	assert.Equal(t, actor.Component.Body.CoverBound(), bounds, "the bodies around it are found against the body lying down")
}

func TestNpcWalksAroundAFallenScientist(t *testing.T) {
	scene := newDeathScene(t)
	fallen := scene.AddNpc(worldtest.V(400, 400))
	walker := scene.AddNpc(worldtest.V(150, 400))
	target := worldtest.V(650, 400)

	scene.Run(100)
	world.Damage(scene.World, fallen.Entity, 200)
	require.Equal(t, constants.BodyFallenScientist, fallen.Component.Body.Name)
	fell := fallen.Component.Body.Position

	// The body lies across the straight line from the walker to where it is sent
	lying := fallen.Component.Body.CoverBound()
	require.Less(t, lying.Min.Y, float32(400))
	require.Greater(t, lying.Max.Y, float32(400))

	farthestFromLine := float32(0)
	deepestOverlap := float32(0)
	npc.SendTo(scene.World, target)
	scene.Run(15000, func() {
		position := walker.Component.Body.Position
		farthestFromLine = max(farthestFromLine, position.Y-400, 400-position.Y)

		// How far the walker's collider reaches into the bounds of the body
		lying := fallen.Component.Body.CoverBound()
		reach := min(position.X+constants.AgentApothem-lying.Min.X, lying.Max.X-(position.X-constants.AgentApothem))
		if position.Y > lying.Min.Y && position.Y < lying.Max.Y {
			deepestOverlap = max(deepestOverlap, reach)
		}
	})

	assert.Less(t, walker.Component.Body.Position.Sub(target).Len(), float32(constants.TileSize), "the walker got to where it was sent")
	assert.Nil(t, walker.Path.Target)
	assert.Greater(t, farthestFromLine, float32(constants.AgentApothem), "it left the straight line to get there")
	assert.Less(t, deepestOverlap, float32(constants.AgentApothem)/2, "it did not walk through the body")

	assert.Less(t, fallen.Component.Body.Position.Sub(fell).Len(), float32(constants.AgentApothem)/2, "the body was not pushed along")
	assert.Equal(t, constants.BodyFallenScientist, fallen.Component.Body.Name)
	assert.Len(t, scene.deaths.deaths, 1)
}
