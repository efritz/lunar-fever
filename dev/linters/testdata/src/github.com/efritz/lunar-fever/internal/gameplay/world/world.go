package world

import (
	"math/rand"
	"slices"
	"sort"
	"strings"
	"time"
)

type system struct {
	elapsedMs int64
	rng       *rand.Rand
	health    map[int]int
}

func newSystem(seed int64) *system {
	return &system{rng: rand.New(rand.NewSource(seed)), health: map[int]int{}}
}

func (s *system) process(elapsedMs int64) time.Duration {
	s.elapsedMs += elapsedMs
	_ = s.rng.Float32()
	_ = s.rng.Intn(4)

	return time.Duration(s.elapsedMs) * time.Millisecond
}

func (s *system) count() (n int) {
	for range s.health {
		n++
	}
	for _ = range s.health {
		n++
	}

	return n
}

// The loops below do the same thing in whatever order the entries come.
func (s *system) commutative(byRoom map[int]map[int]int) (total int, mask uint, ids []int) {
	for id, health := range s.health {
		if health <= 0 {
			delete(s.health, id)
			continue
		}

		total += health
		mask |= uint(health)
	}

	for _, room := range byRoom {
		for id, health := range room {
			if health <= 0 {
				delete(room, id)
			} else {
				total++
			}
		}
	}

	for id := range s.health {
		if id > 0 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)

	var names []string
	for id := range s.health {
		names = append(names, string(rune(id)))
	}
	slices.SortFunc(names, strings.Compare)

	return total, mask, ids
}

func (s *system) orderReachesResult(other map[int]int) (ids []int, sum float32, last int) {
	for id := range s.health { // want `range over a map`
		ids = append(ids, id) // never sorted
	}

	var sorted []int
	sort.Ints(sorted)
	for id := range s.health { // want `range over a map`
		sorted = append(sorted, id) // sorted before the loop, not after
	}

	for _, health := range s.health { // want `range over a map`
		sum += float32(health) // floats round differently in a different order
	}

	for id := range s.health { // want `range over a map`
		delete(other, id)
		last = id
	}

	for id := range s.health { // want `range over a map`
		s.process(int64(id))
	}

	return append(ids, sorted...), sum, last
}

func (s *system) clock() time.Duration {
	start := time.Now()   // want `time.Now reads the wall clock`
	_ = time.Until(start) // want `time.Until reads the wall clock`

	return time.Since(start) // want `time.Since reads the wall clock`
}

func (s *system) random() float32 {
	rand.Shuffle(2, func(i, j int) {}) // want `rand.Shuffle draws from the shared random source`

	return rand.Float32() // want `rand.Float32 draws from the shared random source`
}

func (s *system) order() (first int) {
	for id := range s.health { // want `range over a map`
		return id
	}

	return first
}
