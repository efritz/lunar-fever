package debug

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// breachKey breaches the wall or door under the mouse while the debug overlay is on.
const breachKey = glfw.KeyX

// breachKeySystem breaches the wall or door under the mouse when a key is pressed. It
// stands in for whatever will breach a wall in the game, and works only while the debug
// overlay is on, where the wall that would go is marked (breachTargetRenderSystem).
//
// It runs among the controllers, before the npc movement system, so that npcs plan over
// the new mesh in the update the wall goes.
type breachKeySystem struct {
	*client.GameContext
}

func NewBreachKeySystem(ctx *client.GameContext) system.System {
	return &breachKeySystem{GameContext: ctx}
}

func (s *breachKeySystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugBreach) || !s.Keyboard.IsKeyNewlyDown(breachKey) {
		return
	}

	target, ok := pickBreachTarget(s.TileMap, s.Camera.Unproject(s.Mouse.Position()))
	if !ok {
		return
	}

	world.Breach(s.World, target.Row, target.Col, target.Edge)
}

// breachShakeMagnitude is the shake the camera is given when a wall or door is breached.
// The camera director counts a shake down by the milliseconds that pass, so this is also
// how long the shake lasts.
const breachShakeMagnitude = float32(150)

// breachFeedbackSystem shakes the camera when a wall or door is breached, whatever breached
// it, and when a charge goes off, wherever it lay. It does nothing on an update: it only listens, and the camera director plays the
// shake.
type breachFeedbackSystem struct {
	*client.GameContext
}

func NewBreachFeedbackSystem(ctx *client.GameContext) system.System {
	return &breachFeedbackSystem{GameContext: ctx}
}

func (s *breachFeedbackSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)
	s.ChargeDetonated.Subscribe(s.onChargeDetonated)
}

func (s *breachFeedbackSystem) Process(elapsedMs int64) {}

func (s *breachFeedbackSystem) onWallBreached(world.WallBreachedEvent) {
	s.CameraDirector.AddShake(breachShakeMagnitude)
}

func (s *breachFeedbackSystem) onChargeDetonated(world.ChargeDetonatedEvent) {
	s.CameraDirector.AddShake(breachShakeMagnitude)
}
