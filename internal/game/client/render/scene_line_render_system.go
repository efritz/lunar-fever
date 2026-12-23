package render

import (
	"slices"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// sceneLineWidth is the widest a line of speech over a speaker is drawn before it is wrapped,
	// in world units at worldLabelScale, and sceneLineHeight how far apart its rows are.
	sceneLineWidth  = float32(220)
	sceneLineHeight = float32(16)

	// sceneLineRise is how far above the middle of its speaker the bottom row of a line is drawn,
	// clear of the body and of its overlay.
	sceneLineRise = float32(40)

	// scenePromptWidth is the widest a prompt or a subtitle is drawn in the window before it is
	// wrapped, scenePromptScale its size, and scenePromptLineHeight how far apart its rows are.
	scenePromptWidth      = float32(520)
	scenePromptScale      = float32(0.4)
	scenePromptLineHeight = float32(22)

	// scenePromptTop is where the plate of the prompts stands from the top of the window, and
	// sceneSubtitleBottom where the subtitles end above the bottom, over the inventory.
	scenePromptTop      = float32(90)
	sceneSubtitleBottom = float32(110)

	// sceneHint is what the window says while a cutscene runs, in its bottom right corner.
	sceneHint      = "Esc to skip"
	sceneHintScale = float32(0.3)
)

var (
	// sceneSpeakerColor is the color of the name of who says a line, and sceneLineColor of what
	// is said. scenePromptColor is the color of a prompt.
	sceneSpeakerColor = rendering.Color{R: 1, G: 0.85, B: 0.45, A: 1}
	sceneLineColor    = rendering.Color{R: 1, G: 1, B: 1, A: 1}
	scenePromptColor  = rendering.Color{R: 0.7, G: 0.95, B: 1, A: 1}
)

// sceneLineRenderSystem draws each line of speech that a scene shows (World.SceneLines) over its
// speaker, wrapped, with the speaker's name above it. A line whose speaker is off the screen is
// drawn as a subtitle by the scene prompt system, in the space of the window.
type sceneLineRenderSystem struct {
	*client.GameContext
}

func NewSceneLineRenderSystem(ctx *client.GameContext) system.System {
	return &sceneLineRenderSystem{GameContext: ctx}
}

func (s *sceneLineRenderSystem) Process(int64) {
	lines := s.SceneLines()
	if len(lines) == 0 {
		return
	}

	s.SpriteBatch.Begin()
	for _, line := range lines {
		at, ok := speakerOnScreen(s.GameContext, line)
		if !ok {
			continue
		}

		rows := wrapText(line.Text, sceneLineWidth, func(text string) float32 { return s.Font.Width(text, worldLabelScale) })
		y := at.Y - sceneLineRise - float32(len(rows)-1)*sceneLineHeight
		if name := speakerName(s.World, line); name != "" {
			drawWorldLabel(s.SpriteBatch, s.Font, at.X, y-sceneLineHeight, name, sceneSpeakerColor)
		}

		for i, row := range rows {
			drawWorldLabel(s.SpriteBatch, s.Font, at.X, y+float32(i)*sceneLineHeight, row, sceneLineColor)
		}
	}
	s.SpriteBatch.End()
}

// scenePromptRenderSystem draws, in the space of the window, the prompts that scenes show at the
// top, the lines of speakers off the screen as subtitles at the bottom, and, while a cutscene runs,
// the hint that escape skips it (from the pause menu).
type scenePromptRenderSystem struct {
	*client.GameContext
}

func NewScenePromptRenderSystem(ctx *client.GameContext) system.System {
	return &scenePromptRenderSystem{GameContext: ctx}
}

