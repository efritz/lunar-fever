package debug

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// forceLineThickness is how thick the line of a force is drawn.
const forceLineThickness = float32(2)

// pressureFlowRenderSystem is part of the debug overlay: on every tile in view that a burst
// is emptying it draws an arrow the way a body there is pushed, so that the way the air
// takes to the hole, round corners and through doorways, can be seen. It draws on the floor,
// above the tint of the rooms and beneath what stands there.
//
// The bursts are read from the world on every frame: they end, and a breach adds more.
type pressureFlowRenderSystem struct {
	*client.GameContext
}

func NewPressureFlowRenderSystem(ctx *client.GameContext) system.System {
	return &pressureFlowRenderSystem{GameContext: ctx}
}

func (s *pressureFlowRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugPressure) || len(s.Bursts) == 0 {
		return
	}

	partition := s.Rooms
	visible := maps.TilesIn(s.Camera.Bounds(), partition.Width(), partition.Height())
	shape := flowArrow()
	color := rendering.Color{R: 0.8, G: 0.93, B: 1, A: 0.9}

	s.SpriteBatch.Begin()

	for row := visible.StartRow; row < visible.EndRow; row++ {
		for col := visible.StartCol; col < visible.EndCol; col++ {
			center := maps.TileCenter(row, col)

			// A burst pushes on nothing off the tiles it empties, so a tile with a force on
			// it is one that air is leaving.
			along := shape.along(s.PressureForce(center))
			if along == (math.Vector{}) {
				continue
			}

			tip := forceArrowTip(center, along)
			s.SpriteBatch.DrawLine(center, center.Add(along), forceLineThickness, color)
			fillBounds(s.SpriteBatch, tip, color)
		}
	}

	s.SpriteBatch.End()
}

// burstHoleRenderSystem is part of the debug overlay: it marks the hole of every burst under
// way, on the edge the air leaves through, and writes beside it how much of the difference
// in pressure across the hole is left. It draws with the portals and the labels of the
// rooms, above the doors.
type burstHoleRenderSystem struct {
	*client.GameContext

	labels labelPlates

	// texts holds, at the index of a percent, the label that reads it and how wide that is
	// drawn. The strength of a burst falls on every frame, and there are only so many whole
	// percents it can read, so each label is built once however many bursts there are.
	texts [101]burstLabelText
}

// burstLabelText is the label of a percent and how wide it is drawn.
type burstLabelText struct {
	text  string
	width float32
}

func NewBurstHoleRenderSystem(ctx *client.GameContext) system.System {
	return &burstHoleRenderSystem{GameContext: ctx}
}

func (s *burstHoleRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugPressure) || len(s.Bursts) == 0 {
		return
	}

	view := s.Camera.Bounds()
	s.labels.reset()

	s.SpriteBatch.Begin()

	for _, burst := range s.Bursts {
		mark := burstHoleMark(burst.Tile, burst.Side)
		if !view.Intersects(mark) {
			continue
		}

		fillBounds(s.SpriteBatch, mark, rendering.Color{R: 1, G: 0.75, B: 0, A: 1})

		label := s.label(pressurePercent(burst.Strength))
		s.labels.add(s.SpriteBatch, burstLabelCenter(burst.Tile, burst.Side), label.text, label.width, rendering.Color{R: 0.35, G: 0.2, B: 0, A: 0.8})
	}

	s.labels.drawText(s.SpriteBatch, s.Font)

	s.SpriteBatch.End()
}

// label returns the label that reads a percent, building it the first time it is asked for.
func (s *burstHoleRenderSystem) label(percent int) burstLabelText {
	kept := &s.texts[percent]
	if kept.text == "" {
		text := percentLabel(percent)
		*kept = burstLabelText{text: text, width: s.Font.Width(text, labelScale)}
	}

	return *kept
}

// pressureForceRenderSystem is part of the debug overlay: from every body that a burst is
// pushing it draws a line the way it is pushed, and the longer the harder. It asks the world
// for the force the way the system that applies it does, so what is drawn is what the body
// gets. It draws above the bodies and the doors.
type pressureForceRenderSystem struct {
	*client.GameContext
}

func NewPressureForceRenderSystem(ctx *client.GameContext) system.System {
	return &pressureForceRenderSystem{GameContext: ctx}
}

func (s *pressureForceRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugPressure) || len(s.Bursts) == 0 {
		return
	}

	view := s.Camera.Bounds()
	shape := bodyForceArrow()
	color := rendering.Color{R: 1, G: 0.2, B: 0.8, A: 1}

	s.SpriteBatch.Begin()

	for _, entity := range s.PhysicsCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || physicsComponent.Body.Static() {
			continue
		}

		from := physicsComponent.Body.Position
		along := shape.along(s.PressureForce(from))
		if along == (math.Vector{}) {
			continue
		}

		tip := forceArrowTip(from, along)
		if !view.Intersects(tip.Including(from)) {
			continue
		}

		s.SpriteBatch.DrawLine(from, from.Add(along), forceLineThickness, color)
		fillBounds(s.SpriteBatch, tip, color)
	}

	s.SpriteBatch.End()
}
