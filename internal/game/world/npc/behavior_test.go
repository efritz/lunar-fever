package npc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBehaviorTraits(t *testing.T) {
	for _, tc := range []struct {
		behavior Behavior
		expected behaviorTraits
	}{
		{BehaviorReroute, behaviorTraits{letter: "R", avoids: true, sidesteps: true, reroutes: true, givesWay: true, stepsAside: true}},
		{BehaviorWait, behaviorTraits{letter: "W", avoids: true, sidesteps: true, givesWay: true, stepsAside: true}},
		{BehaviorHold, behaviorTraits{letter: "H", avoids: true}},
		{BehaviorShove, behaviorTraits{letter: "S", leans: true}},
	} {
		t.Run(tc.expected.letter, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.behavior.traits())
			assert.Equal(t, tc.expected.letter, tc.behavior.Letter())
		})
	}
}

func TestBehaviorTraitsAreConsistent(t *testing.T) {
	letters := map[string]Behavior{}
	for behavior, traits := range traitsByBehavior {
		_, dup := letters[traits.letter]
		assert.False(t, dup, "behavior %d shares the letter %s", behavior, traits.letter)
		letters[traits.letter] = behavior

		// Turning off its line or looking for another way only means something to an npc
		// that keeps clear of bodies, and leaning only to one that walks into them
		if traits.sidesteps || traits.reroutes {
			assert.True(t, traits.avoids, traits.letter)
		}
		if traits.leans {
			assert.False(t, traits.avoids, traits.letter)
		}
	}
}

func TestUnknownBehaviorIsTheDefault(t *testing.T) {
	assert.Equal(t, BehaviorReroute.traits(), Behavior(42).traits())
	assert.Equal(t, "R", Behavior(42).Letter())
}
