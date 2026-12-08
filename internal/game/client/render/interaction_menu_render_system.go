package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// interactionMenuRenderSystem draws the interaction menu while it is open: a ring around
// what the player is working at, with a wedge for each choice and its name on it. The
// wedge the mouse points at is lit, and one that cannot be chosen is dim.
type interactionMenuRenderSystem struct {
	*client.GameContext
}

func NewInteractionMenuRenderSystem(ctx *client.GameContext) system.System {
	return &interactionMenuRenderSystem{GameContext: ctx}
}

const (
	// wedgeGap is the angle left empty between two wedges, in radians. Half of it comes
	// off each side of a wedge.
	wedgeGap = float32(0.08)

	// wedgeSliceAngle is the angle of each of the slices a wedge is drawn in, in radians.
	// The batch draws rectangles, so a wedge is a fan of them, each along a radius.
	wedgeSliceAngle = float32(0.05)

	wedgeLabelScale = float32(0.3)
)

// The colors are opaque: the slices of a wedge overlap toward the middle of the ring, and
// where they did so a color that let the ground through would be darker.
var (
	wedgeColor            = rendering.Color{0.16, 0.20, 0.27, 1}
	wedgeHighlightColor   = rendering.Color{0.96, 0.74, 0.26, 1}
	wedgeDisabledColor    = rendering.Color{0.11, 0.12, 0.15, 1}
	wedgeDisabledLitColor = rendering.Color{0.20, 0.20, 0.22, 1}

	wedgeLabelColor          = rendering.Color{0.92, 0.94, 0.97, 1}
	wedgeHighlightLabelColor = rendering.Color{0.10, 0.08, 0.02, 1}
	wedgeDisabledLabelColor  = rendering.Color{0.42, 0.44, 0.48, 1}
)

// wedgeColors returns the colors of a wedge and of the name on it.
func wedgeColors(enabled, highlighted bool) (wedge, label rendering.Color) {
	switch {
	case !enabled && highlighted:
		return wedgeDisabledLitColor, wedgeDisabledLabelColor
	case !enabled:
		return wedgeDisabledColor, wedgeDisabledLabelColor
	case highlighted:
		return wedgeHighlightColor, wedgeHighlightLabelColor
	default:
		return wedgeColor, wedgeLabelColor
	}
}

func (s *interactionMenuRenderSystem) Process(elapsedMs int64) {
	menu := s.InteractionMenu
	if !menu.Open() {
		return
	}

	center := menu.Target.Position
	if len(menu.Choices) == 0 {
		s.SpriteBatch.Begin()
		s.drawName(menu)
		s.SpriteBatch.End()

		// A thing that offers nothing now says so, where its wedges would be
		const nothing = "Nothing to do"
		width := s.Font.Width(nothing, wedgeLabelScale)
		s.SpriteBatch.Begin()
		s.SpriteBatch.DrawText(s.Font, center.X-width/2, center.Y-client.InteractionMenuInnerRadius, nothing,
			rendering.WithTextScale(wedgeLabelScale),
			rendering.WithTextColor(wedgeDisabledLabelColor),
		)
		s.SpriteBatch.End()

		return
	}

	wedges := len(menu.Choices)
	sweep := client.WedgeSweep(wedges)

	s.SpriteBatch.Begin()

	for i, choice := range menu.Choices {
		color, _ := wedgeColors(choice.Enabled, i == menu.Highlighted)
		middle := client.WedgeAngle(i, wedges)
		s.fillWedge(center, middle-sweep/2+wedgeGap/2, middle+sweep/2-wedgeGap/2, color)
	}

	// The names follow every wedge, so that none is covered by the wedge beside it.
	labelRadius := (client.InteractionMenuInnerRadius + client.InteractionMenuOuterRadius) / 2
	for i, choice := range menu.Choices {
		_, color := wedgeColors(choice.Enabled, i == menu.Highlighted)
		label := choice.Action.Label()
		at := center.Add(math.UnitVector(client.WedgeAngle(i, wedges)).Muls(labelRadius))

		// With one wedge the ring is whole and its name goes at the top of it, as it would
		// with more. The text is centered on that point: its baseline sits a little below.
		width := s.Font.Width(label, wedgeLabelScale)
		s.SpriteBatch.DrawText(s.Font, at.X-width/2, at.Y+4, label,
			rendering.WithTextScale(wedgeLabelScale),
			rendering.WithTextColor(color),
		)
	}

	s.drawReason(menu)
	s.drawName(menu)

	s.SpriteBatch.End()
}

// reasonColor is the color of the reason that a grey choice that is pointed at gives.
var reasonColor = rendering.Color{R: 1, G: 0.78, B: 0.45, A: 1}

// drawName names what the menu is open on, over the ring.
func (s *interactionMenuRenderSystem) drawName(menu *client.InteractionMenu) {
	name := world.NameOf(s.World, menu.Target)
	if name == "" {
		return
	}

	width := s.Font.Width(name, wedgeLabelScale)
	at := menu.Target.Position.Add(math.Vector{Y: -client.InteractionMenuOuterRadius - 8})
	s.SpriteBatch.DrawText(s.Font, at.X-width/2, at.Y, name,
		rendering.WithTextScale(wedgeLabelScale),
		rendering.WithTextColor(targetColor),
	)
}

// drawReason says, under the ring, why the choice that the mouse points at is grey, where the
// world has a reason to give.
func (s *interactionMenuRenderSystem) drawReason(menu *client.InteractionMenu) {
	if menu.Highlighted < 0 || menu.Highlighted >= len(menu.Choices) || menu.Choices[menu.Highlighted].Enabled {
		return
	}

	players := s.PlayerCollection.Entities()
	if len(players) == 0 {
		return
	}

	reason := world.Why(s.World, players[0], menu.Target, menu.Choices[menu.Highlighted].Action)
	if reason == "" {
		return
	}

	width := s.Font.Width(reason, wedgeLabelScale)
	at := menu.Target.Position.Add(math.Vector{Y: client.InteractionMenuOuterRadius + 16})
	s.SpriteBatch.DrawText(s.Font, at.X-width/2, at.Y, reason,
		rendering.WithTextScale(wedgeLabelScale),
		rendering.WithTextColor(reasonColor),
	)
}

// fillWedge fills the part of the ring between two angles, as a fan of rectangles along its
// radii that are each as wide as the outside of their slice.
func (s *interactionMenuRenderSystem) fillWedge(center math.Vector, from, to float32, color rendering.Color) {
	slices := max(1, int(stdmath.Ceil(float64((to-from)/wedgeSliceAngle))))
	step := (to - from) / float32(slices)
	thickness := 2 * client.InteractionMenuOuterRadius * float32(stdmath.Tan(float64(step/2)))

	for i := range slices {
		direction := math.UnitVector(from + (float32(i)+0.5)*step)
		s.SpriteBatch.DrawLine(
			center.Add(direction.Muls(client.InteractionMenuInnerRadius)),
			center.Add(direction.Muls(client.InteractionMenuOuterRadius)),
			thickness,
			color,
		)
	}
}
