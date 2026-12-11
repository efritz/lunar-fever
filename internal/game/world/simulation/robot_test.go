package simulation

import (
	"fmt"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func robotResult(t *testing.T, name string) Result {
	t.Helper()

	for _, scenario := range RobotScenarios() {
		if scenario.Name == name {
			return OnMap(maps.NewTestMap()).Run(scenario)
		}
	}

	require.FailNow(t, "no robot scenario is named "+name)
	return Result{}
}

// eventsOf returns what the robot of a run did, without when.
func eventsOf(t *testing.T, result Result) []string {
	t.Helper()
	require.Len(t, result.Robots, 1)

	var events []string
	for _, event := range result.Robots[0].Events {
		events = append(events, event.What)
	}

	return events
}

// testMapRoom returns the name of the room of the test map that a tile is in, as a robot's events
// give it.
func testMapRoom(row, col int) string {
	return fmt.Sprintf("room %d", rooms.Build(maps.NewTestMap()).At(row, col))
}

// The robot sweeps room A, goes to room B and sweeps it, and flees the carrier that comes up the
// corridor, and is calm again; it flees it no more than a few times, and does not go back and forth
// between fleeing and calm, and it finishes room B.
func TestTheRobotSweepsRoomAfterRoomAndFleesTheCarrier(t *testing.T) {
	events := eventsOf(t, robotResult(t, "robot-sweeps"))
	roomA, roomB := testMapRoom(3, 3), testMapRoom(3, 8)

	require.GreaterOrEqual(t, len(events), 4, "%v", events)
	assert.Equal(t, []string{"sweeps " + roomA, "cleaned " + roomA, "goes to " + roomB, "sweeps " + roomB}, events[:4])

	fled := slices.Index(events, "flees carrier")
	require.Positive(t, fled, "it fled the carrier: %v", events)
	assert.Contains(t, events[fled:], "calm", "and was calm again")
	assert.Contains(t, events, "cleaned "+roomB, "and finished room B")

	flights := 0
	for _, event := range events {
		if event == "flees carrier" {
			flights++
		}
	}
	assert.LessOrEqual(t, flights, 3, "%v", events)
}

// The body in the doorway from room A to room B blocks the robot there, and it gets into room B by
// the corridors and room C.
func TestTheRobotGoesRoundABodyInTheDoorway(t *testing.T) {
	result := robotResult(t, "robot-reroutes")
	events := eventsOf(t, result)
	roomB, roomC := testMapRoom(3, 8), rooms.Build(maps.NewTestMap()).At(11, 5)

	assert.Contains(t, events, "sweeps "+roomB, "the robot got into room B")
	assert.Positive(t, result.Robots[0].LongestBlockedMs, "after it was blocked")

	var robot Track
	for _, track := range result.Tracks {
		if track.Actor.Robot {
			robot = track
		}
	}

	beganB := slices.IndexFunc(robot.Frames, func(frame Frame) bool { return frame.Room == rooms.Build(maps.NewTestMap()).At(3, 8) })
	require.Positive(t, beganB)
	assert.True(t, slices.ContainsFunc(robot.Frames[:beganB], func(frame Frame) bool { return frame.Room == roomC }), "by room C")
}

func TestARobotScenarioRunTwiceDoesTheSame(t *testing.T) {
	for _, scenario := range RobotScenarios() {
		a := OnMap(maps.NewTestMap()).Run(scenario)
		b := OnMap(maps.NewTestMap()).Run(scenario)
		assert.Equal(t, a.Robots, b.Robots, scenario.Name)
	}
}
