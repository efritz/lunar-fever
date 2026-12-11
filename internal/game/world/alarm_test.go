package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// alarmTile is a tile of room B of the test map, against its east wall.
var alarmTile = maps.Tile{Row: 4, Col: 10}

func TestAnAlarmIsAButtonOnTheWallOfItsTile(t *testing.T) {
	ctx := newTestScene().ctx

	middle := maps.Tile{Row: 3, Col: 8}
	var problem FixtureProblem
	require.ErrorAs(t, ctx.AddAlarm(middle), &problem, "in the middle of room B, with no wall beside it")
	assert.Contains(t, problem.Reason, "no wall")

	require.NoError(t, ctx.AddAlarm(alarmTile))
	alarm := ctx.Alarms()[0]
	center := maps.TileCenter(alarmTile.Row, alarmTile.Col)
	assert.Equal(t, maps.EastSide, alarm.Wall)
	assert.Equal(t, center, alarm.Position, "where a scientist stands to press it")
	assert.InDelta(t, center.Y, alarm.Button.Y, 1e-4)
	assert.InDelta(t, center.X+29, alarm.Button.X, 1e-4, "on the face of the wall")

	// Where two walls meet, the first side in the order of the sides: north before east
	require.NoError(t, ctx.AddAlarm(maps.Tile{Row: 1, Col: 10}))
	assert.Equal(t, maps.NorthSide, ctx.Alarms()[1].Wall)
}

func TestAnAlarmGoesOnFreeFloorOnceAndNotOnAnotherSetPiece(t *testing.T) {
	ctx := newTestScene().ctx

	assert.ErrorAs(t, ctx.AddAlarm(maps.Tile{Row: 0, Col: 0}), &FixtureProblem{}, "not floor")
	require.NoError(t, ctx.AddAlarm(alarmTile))
	assert.Error(t, ctx.AddAlarm(alarmTile), "twice")
	assert.Error(t, ctx.AddTerminal(alarmTile), "a terminal on an alarm")
	require.NoError(t, ctx.AddTerminal(terminalTile))
	assert.Error(t, ctx.AddAlarm(terminalTile), "an alarm on a terminal")

	assert.Len(t, ctx.Alarms(), 1)
}

func TestAScientistAtAnAlarmRaisesItOnce(t *testing.T) {
	ctx := newTestScene().ctx
	require.NoError(t, ctx.AddAlarm(alarmTile))

	var raised []AlarmRaisedEvent
	ctx.AlarmRaised.Subscribe(func(e AlarmRaisedEvent) { raised = append(raised, e) })

	player := CreatePlayer(ctx, maps.TileCenter(alarmTile.Row, alarmTile.Col-1))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableAlarm, target.Kind)
	assert.Equal(t, "Alarm", NameOf(ctx, target))
	assert.Equal(t, []Choice{{ActionRaiseAlarm, true}}, Choices(ctx, player, target))

	require.True(t, Interact(ctx, player, target, ActionRaiseAlarm))
	assert.True(t, ctx.Alarms()[0].Raised)
	require.Len(t, raised, 1)
	assert.Equal(t, AlarmRaisedEvent{By: player, Tile: alarmTile}, raised[0])

	assert.Equal(t, []Choice{{ActionRaiseAlarm, false}}, Choices(ctx, player, target), "grey once it is raised")
	assert.True(t, RaiseAlarm(ctx, player, alarmTile), "raising it again does nothing")
	assert.Len(t, raised, 1, "and is not announced again")

	assert.Equal(t, 1, ResetAlarms(ctx))
	assert.False(t, ctx.Alarms()[0].Raised)
	assert.False(t, RaiseAlarm(ctx, player, terminalTile), "there is no alarm there")
}
