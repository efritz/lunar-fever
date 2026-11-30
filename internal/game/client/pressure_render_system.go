package client

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// forceLineThickness is how thick the line of a force is drawn. DrawLine turns a line about
// the point one unit below the one it is given, which is the middle of the near end of a
// line this thick, so a line drawn from one unit above a point starts on the point.
const forceLineThickness = float32(2)

// pressureFlowRenderSystem is part of the debug overlay: on every tile in view that a burst
// is emptying it draws an arrow the way a body there is pushed, so that the way the air
// takes to the hole, round corners and through doorways, can be seen. It draws on the floor,
// above the tint of the rooms and beneath what stands there.
//
// The bursts are read from the world on every frame: they end, and a breach adds more.
type pressureFlowRenderSystem struct {
	*GameContext
}

func NewPressureFlowRenderSystem(ctx *GameContext) system.System {
	return &pressureFlowRenderSystem{GameContext: ctx}
}

func (s *pressureFlowRenderSystem) Process(elapsedMs int64) {
	if !s.Debug || len(s.Bursts) == 0 {
		return
	}

	partition := s.Rooms
	visible := visibleTiles(s.Camera.Bounds(), partition.Width(), partition.Height())
	shape := flowArrow()
	color := rendering.Color{R: 0.8, G: 0.93, B: 1, A: 0.9}

	s.SpriteBatch.Begin()

	for row := visible.startRow; row < visible.endRow; row++ {
		for col := visible.startCol; col < visible.endCol; col++ {
			center := maps.TileCenter(row, col)

			// A burst pushes on nothing off the tiles it empties, so a tile with a force on
			// it is one that air is leaving.
			along := shape.along(s.PressureForce(center))
			if along == (math.Vector{}) {
				continue
			}

			tip := forceArrowTip(center, along)
			s.SpriteBatch.DrawLine(center.X, center.Y-forceLineThickness/2, along, forceLineThickness, color)
			s.SpriteBatch.FillRect(tip.Min.X, tip.Min.Y, tip.Width(), tip.Height(), color)
		}
	}

	s.SpriteBatch.End()
}

// burstHoleRenderSystem is part of the debug overlay: it marks the hole of every burst under
// way, on the edge the air leaves through, and writes beside it how much of the difference
// in pressure across the hole is left. It draws with the portals and the labels of the
// rooms, above the doors.
type burstHoleRenderSystem struct {
	*GameContext

	// labels holds the labels of the frame being drawn. It is kept between frames so that
	// drawing them allocates nothing.
	labels []roomLabelPlacement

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

func NewBurstHoleRenderSystem(ctx *GameContext) system.System {
	return &burstHoleRenderSystem{GameContext: ctx}
}

func (s *burstHoleRenderSystem) Process(elapsedMs int64) {
	if !s.Debug || len(s.Bursts) == 0 {
		return
	}

	view := s.Camera.Bounds()
	s.labels = s.labels[:0]

	s.SpriteBatch.Begin()

	for _, burst := range s.Bursts {
		mark := burstHoleMark(burst.Tile, burst.Side)
		if !view.Intersects(mark) {
			continue
		}

		s.SpriteBatch.FillRect(mark.Min.X, mark.Min.Y, mark.Width(), mark.Height(), rendering.Color{R: 1, G: 0.75, B: 0, A: 1})

		label := s.label(pressurePercent(burst.Strength))
		center := burstLabelCenter(burst.Tile, burst.Side)
		plateWidth := label.width + 2*roomLabelPadding

		s.SpriteBatch.FillRect(
			center.X-plateWidth/2, center.Y-roomLabelHeight/2, plateWidth, roomLabelHeight,
			rendering.Color{R: 0.35, G: 0.2, B: 0, A: 0.8},
		)
		s.labels = append(s.labels, roomLabelPlacement{center: center, text: label.text, width: label.width})
	}

	// As with the labels of the rooms, every rectangle is drawn before any text: the batch
	// goes to the graphics card whenever the texture changes.
	for _, l := range s.labels {
		s.SpriteBatch.DrawText(
			s.Font, l.center.X-l.width/2, l.center.Y+roomLabelBaseline, l.text,
			rendering.WithTextScale(roomLabelScale),
			rendering.WithTextColor(rendering.White),
		)
	}

	s.SpriteBatch.End()
}

// label returns the label that reads a percent, building it the first time it is asked for.
func (s *burstHoleRenderSystem) label(percent int) burstLabelText {
	kept := &s.texts[percent]
	if kept.text == "" {
		text := percentLabel(percent)
		*kept = burstLabelText{text: text, width: s.Font.Width(text, roomLabelScale)}
	}

	return *kept
}

// pressureForceRenderSystem is part of the debug overlay: from every body that a burst is
// pushing it draws a line the way it is pushed, and the longer the harder. It asks the world
// for the force the way the system that applies it does, so what is drawn is what the body
// gets. It draws above the bodies and the doors.
type pressureForceRenderSystem struct {
	*GameContext
}

func NewPressureForceRenderSystem(ctx *GameContext) system.System {
	return &pressureForceRenderSystem{GameContext: ctx}
}

func (s *pressureForceRenderSystem) Process(elapsedMs int64) {
	if !s.Debug || len(s.Bursts) == 0 {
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

		s.SpriteBatch.DrawLine(from.X, from.Y-forceLineThickness/2, along, forceLineThickness, color)
		s.SpriteBatch.FillRect(tip.Min.X, tip.Min.Y, tip.Width(), tip.Height(), color)
	}

	s.SpriteBatch.End()
}
