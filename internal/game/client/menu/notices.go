package menu

import (
	"sync"
)

// Notice is a line a screen has to say that is not an entry: what went wrong (an error), or
// what the player should know (a note). Menus draw them in their lower left corner, where
// what is printed to the terminal would not be seen, and where a game that is running writes
// nothing.
type Notice struct {
	Text  string
	Error bool
}

// notices is the list of what the screens have to say. It is added to from any thread, since
// the update check and the building of a game run off the game's thread, and is read by the
// menus on the game's.
type notices struct {
	mu   sync.Mutex
	list []Notice
}

// add appends a notice, unless the same is there already: a check that fails the same way
// twice says so once.
func (n *notices) add(notice Notice) {
	n.mu.Lock()
	defer n.mu.Unlock()

	for _, have := range n.list {
		if have == notice {
			return
		}
	}

	n.list = append(n.list, notice)
}

// all returns the notices in the order they were added.
func (n *notices) all() []Notice {
	n.mu.Lock()
	defer n.mu.Unlock()

	return append([]Notice(nil), n.list...)
}
