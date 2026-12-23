package level

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Level is somewhere to play: a tile map and where everything on it starts, in world units.
// The places are places on the map, and have nothing to do with the size of the window.
type Level struct {
	TileMap *maps.TileMap
	Player  math.Vector

	// PlayerUnplaced is true for a level whose map placed no player, so that Player is where
	// they start on the default map, floor or not, and Populate says so.
	PlayerUnplaced bool
	Rovers         []math.Vector
	Npcs           []npc.Spawn
	Objects        []ObjectSpawn

	// Robots are where the robot vacuums start, which are made after the npcs.
	Robots []math.Vector

	// AirLocks are the tiles that air locks were placed on. A tile whose room is not a place
	// with two doorways is not one, and Populate says so.
	AirLocks []maps.Tile

	// RoverDoors are the tiles that rover doors were placed on, each beside a door whose doorway
	// becomes one. A tile with no door on an edge is not one, and Populate says so.
	RoverDoors []maps.Tile

	// Switches are the tiles that switches were placed on, each paired with the doorway nearest
	// to it. A tile with no doorway near it is not one, and Populate says so.
	Switches []maps.Tile

	// Lockers, Racks, Terminals, and Alarms are the tiles that receiving lockers, racks of suits,
	// terminals, and alarms were placed on. Each rack starts with a suit hung in its first slot.
	Lockers   []maps.Tile
	Racks     []maps.Tile
	Terminals []maps.Tile
	Alarms    []maps.Tile

	// Stocked are the objects that the lockers start with, each in the first empty slot of the locker
	// on its tile. A tile with no locker is told of by Populate.
	Stocked []Stocking

	// Routines are the routines of the roles of the level, which the npcs of those roles keep.
	// A stop on a tile that is not floor is told of by Populate.
	Routines []world.Routine

	// Outdoors are tiles of the surface: the rooms of them start with no air. A level from the
	// editor has those it was given a surface item on, and a room of it with a hole in its hull
	// and none starts full and empties.
	Outdoors []maps.Tile

	// Vents are the vents that were placed: the two ends that the items are joined by, in the
	// order the first end of each was placed. LooseVents are the ends that are joined to none,
	// and Populate says of each.
	Vents      [][2]maps.Tile
	LooseVents []maps.Tile

	// Scenes are the scenes written for the level's map, and PlayScenes says that they are to be
	// played: Populate gives them to the world only then, which a new game from the main menu asks
	// for and nothing else does, so the simulator and the tests play none unless they ask.
	Scenes     []world.Scene
	PlayScenes bool
}

// Stocking is an object that a receiving locker starts with.
type Stocking struct {
	Tile maps.Tile
	Kind world.ObjectKind
}

// ObjectSpawn is an object that a level starts with, and where it lies.
type ObjectSpawn struct {
	Kind     world.ObjectKind
	Position math.Vector
}

