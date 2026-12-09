package sound

import (
	"testing"

	"github.com/efritz/lunar-fever/assets"
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listening returns a game with a recorder for its sounds and a cue system that is
// initialized, with the middle of the view at (1000, 1000).
func listening(t *testing.T) (*client.GameContext, *cueSystem, *audio.Recorder) {
	t.Helper()

	ctx, _ := clienttest.GameContext(t)
	recorder := clienttest.RecordAudio(ctx)
	ctx.Camera.LookAt(1000, 1000)

	s := newCueSystem(ctx)
	s.Init()

	return ctx, s, recorder
}

func at(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

// playerAt moves the player of a test game, who is the scientist it has, to a place.
func playerAt(t *testing.T, ctx *client.GameContext, position math.Vector) entity.Entity {
	t.Helper()

	player := ctx.PlayerCollection.Entities()[0]
	component, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	component.Body.Position = position

	return player
}

func TestEveryCueHasAFileThatCanBePlayed(t *testing.T) {
	for _, sound := range Sounds {
		data, err := assets.Source{}.LoadSound(string(sound))
		require.NoError(t, err, "%s: the sounds are generated and not committed, so run ./scripts/generate.sh", sound)

		clip, err := audio.DecodeWAV(data)
		require.NoError(t, err, sound)
		assert.Positive(t, clip.Len(), sound)
	}
}

func TestAWallBreachedIsHeardWhereItStood(t *testing.T) {
	ctx, _, recorder := listening(t)

	// The east edge of the tile that ends at x of 1024, close to the middle of the view
	ctx.WallBreached.Publish(world.WallBreachedEvent{EdgeRef: maps.EdgeRef{Row: 15, Col: 15, Edge: maps.EastEdge}})

	require.Len(t, recorder.Played, 1)
	played := recorder.Played[0]
	assert.Equal(t, Breach, played.Sound)
	assert.InDelta(t, 0.8, played.Volume, 0.05, "as loud as it is, nearly, from here")
	assert.Greater(t, played.Pan, float32(0), "a little to the right")
	assert.Less(t, played.Pan, float32(0.2))
}

func TestAWallBreachedOutOfHearingIsNotAskedFor(t *testing.T) {
	ctx, _, recorder := listening(t)

	ctx.WallBreached.Publish(world.WallBreachedEvent{EdgeRef: maps.EdgeRef{Row: 0, Col: 0, Edge: maps.EastEdge}})

	assert.Empty(t, recorder.Played)
}

func TestAChargeIsHeardFromTheSideItWentOffOn(t *testing.T) {
	ctx, _, recorder := listening(t)

	ctx.ChargeDetonated.Publish(world.ChargeDetonatedEvent{Position: at(700, 1000)})
	ctx.ChargeDetonated.Publish(world.ChargeDetonatedEvent{Position: at(1000, 1000)})
	ctx.ChargeDetonated.Publish(world.ChargeDetonatedEvent{Position: at(1300, 1000)})

	require.Equal(t, []audio.Sound{Explosion, Explosion, Explosion}, recorder.Sounds())
	left, middle, right := recorder.Played[0], recorder.Played[1], recorder.Played[2]

	assert.Less(t, left.Pan, float32(0))
	assert.Zero(t, middle.Pan)
	assert.Greater(t, right.Pan, float32(0))
	assert.Equal(t, float32(1), middle.Volume, "at the middle of the view it is as loud as it goes")
	assert.Less(t, left.Volume, middle.Volume, "and further off it is quieter")
	assert.InDelta(t, left.Volume, right.Volume, 1e-4, "by how far and not by which side")
}

func TestAScientistThatIsHurtCriesOutOnceAWhile(t *testing.T) {
	ctx, s, recorder := listening(t)
	scientist := playerAt(t, ctx, at(1000, 1000))

	// Being outside hurts on every update
	for range 5 {
		world.Damage(ctx.World, scientist, 1)
		s.Process(10)
	}
	assert.Equal(t, []audio.Sound{Hurt}, recorder.Sounds())

	s.Process(hurtGapMs)
	world.Damage(ctx.World, scientist, 1)
	assert.Equal(t, []audio.Sound{Hurt, Hurt}, recorder.Sounds())
}

func TestScientistsCryOutInVoicesOfTheirOwn(t *testing.T) {
	ctx, _, recorder := listening(t)
	first := playerAt(t, ctx, at(1000, 1000))
	second := npc.Create(ctx.World, npc.Spawn{Position: at(1000, 1000)})

	world.Damage(ctx.World, first, 1)
	world.Damage(ctx.World, second, 1)
	world.Damage(ctx.World, second, 1)
	require.Len(t, recorder.Played, 2, "the second of a scientist's cries is held back")

	assert.NotEqual(t, recorder.Played[0].Pitch, recorder.Played[1].Pitch)
	for _, played := range recorder.Played {
		assert.InDelta(t, 1, played.Pitch, 0.11)
	}
	assert.Equal(t, voicePitch(first.ID), recorder.Played[0].Pitch, "which is the same every time")
}

func TestABlowThatKillsIsHeardAsADeathAndNotAsAHurt(t *testing.T) {
	ctx, _, recorder := listening(t)
	scientist := playerAt(t, ctx, at(1000, 1000))

	// The health system announces the death, and it is not one of the systems of this test
	world.Damage(ctx.World, scientist, 500)
	assert.Empty(t, recorder.Played, "no cry from one who has none left")

	ctx.EntityDied.Publish(world.EntityDeathEvent{Entity: scientist})
	assert.Equal(t, []audio.Sound{Death}, recorder.Sounds())
}

func TestAnEntityThatIsGoneIsNotHeard(t *testing.T) {
	ctx, _, recorder := listening(t)

	ctx.EntityDied.Publish(world.EntityDeathEvent{Entity: ctx.EntityManager.Create()})

	assert.Empty(t, recorder.Played, "it has no body to place a sound at")
}

func TestTheRoverIsHeardHittingSomethingHard(t *testing.T) {
	ctx, s, recorder := listening(t)
	rover := world.CreateRover(ctx.World, at(1000, 1000))
	wall := ctx.EntityManager.Create()

	collide := func(speed float32) {
		ctx.EntitiesCollided.Publish(physics.EntitiesCollidedEvent{
			Entity1: rover, Entity2: wall, Normal: at(1, 0), Velocity1: at(speed, 0),
		})
	}

	collide(0.02)
	assert.Empty(t, recorder.Played, "a rover that settles against a wall is quiet")

	collide(0.35)
	require.Equal(t, []audio.Sound{Thud}, recorder.Sounds())
	assert.InDelta(t, 0.9, recorder.Played[0].Volume, 1e-4)

	collide(0.35)
	assert.Len(t, recorder.Played, 1, "and one blow is heard once")

	s.Process(thudGapMs)
	collide(0.175)
	require.Len(t, recorder.Played, 2)
	assert.InDelta(t, 0.45, recorder.Played[1].Volume, 1e-4, "a softer blow is quieter")

	assert.InDelta(t, 0.8, recorder.Played[0].Pitch, 1e-4, "and a hard one is lower")
	assert.InDelta(t, 1.0, recorder.Played[1].Pitch, 1e-4, "than a soft one")
}

func TestTheRoverIsHeardWhicheverBodyHasTheLowerId(t *testing.T) {
	ctx, _, recorder := listening(t)
	wall := ctx.EntityManager.Create()
	rover := world.CreateRover(ctx.World, at(1000, 1000))

	// The rover is the second of the pair, so the velocity it came with is the second, and
	// the normal points toward it.
	ctx.EntitiesCollided.Publish(physics.EntitiesCollidedEvent{
		Entity1: wall, Entity2: rover, Normal: at(1, 0), Velocity2: at(-0.35, 0),
	})

	assert.Equal(t, []audio.Sound{Thud}, recorder.Sounds())
	assert.Zero(t, recorder.Played[0].Pan, "it is placed where the rover is")
}

func TestOtherBodiesMeetingAreNotHeard(t *testing.T) {
	ctx, _, recorder := listening(t)
	first, second := ctx.EntityManager.Create(), ctx.EntityManager.Create()

	ctx.EntitiesCollided.Publish(physics.EntitiesCollidedEvent{
		Entity1: first, Entity2: second, Normal: at(1, 0), Velocity1: at(1, 0),
	})

	assert.Empty(t, recorder.Played)
}

func TestAFuseTickIsHeardWhereTheChargeLies(t *testing.T) {
	ctx, _, recorder := listening(t)

	ctx.ChargeFuseTicked.Publish(world.ChargeFuseTickedEvent{Position: at(1000, 1000)})
	ctx.ChargeFuseTicked.Publish(world.ChargeFuseTickedEvent{Position: at(1300, 1000)})

	require.Equal(t, []audio.Sound{FuseTick, FuseTick}, recorder.Sounds())
	assert.InDelta(t, 0.5, recorder.Played[0].Volume, 1e-4)
	assert.Zero(t, recorder.Played[0].Pan)
	assert.Greater(t, recorder.Played[1].Pan, float32(0))
}

func TestArmingAChargeIsHeardAsATick(t *testing.T) {
	ctx, _, recorder := listening(t)
	charge := world.CreateObject(ctx.World, world.ObjectCharge, at(1000, 1000))

	require.True(t, world.Arm(ctx.World, charge))

	assert.Equal(t, []audio.Sound{FuseTick}, recorder.Sounds())
}

func TestAChargeThatGoesOffIsAnExplosionAndABreach(t *testing.T) {
	ctx, _, recorder := listening(t)
	ctx.Camera.LookAt(100, 100)

	// Against the hull of the little map of the test, so that there is a wall to take
	ctx.TileMap.AddFloor(1, 1)
	ctx.TileMap.SetEdge(1, 1, maps.EastEdge, maps.EdgeWall)
	position := maps.TileCenter(1, 1).Add(at(20, 0))

	charge := world.CreateObject(ctx.World, world.ObjectCharge, position)
	require.True(t, world.Detonate(ctx.World, charge))

	assert.Equal(t, []audio.Sound{Explosion, Breach}, recorder.Sounds(), "the bang comes before the hole")
}

func TestADoorOpeningAndShuttingIsHeardAtTheDoor(t *testing.T) {
	ctx, _, recorder := listening(t)

	// The east edge of the tile that ends at x of 1024, close to the middle of the view
	door := maps.EdgeRef{Row: 15, Col: 15, Edge: maps.EastEdge}
	ctx.DoorOpened.Publish(world.DoorOpenedEvent{EdgeRef: door})
	ctx.DoorShut.Publish(world.DoorShutEvent{EdgeRef: door})

	require.Len(t, recorder.Played, 2)
	assert.Equal(t, DoorOpen, recorder.Played[0].Sound)
	assert.Equal(t, DoorShut, recorder.Played[1].Sound)
	assert.Greater(t, recorder.Played[0].Pan, float32(0), "a little to the right")
}

func TestADoorOutOfHearingIsNotAskedFor(t *testing.T) {
	ctx, _, recorder := listening(t)

	ctx.DoorOpened.Publish(world.DoorOpenedEvent{EdgeRef: maps.EdgeRef{Row: 0, Col: 0, Edge: maps.EastEdge}})

	assert.Empty(t, recorder.Played)
}

func TestARefusedDoorIsHeardOnceInAWhile(t *testing.T) {
	ctx, s, recorder := listening(t)
	door := maps.EdgeRef{Row: 15, Col: 15, Edge: maps.EastEdge}

	// An npc waiting at the door asks again on every update
	for i := 0; i < 10; i++ {
		ctx.DoorRefused.Publish(world.DoorRefusedEvent{EdgeRef: door})
		s.Process(16)
	}

	require.Len(t, recorder.Played, 1)
	assert.Equal(t, DoorRefused, recorder.Played[0].Sound)

	// Another door is its own
	ctx.DoorRefused.Publish(world.DoorRefusedEvent{EdgeRef: maps.EdgeRef{Row: 15, Col: 14, Edge: maps.EastEdge}})
	assert.Len(t, recorder.Played, 2)

	s.Process(refusedGapMs)
	ctx.DoorRefused.Publish(world.DoorRefusedEvent{EdgeRef: door})
	assert.Len(t, recorder.Played, 3)
}

func TestASuitIsHeardFromTheScientistWhoWearsIt(t *testing.T) {
	ctx, _, recorder := listening(t)
	player := playerAt(t, ctx, at(1000, 1000))

	ctx.SuitChanged.Publish(world.SuitChangedEvent{Scientist: player, Worn: true})
	ctx.SuitChanged.Publish(world.SuitChangedEvent{Scientist: player, Worn: true, Sealed: true})
	ctx.SuitChanged.Publish(world.SuitChangedEvent{Scientist: player, Worn: true})
	ctx.SuitChanged.Publish(world.SuitChangedEvent{Scientist: player})

	assert.Equal(t, []audio.Sound{SuitRustle, SuitSeal, SuitRustle, SuitRustle}, recorder.Sounds())
}
