package maps

import "slices"

// ItemKind is what sort of thing an item is. The number of a kind is for the code alone: a
// saved map holds the name of each (Name), so a kind can be added or moved among the others
// without changing what a file means.
type ItemKind int

const (
	// ItemCharge is an explosive charge.
	ItemCharge ItemKind = iota

	// ItemPlayer is where the player starts. A map has at most one.
	ItemPlayer

	// ItemRover is where a rover is parked. A map has as many as it has places to park them.
	ItemRover

	// ItemNpc is where an npc starts.
	ItemNpc

	// ItemAirLock marks the room it is in as an air lock: a room between two doors, which the
	// world keeps from having both open at once. It is placed on a floor tile of that room.
	ItemAirLock

	// ItemVent is one end of a vent, a grate on the floor of a room. The ends of a map are
	// joined in the order they were placed: the first with the second, the third with the
	// fourth. An odd one at the end leads nowhere.
	ItemVent

	// ItemPatient is where an infected npc starts: a scientist of the hive mind that the player
	// can take control of.
	ItemPatient

	// ItemSwitch is the control of a doorway: a scientist works at it, or a driver from the seat
	// of a rover, to open and close the doorway nearest it, within six tiles. A doorway that has
	// one opens only when it is asked to, and not when someone comes near.
	ItemSwitch

	// ItemSurface marks the room it is in as the surface: outdoors, which starts with no air.
	// It is placed on a floor tile of a room with a hole in its hull, and a room with none is
	// reported when a game on the map starts.
	ItemSurface

	// ItemCase is a sample case that lies on the floor to be taken, carried, and handed over.
	ItemCase

	// ItemBadge is a badge that lies on the floor. It names the role of whoever carries it,
	// the scientist's.
	ItemBadge

	// ItemKeycard is a keycard that lies on the floor. Whoever carries it can always open the
	// door of an air lock.
	ItemKeycard

	// ItemLocker is a receiving locker: a scientist at it puts what they carry in and takes
	// out what is there. It is placed on a free floor tile, and is not solid.
	ItemLocker

	// ItemTerminal is a terminal: a scientist at it looks up the roles of the base and where
	// each goes. It is placed on a free floor tile, and is not solid.
	ItemTerminal

	// ItemRoverDoor makes the doorway beside the tile it is on a rover door: a door of a bay,
	// wide enough for a rover, with states of its own, worked from its switch. It is placed on
	// a floor tile that has a door of the doorway on one of its edges, and covers the whole
	// width of the doorway.
	ItemRoverDoor

	// ItemCrate is a crate that lies on the floor: freight too big for a body to carry, which is
	// pushed along the floor and loaded into the cargo area of a rover.
	ItemCrate

	// ItemSuit is a space suit that lies on the floor to be taken, worn, and sealed.
	ItemSuit

	// ItemCanister is a canister of air for a suit that lies on the floor to be taken.
	ItemCanister

	// ItemRack is a rack of suits: a scientist at it hangs up the suit they wear or carry and
	// takes one down. It is placed on a free floor tile, and is not solid.
	ItemRack

	// ItemAlarm is an alarm: a scientist at it raises the alarm, and a wary npc walks to the
	// nearest to raise it. It is placed on a free floor tile, and is not solid.
	ItemAlarm

	// ItemRobot is where a robot vacuum starts, which cleans the rooms of the base one after
	// another and flees the infected.
	ItemRobot

	// ItemKinds is how many kinds of item there are, and so one past the last of them.
	ItemKinds
)

