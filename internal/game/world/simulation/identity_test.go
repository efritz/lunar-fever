package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheActorsOfAScenarioAreNamedAndTheCarrierIsThePatientZeroOfTheCrew(t *testing.T) {
	sim := OnMap(maps.NewTestMap())
	actors := []*actorState{sim.npc, sim.addActor(Actor{Name: "bystander"}), sim.addActor(Actor{Name: "carrier", Carrier: true}), sim.addActor(Actor{Name: "robot", Robot: true})}

	sim.name(actors)

	people := crew.Draw(sim.ctx.Seed(), 3)
	identity := func(i int) *world.IdentityComponent {
		component, ok := sim.ctx.IdentityComponentManager.GetComponent(actors[i].entity)
		require.True(t, ok || i == 3, "actor %d", i)
		return component
	}

	assert.Equal(t, people[0], identity(2).Identity, "the carrier is the first of the crew")
	assert.Equal(t, world.TitlePatientZero, identity(2).Title)
	assert.Equal(t, people[1], identity(0).Identity)
	assert.Equal(t, people[2], identity(1).Identity)
	assert.Empty(t, identity(0).Title)
	assert.Nil(t, identity(3), "a robot has no name")
}
