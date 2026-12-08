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
	// lockerPanelWidth is as wide as the plate of the objective, which it is drawn over.
	lockerPanelWidth = objectiveHudWidth

	// lockerPanelPad is the room inside the plate, lockerPanelTitleHeight the height of the
	// title and its rule, lockerPanelRow the height of a row (a slot, or a carried object),
	// lockerPanelHeader the height of the line that heads the carried objects, and
	// lockerPanelFooter the height of the line of keys, or of the reason for a refusal, at the
	// bottom.
	lockerPanelPad         = float32(10)
	lockerPanelTitleHeight = float32(32)
	lockerPanelRow         = float32(20)
	lockerPanelHeader      = float32(26)
	lockerPanelFooter      = float32(24)

	lockerPanelTextScale   = float32(0.3)
	lockerPanelTitleScale  = float32(0.34)
	lockerPanelSmallScale  = float32(0.27)
	lockerPanelIndexWidth  = float32(22)
	lockerPanelSelectedBar = float32(3)
)

// lockerPanelBounds is where the panel of the slots stands, and the one place that says so:
// the top left corner of the window, as wide as the objective plate, and as tall as it takes
// for the title, the slots, and what the player carries. It reads nothing of the objective,
// which it is drawn over while it is open, so that a change to the HUD moves the panel by
// this function alone.
func lockerPanelBounds(slots, carried int) math.Rect {
	height := 2*lockerPanelPad + lockerPanelTitleHeight + float32(slots)*lockerPanelRow +
		lockerPanelHeader + float32(max(carried, 1))*lockerPanelRow + lockerPanelFooter

	return math.Rect{
		Min: math.Vector{X: healthHudMargin, Y: healthHudMargin},
		Max: math.Vector{X: healthHudMargin + lockerPanelWidth, Y: healthHudMargin + height},
	}
}

// lockerPanelSlotRow is the row of the slot at an index, which is where the mouse chooses it.
func lockerPanelSlotRow(bounds math.Rect, slot int) math.Rect {
	top := bounds.Min.Y + lockerPanelPad + lockerPanelTitleHeight + float32(slot)*lockerPanelRow

	return math.Rect{
		Min: math.Vector{X: bounds.Min.X, Y: top},
		Max: math.Vector{X: bounds.Max.X, Y: top + lockerPanelRow},
	}
}

// lockerPanelCarriedRow is the row of the carried object at an index.
func lockerPanelCarriedRow(bounds math.Rect, slots, carried int) math.Rect {
	top := bounds.Min.Y + lockerPanelPad + lockerPanelTitleHeight + float32(slots)*lockerPanelRow +
		lockerPanelHeader + float32(carried)*lockerPanelRow

	return math.Rect{
		Min: math.Vector{X: bounds.Min.X, Y: top},
		Max: math.Vector{X: bounds.Max.X, Y: top + lockerPanelRow},
	}
}

// LockerPanelRowAt says what a point of the window is over in a panel of that many slots over
// that many carried objects: the index of a slot, or the index of a carried object. Neither
// is set (-1) over the rest of the panel and outside it.
func LockerPanelRowAt(point math.Vector, slots, carried int) (slot, object int) {
	bounds := lockerPanelBounds(slots, carried)
	if !contains(bounds, point) {
		return -1, -1
	}

	for i := range slots {
		if contains(lockerPanelSlotRow(bounds, i), point) {
			return i, -1
		}
	}

	for i := range carried {
		if contains(lockerPanelCarriedRow(bounds, slots, i), point) {
			return -1, i
		}
	}

	return -1, -1
}

// LockerPanelContains returns true if a point of the window is on the panel, which is where a
// click is the panel's and not the game's.
func LockerPanelContains(point math.Vector, slots, carried int) bool {
	return contains(lockerPanelBounds(slots, carried), point)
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
		drawSlotPanel(s.SpriteBatch, s.Font, panel, client.LockerView(s.World, panel.Target, player))
		return
	}
}

