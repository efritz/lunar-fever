package world

import "strconv"

// ObjectiveText is what the game asks of the player, as they are shown it.
const ObjectiveText = "Infect every scientist"

// Hosts is how far the player has got with what the game asks of them, which is to infect
// every scientist: how many of the scientists are infected and up, how many are up and not
// infected, and how many have fallen. A scientist is counted once, so the three add up to
// all of them, the body the player is among them.
type Hosts struct {
	Infected   int
	Uninfected int
	Dead       int
}

// Total returns how many scientists there are, of any of the three kinds.
func (h Hosts) Total() int {
	return h.Infected + h.Uninfected + h.Dead
}

// Progress returns how many of each there are, as the player is shown it.
func (h Hosts) Progress() string {
	return strconv.Itoa(h.Infected) + " infected, " +
		strconv.Itoa(h.Uninfected) + " uninfected, " +
		strconv.Itoa(h.Dead) + " dead"
}

// Hosts returns how many scientists are infected, uninfected, and dead. It is counted from
// the scientists when it is asked and kept nowhere, so nothing has to hear of an infection
// or a death for it to be right. It counts the scientists and not the npcs, since the body
// the player is is not an npc and the body they left is. A scientist that has fallen is dead
// whether or not it was infected (Fallen).
func (w *World) Hosts() Hosts {
	hosts := Hosts{}
	for _, scientist := range w.ScientistCollection.Entities() {
		switch {
		case w.Fallen(scientist):
			hosts.Dead++
		case w.Infected(scientist):
			hosts.Infected++
		default:
			hosts.Uninfected++
		}
	}

	return hosts
}
