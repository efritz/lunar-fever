package world

import "strconv"

// ObjectiveText is what the game asks of the player, as they are shown it.
const ObjectiveText = "Kill every scientist"

// Objective is how far the player has got with what the game asks of them, which is to
// kill every npc: how many npcs there are, and how many of them are still alive.
type Objective struct {
	Alive int
	Total int
}

// Complete returns true once no npc is alive, which is so from the start in a world
// without any.
func (o Objective) Complete() bool {
	return o.Alive == 0
}

// Progress returns how far the objective has got, as the player is shown it.
func (o Objective) Progress() string {
	if o.Complete() {
		return "Complete"
	}

	return strconv.Itoa(o.Alive) + " of " + strconv.Itoa(o.Total) + " alive"
}

// Objective returns how far the player has got with the objective. It is counted from the
// npcs when it is asked and kept nowhere, so nothing has to hear of a death for it to be
// right. An npc that has died is still an npc (Fallen).
func (w *World) Objective() Objective {
	objective := Objective{}
	for _, npc := range w.NpcCollection.Entities() {
		objective.Total++

		if !w.Fallen(npc) {
			objective.Alive++
		}
	}

	return objective
}
