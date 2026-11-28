package world

// NpcBehavior is how an npc deals with the bodies in its way. It is chosen for each npc by
// whatever decides what that npc is doing, and may change at any time.
type NpcBehavior int

const (
	// NpcBehaviorReroute steps around other bodies. When one blocks its way for longer than
	// its patience it looks for another way to its target, and waits if there is none.
	NpcBehaviorReroute NpcBehavior = iota

	// NpcBehaviorWait steps around other bodies, and stops short of one it cannot get around
	// for as long as that body is in its way.
	NpcBehaviorWait

	// NpcBehaviorHold stays on its line. It stops short of a body in its way instead of
	// stepping around it.
	NpcBehaviorHold

	// NpcBehaviorShove ignores other bodies and walks into them.
	NpcBehaviorShove
)

// behaviorTraits is everything that sets one behavior apart from another. The movement
// system asks for these and never for a particular behavior, so what a behavior means is
// read off its row of the table below, and a new behavior is a new row.
type behaviorTraits struct {
	// letter identifies the behavior on an npc's badge.
	letter string

	// avoids is true if the npc keeps clear of other bodies: it slows or stops for one in
	// its way, and counts as having arrived once it has stopped for one standing on its
	// target. One that does not walks into them.
	avoids bool

	// sidesteps is true if the npc turns off its line to get around a body, where the
	// navigation mesh leaves it room to. It only matters to one that avoids.
	sidesteps bool

	// reroutes is true if the npc looks for another way to its target once a body has
	// blocked its way for longer than its patience.
	reroutes bool

	// givesWay is true if the npc stays out of a lane that any other npc is coming through
	// the other way, and gets out of the way of one that it is in a standoff with. One that
	// does not takes turns only with others like it.
	givesWay bool

	// stepsAside is true if the npc moves out of the way of another npc when it has nowhere
	// to go itself.
	stepsAside bool

	// leans is true if the npc turns to its right once a body has stopped it, so that two
	// of them pushing against each other slide past instead of staying nose to nose.
	leans bool
}

var traitsByBehavior = map[NpcBehavior]behaviorTraits{
	NpcBehaviorReroute: {letter: "R", avoids: true, sidesteps: true, reroutes: true, givesWay: true, stepsAside: true},
	NpcBehaviorWait:    {letter: "W", avoids: true, sidesteps: true, givesWay: true, stepsAside: true},
	NpcBehaviorHold:    {letter: "H", avoids: true},
	NpcBehaviorShove:   {letter: "S", leans: true},
}

// traits returns what the behavior does. A behavior that is not in the table is the default.
func (b NpcBehavior) traits() behaviorTraits {
	if traits, ok := traitsByBehavior[b]; ok {
		return traits
	}

	return traitsByBehavior[NpcBehaviorReroute]
}

// Letter returns the letter that identifies the behavior on an npc's badge.
func (b NpcBehavior) Letter() string { return b.traits().letter }