// Edited returns a level over a map saved from the editor, with what was placed on it
// there in the middle of its tile, in the order it was placed: the player, the rovers, the
// npcs, the charges, the cases, the badges, the keycards, the air locks, the rover doors, the switches, the receiving lockers, the terminals, the alarms, the surface, and the vents, each of whose ends is joined to the other by the
// link they hold, and one that is loose is left to be told of (Level.LooseVents). Nobody is
// on such a map who was not placed on it, so one without
// a rover has none, and one without an npc has nobody to kill. A game needs its player,
// so on a map without one the player starts where they do on the default map, wherever
// that turns out to be on the map that was drawn.
func Edited(tileMap *maps.TileMap, items *maps.Items) Level {
	level := Level{TileMap: tileMap, Player: defaultPlayerSpawn, PlayerUnplaced: true}

	joined := map[maps.Tile]bool{}

	for _, item := range items.On(tileMap) {
		position := maps.TileCenter(item.Tile.Row, item.Tile.Col)

		switch item.Kind {
		case maps.ItemPlayer:
			level.Player, level.PlayerUnplaced = position, false
		case maps.ItemRover:
			level.Rovers = append(level.Rovers, position)
		case maps.ItemNpc:
			level.Npcs = append(level.Npcs, npc.Spawn{Position: position})
		case maps.ItemPatient:
			level.Npcs = append(level.Npcs, npc.Spawn{Position: position, Infected: true})
		case maps.ItemRobot:
			level.Robots = append(level.Robots, position)
		case maps.ItemCharge:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectCharge, Position: position})
		case maps.ItemCase:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectCase, Position: position})
		case maps.ItemBadge:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectBadge, Position: position})
		case maps.ItemKeycard:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectKeycard, Position: position})
		case maps.ItemCanister:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectCanister, Position: position})
		case maps.ItemSuit:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectSuit, Position: position})
		case maps.ItemCrate:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectCrate, Position: position})
		case maps.ItemAirLock:
			level.AirLocks = append(level.AirLocks, item.Tile)
		case maps.ItemRoverDoor:
			level.RoverDoors = append(level.RoverDoors, item.Tile)
		case maps.ItemSwitch:
			level.Switches = append(level.Switches, item.Tile)
		case maps.ItemLocker:
			level.Lockers = append(level.Lockers, item.Tile)
		case maps.ItemRack:
			level.Racks = append(level.Racks, item.Tile)
		case maps.ItemTerminal:
			level.Terminals = append(level.Terminals, item.Tile)
		case maps.ItemAlarm:
			level.Alarms = append(level.Alarms, item.Tile)
		case maps.ItemSurface:
			level.Outdoors = append(level.Outdoors, item.Tile)
		case maps.ItemVent:
			switch {
			case !item.Linked:
				level.LooseVents = append(level.LooseVents, item.Tile)
			case !joined[item.Tile]:
				// Each join is made once, from the end that was placed first.
				joined[item.Link] = true
				level.Vents = append(level.Vents, [2]maps.Tile{item.Tile, item.Link})
			}
		}
	}

	return level
}

// Populate creates everything a level places in the world made over its map: who is in it
// (PlaceOccupants) and then its base (PlaceBase). They are created in that order, so that
// entities get the same ids on every run. It gives the world the level's scenes if it is to play
// them (PlayScenes).
//
// It returns what PlaceBase returns.
func Populate(w *world.World, level Level) []error {
	PlaceOccupants(w, level)
	problems := PlaceBase(w, level)

	if level.PlayScenes {
		for _, scene := range level.Scenes {
			w.AddScene(scene)
		}
	}

	return problems
}

// PlaceOccupants creates who is in the level: the player, the npcs, and the robots, in that order. The
// player is patient zero: infected from the start, so that the body they leave when they
// switch is one they can come back to (world.Possess). A run that has its own actors, as the
// simulator does, places the base alone.
//
// The scientists are named from a crew drawn for the seed of the world (crew.Draw), one more than
// the npcs: the first is the player's, whose body is given the title of Patient Zero, and the rest
// are the npcs' in their order, except that a spawn that names its own person (npc.Spawn.Identity)
// keeps them, and still uses up its place in the crew, so that naming one renames no other. Robots
// have no names. No entity is made for an identity, so the ids stay as they are.
func PlaceOccupants(w *world.World, level Level) {
	people := crew.Draw(w.Seed(), len(level.Npcs)+1)

	player := world.CreatePlayer(w, level.Player)
	world.GiveIdentity(w, player, people[0], world.TitlePatientZero)
	world.Infect(w, player)

	for i, spawn := range level.Npcs {
		if spawn.Identity == nil {
			spawn.Identity = &people[i+1]
		}

		npc.Create(w, spawn)
	}
	for _, position := range level.Robots {
		npc.CreateRobot(w, position)
	}
}

