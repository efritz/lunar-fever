package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/stretchr/testify/assert"
)

func TestCanInteract(t *testing.T) {
	for _, tc := range []struct {
		name     string
		health   float32
		speed    float32
		cooldown int64
		expected bool
	}{
		{"idle and healthy", 100, 0, 0, true},
		{"dead", 0, 0, 0, false},
		{"moving", 100, StandingSpeed, 0, false},
		{"barely moving", 100, StandingSpeed / 2, 0, true},
		{"cooling down", 100, 0, 1, false},
		{"cooled down", 100, 0, -5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := physics.NewBody("test", nil)
			body.LinearVelocity = math.Vector{X: tc.speed}

			assert.Equal(t, tc.expected, CanInteract(
				&physics.PhysicsComponent{Body: body},
				&InteractionComponent{CooldownTimer: tc.cooldown},
				&HealthComponent{Health: tc.health},
			))
		})
	}
}
