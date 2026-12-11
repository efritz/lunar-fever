package sound

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The alarms of these tests are on the north walls of a row of floor, which is far enough along
// for the view to be to either side of them.
var (
	westAlarm = maps.Tile{Row: 1, Col: 1}
	eastAlarm = maps.Tile{Row: 1, Col: 30}
)

// sounding returns a game with a recorder for its sounds, an alarm system, and two alarms that are
// not raised, with the middle of the view on the west alarm.
func sounding(t *testing.T) (*client.GameContext, *alarmSystem, *audio.Recorder) {
	t.Helper()

	ctx, _ := clienttest.GameContext(t)
	ctx.TileMap = maps.NewTileMap(32, 3)
	for col := 1; col <= 30; col++ {
		ctx.TileMap.AddFloor(1, col)
	}
	require.NoError(t, ctx.AddAlarm(westAlarm))
	require.NoError(t, ctx.AddAlarm(eastAlarm))

	recorder := clienttest.RecordAudio(ctx)
	ctx.Camera.LookAt(ctx.Alarms()[0].Button.X, ctx.Alarms()[0].Button.Y)

	return ctx, newAlarmSystem(ctx), recorder
}

func TestAnAlarmThatIsNotRaisedIsSilent(t *testing.T) {
	_, s, recorder := sounding(t)

	s.Process(10)

	assert.Empty(t, recorder.Played)
}

func TestARaisedAlarmSoundsInALoopFromItsButtonUntilItIsReset(t *testing.T) {
	ctx, s, recorder := sounding(t)
	scientist := playerAt(t, ctx, maps.TileCenter(westAlarm.Row, westAlarm.Col))
	require.True(t, world.RaiseAlarm(ctx.World, scientist, westAlarm))

	s.Process(10)
	require.Len(t, recorder.Played, 1)
	heard := recorder.Played[0]
	assert.Equal(t, Siren, heard.Sound)
	assert.True(t, heard.Loop, "it lasts")
	assert.InDelta(t, sirenVolume, heard.Volume, 1e-4, "as loud as it gets with the view on it")
	assert.Zero(t, heard.Pan)

	s.Process(10)
	require.Len(t, recorder.Played, 1, "one voice, which is told of the change")
	assert.Len(t, recorder.Played[0].Updates, 1)

	ctx.Camera.LookAt(ctx.Alarms()[0].Button.X+10*64, ctx.Alarms()[0].Button.Y)
	s.Process(10)
	walked := recorder.Played[0].Updates[1]
	assert.Less(t, walked.Volume, heard.Volume, "quieter from further off")
	assert.Less(t, walked.Pan, float32(0), "and to the left of the view")

	world.ResetAlarms(ctx.World)
	s.Process(10)
	assert.True(t, recorder.Played[0].Stopped, "silent once it is reset")
}

func TestARaisedAlarmOutOfEarshotIsStoppedAndStartsAgainOnReturning(t *testing.T) {
	ctx, s, recorder := sounding(t)
	scientist := playerAt(t, ctx, maps.TileCenter(westAlarm.Row, westAlarm.Col))
	require.True(t, world.RaiseAlarm(ctx.World, scientist, westAlarm))

	s.Process(10)
	require.Len(t, recorder.Played, 1)

	button := ctx.Alarms()[0].Button
	ctx.Camera.LookAt(button.X+sirenRange*2, button.Y)
	s.Process(10)
	assert.True(t, recorder.Played[0].Stopped, "it gives up its voice")

	s.Process(10)
	assert.Len(t, recorder.Played, 1, "and asks for none while out of range")

	ctx.Camera.LookAt(button.X, button.Y)
	s.Process(10)
	require.Len(t, recorder.Played, 2)
	assert.False(t, recorder.Played[1].Stopped)
}

func TestEveryRaisedAlarmHasItsOwnVoice(t *testing.T) {
	ctx, s, recorder := sounding(t)
	scientist := playerAt(t, ctx, maps.TileCenter(westAlarm.Row, westAlarm.Col))
	require.True(t, world.RaiseAlarm(ctx.World, scientist, westAlarm))
	require.True(t, world.RaiseAlarm(ctx.World, scientist, eastAlarm))

	middle := ctx.Alarms()[0].Button.Add(ctx.Alarms()[1].Button).Muls(0.5)
	ctx.Camera.LookAt(middle.X, middle.Y)
	s.Process(10)

	require.Len(t, recorder.Played, 2)
	assert.Less(t, recorder.Played[0].Pan, float32(0))
	assert.Greater(t, recorder.Played[1].Pan, float32(0))
}

func TestTheSirensStopWhenTheGameIsLeft(t *testing.T) {
	ctx, s, recorder := sounding(t)
	scientist := playerAt(t, ctx, maps.TileCenter(westAlarm.Row, westAlarm.Col))
	require.True(t, world.RaiseAlarm(ctx.World, scientist, westAlarm))
	s.Process(10)

	s.Exit()

	assert.True(t, recorder.Played[0].Stopped)
}
