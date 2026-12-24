package systems_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sceneLog is what the scenes of a world announced, each with the clock it was announced at.
type sceneLog struct {
	ctx    *world.World
	lines  []string
	starts []string
	ends   []world.SceneEndedEvent
}

func listenToScenes(ctx *world.World) *sceneLog {
	log := &sceneLog{ctx: ctx}
	ctx.SceneStarted.Subscribe(func(e world.SceneStartedEvent) { log.starts = append(log.starts, e.Scene) })
	ctx.SceneLine.Subscribe(func(e world.SceneLineEvent) {
		log.lines = append(log.lines, fmt.Sprintf("%d %s", ctx.Clock(), e.Text))
	})
	ctx.SceneEnded.Subscribe(func(e world.SceneEndedEvent) { log.ends = append(log.ends, e) })

	return log
}

// defaultLevelWithScenes is the default level as a new game from the main menu plays it.
func defaultLevelWithScenes(t *testing.T) (*world.World, *system.Manager) {
	t.Helper()

	defaultLevel := level.Default()
	defaultLevel.PlayScenes = true
	ctx := world.New(defaultLevel.TileMap, navmesh.Construct(defaultLevel.TileMap))
	manager := system.NewManager()
	systems.Add(manager, ctx)
	require.Empty(t, level.Populate(ctx, defaultLevel))
	manager.Init()

	return ctx, manager
}

func run(manager *system.Manager, ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		manager.Process(constants.StepMs)
	}
}

func TestTheDefaultLevelPlaysNoSceneUnlessAsked(t *testing.T) {
	ctx, manager, defaultLevel := populatedDefaultLevel(t)
	require.NotEmpty(t, defaultLevel.Scenes)

	run(manager, 1000)
	assert.Empty(t, ctx.Scenes.All)
	assert.Empty(t, ctx.Scenes.Running)
}

// The opening plays out whole in about eight seconds: Patient Zero's line, then the nearest
// scientist's, who is sent over and goes back to their routine. The tutorial follows it, and each
// of its prompts is shown until the player does what it asks.
func TestANewGameOfTheDefaultLevelPlaysTheOpeningAndThenTheTutorial(t *testing.T) {
	ctx, manager := defaultLevelWithScenes(t)
	log := listenToScenes(ctx)

	run(manager, 12_000)
	require.Equal(t, []string{level.SceneOpening, level.SceneTutorialInfect}, log.starts)
	require.Equal(t, []world.SceneEndedEvent{{Scene: level.SceneOpening}}, log.ends, "the opening ended whole")
	require.Len(t, log.lines, 3)
	assert.True(t, strings.HasSuffix(log.lines[0], "Operations hub. My head is splitting."))

	player, _ := ctx.Controlled()
	identity, _ := ctx.IdentityComponentManager.GetComponent(player)
	assert.True(t, strings.HasSuffix(log.lines[1], identity.First+", you look awful. Get some rest."), log.lines[1])
	assert.True(t, strings.HasSuffix(log.lines[2], "Hold E near a scientist and choose Infect."))

	var at int64
	_, err := fmt.Sscanf(log.lines[1], "%d", &at)
	require.NoError(t, err)
	assert.Less(t, at, int64(8_000), "the colleague's line is said within the eight seconds")

	assert.True(t, doorsLocked(ctx), "the doors are locked while the tutorial runs")
	run(manager, 5_000)
	assert.Len(t, log.lines, 3, "and is shown until the player infects someone")

	// The player's body is put beside a scientist and begins to infect them
	target := nearestUninfected(t, ctx, player)
	place(t, ctx, player, target)
	require.True(t, world.StartInfection(ctx, player, target))
	run(manager, 4*constants.StepMs)

	assert.Equal(t, []string{level.SceneOpening, level.SceneTutorialInfect, level.SceneTutorialSwitch}, log.starts)
	require.Len(t, log.lines, 4)
	assert.True(t, strings.HasSuffix(log.lines[3], "Press Q to move into another host."))

	run(manager, 3_000)
	assert.Len(t, ctx.Scenes.Running, 1, "the second is shown until the player switches")

	host := otherHost(t, ctx, player)
	require.True(t, world.Possess(ctx, player, host))
	run(manager, 4*constants.StepMs)

	assert.Empty(t, ctx.Scenes.Running)
	assert.Empty(t, ctx.Scenes.Lines)
	assert.False(t, doorsLocked(ctx), "and given back when it is done")
}

