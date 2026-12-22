package menu

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"

	"github.com/go-gl/glfw/v3.3/glfw"
)

type MenuDelegate interface {
	Init()
	Exit()
	Update(elapsedMs int64, hasFocus bool)
	Render(elapsedMs int64)
}

// Menu is a screen that lists entries, in the one style of style.go, and is the one place
// that reads how an entry is chosen: up, down, and enter, and the mouse, which highlights the
// entry it is over and chooses it with the left button. A menu of the game is a Menu with a
// delegate for what is particular to it.
type Menu struct {
	*window.Context
	transition  *view.Transition
	delegate    MenuDelegate
	initialized bool
	selected    int
	entries     []*MenuEntry

	// title and subtitle are what the screen is called and a line more of it, either of which
	// may be empty.
	title, subtitle string

	// notices is asked for what the screen has to say of what went wrong or what to know,
	// on every frame. It may be nil.
	notices func() []Notice

	// mouse is where the mouse was on the last update, so that a mouse at rest does not take
	// the selection back from the keys.
	mouse math.Vector
}

// NewMenu returns a menu with no entries. Its entries fade with the transition, and are
// drawn as they are when it is nil. The delegate, when there is one, is updated and drawn
// beneath the entries.
func NewMenu(engineCtx *window.Context, transition *view.Transition, delegate MenuDelegate) *Menu {
	return &Menu{
		Context:    engineCtx,
		transition: transition,
		delegate:   delegate,
	}
}

// SetTitle sets what the screen is called, and a line more of it.
func (m *Menu) SetTitle(title, subtitle string) {
	m.title, m.subtitle = title, subtitle
}

// SetNotices has the menu draw what source returns in its lower left corner.
func (m *Menu) SetNotices(source func() []Notice) {
	m.notices = source
}

// AddEntry adds an entry under the others. A menu that is up takes one at any time: it
// appears at the bottom.
func (m *Menu) AddEntry(text string, onSelect func()) {
	menuEntry := NewMenuEntry(m.Context, text, onSelect)
	m.entries = append(m.entries, menuEntry)

	if m.initialized {
		menuEntry.Init()
	}
}

// AddChangingEntry adds an entry whose text is what text says, asked again on every update:
// a setting that says its state.
func (m *Menu) AddChangingEntry(text func() string, onSelect func()) {
	m.AddEntry(text(), onSelect)
	m.entries[len(m.entries)-1].textOf = text
}

func (m *Menu) Init() {
	if m.delegate != nil {
		m.delegate.Init()
	}

	for _, entry := range m.entries {
		entry.Init()
	}

	m.initialized = true
}

func (m *Menu) Exit() {
	if m.delegate != nil {
		m.delegate.Exit()
	}

	for _, entry := range m.entries {
		entry.Exit()
	}
}

func (m *Menu) Update(elapsedMs int64, hasFocus bool) {
	if m.delegate != nil {
		m.delegate.Update(elapsedMs, hasFocus)
	}

	m.updateSelection(hasFocus)

	for i, entry := range m.entries {
		entry.Update(elapsedMs, i == m.selected)
	}
}

// updateSelection moves the selection by the keys and the mouse, and chooses what enter or a
// click chooses.
//
//   - Up and down move through the entries and wrap, and enter chooses the selected one.
//   - A mouse that moves onto an entry selects it, and one that is at rest selects nothing,
//     so that the keys are not undone by a mouse the player is not using.
//   - A click on an entry selects and chooses it. A click is not read while the menu is
//     fading in: the one that opened it is still being made.
//   - A menu that another view covers (the Controls panel over the pause menu) reads
//     nothing, so that a click on Back does not also choose what is beneath it.
func (m *Menu) updateSelection(hasFocus bool) {
	position := m.Mouse.Position()
	moved := position != m.mouse
	m.mouse = position

	if len(m.entries) == 0 || !hasFocus {
		return
	}

	if m.Keyboard.IsKeyNewlyDown(glfw.KeyUp) {
		m.selected--
		if m.selected < 0 {
			m.selected = len(m.entries) - 1
		}
	}

	if m.Keyboard.IsKeyNewlyDown(glfw.KeyDown) {
		m.selected++
		if m.selected >= len(m.entries) {
			m.selected = 0
		}
	}

	over := rowAt(position.X, position.Y, len(m.entries))
	if moved && over >= 0 {
		m.selected = over
	}

	if m.Mouse.LeftButtonNewlyDown() && over >= 0 && m.alpha() >= 0.5 {
		m.selected = over
		m.entries[over].OnSelect()
		return
	}

	if m.Keyboard.IsKeyNewlyDown(glfw.KeyEnter) {
		m.entries[m.selected].OnSelect()
	}
}

func (m *Menu) Render(elapsedMs int64) {
	alpha := m.alpha()

	m.SpriteBatch.Begin()
	drawBackdrop(m.SpriteBatch, alpha)
	m.SpriteBatch.End()

	if m.delegate != nil {
		m.delegate.Render(elapsedMs)
	}

	m.SpriteBatch.Begin()
	drawTitle(m.SpriteBatch, m.Font, m.title, m.subtitle, alpha)
	if m.notices != nil {
		drawNotices(m.SpriteBatch, m.Font, m.notices(), alpha)
	}
	m.SpriteBatch.End()

	for i, entry := range m.entries {
		entry.Render(elapsedMs, i, i == m.selected, alpha)
	}
}

// alpha is how visible the menu is: the transition's, and one for a menu with none.
func (m *Menu) alpha() float32 {
	if m.transition == nil {
		return 1
	}

	return m.transition.Alpha()
}

func (m *Menu) IsOverlay() bool {
	return false
}
