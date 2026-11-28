package gameplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A gameplay view with no context panics as soon as it reads a key or runs a system, so an
// update that returns normally did neither.
func TestGameplayUpdateWithoutFocusDoesNothing(t *testing.T) {
	g := &Gameplay{}
	assert.NotPanics(t, func() { g.Update(8, false) })
	assert.Panics(t, func() { g.Update(8, true) })
}
