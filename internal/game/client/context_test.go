package client_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/stretchr/testify/assert"
)

// A new game starts on foot with the overlay off, whatever the last one was left doing.
func TestGameStateIsNotSharedBetweenGames(t *testing.T) {
	first, _ := clienttest.GameContext(t)
	first.Debug = true
	first.ControllingRover = true
	first.TireRotation = 0.3

	second, _ := clienttest.GameContext(t)
	assert.False(t, second.Debug)
	assert.False(t, second.ControllingRover)
	assert.Zero(t, second.TireRotation)
}
