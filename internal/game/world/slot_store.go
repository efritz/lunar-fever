package world

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// Slot is one slot of a store: the object in it, if Filled.
type Slot struct {
	Object entity.Entity
	Filled bool
}

// LockerSlot is a Slot of a receiving locker.
type LockerSlot = Slot

// SlotStore is a row of slots that each hold one object or are empty: the one thing that a
// receiving locker, the cargo area of a rover, and the rack of the suits are. It
// does not know whose it is, and does not know how many slots it has: the owner says (Tuning)
// when it asks, so that the number can be tuned while the world runs. An object in a slot is
// Carried and has no body, as one in an inventory has none, so that it is in exactly one place
// (World.PlacesOf).
//
// A store has a rule of what it takes (Accepts): by size, and for a rack by kind.
type SlotStore struct {
	// size is the size of object that the store takes, and nothing else.
	size ObjectSize

	// only, if only is set, is the one kind that the store takes, as the rack takes suits.
	only    ObjectKind
	hasOnly bool

	// slots is what is in each slot, from the first. It is as long as the last slot that holds
	// something, and a slot past its end is empty, so a store whose capacity was lowered keeps
	// the objects it held past the new end, which can be taken out and not put back.
	slots []Slot
}

// NewSlotStore returns an empty store that takes objects of a size.
func NewSlotStore(size ObjectSize) *SlotStore {
	return &SlotStore{size: size}
}

// NewKindStore returns an empty store that takes objects of one kind and no other.
func NewKindStore(kind ObjectKind) *SlotStore {
	return &SlotStore{size: kind.Size(), only: kind, hasOnly: true}
}

// Clone returns a copy that shares nothing with the store.
func (s *SlotStore) Clone() *SlotStore {
	return &SlotStore{size: s.size, only: s.only, hasOnly: s.hasOnly, slots: append([]Slot(nil), s.slots...)}
}

// Accepts returns an error that says why the store does not take an object of a kind, or nil
// if it does.
func (s *SlotStore) Accepts(kind ObjectKind) error {
	switch {
	case s.hasOnly && kind != s.only:
		return fmt.Errorf("only a %s hangs here, not a %s", strings.ToLower(s.only.Name()), strings.ToLower(kind.Name()))
	case kind.Size() == s.size:
		return nil
	case s.size == SizeSmall:
		return fmt.Errorf("a %s is too big to fit", kind.Name())
	default:
		return fmt.Errorf("a %s is too small to be worth a slot", kind.Name())
	}
}

// Filled returns true if a slot holds an object.
func (s *SlotStore) Filled(slot int) bool {
	return slot >= 0 && slot < len(s.slots) && s.slots[slot].Filled
}

// At returns the object in a slot, and false if it is empty or not a slot.
func (s *SlotStore) At(slot int) (entity.Entity, bool) {
	if !s.Filled(slot) {
		return entity.Entity{}, false
	}

	return s.slots[slot].Object, true
}

// FirstFilled returns the first slot that holds an object, and false if none does.
func (s *SlotStore) FirstFilled() (int, bool) {
	for i, slot := range s.slots {
		if slot.Filled {
			return i, true
		}
	}

	return 0, false
}

// LastFilled returns the last slot that holds an object, and false if none does.
func (s *SlotStore) LastFilled() (int, bool) {
	if len(s.slots) == 0 {
		return 0, false
	}

	return len(s.slots) - 1, true
}

// Free returns true if an object can be put in a slot of a store of a number of slots: it is
// one of them, and is empty.
func (s *SlotStore) Free(slot, capacity int) bool {
	return slot >= 0 && slot < capacity && !s.Filled(slot)
}

// FirstFree returns the first empty slot of a store of a number of slots, and false if every
// one is filled.
func (s *SlotStore) FirstFree(capacity int) (int, bool) {
	for i := range capacity {
		if !s.Filled(i) {
			return i, true
		}
	}

	return 0, false
}

// Count returns how many slots hold an object.
func (s *SlotStore) Count() int {
	count := 0
	for _, slot := range s.slots {
		if slot.Filled {
			count++
		}
	}

	return count
}

// Put fills a slot with an object, which must have no body and be carried. The slot must be
// free (Free) and the object accepted (Accepts), which the caller has asked.
func (s *SlotStore) Put(slot int, object entity.Entity) {
	for len(s.slots) <= slot {
		s.slots = append(s.slots, Slot{})
	}

	s.slots[slot] = Slot{Object: object, Filled: true}
}

// Take empties a filled slot, and returns what was in it.
func (s *SlotStore) Take(slot int) entity.Entity {
	object := s.slots[slot].Object
	s.slots[slot] = Slot{}

	for len(s.slots) > 0 && !s.slots[len(s.slots)-1].Filled {
		s.slots = s.slots[:len(s.slots)-1]
	}

	return object
}

// Slots returns the slots from the first, as many as a store of a number of slots has, or more
// while a slot past that number still holds an object.
func (s *SlotStore) Slots(capacity int) []Slot {
	slots := make([]Slot, max(capacity, len(s.slots)))
	copy(slots, s.slots)

	return slots
}

// FindHeld returns the first object held, in the order of the slots, that the test accepts,
// without making a list of them as Held does.
func (s *SlotStore) FindHeld(accept func(entity.Entity) bool) (entity.Entity, bool) {
	for _, slot := range s.slots {
		if slot.Filled && accept(slot.Object) {
			return slot.Object, true
		}
	}

	return entity.Entity{}, false
}

// Held returns the objects in the slots, in the order of the slots, and nil if there are none.
func (s *SlotStore) Held() []entity.Entity {
	var held []entity.Entity
	for _, slot := range s.slots {
		if slot.Filled {
			held = append(held, slot.Object)
		}
	}

	return held
}