// The first time the player's body enters the ward of the medbay, the nearest scientist turns to
// them and says a line; the second time, nothing is said.
func TestEnteringTheWardOfTheDefaultLevelPlaysItsBeatOnce(t *testing.T) {
	ctx, manager := defaultLevelWithScenes(t)
	log := listenToScenes(ctx)
	player, _ := ctx.Controlled()

	run(manager, 12_000)
	before := len(log.lines)

	teleport(t, ctx, player, maps.TileCenter(30, 20))
	run(manager, 500)

	require.Contains(t, log.starts, level.SceneWard)
	require.Len(t, log.lines, before+1)
	identity, _ := ctx.IdentityComponentManager.GetComponent(player)
	assert.True(t, strings.HasSuffix(log.lines[before], "Back again, "+identity.First+"? Sit down, I'll find you a bed."), log.lines[before])

	teleport(t, ctx, player, maps.TileCenter(25, 20))
	run(manager, 500)
	teleport(t, ctx, player, maps.TileCenter(30, 20))
	run(manager, 4_000)
	assert.Len(t, log.lines, before+1, "once")
}

func nearestUninfected(t *testing.T, ctx *world.World, player entity.Entity) entity.Entity {
	t.Helper()

	from := bodyOf(t, ctx, player).Position
	var nearest entity.Entity
	best := float32(-1)
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if scientist == player || ctx.Infected(scientist) {
			continue
		}

		if distance := bodyOf(t, ctx, scientist).Position.Sub(from).Len(); best < 0 || distance < best {
			nearest, best = scientist, distance
		}
	}
	require.GreaterOrEqual(t, best, float32(0))

	return nearest
}

func otherHost(t *testing.T, ctx *world.World, player entity.Entity) entity.Entity {
	t.Helper()

	for _, scientist := range ctx.ScientistCollection.Entities() {
		if scientist != player && ctx.Infected(scientist) && !ctx.Fallen(scientist) {
			return scientist
		}
	}
	require.Fail(t, "no other host")

	return entity.Entity{}
}

// place puts a body beside another, a little over a half a tile to its west.
func place(t *testing.T, ctx *world.World, body, beside entity.Entity) {
	t.Helper()

	to := bodyOf(t, ctx, beside).Position
	to.X -= constants.TileSize / 2
	teleport(t, ctx, body, to)
}

func bodyOf(t *testing.T, ctx *world.World, body entity.Entity) *physics.Body {
	t.Helper()

	component, ok := ctx.PhysicsComponentManager.GetComponent(body)
	require.True(t, ok)

	return component.Body
}

// teleport puts a body at a point, at rest.
func teleport(t *testing.T, ctx *world.World, body entity.Entity, to math.Vector) {
	t.Helper()

	physicsBody := bodyOf(t, ctx, body)
	physicsBody.Position, physicsBody.LinearVelocity = to, math.Vector{}
}

// doorsLocked is true while the tutorial holds doors it locked.
func doorsLocked(ctx *world.World) bool {
	return len(ctx.Scenes.LockedDoors) > 0
}

// lockedCount is how many doors of the world are locked.
func lockedCount(ctx *world.World) int {
	count := 0
	for _, door := range ctx.DoorCollection.Entities() {
		if component, ok := ctx.DoorComponentManager.GetComponent(door); ok && component.Locked {
			count++
		}
	}

	return count
}

func TestTheTutorialLocksTheDoorsUntilItIsDone(t *testing.T) {
	ctx, manager := defaultLevelWithScenes(t)
	player, _ := ctx.Controlled()

	before := lockedCount(ctx)
	run(manager, 12_000)
	require.True(t, doorsLocked(ctx), "locked once the tutorial begins")
	require.Greater(t, lockedCount(ctx), before)

	target := nearestUninfected(t, ctx, player)
	place(t, ctx, player, target)
	require.True(t, world.StartInfection(ctx, player, target))
	run(manager, 4*constants.StepMs)
	assert.True(t, doorsLocked(ctx), "still locked for the second prompt")

	require.True(t, world.Possess(ctx, player, otherHost(t, ctx, player)))
	run(manager, 4*constants.StepMs)
	assert.False(t, doorsLocked(ctx), "given back when the player has switched")
	assert.Equal(t, before, lockedCount(ctx), "and those that were locked before stay so")
}

func TestSkippingTheTutorialGivesBackTheDoorsAndEndsIt(t *testing.T) {
	ctx, manager := defaultLevelWithScenes(t)
	log := listenToScenes(ctx)

	run(manager, 12_000)
	require.True(t, doorsLocked(ctx))
	require.True(t, ctx.SceneSkippable())

	ctx.SkipScene()
	run(manager, 1_000)

	assert.False(t, doorsLocked(ctx))
	assert.False(t, ctx.SceneSkippable())
	assert.Empty(t, ctx.Scenes.Running, "the second prompt does not follow a skipped first")
	assert.Equal(t, []string{level.SceneOpening, level.SceneTutorialInfect}, log.starts)
}

func TestSkippingTheOpeningStillPlaysTheTutorial(t *testing.T) {
	ctx, manager := defaultLevelWithScenes(t)
	log := listenToScenes(ctx)

	run(manager, 1_000)
	ctx.SkipScene()
	run(manager, 1_000)

	assert.Equal(t, []string{level.SceneOpening, level.SceneTutorialInfect}, log.starts)
	assert.True(t, doorsLocked(ctx))
}
