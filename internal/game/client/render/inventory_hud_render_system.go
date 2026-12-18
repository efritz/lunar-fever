package render

import (
	"fmt"
	"strconv"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// inventorySlotSize is the width and height of a slot, inventorySlotGap the room
	// between two slots and between the slots and the health below them, and
	// inventorySlotInset how far the object in a slot stands in from its edge.
	inventorySlotSize  = float32(22)
	inventorySlotGap   = float32(4)
	inventorySlotInset = float32(4)

	inventoryLetterScale = float32(0.3)

	// inventoryNumberScale is the size of the number of a place in the corner of its slot, which
	// is the key that opens the menu of what is in it.
	inventoryNumberScale = float32(0.2)
)

// slotNumber is the number of a place of the inventory as it is shown, counted from 1.
func slotNumber(index int) string {
	return strconv.Itoa(index + 1)
}

// inventoryLetterColor is the color of the letter on an object in a slot.
var inventoryLetterColor = rendering.Color{0.1, 0.08, 0.02, 1}

// inventoryHudRenderSystem draws what the player carries in the bottom left corner of the
// window, above their health: a slot for each place in the inventory, with the sprite of its
// kind in each one that is taken, the same sprite the floor and the editor show. A kind with no
// sprite is a square of its color and its first letter.
type inventoryHudRenderSystem struct {
	*client.GameContext

	// slots is where each slot is drawn, which is the same on every frame, so each is worked
	// out once, and more are when the capacity of the inventory grows.
	slots []math.Rect

	// labels is the letter of each kind of object and how wide it is drawn, which is the same
	// every time, so each is worked out the first time it is wanted.
	labels map[world.ObjectKind]inventoryLabel

	// letters holds the letters of the frame being drawn. It is kept between frames so that
	// drawing them allocates nothing.
	letters []inventoryLetter
}

// inventoryLabel is the letter that stands for a kind of object, and its width on a slot.
type inventoryLabel struct {
	text  string
	width float32
}

// inventoryLetter is the letter of an object and the slot it is drawn in.
type inventoryLetter struct {
	slot math.Rect
	inventoryLabel
}

func NewInventoryHudRenderSystem(ctx *client.GameContext) system.System {
	s := &inventoryHudRenderSystem{GameContext: ctx, labels: map[world.ObjectKind]inventoryLabel{}}

	return s
}

// label returns the letter of a kind of object, and how wide it is.
func (s *inventoryHudRenderSystem) label(kind world.ObjectKind) inventoryLabel {
	label, ok := s.labels[kind]
	if !ok {
		text := objectLetter(kind)
		label = inventoryLabel{text: text, width: s.Font.Width(text, inventoryLetterScale)}
		s.labels[kind] = label
	}

	return label
}

// InventorySlotAt says which place of the inventory a point of the window is over, or -1 over
// none, for an inventory of a number of places.
func InventorySlotAt(point math.Vector, capacity int) int {
	for i := range capacity {
		if contains(inventorySlot(i), point) {
			return i
		}
	}

	return -1
}

// InventorySlotCenter returns the middle of a place of the inventory in the window.
func InventorySlotCenter(index int) math.Vector {
	return inventorySlot(index).Center()
}

// inventoryLitColor is the color the places of the inventory are framed in while objects can be
// moved between them and a box, and inventoryTargetColor the one that an object held is over.
var (
	inventoryLitColor    = rendering.Color{R: 0.95, G: 0.75, B: 0.2, A: 0.9}
	inventoryTargetColor = rendering.Color{R: 0.4, G: 1, B: 0.5, A: 1}
)

// frameRect draws the outline of a rectangle, a thickness wide, inside it.
func frameRect(sb *rendering.SpriteBatch, r math.Rect, thickness float32, color rendering.Color) {
	sb.FillRect(r.Min.X, r.Min.Y, r.Width(), thickness, color)
	sb.FillRect(r.Min.X, r.Max.Y-thickness, r.Width(), thickness, color)
	sb.FillRect(r.Min.X, r.Min.Y, thickness, r.Height(), color)
	sb.FillRect(r.Max.X-thickness, r.Min.Y, thickness, r.Height(), color)
}

func (s *inventoryHudRenderSystem) Process(elapsedMs int64) {
	for _, entity := range s.PlayerCollection.Entities() {
		inventoryComponent, ok := s.InventoryComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		s.letters = s.letters[:0]
		s.SpriteBatch.Begin()

		capacity := s.Tuning.Body.InventoryCapacity
		for len(s.slots) < capacity {
			s.slots = append(s.slots, inventorySlot(len(s.slots)))
		}

		for i := range capacity {
			slot := s.slots[i]
			fillRect(s.SpriteBatch, slot, healthBarBacking)
			s.SpriteBatch.DrawText(s.Font, slot.Min.X+2, slot.Min.Y+9, slotNumber(i), rendering.WithTextScale(inventoryNumberScale))

			if i >= len(inventoryComponent.Items()) {
				continue
			}

			objectComponent, ok := s.ObjectComponentManager.GetComponent(inventoryComponent.Items()[i])
			if !ok {
				continue
			}

			inner := math.Rect{
				Min: slot.Min.Add(math.Vector{X: inventorySlotInset, Y: inventorySlotInset}),
				Max: slot.Max.Sub(math.Vector{X: inventorySlotInset, Y: inventorySlotInset}),
			}
			if !drawObjectSprite(s.SpriteBatch, s.Sprites, objectComponent.Kind, slot) {
				fillRect(s.SpriteBatch, inner, objectColor(objectComponent.Kind))
				s.letters = append(s.letters, inventoryLetter{slot: slot, inventoryLabel: s.label(objectComponent.Kind)})
			}
		}

		// While objects can be moved, the places are lit, and the one that a held object is over
		// is lit more, and the object is drawn at the mouse. The places do not move.
		if s.SlotPanel.Open() || s.Drag.Active {
			over := InventorySlotAt(s.Mouse.Position(), capacity)
			for i := range capacity {
				switch {
				case s.Drag.Active && i == over:
					frameRect(s.SpriteBatch, s.slots[i], 3, inventoryTargetColor)
				default:
					frameRect(s.SpriteBatch, s.slots[i], 2, inventoryLitColor)
				}
			}
		}

		// The letters follow every square, so that nothing is drawn over one.
		for _, l := range s.letters {
			center := l.slot.Center()
			s.SpriteBatch.DrawText(
				s.Font, center.X-l.width/2, center.Y+4, l.text,
				rendering.WithTextScale(inventoryLetterScale),
				rendering.WithTextColor(inventoryLetterColor),
			)
		}

		s.drawHeld()
		s.drawCargoCount(entity)
		s.drawSuitState(entity)
		s.drawHostName(entity)
		s.SpriteBatch.End()
	}
}

