package sound

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// humming returns a game with a recorder for its sounds and a beacon system, with the middle
// of the view at (1000, 1000).
func humming(t *testing.T) (*client.GameContext, *beaconSystem, *audio.Recorder) {
	t.Helper()

	ctx, _ := clienttest.GameContext(t)
	recorder := clienttest.RecordAudio(ctx)
	ctx.Camera.LookAt(1000, 1000)

	return ctx, newBeaconSystem(ctx), recorder
}

func TestABeaconHumsInALoopAndGetsLouderAsTheViewComesUp(t *testing.T) {
	ctx, s, recorder := humming(t)
	world.CreateObject(ctx.World, world.ObjectBeacon, at(1000+6*64, 1000))

	s.Process(10)
	require.Len(t, recorder.Played, 1)
	far := recorder.Played[0]
	assert.Equal(t, Hum, far.Sound)
	assert.True(t, far.Loop, "it lasts")
	assert.Greater(t, far.Pan, float32(0), "to the right of the view")

	s.Process(10)
	require.Len(t, recorder.Played, 1, "one voice, which is told of the change")
	assert.Len(t, recorder.Played[0].Updates, 1)

	// The view walks up to it
	for x := float32(1000 + 64); x <= 1000+6*64; x += 64 {
		ctx.Camera.LookAt(x, 1000)
		s.Process(10)
	}
	heard := recorder.Played[0].Updates[1:]
	require.Len(t, heard, 6)
	for i := 1; i < len(heard); i++ {
		assert.Greater(t, heard[i].Volume, heard[i-1].Volume, "louder with each step")
		assert.Greater(t, heard[i].Pitch, heard[i-1].Pitch, "and higher")
		assert.LessOrEqual(t, heard[i].Pan, heard[i-1].Pan, "and in the middle as the view reaches it")
	}
	assert.InDelta(t, beaconVolume, heard[len(heard)-1].Volume, 1e-4, "as loud as it gets at the middle")
	assert.InDelta(t, beaconHighestPitch, heard[len(heard)-1].Pitch, 1e-4)
	assert.Zero(t, heard[len(heard)-1].Pan)
	assert.False(t, recorder.Played[0].Stopped)
}

func TestABeaconOutOfEarshotIsNotAskedFor(t *testing.T) {
	ctx, s, recorder := humming(t)
	world.CreateObject(ctx.World, world.ObjectBeacon, at(1000+beaconRange+1, 1000))

	s.Process(10)

	assert.Empty(t, recorder.Played)
}

func TestABeaconThatGoesOutOfEarshotIsStoppedAndStartsAgainOnReturning(t *testing.T) {
	ctx, s, recorder := humming(t)
	world.CreateObject(ctx.World, world.ObjectBeacon, at(1000, 1000))

	s.Process(10)
	require.Len(t, recorder.Played, 1)

	ctx.Camera.LookAt(1000+beaconRange*2, 1000)
	s.Process(10)
	assert.True(t, recorder.Played[0].Stopped, "it gives up its voice")

	s.Process(10)
	assert.Len(t, recorder.Played, 1, "and asks for none while out of range")

	ctx.Camera.LookAt(1000, 1000)
	s.Process(10)
	require.Len(t, recorder.Played, 2)
	assert.False(t, recorder.Played[1].Stopped)
}

func TestABeaconThatIsCarriedIsSilentUntilItIsSetDown(t *testing.T) {
	ctx, s, recorder := humming(t)
	scientist := playerAt(t, ctx, at(1000, 1000))
	beacon := world.CreateObject(ctx.World, world.ObjectBeacon, at(1010, 1000))

	s.Process(10)
	require.Len(t, recorder.Played, 1)

	require.True(t, world.PickUp(ctx.World, scientist, beacon))
	s.Process(10)
	assert.True(t, recorder.Played[0].Stopped, "a beacon in a pocket is not heard")

	require.True(t, world.Drop(ctx.World, scientist))
	s.Process(10)
	require.Len(t, recorder.Played, 2, "and is heard again where it is put down")
	assert.False(t, recorder.Played[1].Stopped)
}

func TestABeaconThatIsGoneIsStopped(t *testing.T) {
	ctx, s, recorder := humming(t)
	beacon := world.CreateObject(ctx.World, world.ObjectBeacon, at(1000, 1000))
	s.Process(10)

	ctx.EntityManager.Remove(beacon)
	s.Process(10)

	assert.True(t, recorder.Played[0].Stopped)
}

func TestOtherObjectsDoNotHumAndEveryBeaconHasItsOwnVoice(t *testing.T) {
	ctx, s, recorder := humming(t)
	world.CreateObject(ctx.World, world.ObjectCharge, at(1000, 1000))
	world.CreateObject(ctx.World, world.ObjectBeacon, at(900, 1000))
	world.CreateObject(ctx.World, world.ObjectBeacon, at(1100, 1000))

	s.Process(10)

	require.Len(t, recorder.Played, 2)
	assert.Less(t, recorder.Played[0].Pan, float32(0))
	assert.Greater(t, recorder.Played[1].Pan, float32(0))
}

func TestTheHumsStopWhenTheGameIsLeft(t *testing.T) {
	ctx, s, recorder := humming(t)
	world.CreateObject(ctx.World, world.ObjectBeacon, at(1000, 1000))
	s.Process(10)

	s.Exit()

	assert.True(t, recorder.Played[0].Stopped)
}
