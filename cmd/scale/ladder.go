package main

import (
	"fmt"
	"slices"
	"strings"
)

// A ladder is a series of sizes, each larger than the one before, that is run to see how the
// cost of a step grows. The first rungs of each are what a run covers unless it asks for more
// (-rungs): the last of them takes minutes and is for when the ones before it were not enough
// to see a trend.
type ladder struct {
	sizes    []size
	standard int
}

const (
	// crowdRooms is the base the crowd ladder holds still: 3,072 tiles, which a crowd of
	// its last rung fills a third of.
	crowdRooms = 64
)

var ladders = map[string]ladder{
	// rooms grows the base and the crowd together, as a larger base would have both. The cost
	// of each npc should stay the same as the base grows, which a bigger mesh to find a way
	// through, and more walls to look at, do not quite allow.
	"rooms": {
		sizes: []size{
			roomsSize(4), roomsSize(16), roomsSize(64), roomsSize(256), roomsSize(1024),
		},
		standard: 4,
	},

	// crowd grows the crowd on a base that stays the same, so that what grows is the number
	// of npcs that each one has to keep clear of.
	"crowd": {
		sizes: []size{
			crowdSize(10), crowdSize(40), crowdSize(160), crowdSize(640), crowdSize(1280),
		},
		standard: 4,
	},
}

func roomsSize(rooms int) size {
	return size{name: fmt.Sprintf("rooms-%04d", rooms), rooms: rooms, npcs: npcsPerRoom * rooms}
}

func crowdSize(npcs int) size {
	return size{name: fmt.Sprintf("crowd-%04d", npcs), rooms: crowdRooms, npcs: npcs}
}

func ladderNames() []string {
	var names []string
	for name := range ladders {
		names = append(names, name)
	}

	slices.Sort(names)
	return names
}

// ladderSizes returns the sizes of a ladder to run: the first n, or its standard ones if n
// is zero.
func ladderSizes(name string, n int) ([]size, error) {
	l, ok := ladders[name]
	if !ok {
		return nil, fmt.Errorf("there is no ladder %q; they are %s", name, strings.Join(ladderNames(), ", "))
	}

	if n == 0 {
		n = l.standard
	}
	if n < 1 || n > len(l.sizes) {
		return nil, fmt.Errorf("the %s ladder has %d sizes, not %d", name, len(l.sizes), n)
	}

	return l.sizes[:n], nil
}
