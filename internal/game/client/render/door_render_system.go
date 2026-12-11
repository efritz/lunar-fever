package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

type doorRenderSystem struct {
	*client.GameContext
	texture        rendering.Texture
	airLockTexture rendering.Texture
}

// airLockDoorHalfThickness is half the thickness an air lock door is drawn at, across the edge it
// stands on, which is more than the bodies of a door cover (they reach constants.WallHalfThickness
// past the edge on each side, one unit into the far tile and three into their own). It is how
// thick the door looks and not how thick it is: its bodies, which the navigation mesh is inset
// from, are those of any door.
const airLockDoorHalfThickness = float32(5)

// airLockDoorBounds returns where an air lock door is drawn: as long as the body of the door
// along the edge, and airLockDoorHalfThickness to either side of the edge across it, so that
// the two bodies of a door draw the same strip.
func airLockDoorBounds(bounds math.Rect, edge maps.EdgeRef) math.Rect {
	from, _ := edge.Ends()
	if edge.Edge == maps.EastEdge {
		bounds.Min.X, bounds.Max.X = from.X-airLockDoorHalfThickness, from.X+airLockDoorHalfThickness
	} else {
		bounds.Min.Y, bounds.Max.Y = from.Y-airLockDoorHalfThickness, from.Y+airLockDoorHalfThickness
	}

	return bounds
}

func NewDoorRenderSystem(ctx *client.GameContext) system.System {
	return &doorRenderSystem{GameContext: ctx}
}

// lockedDoorColor tints the texture of a door that is locked.
var lockedDoorColor = rendering.Color{1, 0.35, 0.3, 1}

// refusedDoorColor tints the texture of a door that an air lock keeps shut for someone who is
// at it, which is not red, as a lock is.
var refusedDoorColor = rendering.Color{1, 0.75, 0.25, 1}

// operatedDoorColor tints the texture of a shut door that is worked from a switch (or, as an air
// lock's is, by hand) and not by walking up to it, so that it is not mistaken for one that opens
// for whoever comes near.
var operatedDoorColor = rendering.Color{0.55, 0.85, 1, 1}

// The colors of a shut door of an air lock that nothing else is said of, by what its air says: the
// chamber and the room beside it are at one pressure (green, and it will open), are not (violet),
// the chamber is being brought to one (a lighter violet), or the pressure cannot be read yet
// (grey).
var (
	matchedDoorColor  = rendering.Color{0.55, 1, 0.65, 1}
	differsDoorColor  = rendering.Color{0.65, 0.6, 1, 1}
	cyclingDoorColor  = rendering.Color{0.85, 0.75, 1, 1}
	unsteadyDoorColor = rendering.Color{0.65, 0.68, 0.72, 1}
)

// airLockDoorColor returns the color of a door of an air lock that is drawn in the color of an
// operated door, which says nothing of its air: the door in the color of its air. A color that
// says more (a lock, a refusal) is kept.
func airLockDoorColor(color rendering.Color, air world.DoorAir) rendering.Color {
	if color != operatedDoorColor {
		return color
	}

	switch air {
	case world.DoorAirDiffers:
		return differsDoorColor
	case world.DoorAirCycling:
		return cyclingDoorColor
	case world.DoorAirUnsteady:
		return unsteadyDoorColor
	default:
		return matchedDoorColor
	}
}

func (s *doorRenderSystem) Init() {
	s.texture = s.Sprites.Door
	s.airLockTexture = s.Sprites.AirLockDoor
}

// doorColor returns the color a shut door is drawn in: its own, unless it is locked, an air
// lock is keeping it shut, or it is operated. A lock comes first, since the door will not open
// when the rules do, then a refusal, which says why the door will not open when asked.
func doorColor(doorComponent *world.DoorComponent) rendering.Color {
	switch {
	case doorComponent.Locked:
		return lockedDoorColor
	case doorComponent.Refused:
		return refusedDoorColor
	case doorComponent.Operated:
		return operatedDoorColor
	default:
		return rendering.White
	}
}

// roverDoorOpeningColor tints a door of a rover door while it is opening, which is a placeholder
// for a sprite of its own: the door is solid and drawn then, and is not drawn once it is open.
var roverDoorOpeningColor = rendering.Color{1, 0.9, 0.4, 1}

// roverDoorColor returns the color a door of a rover door is drawn in: a lock still shows red and
// a destroyed one is a door like any other, and while it opens it is yellow.
func roverDoorColor(doorComponent *world.DoorComponent, state world.RoverDoorState) rendering.Color {
	switch {
	case doorComponent.Locked || state == world.RoverDoorDestroyed:
		return doorColor(doorComponent)
	case state == world.RoverDoorOpening:
		return roverDoorOpeningColor
	default:
		return operatedDoorColor
	}
}

func (s *doorRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()

	for _, entity := range s.DoorCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || component.CollisionsDisabled {
			continue
		}

		// An air lock door, whether or not its air lock is one still, is drawn thicker and with
		// its own sprite, under the same colors as any door
		bounds, texture := component.Body.CoverBound(), s.texture
		doorComponent, hasDoor := s.DoorComponentManager.GetComponent(entity)
		if hasDoor && s.GroupManager.HasGroup(entity, constants.GroupAirLockDoor) {
			bounds, texture = airLockDoorBounds(bounds, doorComponent.Edge), s.airLockTexture
		}
		w, h := bounds.Width(), bounds.Height()

		// The options are filled in here and not handed over as functions: a slice of
		// them, and each function in it, would be made anew for every door on every frame.
		options := rendering.DrawOptions{Color: rendering.White, ScaleX: 1, ScaleY: 1}
		if h > w {
			w, h = h, w
			options.OriginX, options.OriginY = 32, 32
			options.Rotation = (90 + 180) * stdmath.Pi / 180
		}

		// A locked door is drawn in red, so that it can be told from one that will open, and
		// one that an air lock refuses in amber, and one that is operated in pale blue
		if hasDoor {
			options.Color = doorColor(doorComponent)

			// A shut door of an air lock is in the color of its air
			if doorComponent.Operated && options.Color == operatedDoorColor {
				if air, ok := s.World.AirLockDoorAir(doorComponent.Edge); ok {
					options.Color = airLockDoorColor(options.Color, air)
				}
			}

			// A door of a rover door is in the color of its state
			if state, ok := s.RoverDoorState(doorComponent.Edge); ok {
				options.Color = roverDoorColor(doorComponent, state)
			}
		}

		s.SpriteBatch.DrawWithOptions(texture, bounds.Min.X, bounds.Min.Y, w, h, options)
	}

	s.SpriteBatch.End()
}
