package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The body the player holds dies in a running game with a patient in the room: the player
// is moved into the patient, the menu that was open closes, and the camera goes to them.
func TestThePlayerWhoDiesGoesOnInThePatient(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	lvl := openRoomLevel()
	lvl.Npcs[0] = npc.Spawn{Position: lvl.Npcs[0].Position, Infected: true}
	g := newGameplay(engineCtx, nil, lvl)
	g.updateSystemManager.Init()

	player := g.PlayerCollection.Entities()[0]
	patient := g.NpcCollection.Entities()[0]
	require.True(t, g.Infected(patient))

	g.InteractionMenu.Show(world.Interactable{}, nil)
	world.Damage(g.World, player, 1000)
	g.Update(constants.StepMs, true)

	controlled, ok := g.Controlled()
	require.True(t, ok)
	assert.Equal(t, patient, controlled)
	assert.False(t, g.InteractionMenu.Open())

	for range 200 {
		g.Update(constants.StepMs, true)
	}
	body, _ := g.PhysicsComponentManager.GetComponent(patient)
	center := body.Body.CoverBound().Center()
	assert.InDelta(t, center.X, g.Camera.Bounds().Center().X, 1)
	assert.InDelta(t, center.Y, g.Camera.Bounds().Center().Y, 1)
}
