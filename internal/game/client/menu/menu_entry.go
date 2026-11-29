package menu

import (
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

type MenuEntry struct {
	*window.Context
	onSelect func()
	text     string
}

// NewMenuEntry returns an entry with the given label that calls onSelect when it is chosen.
func NewMenuEntry(engineCtx *window.Context, text string, onSelect func()) *MenuEntry {
	return &MenuEntry{
		Context:  engineCtx,
		text:     text,
		onSelect: onSelect,
	}
}

func (e *MenuEntry) OnSelect() {
	e.onSelect()
}

func (e *MenuEntry) Init() {
}

func (e *MenuEntry) Exit() {}

func (e *MenuEntry) Update(elapsedMs int64, selected bool) {}

// Render draws the entry on the line of the given index, dimmed unless it is selected, at
// the given alpha of the menu it belongs to.
func (e *MenuEntry) Render(elapsedMs int64, index int, selected bool, alpha float32) {
	a := alpha
	if !selected {
		a *= 0.5
	}

	// e.SpriteBatch.Begin()
	// e.SpriteBatch.FillRect(float32(e.xpos), float32(e.ypos)+8, 256, 2, rendering.Color{1, 1, 1, a})
	// e.SpriteBatch.End()

	e.Font.Printf(
		float32(128),
		float32(128+32*index),
		strings.ToUpper(e.text),
		rendering.WithTextScale(0.4),
		rendering.WithTextColor(rendering.Color{1, 1, 1, a}),
	)
}