// kindNames is the name each kind is saved by. A name is written to files and is never
// changed or reused for another kind: that is what keeps a saved map meaning what it did.
// It is lower case, with underscores between words, and no longer than maxKindNameLength.
var kindNames = [ItemKinds]string{
	ItemCharge:   "charge",
	ItemPlayer:   "player",
	ItemRover:    "rover",
	ItemNpc:      "npc",
	ItemAirLock:  "air_lock",
	ItemVent:     "vent",
	ItemPatient:  "patient",
	ItemSwitch:   "switch",
	ItemSurface:  "surface",
	ItemCase:     "case",
	ItemBadge:    "badge",
	ItemKeycard:  "keycard",
	ItemLocker:   "receiving_locker",
	ItemTerminal: "terminal",

	ItemRoverDoor: "rover_door",
	ItemCrate:     "crate",
	ItemSuit:      "suit",
	ItemCanister:  "canister",
	ItemRack:      "suit_rack",
	ItemAlarm:     "alarm",
	ItemRobot:     "robot",
}

// maxKindNameLength is the longest name a kind has, which is the most a saved map is read
// for.
const maxKindNameLength = 32

// Name returns the name that a saved map holds for the kind, or "" for a number that is no
// kind.
func (k ItemKind) Name() string {
	if k < 0 || k >= ItemKinds {
		return ""
	}

	return kindNames[k]
}

// LookupItemKind returns the kind with the given name, and false if there is none.
func LookupItemKind(name string) (ItemKind, bool) {
	for kind, named := range kindNames {
		if named == name {
			return ItemKind(kind), true
		}
	}

	return 0, false
}

// Single returns true for a kind of item that a map has at most one of.
func (k ItemKind) Single() bool {
	return k == ItemPlayer
}

// Links returns true for a kind of item that is joined to another of its kind: the two ends
// of a vent.
func (k ItemKind) Links() bool {
	return k == ItemVent
}

// Item is something that is on a tile of a map when a game on it starts, in the middle of
// the tile: an object that lies there, or somebody who starts there. It is not part of the
// tile map: the tiles say nothing of it.
//
// An item of a kind that links (ItemKind.Links) may be joined to another of its kind, which
// the tile of Link names while Linked is true. The join is held by both: Items keeps
// the two agreeing, and an item that is not joined is loose.
type Item struct {
	Kind   ItemKind
	Tile   Tile
	Link   Tile
	Linked bool
}

// Items are the items placed on a map, at most one to a tile and one of a kind that is
// single (ItemKind.Single), in the order they were placed. A nil Items holds none.
type Items struct {
	items []Item
}

// NewItems returns a set of the given items. Of two on one tile, or two of a kind a map
// has one of, it holds the first.
func NewItems(items ...Item) *Items {
	s := &Items{}
	for _, item := range items {
		s.Place(item)
	}

	return s
}

// All returns every item, in the order they were placed. Some may lie where the map has
// since changed under them (On).
func (s *Items) All() []Item {
	if s == nil {
		return nil
	}

	return s.items
}

// At returns the item on the tile at (row, col), and false if there is none.
func (s *Items) At(row, col int) (Item, bool) {
	for _, item := range s.All() {
		if item.Tile == (Tile{row, col}) {
			return item, true
		}
	}

	return Item{}, false
}

// Of returns the first item of a kind, and false if there is none. It is the only one of a
// kind that is single.
func (s *Items) Of(kind ItemKind) (Item, bool) {
	for _, item := range s.All() {
		if item.Kind == kind {
			return item, true
		}
	}

	return Item{}, false
}

// Place adds an item, after those already placed. It returns false, and adds nothing, if
// there is an item on its tile already, or one of its kind and the kind is single.
//
// An item that has a link keeps it if the item it names is there and is loose, or is joined
// to it already, and is placed loose otherwise. It is how an item that was taken away is put
// back joined to what it was joined to.
func (s *Items) Place(item Item) bool {
	if _, ok := s.At(item.Tile.Row, item.Tile.Col); ok {
		return false
	}
	if _, ok := s.Of(item.Kind); ok && item.Kind.Single() {
		return false
	}

	if item.Linked {
		i, partner := s.index(item.Link)
		switch {
		case i < 0 || partner.Kind != item.Kind || !item.Kind.Links():
			item.Link, item.Linked = Tile{}, false
		case !partner.Linked:
			s.items[i].Link, s.items[i].Linked = item.Tile, true
		case partner.Link != item.Tile:
			item.Link, item.Linked = Tile{}, false
		}
	}

	s.items = append(s.items, item)
	return true
}