func (s *scenePromptRenderSystem) Process(int64) {
	lines := s.SceneLines()
	skippable := s.SceneSkippable()
	if len(lines) == 0 && !skippable {
		return
	}

	width := func(text string) float32 { return s.Font.Width(text, scenePromptScale) }

	s.SpriteBatch.Begin()

	top := scenePromptTop
	for _, line := range lines {
		if line.Prompt {
			top = s.drawBlock(wrapText(line.Text, scenePromptWidth, width), top, scenePromptColor) + healthHudPadding
		}
	}

	bottom := constants.DisplayHeight - sceneSubtitleBottom
	for _, line := range slices.Backward(lines) {
		if line.Prompt {
			continue
		}

		if _, ok := speakerOnScreen(s.GameContext, line); ok {
			continue
		}

		text := line.Text
		if name := speakerName(s.World, line); name != "" {
			text = name + ": " + text
		}

		rows := wrapText(text, scenePromptWidth, width)
		height := float32(len(rows))*scenePromptLineHeight + 2*healthHudPadding
		s.drawBlock(rows, bottom-height, sceneLineColor)
		bottom -= height + healthHudPadding
	}

	if skippable {
		x := constants.DisplayWidth - healthHudMargin - s.Font.Width(sceneHint, sceneHintScale)
		y := constants.DisplayHeight - healthHudMargin
		s.SpriteBatch.DrawText(s.Font, x, y, sceneHint, rendering.WithTextScale(sceneHintScale), rendering.WithTextColor(rendering.White))
	}

	s.SpriteBatch.End()
}

// drawBlock draws rows of text centered in the window on a plate whose top is at top, and returns
// where the plate ends.
func (s *scenePromptRenderSystem) drawBlock(rows []string, top float32, color rendering.Color) float32 {
	widest := float32(0)
	for _, row := range rows {
		widest = max(widest, s.Font.Width(row, scenePromptScale))
	}

	plate := scenePlate(widest, len(rows), top)
	fillRect(s.SpriteBatch, plate, healthBarBacking)

	for i, row := range rows {
		x := (constants.DisplayWidth - s.Font.Width(row, scenePromptScale)) / 2
		y := top + healthHudPadding + float32(i+1)*scenePromptLineHeight - 5
		s.SpriteBatch.DrawText(s.Font, x, y, row, rendering.WithTextScale(scenePromptScale), rendering.WithTextColor(color))
	}

	return plate.Max.Y
}

// scenePlate returns the plate behind rows of a prompt or a subtitle as wide as widest, centered
// in the window, with its top at top.
func scenePlate(widest float32, rows int, top float32) math.Rect {
	half := widest/2 + 2*healthHudPadding
	return math.Rect{
		Min: math.Vector{X: constants.DisplayWidth/2 - half, Y: top},
		Max: math.Vector{X: constants.DisplayWidth/2 + half, Y: top + float32(rows)*scenePromptLineHeight + 2*healthHudPadding},
	}
}

// speakerOnScreen returns where the speaker of a line is, if it is a line of speech whose speaker
// the camera shows.
func speakerOnScreen(ctx *client.GameContext, line world.SceneLine) (math.Vector, bool) {
	if line.Prompt {
		return math.Vector{}, false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(line.Speaker)
	if !ok {
		return math.Vector{}, false
	}

	at := physicsComponent.Body.Position
	return at, ctx.Camera.Bounds().Contains(at)
}

// speakerName returns the name of who says a line, and empty for a prompt or a body with no
// identity.
func speakerName(ctx *world.World, line world.SceneLine) string {
	if line.Prompt {
		return ""
	}

	name, _ := world.FullName(ctx, line.Speaker)
	return name
}

// wrapText breaks text into rows at its spaces, each as wide as it can be without passing width as
// measured, and a word wider than width on a row of its own.
func wrapText(text string, width float32, measure func(string) float32) []string {
	var rows []string
	row := ""

	for word := range strings.FieldsSeq(text) {
		if row == "" {
			row = word
			continue
		}

		if next := row + " " + word; measure(next) <= width {
			row = next
			continue
		}

		rows = append(rows, row)
		row = word
	}

	if row != "" || len(rows) == 0 {
		rows = append(rows, row)
	}

	return rows
}
