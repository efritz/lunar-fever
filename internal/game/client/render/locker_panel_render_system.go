package render

import (
	"strconv"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
)

const (
	// lockerPanelPad is the room inside the plate, lockerPanelTitleHeight the height of the title and
	// its rule, lockerPanelFooter the height of the line at the bottom (the reason for a refusal, or
	// what is selected), and lockerPanelGap the room between two boxes.
	lockerPanelPad         = float32(10)
	lockerPanelTitleHeight = float32(32)
	lockerPanelFooter      = float32(24)
	lockerPanelGap         = float32(6)

	lockerPanelTitleScale = float32(0.34)
	lockerPanelSmallScale = float32(0.27)
	lockerPanelBoxScale   = float32(0.3)
	lockerPanelNumber     = float32(0.2)
	lockerPanelRule       = float32(2)
)

// panelRows returns how many rows of boxes a view has.
func panelRows(view client.SlotView) int {
	if view.Columns <= 0 {
		return 0
	}

	return (len(view.Slots) + view.Columns - 1) / view.Columns
}

// lockerPanelBounds is where the panel of a box stands, and the one place that says so: the top
// left corner of the window, as wide as its row of boxes needs and no narrower than its title,
// and as tall as the rows of boxes take. It reads nothing of the objective, which it is drawn over
// while it is open, so that a change to the HUD moves the panel by this function alone.
func lockerPanelBounds(view client.SlotView) math.Rect {
	across := float32(view.Columns)*(view.Box+lockerPanelGap) - lockerPanelGap
	down := float32(panelRows(view))*(view.Box+lockerPanelGap) - lockerPanelGap

	width := max(across+2*lockerPanelPad, 190)
	height := 2*lockerPanelPad + lockerPanelTitleHeight + max(down, 0) + lockerPanelFooter

	return math.Rect{
		Min: math.Vector{X: healthHudMargin, Y: healthHudMargin},
		Max: math.Vector{X: healthHudMargin + width, Y: healthHudMargin + height},
	}
}

// lockerPanelBox is the box of the slot at an index, which is where the mouse chooses it.
func lockerPanelBox(bounds math.Rect, view client.SlotView, slot int) math.Rect {
	column, row := slot%view.Columns, slot/view.Columns
	left := bounds.Min.X + lockerPanelPad + float32(column)*(view.Box+lockerPanelGap)
	top := bounds.Min.Y + lockerPanelPad + lockerPanelTitleHeight + float32(row)*(view.Box+lockerPanelGap)

	return math.Rect{
		Min: math.Vector{X: left, Y: top},
		Max: math.Vector{X: left + view.Box, Y: top + view.Box},
	}
}

// PanelSlotAt says which slot of a panel of a view a point of the window is over, or -1 over none,
// which is the rest of the panel and outside it.
func PanelSlotAt(point math.Vector, view client.SlotView) int {
	if view.Columns <= 0 {
		return -1
	}

	bounds := lockerPanelBounds(view)
	if !contains(bounds, point) {
		return -1
	}

	for i := range view.Slots {
		if contains(lockerPanelBox(bounds, view, i), point) {
			return i
		}
	}

	return -1
}

// PanelSlotCenter returns the middle of the box of a slot of a panel in the window.
func PanelSlotCenter(view client.SlotView, slot int) math.Vector {
	return lockerPanelBox(lockerPanelBounds(view), view, slot).Center()
}

// PanelContains returns true if a point of the window is on the panel, which is where a click is
// the panel's and not the game's.
func PanelContains(point math.Vector, view client.SlotView) bool {
	return contains(lockerPanelBounds(view), point)
}

func contains(r math.Rect, p math.Vector) bool {
	return p.X >= r.Min.X && p.X < r.Max.X && p.Y >= r.Min.Y && p.Y < r.Max.Y
}

// lockerPanelRenderSystem draws the panel of a locker's slots in the top left corner of the
// window, over the objective and the legend of the controls, while it is open. It is part of
// the interface, so it is drawn in the space of the window, in the look of the menus.
type lockerPanelRenderSystem struct {
	*client.GameContext
}

func NewLockerPanelRenderSystem(ctx *client.GameContext) system.System {
	return &lockerPanelRenderSystem{GameContext: ctx}
}