// Remove takes away the item on the tile at (row, col) and returns it, and false if there
// was none. The item it was joined to is loose after.
func (s *Items) Remove(row, col int) (Item, bool) {
	i, item := s.index(Tile{row, col})
	if i < 0 {
		return Item{}, false
	}

	s.items = slices.Delete(s.items, i, i+1)
	if item.Linked {
		if j, _ := s.index(item.Link); j >= 0 {
			s.items[j].Link, s.items[j].Linked = Tile{}, false
		}
	}

	return item, true
}

// index returns where in the order placed the item on a tile is, with the item, and -1 if
// there is none.
func (s *Items) index(tile Tile) (int, Item) {
	for i, item := range s.All() {
		if item.Tile == tile {
			return i, item
		}
	}

	return -1, Item{}
}

// Join joins the items on two tiles to each other, and returns false, joining nothing, if
// either is missing, they are not two items of one kind that links, or either is joined
// already.
func (s *Items) Join(a, b Tile) bool {
	i, first := s.index(a)
	j, second := s.index(b)
	if i < 0 || j < 0 || i == j || first.Kind != second.Kind || !first.Kind.Links() || first.Linked || second.Linked {
		return false
	}

	s.items[i].Link, s.items[i].Linked = b, true
	s.items[j].Link, s.items[j].Linked = a, true
	return true
}

// Partner returns the item that the given one is joined to, and false if it is loose.
func (s *Items) Partner(item Item) (Item, bool) {
	if !item.Linked {
		return Item{}, false
	}

	i, partner := s.index(item.Link)
	return partner, i >= 0
}

// FirstLoose returns the first item of a kind that links, in the order placed, that is
// joined to none, and false if there is none.
func (s *Items) FirstLoose(kind ItemKind) (Item, bool) {
	for _, item := range s.All() {
		if item.Kind == kind && kind.Links() && !item.Linked {
			return item, true
		}
	}

	return Item{}, false
}

// Shift moves every item down by dRow tiles and right by dCol, as when the map they are on
// is given more rows above or columns to the left, or is trimmed of them.
func (s *Items) Shift(dRow, dCol int) {
	for i := range s.All() {
		s.items[i].Tile.Row += dRow
		s.items[i].Tile.Col += dCol
		if s.items[i].Linked {
			s.items[i].Link.Row += dRow
			s.items[i].Link.Col += dCol
		}
	}
}

// On returns the items that lie where an item can on a map, in the order they were placed:
// on floor that no fixture covers (CanHoldItem). An item is not part of the tile map, so
// an edit to the tiles can leave one over nothing or under a bench. Such an item is not
// drawn, saved, or put in a game, and is found again if the tiles are put back. The item
// that was joined to one that is left out is loose in what it returns.
func (s *Items) On(m *TileMap) []Item {
	var on []Item
	for _, item := range s.All() {
		if m.CanHoldItem(item.Tile.Row, item.Tile.Col) {
			on = append(on, item)
		}
	}

	var present map[Tile]bool
	for i, item := range on {
		if !item.Linked {
			continue
		}

		if present == nil {
			present = make(map[Tile]bool, len(on))
			for _, other := range on {
				present[other.Tile] = true
			}
		}

		if !present[item.Link] {
			on[i].Link, on[i].Linked = Tile{}, false
		}
	}

	return on
}

// CanHoldItem returns true if an item can lie on the tile at (row, col): it is floor, and
// no fixture covers it.
func (m *TileMap) CanHoldItem(row, col int) bool {
	if !m.GetBit(row, col, FloorBit) {
		return false
	}

	_, covered := m.FixtureCovering(row, col)
	return !covered
}
