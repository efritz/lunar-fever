package gameplay

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openRoomLevel is one open room with the player in the middle of it, an npc to the left of
// the player, and the rover out of the way. The room fits in the window, so with the camera
// where it starts a point of the window is the same point of the world. A door stands by
// itself just above the player, for them to work at.
func openRoomLevel() level.Level {
	tileMap := maps.NewTileMap(14, 8)
	for row := 1; row <= 6; row++ {
		for col := 1; col <= 12; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	tileMap.SetEdge(openRoomDoor.Row, openRoomDoor.Col, openRoomDoor.Edge, maps.EdgeDoor)

	return level.Level{
		TileMap: tileMap,
		Player:  math.Vector{X: 400, Y: 250},
		Rovers:  []math.Vector{{X: 700, Y: 1500}},
		Npcs:    []npc.Spawn{{Position: math.Vector{X: 150, Y: 250}}},
	}
}

// openRoomDoor is the door of the open room, which runs from (384, 192) to (448, 192).
var openRoomDoor = maps.EdgeRef{Row: 2, Col: 6, Edge: maps.SouthEdge}

// The player is killed at the keyboard in a running game, and everything that has to know
// does: the health system announces it once and lays the body down, the keys no longer move
// or work the body, the physics finds other bodies against it as it lies, and an npc sent
// across the room walks around it.
func TestPlayerDiesInARunningGame(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	g := newGameplay(engineCtx, nil, openRoomLevel())
	g.updateSystemManager.Init()

	var deaths []entity.Entity
	g.EntityDied.Subscribe(func(e world.EntityDeathEvent) { deaths = append(deaths, e.Entity) })

	player := g.PlayerCollection.Entities()[0]
	npc := g.NpcCollection.Entities()[0]
	playerPhysics, _ := g.PhysicsComponentManager.GetComponent(player)
	npcPhysics, _ := g.PhysicsComponentManager.GetComponent(npc)
	health, _ := g.HealthComponentManager.GetComponent(player)
	interaction, _ := g.InteractionComponentManager.GetComponent(player)

	// update runs the game for a number of updates over the input given since the last
	update := func(n int) {
		for range n {
			g.Keyboard.Update()
			g.Mouse.Update()
			g.Update(constants.StepMs, true)
		}
	}
	tap := func(key glfw.Key) {
		g.Keyboard.OnKeyChange(key, glfw.Press)
		update(1)
		g.Keyboard.OnKeyChange(key, glfw.Release)
		update(1)
	}

	// Alive, the player faces the mouse, walks with the keys, and works with its hands
	// The camera follows the player, who is in the middle of the window
	g.Mouse.OnPositionChange(constants.DisplayWidth/2, 20)
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Press)
	update(30)
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Release)
	update(120)
	require.Less(t, playerPhysics.Body.Position.Y, float32(245), "the player walked up the window")
	facing := playerPhysics.Body.Orient
	require.InDelta(t, 1, stdmath.Cos(float64(facing)), 1e-6, "facing the mouse above it")

	// The interaction key brings up the menu on the door, and letting it go with the mouse
	// above the door locks it
	g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Press)
	update(2)
	require.True(t, g.InteractionMenu.Open())

	// the mouse on the ring, above the middle of the door, and not off it, which chooses nothing
	menuView := g.Camera.Bounds()
	doorAt := g.InteractionMenu.Target.Position
	g.Mouse.OnPositionChange(float64(doorAt.X-menuView.Min.X), float64(doorAt.Y-menuView.Min.Y-40))
	update(1)
	g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Release)
	update(1)
	require.True(t, interaction.Interacting)
	require.True(t, g.DoorLocked(openRoomDoor))
	g.Mouse.OnPositionChange(constants.DisplayWidth/2, 20)
	update(120)

	// Six hits hurt and the seventh kills, once the keys that hurt are let on
	g.Debug.Show(client.DebugCheats)
	for range 6 {
		tap(glfw.KeyB)
	}
	require.Equal(t, float32(10), health.Health)
	assert.Empty(t, deaths)
	assert.False(t, g.Fallen(player))
	assert.Equal(t, constants.KindScientist, playerPhysics.Body.Name)
	stood := playerPhysics.Body.Position

	tap(glfw.KeyB)
	assert.Equal(t, []entity.Entity{player}, deaths)
	assert.True(t, g.Fallen(player))
	require.Equal(t, constants.BodyFallenScientist, playerPhysics.Body.Name)

	// The body lies along the way the player faced, from behind where it stood to ahead
	fallen := playerPhysics.Body
	fell := fallen.Position
	lying := fallen.CoverBound()
	assert.InDelta(t, stood.X, lying.Center().X, 1e-2)
	assert.InDelta(t, 2*constants.AgentApothem, lying.Width(), 1e-2)
	assert.InDelta(t, 4*constants.AgentApothem, lying.Height(), 1e-2)
	assert.Less(t, lying.Min.Y, stood.Y-constants.AgentApothem)

	indexed, ok := g.BodyIndex.Bounds(player)
	require.True(t, ok)
	assert.Equal(t, lying, indexed, "the physics looks for collisions against the body lying down")

	// The keys do nothing for it now
	g.Mouse.OnPositionChange(900, constants.DisplayHeight/2)
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Press)
	g.Keyboard.OnKeyChange(glfw.KeyLeftShift, glfw.Press)
	update(60)
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Release)
	g.Keyboard.OnKeyChange(glfw.KeyLeftShift, glfw.Release)
	assert.Equal(t, fell, playerPhysics.Body.Position)
	assert.Equal(t, math.Vector{}, playerPhysics.Body.LinearVelocity)
	assert.Equal(t, facing, playerPhysics.Body.Orient, "it does not turn to the mouse")

	g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Press)
	update(1)
	assert.False(t, g.InteractionMenu.Open())
	assert.False(t, interaction.Interacting)
	g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Release)

	tap(glfw.KeyB)
	assert.Len(t, deaths, 1, "a body that is hit again does not die again")
	assert.Same(t, fallen, playerPhysics.Body)

	// A click sends the infected npcs to the far side of the room, and the body is in its way
	world.Infect(g.World, npc)
	target := math.Vector{X: 650, Y: lying.Center().Y}
	npcPhysics.Body.Position.Y = target.Y
	// in the window, where the camera that follows the body shows it
	view := g.Camera.Bounds()
	g.Mouse.OnPositionChange(float64(target.X-view.Min.X), float64(target.Y-view.Min.Y))
	g.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	update(1)
	g.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)

	farthestFromLine := float32(0)
	for range 1800 {
		update(1)
		y := npcPhysics.Body.Position.Y
		farthestFromLine = max(farthestFromLine, y-target.Y, target.Y-y)
	}

	assert.Less(t, npcPhysics.Body.Position.Sub(target).Len(), float32(constants.TileSize), "the npc got to where it was sent")
	assert.Greater(t, farthestFromLine, float32(constants.AgentApothem), "it went around the body to get there")
	assert.Less(t, playerPhysics.Body.Position.Sub(fell).Len(), float32(constants.AgentApothem)/2, "the body was not pushed along")
	assert.Len(t, deaths, 1)
}

// The objective of a game is to infect its scientists, and a game says how far that has got.
func TestObjectiveOfARunningGameIsToInfectItsScientists(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	played := openRoomLevel()
	played.Npcs = append(played.Npcs, npc.Spawn{Position: math.Vector{X: 150, Y: 350}})
	g := newGameplay(engineCtx, nil, played)
	g.updateSystemManager.Init()

	require.Equal(t, world.Hosts{Infected: 1, Uninfected: 2}, g.Hosts(), "the player is among the scientists, and patient zero")

	npcs := g.NpcCollection.Entities()
	world.Infect(g.World, npcs[0])
	g.Update(constants.StepMs, true)
	assert.Equal(t, world.Hosts{Infected: 2, Uninfected: 1}, g.Hosts())

	world.Damage(g.World, npcs[1], 100)
	g.Update(constants.StepMs, true)
	assert.Equal(t, world.Hosts{Infected: 2, Dead: 1}, g.Hosts())
}
