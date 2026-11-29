package constants

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAgentRadiusCoversTheCollider(t *testing.T) {
	// The vertices of an octagon are further out than the middles of its sides
	circumradius := AgentApothem / math.Cos(math.Pi/8)

	assert.GreaterOrEqual(t, float64(AgentRadius), circumradius)
	assert.Less(t, float64(AgentRadius), circumradius+0.5, "the radius is rounded up to the mesh's grid, and no more")
}

func TestABodyAtRestIsSlowerThanAWalk(t *testing.T) {
	assert.Less(t, RestingSpeed, WalkSpeed)
}