func (s *lockerPanelRenderSystem) Process(elapsedMs int64) {
	panel := s.SlotPanel
	if !panel.Open() {
		return
	}

	for _, player := range s.PlayerCollection.Entities() {
		s.drawSlotPanel(panel, client.PanelView(s.World, panel.Target, player))
		return
	}
}

// drawSlotPanel draws a panel of boxes and a title, whatever holds them: the same boxes as the
// inventory has, in the number, size, and layout of what holds them, the sprite of the kind of what is in
// one (a square of its color and a letter where it has none), and the one that is selected framed.
func (s *lockerPanelRenderSystem) drawSlotPanel(panel *client.SlotPanel, view client.SlotView) {
	sb, font := s.SpriteBatch, s.Font
	bounds := lockerPanelBounds(view)
	width := bounds.Max.X - bounds.Min.X
	textX := bounds.Min.X + lockerPanelPad

	sb.Begin()
	fillRect(sb, bounds, menu.BackdropColor(1))
	sb.FillRect(bounds.Min.X, bounds.Min.Y, 2, bounds.Max.Y-bounds.Min.Y, menu.FeverColor(0.7))

	title := strings.ToUpper(view.Title)
	titleY := bounds.Min.Y + lockerPanelPad + 18
	sb.DrawText(font, textX, titleY, title,
		rendering.WithTextScale(lockerPanelTitleScale), rendering.WithTextColor(menu.TextColor(1)))
	sb.FillRect(textX, titleY+6, font.Width(title, lockerPanelTitleScale), lockerPanelRule, menu.FeverColor(1))

	over := PanelSlotAt(s.Mouse.Position(), view)
	for i, slot := range view.Slots {
		box := lockerPanelBox(bounds, view, i)
		fillRect(sb, box, healthBarBacking)

		if slot.Filled {
			inner := math.Rect{
				Min: box.Min.Add(math.Vector{X: inventorySlotInset, Y: inventorySlotInset}),
				Max: box.Max.Sub(math.Vector{X: inventorySlotInset, Y: inventorySlotInset}),
			}
			if !drawObjectSprite(sb, s.Sprites, slot.Kind, box) {
				fillRect(sb, inner, objectColor(slot.Kind))

				letter := objectLetter(slot.Kind)
				letterWidth := font.Width(letter, lockerPanelBoxScale)
				sb.DrawText(font, box.Center().X-letterWidth/2, box.Center().Y+4, letter,
					rendering.WithTextScale(lockerPanelBoxScale), rendering.WithTextColor(inventoryLetterColor))
			}
		}

		sb.DrawText(font, box.Min.X+2, box.Min.Y+9, strconv.Itoa(i+1),
			rendering.WithTextScale(lockerPanelNumber), rendering.WithTextColor(menu.DimTextColor(1)))

		switch {
		case s.Drag.Active && s.Drag.Moved && i == over:
			frameRect(sb, box, 3, inventoryTargetColor)
		case i == panel.Slot:
			frameRect(sb, box, 2, menu.FeverColor(1))
		}
	}

	footer := bounds.Max.Y - lockerPanelPad
	text, color := panelFooter(panel, view), menu.DimTextColor(0.8)
	if panel.Notice != "" {
		color = menu.ErrorColor(1)
	}
	sb.DrawText(font, textX, footer, menu.Fit(font, text, lockerPanelSmallScale, width-2*lockerPanelPad),
		rendering.WithTextScale(lockerPanelSmallScale), rendering.WithTextColor(color))

	sb.End()
}

// panelFooter is the line at the foot of a panel: why the last thing asked was refused, or else
// what the selected box holds and how the panel is worked.
func panelFooter(panel *client.SlotPanel, view client.SlotView) string {
	if panel.Notice != "" {
		return panel.Notice
	}

	if panel.Slot >= 0 && panel.Slot < len(view.Slots) {
		return strconv.Itoa(panel.Slot+1) + ": " + view.Slots[panel.Slot].Label + ". " + slotPanelKeys
	}

	return slotPanelKeys
}

// slotPanelKeys is what works a panel: what is carried is the inventory at the foot of the window,
// which is lit while the panel is up.
const slotPanelKeys = "Drag to move, Esc shuts"
