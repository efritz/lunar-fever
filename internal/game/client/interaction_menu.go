package client

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// The interaction menu is a ring around what the player is working at, cut into one wedge
// for each action it offers. Its sizes are in world units, as it is drawn in the world.
const (
	// InteractionMenuDeadRadius is how far from the middle of the menu the mouse has to be
	// to point at a wedge. Nearer than that it points at none, which is how to back out.
	InteractionMenuDeadRadius = float32(14)

	// InteractionMenuInnerRadius and InteractionMenuOuterRadius are the inside and the
	// outside of the ring. A wedge goes on past the outside for the mouse: only the
	// direction it lies in matters there.
	InteractionMenuInnerRadius = float32(22)
	InteractionMenuOuterRadius = float32(72)

	// InteractionMenuCancelRadius is how far from the middle the mouse is off the ring: letting
	// go beyond it, as in the middle of it, chooses nothing.
	InteractionMenuCancelRadius = InteractionMenuOuterRadius + 12

	// InteractionMenuSlowdown is how many times slower the world runs while the menu is
	// open.
	InteractionMenuSlowdown = 4
)

// InteractionMenu is the radial menu of what the player can do to the thing in their reach.
// It is opened and closed by the interaction system, which reads the keys, and drawn by a
// render system.
type InteractionMenu struct {
	open bool

	// Target is what the menu was opened on, and Choices the actions it offers: the first
	// at the top of the ring, and the rest clockwise from it.
	Target  world.Interactable
	Choices []world.Choice

	// Highlighted is the index of the choice that the mouse points at, or -1 for none.
	Highlighted int
}

func NewInteractionMenu() *InteractionMenu {
	return &InteractionMenu{Highlighted: -1}
}

// Open returns true while the menu is up.
func (m *InteractionMenu) Open() bool {
	return m.open
}

// Show opens the menu on something, with the actions it offers. The menu keeps a copy of them,
// so the list given is the caller's to reuse.
func (m *InteractionMenu) Show(target world.Interactable, choices []world.Choice) {
	*m = InteractionMenu{open: true, Target: target, Choices: append(m.Choices[:0], choices...), Highlighted: -1}
}

// Follow keeps the open menu on what it was opened on, where that is now and with what it
// offers now. What the mouse points at is left as it is.
func (m *InteractionMenu) Follow(target world.Interactable, choices []world.Choice) {
	m.Target, m.Choices = target, append(m.Choices[:0], choices...)
}

// Close takes the menu down without choosing anything.
func (m *InteractionMenu) Close() {
	*m = InteractionMenu{Highlighted: -1}
}

// Point highlights the choice that a point of the world lies toward from the middle of the
// menu, which is where the mouse is.
func (m *InteractionMenu) Point(at math.Vector) {
	offset := at.Sub(m.Target.Position)
	if offset.Len() > InteractionMenuCancelRadius {
		m.Highlighted = -1
		return
	}

	m.Highlighted = WedgeAt(offset, len(m.Choices), InteractionMenuDeadRadius)
}

// Chosen returns the action that is highlighted. The flag is false if none is, or if the
// one that is cannot be done.
func (m *InteractionMenu) Chosen() (world.Action, bool) {
	if !m.open || m.Highlighted < 0 || m.Highlighted >= len(m.Choices) || !m.Choices[m.Highlighted].Enabled {
		return 0, false
	}

	return m.Choices[m.Highlighted].Action, true
}

// Pointed returns the action that is highlighted whether or not it can be done. The flag is
// false only if none is highlighted. The world is asked for one that cannot be done, as a door
// of an air lock that refuses it is heard to ([world.Interact]).
func (m *InteractionMenu) Pointed() (world.Action, bool) {
	if !m.open || m.Highlighted < 0 || m.Highlighted >= len(m.Choices) {
		return 0, false
	}

	return m.Choices[m.Highlighted].Action, true
}

// WedgeAngle returns the direction, in radians, of the middle of one of the wedges that a
// ring is cut into. The first wedge is at the top and the rest go clockwise from it.
func WedgeAngle(wedge, wedges int) float32 {
	return -stdmath.Pi/2 + float32(wedge)*WedgeSweep(wedges)
}

// WedgeSweep returns the angle, in radians, that each of the wedges of a ring covers.
func WedgeSweep(wedges int) float32 {
	return 2 * stdmath.Pi / float32(wedges)
}

// WedgeAt returns which of the wedges of a ring an offset from its middle points into, or -1
// if the offset is shorter than the dead radius or there are no wedges.
func WedgeAt(offset math.Vector, wedges int, deadRadius float32) int {
	if wedges <= 0 || offset.Len() < deadRadius {
		return -1
	}

	// The angle past the leading edge of the first wedge, which is half a wedge short of
	// straight up
	sweep := WedgeSweep(wedges)
	angle := math.Atan232(offset.Y, offset.X) + stdmath.Pi/2 + sweep/2
	turn := float32(2 * stdmath.Pi)
	for angle < 0 {
		angle += turn
	}
	for angle >= turn {
		angle -= turn
	}

	return min(int(angle/sweep), wedges-1)
}
