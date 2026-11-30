package debug

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// roomTintRenderSystem is part of the debug overlay: it lays the color of its room over
// every floor tile in view. It draws beneath everything that stands on the floor.
//
// The partition is read from the world on every frame and nothing of it is kept, because
// the rooms change while the game runs.
type roomTintRenderSystem struct {
	*client.GameContext
}

func NewRoomTintRenderSystem(ctx *client.GameContext) system.System {
	return &roomTintRenderSystem{GameContext: ctx}
}

func (s *roomTintRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugRooms) {
		return
	}

	partition := s.Rooms
	visible := maps.TilesIn(s.Camera.Bounds(), partition.Width(), partition.Height())

	s.SpriteBatch.Begin()

	// The tiles of one room that lie side by side in a row are drawn as one rectangle.
	// That is fewer rectangles than one a tile, and no seam shows between tiles where the
	// camera's zoom rounds their edges apart.
	for row := visible.StartRow; row < visible.EndRow; row++ {
		for col := visible.StartCol; col < visible.EndCol; {
			id := partition.At(row, col)

			end := col + 1
			for end < visible.EndCol && partition.At(row, end) == id {
				end++
			}

			if id != rooms.Outside {
				origin := maps.TileOrigin(row, col)
				s.SpriteBatch.FillRect(
					origin.X, origin.Y,
					float32((end-col)*constants.TileSize), constants.TileSize,
					roomTint(id, s.RoomState(id).Pressure),
				)
			}

			col = end
		}
	}

	s.SpriteBatch.End()
}

// roomLabelRenderSystem is part of the debug overlay: it marks every portal between rooms
// and writes on each room its id, its size, and its pressure. It draws above the doors, which would
// otherwise cover the portals they stand on.
//
// Like the tint, it reads the partition from the world on every frame.
type roomLabelRenderSystem struct {
	*client.GameContext

	labels labelPlates

	// texts holds, at the index of a room's id, the last label built for that room. One is
	// used again only while the fields it was built from are the room's fields still, which
	// are all that a label depends on, so a room that changes gets a new label and a frame
	// in which no room changed builds no strings.
	texts []roomLabelText
}

// roomLabelText is a label, how wide it is drawn, and the fields it was built from.
type roomLabelText struct {
	fields roomLabelFields
	text   string
	width  float32
}

func NewRoomLabelRenderSystem(ctx *client.GameContext) system.System {
	return &roomLabelRenderSystem{GameContext: ctx}
}

func (s *roomLabelRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugRooms) {
		return
	}

	partition := s.Rooms
	view := s.Camera.Bounds()
	visible := maps.TilesIn(view, partition.Width(), partition.Height())
	s.labels.reset()

	s.SpriteBatch.Begin()

	for _, portal := range partition.Portals() {
		mark := edgeMark(portal.EdgeRef)
		if !view.Intersects(mark) {
			continue
		}

		fillBounds(s.SpriteBatch, mark, rendering.Color{R: 1, G: 1, B: 1, A: 0.9})
	}

	// A room is labeled when its anchor is in view. Looking for anchors among the tiles in
	// view finds those rooms without asking the partition for a list of every room, which
	// it would allocate on every frame.
	for row := visible.StartRow; row < visible.EndRow; row++ {
		for col := visible.StartCol; col < visible.EndCol; col++ {
			room, ok := partition.Room(partition.At(row, col))
			if !ok || room.Anchor != (maps.Tile{Row: row, Col: col}) {
				continue
			}

			label := s.label(roomLabelFields{
				ID:      room.ID,
				Tiles:   room.Tiles,
				Percent: pressurePercent(s.RoomState(room.ID).Pressure),
			})
			s.labels.add(s.SpriteBatch, maps.TileCenter(row, col), label.text, label.width, rendering.Color{R: 0, G: 0, B: 0, A: 0.6})
		}
	}

	s.labels.drawText(s.SpriteBatch, s.Font)

	s.SpriteBatch.End()
}

// label returns the label of a room with the given fields, building it only if the label
// kept for the room was built from other fields.
func (s *roomLabelRenderSystem) label(fields roomLabelFields) roomLabelText {
	index := int(fields.ID)
	for len(s.texts) <= index {
		s.texts = append(s.texts, roomLabelText{})
	}

	if kept := &s.texts[index]; kept.text == "" || kept.fields != fields {
		text := roomLabel(fields)
		*kept = roomLabelText{fields: fields, text: text, width: s.Font.Width(text, labelScale)}
	}

	return s.texts[index]
}
