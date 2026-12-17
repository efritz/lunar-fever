// Package crew is who the people of a level are: a first name and a surname and the color of the
// hair, each drawn from a pool by a seed. It imports nothing of the world, so a level, the
// simulator, and a test all draw the same crew from the same seed.
//
// Everything here is deterministic: the draw uses a *rand.Rand of its own, seeded from the seed
// it is given, and never the source that the world's motes draw on, so drawing a crew changes
// nothing that the update reads.
package crew

import (
	"math/rand"
	"strconv"
)

// Color is a color of hair, as the three channels of a screen.
type Color struct {
	R, G, B uint8
}

// Identity is a person's name and look.
type Identity struct {
	First   string
	Surname string
	Hair    Color
}

// FullName returns the first name and the surname: "Ines Varga".
func (i Identity) FullName() string {
	return i.First + " " + i.Surname
}

// Initial returns the first initial and the surname, which is what a badge says: "I. Varga".
func (i Identity) Initial() string {
	if i.First == "" {
		return i.Surname
	}

	return string([]rune(i.First)[:1]) + ". " + i.Surname
}

// Pairs is how many full names the pools make before a surname is given a numeral.
const Pairs = len(FirstNames) * len(Surnames)

// salts keep the sources of the crew apart from each other and from every other use of a seed.
const (
	crewSalt = int64(0x4372657753616c74)
	lookSalt = int64(0x4c6f6f6b53616c74)
)

// Draw returns the crew of n people for a seed. No two of a crew share a full name: the pairs of
// first name and surname are shuffled and the first n taken, and past Pairs the shuffle begins
// again with a numeral after the surname. The first k of a crew of n are the crew of k, and the
// look of each person is a function of the seed and their place alone, so that what is added to
// an identity later changes no name and no earlier look.
func Draw(seed int64, n int) []Identity {
	if n <= 0 {
		return nil
	}

	identities := make([]Identity, 0, n)

	for round := 0; len(identities) < n; round++ {
		order := rand.New(rand.NewSource(mix(seed^crewSalt, int64(round)))).Perm(Pairs)

		for _, pair := range order {
			if len(identities) == n {
				break
			}

			surname := Surnames[pair%len(Surnames)]
			if round > 0 {
				surname += " " + strconv.Itoa(round+1)
			}

			identities = append(identities, Identity{
				First:   FirstNames[pair/len(Surnames)],
				Surname: surname,
				Hair:    look(seed, len(identities)),
			})
		}
	}

	return identities
}

// look draws the look of the person at a place of the crew, from a source of its own.
func look(seed int64, index int) Color {
	random := rand.New(rand.NewSource(mix(seed^lookSalt, int64(index))))
	return Hair[random.Intn(len(Hair))]
}

// mix combines a seed and a number into the seed of a source, with the finalizer of splitmix64,
// so that neighboring numbers give sources that have nothing to do with each other.
func mix(seed, n int64) int64 {
	z := uint64(seed) + uint64(n+1)*0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb

	return int64(z ^ (z >> 31))
}
