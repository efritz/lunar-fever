package debug

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// roomGraphRenderSystem is part of the debug overlay: it draws the graph over the rooms,
// which is a node on every room that has a door to another and a link through every such
// door. It draws above the labels of the rooms, which its nodes stand beside, and beneath
// the paths of the npcs.
//
// Like the tint and the labels, it reads the partition from the world on every frame: a
// breach joins rooms, and a door between two that were joined links nothing.
type roomGraphRenderSystem struct {
	*client.GameContext
}

func NewRoomGraphRenderSystem(ctx *client.GameContext) system.System {
	return &roomGraphRenderSystem{GameContext: ctx}
}

func (s *roomGraphRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugRoomGraph) {
		return
	}

	partition := s.Rooms
	view := s.Camera.Bounds()
	color := roomGraphColor()

	s.SpriteBatch.Begin()

	// The rooms are found by way of the portals, and not asked of the partition as a list,
	// which it would allocate on every frame.
	portals := partition.Portals()
	for i, portal := range portals {
		link, ok := portalLink(partition, portal)
		if !ok {
			continue
		}

		if view.Intersects(math.BoundsOf(link.A, link.Door, link.B)) {
			s.SpriteBatch.DrawLine(link.A, link.Door, roomLinkThickness, color)
			s.SpriteBatch.DrawLine(link.Door, link.B, roomLinkThickness, color)
		}

		// The color is partly clear, so a node drawn once for each door of its room would
		// be brighter the more doors the room has.
		if firstLinkOf(portals, i, portal.A) {
			drawRoomNode(s.SpriteBatch, link.A, color)
		}
		if firstLinkOf(portals, i, portal.B) {
			drawRoomNode(s.SpriteBatch, link.B, color)
		}
	}

	// A vent is a link between two rooms that no door makes, from one end to the other
	for _, vent := range s.Vents() {
		from, to := maps.TileCenter(vent.Ends[0].Row, vent.Ends[0].Col), maps.TileCenter(vent.Ends[1].Row, vent.Ends[1].Col)
		if view.Intersects(math.BoundsOf(from, to)) {
			s.SpriteBatch.DrawLine(from, to, roomLinkThickness, ventLinkColor())
			drawRoomNode(s.SpriteBatch, from, ventLinkColor())
			drawRoomNode(s.SpriteBatch, to, ventLinkColor())
		}
	}

	s.SpriteBatch.End()
}

// npcRoomRouteRenderSystem is part of the debug overlay: for each npc that is going
// somewhere it draws the rooms it will go through, as a line from the npc through a door
// between each room and the next to its target, and it crosses out the rooms that the npc
// may not enter. It draws beneath the paths of waypoints, which are thinner and so show on
// top of it.
type npcRoomRouteRenderSystem struct {
	*client.GameContext

	// points and forbidden hold the line and the marks of the npc being drawn. They are
	// kept between frames so that only finding the route allocates.
	points    []math.Vector
	forbidden []rooms.ID
}

func NewNpcRoomRouteRenderSystem(ctx *client.GameContext) system.System {
	return &npcRoomRouteRenderSystem{GameContext: ctx}
}

func (s *npcRoomRouteRenderSystem) Process(elapsedMs int64) {
	// Nothing below runs while the overlay is off, which is what lets it cost what it does
	// while the overlay is on.
	if !s.Debug.Shows(client.DebugRoutes) {
		return
	}

	partition := s.Rooms
	view := s.Camera.Bounds()
	color := roomRouteColor()

	s.SpriteBatch.Begin()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok || pathfindingComponent.Target == nil {
			continue
		}

		position, target := physicsComponent.Body.Position, *pathfindingComponent.Target

		// The route is found again on every frame, and finding it allocates the slice it is
		// returned in. The world keeps no route to read instead, and keeping one here would
		// take knowing when the rooms, the npc's room, and its target have changed. The
		// overlay is a tool for looking at a dozen npcs, not something the game runs with.
		route, ok := partition.Route(position, target, pathfindingComponent.CanEnter)
		if ok {
			s.points = appendRoutePoints(s.points[:0], partition.Portals(), route, position, target)

			if view.Intersects(math.BoundsOf(s.points...)) {
				for i := 1; i < len(s.points); i++ {
					s.SpriteBatch.DrawLine(s.points[i-1], s.points[i], roomRouteThickness, color)
				}
			}
		}

		// The rooms are crossed out whether or not there is a way, since being kept out of
		// them is the likely reason for there being none.
		if pathfindingComponent.CanEnter != nil {
			s.forbidden = appendForbiddenRooms(s.forbidden[:0], partition.Portals(), pathfindingComponent.CanEnter)

			for _, id := range s.forbidden {
				room, ok := partition.Room(id)
				if !ok {
					continue
				}

				drawCross(s.SpriteBatch, roomNode(room), color)
			}
		}
	}

	s.SpriteBatch.End()
}

// drawRoomNode draws the square that stands for a room in the graph over the rooms.
func drawRoomNode(batch *rendering.SpriteBatch, center math.Vector, color rendering.Color) {
	batch.FillRect(center.X-roomNodeSize/2, center.Y-roomNodeSize/2, roomNodeSize, roomNodeSize, color)
}

// drawCross draws the mark of a room that an npc may not enter: two strokes that cross on
// the node of the room.
func drawCross(batch *rendering.SpriteBatch, center math.Vector, color rendering.Color) {
	for _, rotation := range [2]float32{stdmath.Pi / 4, -stdmath.Pi / 4} {
		batch.FillRect(
			center.X-forbiddenMarkSize/2, center.Y-forbiddenMarkThickness/2, forbiddenMarkSize, forbiddenMarkThickness, color,
			rendering.WithRotation(rotation),
			rendering.WithOrigin(forbiddenMarkSize/2, forbiddenMarkThickness/2),
		)
	}
}