// PlaceBase creates what a level places but for who is in it: the rovers, the bodies of the
// map itself, the objects, the air locks, the switches, the surface, and the vents. The objects
// are the last of the entities, so that a level with more or fewer of them gives everything
// else the ids it had.
//
// It returns what is wrong with the level that does not stop it being played: an air lock
// that is not between two doorways is not made one, a tile that is not outdoors is not
// emptied, and a vent that is not between two floor
// tiles, or has one end only, is not made. Nobody is told by the world, which has
// no one to tell, so the caller says.
func PlaceBase(w *world.World, level Level) []error {
	for _, position := range level.Rovers {
		world.CreateRover(w, position)
	}
	world.CreateMapBodies(w)
	for _, spawn := range level.Objects {
		world.CreateObject(w, spawn.Kind, spawn.Position)
	}

	return placeFeatures(w, level)
}

// Problems returns what PlaceBase would return for a level, and nothing else: it is the one
// check of a level, which the editor asks of the map it is drawing. It places only what the
// rules read, which are the rooms of the map, the bodies of its doors and fixtures, and the air,
// so it builds no navigation mesh and creates nobody, and it leaves the level as it was.
func Problems(level Level) []error {
	// No rule reads the mesh, and building it is most of the cost of a level.
	w := world.New(level.TileMap, &navmesh.Base{NavigationGraph: &navmesh.NavigationGraph{}})
	world.CreateMapBodies(w)
	return placeFeatures(w, level)
}

// placeFeatures places what has a rule of where it may go, in the world of a level whose map
// bodies are made, and returns each one that breaks its rule.
func placeFeatures(w *world.World, level Level) []error {
	var problems []error

	if level.PlayerUnplaced {
		start := maps.TileAt(level.Player)
		problems = append(problems, fmt.Errorf("no player is placed: the player would start at row %d and column %d, as on the default map", start.Row, start.Col))
	}

	// A rover that does not fit is still parked, and its map is still played: it is told of
	roverTiles := make([]maps.Tile, len(level.Rovers))
	for i, position := range level.Rovers {
		roverTiles[i] = maps.TileAt(position)
	}
	for i, tile := range roverTiles {
		others := append(append([]maps.Tile{}, roverTiles[:i]...), roverTiles[i+1:]...)
		if err := level.TileMap.RoverClearance(tile.Row, tile.Col, others); err != nil {
			problems = append(problems, fmt.Errorf("the rover at row %d and column %d is cramped: %w", tile.Row, tile.Col, err))
		}
	}

	// An air lock is found from the bodies of the doors, which are made above.
	for _, tile := range level.AirLocks {
		if err := w.AddAirLock(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, tile := range level.RoverDoors {
		if err := w.AddRoverDoor(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, tile := range level.Switches {
		if err := w.AddSwitch(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, tile := range level.Lockers {
		if err := w.AddLocker(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, stocking := range level.Stocked {
		if !w.Stock(stocking.Tile, stocking.Kind) {
			problems = append(problems, fmt.Errorf("the locker at row %d and column %d could not be stocked: there is none, or it is full", stocking.Tile.Row, stocking.Tile.Col))
		}
	}

	for _, tile := range level.Racks {
		if err := w.AddRack(tile); err != nil {
			problems = append(problems, err)
			continue
		}

		w.Stock(tile, world.ObjectSuit)
	}

	for _, tile := range level.Terminals {
		if err := w.AddTerminal(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, tile := range level.Alarms {
		if err := w.AddAlarm(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, routine := range level.Routines {
		if err := w.AddRoutine(routine); err != nil {
			problems = append(problems, err)
		}
	}

	for _, tile := range level.Outdoors {
		if err := w.Evacuate(tile); err != nil {
			problems = append(problems, err)
		}
	}

	for _, ends := range level.Vents {
		if err := w.AddVent(ends[0], ends[1]); err != nil {
			problems = append(problems, err)
		}
	}
	for _, tile := range level.LooseVents {
		problems = append(problems, fmt.Errorf("the vent end at row %d and column %d has no other end to lead to", tile.Row, tile.Col))
	}

	return problems
}
