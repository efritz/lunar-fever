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

	// label is the text as it is drawn, in capitals, which is made once and not on every
	// frame the menu is up.
	label string

	// textOf, when it is set, says the text of an entry that changes, such as a setting's
	// state, and is asked on every update.
	textOf func() string

	// shownMs is how long the entry has been in a menu that is up, and fades it in while it
	// is under entryFadeMs: an entry added to a menu that is up (the update, once the check
	// finds one) appears and does not jump in.
	shownMs int64
}

// NewMenuEntry returns an entry with the given label that calls onSelect when it is chosen.
func NewMenuEntry(engineCtx *window.Context, text string, onSelect func()) *MenuEntry {
	return &MenuEntry{
		Context:  engineCtx,
		text:     text,
		label:    strings.ToUpper(text),
		onSelect: onSelect,
	}
}

func (e *MenuEntry) OnSelect() {
	e.onSelect()
}

func (e *MenuEntry) Init() {
}

func (e *MenuEntry) Exit() {}

func (e *MenuEntry) Update(elapsedMs int64, selected bool) {
	if e.shownMs < entryFadeMs {
		e.shownMs += elapsedMs
	}

	if e.textOf != nil {
		if text := e.textOf(); text != e.text {
			e.text, e.label = text, strings.ToUpper(text)
		}
	}
}

// Text returns the text of the entry as it was last made.
func (e *MenuEntry) Text() string {
	return e.text
}

// rowTop is the top of the row of the entry at the index, which is where the mouse chooses
// it and the highlight is drawn.
func rowTop(index int) float32 {
	return float32(entriesTop+entryStep*index) - entryAbove
}

// rowAt returns the index of the row the point is in, or -1 when it is in none.
func rowAt(x, y float32, count int) int {
	if x < menuLeft-16 || x >= menuLeft-16+entryWidth {
		return -1
	}

	for i := 0; i < count; i++ {
		if top := rowTop(i); y >= top && y < top+entryHeight {
			return i
		}
	}

	return -1
}

// Render draws the entry in the row of the given index at the given alpha of the menu it
// belongs to. The selected entry is in the color of the fever, with a bar and a highlight
// beside and behind it, and the others are dimmed.
func (e *MenuEntry) Render(elapsedMs int64, index int, selected bool, alpha float32) {
	if e.shownMs < entryFadeMs {
		alpha *= float32(e.shownMs) / entryFadeMs
	}

	top := rowTop(index)
	color := DimTextColor(alpha)
	x := float32(menuLeft)

	e.SpriteBatch.Begin()
	if selected {
		color = FeverColor(alpha)
		x += 12

		e.SpriteBatch.FillRect(menuLeft-16, top, entryWidth, entryHeight, HighlightColor(alpha))
		e.SpriteBatch.FillRect(menuLeft-16, top, 4, entryHeight, FeverColor(alpha))
	}

	e.SpriteBatch.DrawText(
		e.Font,
		x,
		float32(entriesTop+entryStep*index),
		e.label,
		rendering.WithTextScale(entryScale),
		rendering.WithTextColor(color),
	)
	e.SpriteBatch.End()
}
