package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// reactionScene is the test scene with its npc in room C, beside the wall stub of the room, and the
// movement system started, so that it hears an npc become wary.
func reactionScene(t *testing.T) (*testScene, *[]world.NpcReactedEvent) {
	t.Helper()

	scene, movement := testMovementSystem(t)
	movement.Init()
	scene.npc.component.Body.Position = maps.TileCenter(9, 7)

	var reacted []world.NpcReactedEvent
	scene.ctx.NpcReacted.Subscribe(func(e world.NpcReactedEvent) { reacted = append(reacted, e) })

	return scene, &reacted
}

func becomesWary(scene *testScene, cause world.Cause) {
	scene.ctx.NpcWary.Publish(world.NpcWaryEvent{Observer: scene.npc.entity, Cause: cause})
}

// The alarm at (9, 5) is two tiles from the npc but behind the stub, and the one at (12, 9) is
// further as the crow flies and nearer to walk to.
func TestAnNpcWaryOfWhatItSawGoesToRaiseTheAlarmNearestToWalkTo(t *testing.T) {
	scene, reacted := reactionScene(t)
	behind, open := maps.Tile{Row: 9, Col: 5}, maps.Tile{Row: 12, Col: 9}
	require.NoError(t, scene.ctx.AddAlarm(behind))
	require.NoError(t, scene.ctx.AddAlarm(open))

	becomesWary(scene, world.CauseRunning)

	require.Len(t, *reacted, 1)
	assert.Equal(t, world.NpcReactedEvent{Npc: scene.npc.entity, Reaction: world.ReactionAlarm, Tile: open}, (*reacted)[0])
	assert.Equal(t, world.InteractableAlarm, scene.npc.path.Work.Target.Kind)
	assert.Equal(t, open, scene.npc.path.Work.Target.Tile)
	assert.Equal(t, world.ActionRaiseAlarm, scene.npc.path.Work.Action)
	assert.Equal(t, WorkWalking, scene.npc.path.Work.State)
}

func TestAnNpcWaryOfNothingItSawDoesNotReact(t *testing.T) {
	scene, reacted := reactionScene(t)
	require.NoError(t, scene.ctx.AddAlarm(maps.Tile{Row: 12, Col: 9}))

	becomesWary(scene, world.CauseNone)

	assert.Empty(t, *reacted, "made wary by a watcher near it or the console, it has nothing to report")
	assert.Nil(t, scene.npc.path.Target)
}

func TestAnNpcInABaseWithNoAlarmDoesNotReact(t *testing.T) {
	scene, reacted := reactionScene(t)

	becomesWary(scene, world.CauseRunning)

	assert.Empty(t, *reacted)
	assert.Nil(t, scene.npc.path.Target)
}

// An alarm that is raised is answered already, and raising it again does nothing: a wary npc walks to
// the nearest that is not raised, though it is the longer walk.
func TestAWaryNpcWalksToTheNearestAlarmThatIsNotRaised(t *testing.T) {
	scene, reacted := reactionScene(t)
	near, far := maps.Tile{Row: 12, Col: 9}, maps.Tile{Row: 1, Col: 8}
	require.NoError(t, scene.ctx.AddAlarm(near))
	require.NoError(t, scene.ctx.AddAlarm(far))
	require.True(t, world.RaiseAlarm(scene.ctx, scene.npc.entity, near))

	becomesWary(scene, world.CauseRunning)

	require.Len(t, *reacted, 1)
	assert.Equal(t, far, (*reacted)[0].Tile)
	assert.Equal(t, far, scene.npc.path.Work.Target.Tile)
}

func TestAWaryNpcWhoseEveryAlarmIsRaisedDoesNotReact(t *testing.T) {
	scene, reacted := reactionScene(t)
	tile := maps.Tile{Row: 12, Col: 9}
	require.NoError(t, scene.ctx.AddAlarm(tile))
	require.True(t, world.RaiseAlarm(scene.ctx, scene.npc.entity, tile))

	becomesWary(scene, world.CauseRunning)

	assert.Empty(t, *reacted, "as in a base with no alarm")
	assert.Nil(t, scene.npc.path.Target)
}

func TestAnAnswererWaryForTheAlarmDoesNotReact(t *testing.T) {
	scene, reacted := reactionScene(t)
	require.NoError(t, scene.ctx.AddAlarm(maps.Tile{Row: 12, Col: 9}))

	becomesWary(scene, world.CauseAlarm)

	assert.Empty(t, *reacted, "an alarm says that something is wrong, and it saw nothing itself")
	assert.Nil(t, scene.npc.path.Target)
}

func TestEveryCauseSaysWhetherItIsReportable(t *testing.T) {
	for _, cause := range world.Causes() {
		_, ok := reportable[cause]
		assert.True(t, ok, "cause %d has no entry in reportable", cause)
	}

	assert.Len(t, reportable, len(world.Causes()), "and no entry is of a cause that is not")
}
