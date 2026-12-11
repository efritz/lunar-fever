package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roleLoop returns a routine of two stops on tiles of one room of the test map: room A (columns 1
// to 5) when inA is true, and room B (columns 6 to 10) when it is not.
func roleLoop(inA bool) []Step {
	col := 8
	if inA {
		col = 3
	}

	return []Step{
		{Stop: Stop{Name: "one", Tile: maps.Tile{Row: 2, Col: col}, DwellMs: 1000}},
		{Stop: Stop{Name: "two", Tile: maps.Tile{Row: 4, Col: col}, DwellMs: 1000}},
	}
}

// The player stands in room A with an npc of room A turned toward it, and stands still, so nothing
// it does but where it is can be read.
func TestABodyIsOutOfPlaceInARoomTheRoleOfItsBadgeDoesNotGoTo(t *testing.T) {
	for _, tc := range []struct {
		name       string
		badge      *Role
		routine    *Routine
		clockMs    int64
		outOfPlace bool
	}{
		{name: "no badge", routine: &Routine{Role: RoleFreightHandler, Steps: roleLoop(false)}},
		{name: "a role that keeps no routine", badge: new(RoleScientist)},
		{name: "a role whose routine goes elsewhere", badge: new(RoleFreightHandler), routine: &Routine{Role: RoleFreightHandler, Steps: roleLoop(false)}, outOfPlace: true},
		{name: "a role whose routine has a stop in the room", badge: new(RoleFreightHandler), routine: &Routine{Role: RoleFreightHandler, Steps: roleLoop(true)}},
		{name: "a schedule whose phase now goes to the room", badge: new(RoleFreightHandler), routine: schedule(), clockMs: 1000},
		{name: "a schedule whose phase now goes elsewhere", badge: new(RoleFreightHandler), routine: schedule(), clockMs: 11_000, outOfPlace: true},
		{name: "a schedule gone round to the phase in the room", badge: new(RoleFreightHandler), routine: schedule(), clockMs: 21_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSuspicionScene(t)
			if tc.routine != nil {
				require.NoError(t, s.ctx.AddRoutine(*tc.routine))
			}
			if tc.badge != nil {
				require.True(t, GiveBadge(s.ctx, s.player, *tc.badge))
			}
			require.True(t, s.ctx.SetClock(tc.clockMs))

			assert.Equal(t, tc.outOfPlace, isOutOfPlace(s.ctx, s.player))

			s.run(1000, constants.StepMs)
			if tc.outOfPlace {
				assert.Equal(t, s.ctx.Tuning.Suspicion.OutOfPlacePerSecond*1000, s.level(), "a witness rises at the rate")
			} else {
				assert.Zero(t, s.level())
			}
		})
	}
}

// schedule is a routine of two phases of ten seconds each: the first goes to room A and the
// second to room B.
func schedule() *Routine {
	return &Routine{Role: RoleFreightHandler, Steps: []Step{
		{Routine: &Routine{Steps: roleLoop(true)}, SpanMs: 10_000},
		{Routine: &Routine{Steps: roleLoop(false)}, SpanMs: 10_000},
	}}
}

func TestABadgeThatIsNotTheBodysOwnIsReadAsItsRole(t *testing.T) {
	s := newSuspicionScene(t)
	require.NoError(t, s.ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: roleLoop(false)}))

	// The player picked up a handler's badge first and its own after: the first is what is read
	require.True(t, GiveBadge(s.ctx, s.player, RoleFreightHandler))
	require.True(t, GiveBadge(s.ctx, s.player, RoleScientist))

	assert.True(t, isOutOfPlace(s.ctx, s.player))
}

func TestAnNpcIsAlertedForABodyOutOfPlace(t *testing.T) {
	s := newSuspicionScene(t)
	require.NoError(t, s.ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: roleLoop(false)}))
	require.True(t, GiveBadge(s.ctx, s.player, RoleFreightHandler))

	var alerted []NpcAlertedEvent
	s.ctx.NpcAlerted.Subscribe(func(e NpcAlertedEvent) { alerted = append(alerted, e) })

	rate := s.ctx.Tuning.Suspicion.OutOfPlacePerSecond
	s.run(s.ctx.Tuning.Suspicion.WatchAt*1000/rate+constants.StepMs, constants.StepMs)

	require.Len(t, alerted, 1)
	assert.Equal(t, CauseOutOfPlace, alerted[0].Cause)
}

func TestLoopAtIsTheLoopOfThePhaseTheClockIsAt(t *testing.T) {
	r := schedule()

	assert.Equal(t, r.Steps[0].Routine.Steps, r.LoopAt(0))
	assert.Equal(t, r.Steps[0].Routine.Steps, r.LoopAt(9999))
	assert.Equal(t, r.Steps[1].Routine.Steps, r.LoopAt(10_000))
	assert.Equal(t, r.Steps[0].Routine.Steps, r.LoopAt(20_000))

	loop := Routine{Steps: roleLoop(true)}
	assert.Equal(t, loop.Steps, loop.LoopAt(123_456), "a routine of stops is its own loop at any time")
}