// drawSlotPanel draws a panel over a list of slots and a title, whatever holds them.
func drawSlotPanel(sb *rendering.SpriteBatch, font *rendering.Font, panel *client.SlotPanel, view client.SlotView) {
	bounds := lockerPanelBounds(len(view.Slots), len(view.Carried))
	width := bounds.Max.X - bounds.Min.X
	textX := bounds.Min.X + lockerPanelPad

	sb.Begin()
	fillRect(sb, bounds, menu.BackdropColor(1))
	sb.FillRect(bounds.Min.X, bounds.Min.Y, 2, bounds.Max.Y-bounds.Min.Y, menu.FeverColor(0.7))

	title := strings.ToUpper(view.Title)
	titleY := bounds.Min.Y + lockerPanelPad + 18
	sb.DrawText(font, textX, titleY, title,
		rendering.WithTextScale(lockerPanelTitleScale), rendering.WithTextColor(menu.TextColor(1)))
	sb.FillRect(textX, titleY+6, font.Width(title, lockerPanelTitleScale), 2, menu.FeverColor(1))

	for i, slot := range view.Slots {
		row := lockerPanelSlotRow(bounds, i)
		color := menu.DimTextColor(1)
		if slot.Filled {
			color = menu.TextColor(1)
		}

		x := textX
		if i == panel.Slot {
			color = menu.FeverColor(1)
			x += 6
			fillRect(sb, row, menu.HighlightColor(1))
			sb.FillRect(row.Min.X, row.Min.Y, lockerPanelSelectedBar, lockerPanelRow, menu.FeverColor(1))
		}

		baseline := row.Min.Y + lockerPanelRow*0.7
		sb.DrawText(font, x, baseline, strconv.Itoa(i+1),
			rendering.WithTextScale(lockerPanelTextScale), rendering.WithTextColor(menu.DimTextColor(1)))
		sb.DrawText(font, x+lockerPanelIndexWidth, baseline,
			menu.Fit(font, slot.Label, lockerPanelTextScale, width-2*lockerPanelPad-lockerPanelIndexWidth),
			rendering.WithTextScale(lockerPanelTextScale), rendering.WithTextColor(color))
	}

	header := lockerPanelCarriedRow(bounds, len(view.Slots), 0).Min.Y - lockerPanelHeader*0.4
	sb.DrawText(font, textX, header, "CARRYING",
		rendering.WithTextScale(lockerPanelSmallScale), rendering.WithTextColor(menu.DimTextColor(1)))

	if len(view.Carried) == 0 {
		row := lockerPanelCarriedRow(bounds, len(view.Slots), 0)
		sb.DrawText(font, textX, row.Min.Y+lockerPanelRow*0.7, "Nothing",
			rendering.WithTextScale(lockerPanelTextScale), rendering.WithTextColor(menu.DimTextColor(0.7)))
	}

	for i, name := range view.Carried {
		row := lockerPanelCarriedRow(bounds, len(view.Slots), i)
		color := menu.TextColor(1)
		if i == panel.Carried {
			color = menu.NoteColor(1)
			sb.FillRect(row.Min.X, row.Min.Y+4, lockerPanelSelectedBar, lockerPanelRow-8, menu.NoteColor(1))
		}

		sb.DrawText(font, textX+6, row.Min.Y+lockerPanelRow*0.7, name,
			rendering.WithTextScale(lockerPanelTextScale), rendering.WithTextColor(color))
	}

	footer := bounds.Max.Y - lockerPanelPad
	if panel.Notice != "" {
		sb.DrawText(font, textX, footer, menu.Fit(font, panel.Notice, lockerPanelSmallScale, width-2*lockerPanelPad),
			rendering.WithTextScale(lockerPanelSmallScale), rendering.WithTextColor(menu.ErrorColor(1)))
	} else {
		sb.DrawText(font, textX, footer, menu.Fit(font, slotPanelKeys, lockerPanelSmallScale, width-2*lockerPanelPad),
			rendering.WithTextScale(lockerPanelSmallScale), rendering.WithTextColor(menu.DimTextColor(0.8)))
	}

	sb.End()
}

// slotPanelKeys is the line at the foot of a panel that says which keys work it.
const slotPanelKeys = "Arrows pick, Enter acts, R shuts"
