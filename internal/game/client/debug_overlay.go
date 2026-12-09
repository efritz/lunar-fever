package client

// DebugDisplay is one part of the debug overlay that is shown and hidden on its own, or
// several of them together: a display is a bit, so a set of displays is a DebugDisplay too.
type DebugDisplay uint16

const (
	// DebugColliders is the cover bound and the fixtures of every body.
	DebugColliders DebugDisplay = 1 << iota

	// DebugNavmesh is the navigation mesh and graph, drawn over the base.
	DebugNavmesh

	// DebugPaths is the waypoints each npc is walking and the spots it found blocked.
	DebugPaths

	// DebugRoutes is each npc's way through the rooms and the rooms it may not enter.
	DebugRoutes

	// DebugRoomGraph is the graph of the rooms and the doorways that join them.
	DebugRoomGraph

	// DebugRooms is the tint and label of each room and the marks on its portals.
	DebugRooms

	// DebugPressure is the flow of air, the holes it leaves by, and its force on bodies.
	DebugPressure

	// DebugBreach is the mark on the wall under the mouse, and the key that breaches it.
	DebugBreach

	// DebugSuspicion is the points of suspicion of each npc that has any, drawn beside it.
	DebugSuspicion

	// DebugCheats is the keys that stand in for what the game does not do yet: hurting the
	// player, and releasing poison. They do nothing while it is hidden, so that a key pressed
	// in play is not a cheat.
	DebugCheats

	// DebugAll is every display.
	DebugAll = DebugCheats<<1 - 1
)

// NamedDebugDisplays is a display, or a set of them, with the name it is asked for by.
type NamedDebugDisplays struct {
	Name     string
	Displays DebugDisplay
	Shows    string
}

// DebugDisplayNames names each display. A new display gets a constant above, a row here,
// and a check of DebugOverlay.Shows in whatever draws it.
var DebugDisplayNames = []NamedDebugDisplays{
	{"collision", DebugColliders, "the bounds and fixtures of every body"},
	{"navmesh", DebugNavmesh, "the navigation mesh and graph"},
	{"paths", DebugPaths, "each npc's waypoints and blocked spots"},
	{"routes", DebugRoutes, "each npc's way through the rooms"},
	{"graph", DebugRoomGraph, "the graph of rooms and doorways"},
	{"rooms", DebugRooms, "the tint, label, and portals of each room"},
	{"pressure", DebugPressure, "the flow of air and its force on bodies"},
	{"breach", DebugBreach, "the wall under the mouse, which x breaches"},
	{"suspicion", DebugSuspicion, "the points of suspicion of each npc that has any"},
	{"cheats", DebugCheats, "the keys b, which hurts the player, and v, which releases poison, and the console commands that change the game"},
}

// DebugDisplaySets names the displays that are worth having up together. A set is asked for
// by name wherever a display is.
var DebugDisplaySets = []NamedDebugDisplays{
	{"all", DebugAll, "every display"},
	{"pathfinding", DebugNavmesh | DebugPaths | DebugRoutes | DebugRoomGraph, "navmesh, paths, routes, graph"},
	{"decompression", DebugRooms | DebugPressure | DebugBreach, "rooms, pressure, breach"},
}

// LookupDebugDisplays returns the display or the set of displays with the given name.
func LookupDebugDisplays(name string) (DebugDisplay, bool) {
	for _, table := range [][]NamedDebugDisplays{DebugDisplayNames, DebugDisplaySets} {
		for _, named := range table {
			if named.Name == name {
				return named.Displays, true
			}
		}
	}

	return 0, false
}

// DebugOverlay is which displays of the debug overlay are shown. The zero value shows none.
type DebugOverlay struct {
	shown DebugDisplay

	// restored is what Toggle brings back: the displays that were shown when it last hid
	// them.
	restored DebugDisplay
}

// Shown returns every display that is shown.
func (o *DebugOverlay) Shown() DebugDisplay {
	return o.shown
}

// Shows returns true if any of the given displays is shown.
func (o *DebugOverlay) Shows(displays DebugDisplay) bool {
	return o.shown&displays != 0
}

// ShowsAll returns true if every one of the given displays is shown.
func (o *DebugOverlay) ShowsAll(displays DebugDisplay) bool {
	return o.shown&displays == displays
}

// Show shows the given displays and leaves the others as they are.
func (o *DebugOverlay) Show(displays DebugDisplay) {
	o.shown |= displays
}

// Hide hides the given displays and leaves the others as they are.
func (o *DebugOverlay) Hide(displays DebugDisplay) {
	o.shown &^= displays
}

// Only shows the given displays and hides every other.
func (o *DebugOverlay) Only(displays DebugDisplay) {
	o.shown = displays
}

// Flip hides the given displays if all of them are shown, and shows them all otherwise.
func (o *DebugOverlay) Flip(displays DebugDisplay) {
	if o.ShowsAll(displays) {
		o.Hide(displays)
	} else {
		o.Show(displays)
	}
}

// Toggle hides the overlay if any of it is shown. Otherwise it shows what it last hid, and
// every display if it has hidden nothing yet.
func (o *DebugOverlay) Toggle() {
	if o.shown != 0 {
		o.restored, o.shown = o.shown, 0
		return
	}

	o.shown = o.restored
	if o.shown == 0 {
		o.shown = DebugAll
	}
}