// drawHeld draws the object that the player holds with the mouse, at the mouse, in the look of a
// place of the inventory.
func (s *inventoryHudRenderSystem) drawHeld() {
	if !s.Drag.Active || !s.Drag.Moved {
		return
	}

	objectComponent, ok := s.ObjectComponentManager.GetComponent(s.Drag.Object)
	if !ok {
		return
	}

	half := inventorySlotSize / 2
	held := math.Rect{
		Min: s.Drag.Mouse.Sub(math.Vector{X: half, Y: half}),
		Max: s.Drag.Mouse.Add(math.Vector{X: half, Y: half}),
	}
	if drawObjectSprite(s.SpriteBatch, s.Sprites, objectComponent.Kind, held) {
		return
	}
	fillRect(s.SpriteBatch, held, objectColor(objectComponent.Kind))

	label := s.label(objectComponent.Kind)
	s.SpriteBatch.DrawText(s.Font, held.Center().X-label.width/2, held.Center().Y+4, label.text,
		rendering.WithTextScale(inventoryLetterScale),
		rendering.WithTextColor(inventoryLetterColor),
	)
}

// drawCargoCount says, above the slots of the inventory of a player who is driving a rover,
// how many slots of its cargo area are full.
func (s *inventoryHudRenderSystem) drawCargoCount(driver entity.Entity) {
	rover, ok := world.Driving(s.World, driver)
	if !ok {
		return
	}

	slot := inventorySlot(0)
	s.SpriteBatch.DrawText(
		s.Font, slot.Min.X, slot.Min.Y-inventorySlotGap, cargoLine(len(world.Cargo(s.World, rover)), s.Tuning.Rover.CargoSlots),
		rendering.WithTextScale(inventoryLetterScale),
	)
}

// drawSuitState says, above the slots of the inventory of a player who has a suit on, whether
// its helmet is sealed or open.
func (s *inventoryHudRenderSystem) drawSuitState(player entity.Entity) {
	if _, worn := world.WearsSuit(s.World, player); !worn {
		return
	}

	slot := inventorySlot(0)
	s.SpriteBatch.DrawText(
		s.Font, slot.Min.X, slot.Min.Y-inventorySlotGap-14, suitLine(world.Sealed(s.World, player)),
		rendering.WithTextScale(inventoryLetterScale),
	)
}

// drawHostName says, above the slots of the inventory and above whatever else is said there, who
// the held body is, where it has a name.
func (s *inventoryHudRenderSystem) drawHostName(player entity.Entity) {
	name, ok := hostLabel(s.World, player)
	if !ok {
		return
	}

	lines := 0
	if _, driving := world.Driving(s.World, player); driving {
		lines++
	}
	if _, worn := world.WearsSuit(s.World, player); worn {
		lines++
	}

	slot := inventorySlot(0)
	s.SpriteBatch.DrawText(
		s.Font, slot.Min.X, slot.Min.Y-inventorySlotGap-float32(lines)*14, name,
		rendering.WithTextScale(inventoryLetterScale),
	)
}

// hostLabel is what is written over the inventory of the body that the player holds: its name,
// and its title where it has one.
func hostLabel(w *world.World, host entity.Entity) (string, bool) {
	return world.TitledName(w, host)
}

// suitLine is what is said of the suit a player has on.
func suitLine(sealed bool) string {
	if sealed {
		return "Suit sealed"
	}

	return "Suit open"
}

// cargoLine is what is said of the cargo of a rover with a number of crates in it, of the
// slots it has.
func cargoLine(crates, slots int) string {
	return fmt.Sprintf("Cargo %d/%d", crates, slots)
}

// inventorySlot returns where a slot of the inventory is drawn in the window. The first is
// at the left, above the plate of the player's health, and the rest follow to its right.
func inventorySlot(index int) math.Rect {
	plate, _, _ := healthHud(0)

	x := plate.Min.X + float32(index)*(inventorySlotSize+inventorySlotGap)
	y := plate.Min.Y - inventorySlotGap - inventorySlotSize

	return math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + inventorySlotSize, Y: y + inventorySlotSize}}
}

// objectLetter returns the letter that stands for a kind of object in a slot: the first of
// its name.
func objectLetter(kind world.ObjectKind) string {
	if name := kind.Name(); name != "" {
		return name[:1]
	}

	return "?"
}
