package crew

import (
	"slices"
	"strings"
	"testing"
)

func TestDrawIsAFunctionOfTheSeed(t *testing.T) {
	a, b := Draw(7, 20), Draw(7, 20)
	if !slices.Equal(a, b) {
		t.Fatalf("the same seed drew two crews:\n%v\n%v", a, b)
	}

	if slices.Equal(a, Draw(8, 20)) {
		t.Fatalf("two seeds drew the same crew")
	}
}

func TestDrawIsPrefixStable(t *testing.T) {
	long := Draw(3, 50)
	for _, k := range []int{0, 1, 2, 17, 50} {
		if short := Draw(3, k); !slices.Equal(short, long[:k]) {
			t.Fatalf("the crew of %d is not the first %d of a crew of 50", k, k)
		}
	}
}

func TestDrawNeverRepeatsAFullName(t *testing.T) {
	crew := Draw(5, Pairs)
	if len(crew) != Pairs {
		t.Fatalf("drew %d, want %d", len(crew), Pairs)
	}

	seen := map[string]bool{}
	for _, person := range crew {
		if seen[person.FullName()] {
			t.Fatalf("%q is in the crew twice", person.FullName())
		}
		seen[person.FullName()] = true

		if strings.ContainsAny(person.Surname, "0123456789") {
			t.Fatalf("%q has a numeral within the first %d", person.FullName(), Pairs)
		}
	}
}

func TestDrawPastThePoolGivesANumeral(t *testing.T) {
	crew := Draw(5, Pairs+1)
	last := crew[Pairs]

	if !strings.HasSuffix(last.Surname, " 2") {
		t.Fatalf("the person after the pool is %q, want a numeral after the surname", last.FullName())
	}

	seen := map[string]bool{}
	for _, person := range crew {
		if seen[person.FullName()] {
			t.Fatalf("%q is in the crew twice", person.FullName())
		}
		seen[person.FullName()] = true
	}
}

func TestLookDoesNotDependOnTheNames(t *testing.T) {
	// The look of the person at a place is a function of the seed and the place alone.
	for i, person := range Draw(9, 30) {
		if person.Hair != look(9, i) {
			t.Fatalf("person %d has hair %v, want %v", i, person.Hair, look(9, i))
		}
	}
}

func TestSeveralHairColorsAreDrawn(t *testing.T) {
	colors := map[Color]bool{}
	for _, person := range Draw(1, 10) {
		colors[person.Hair] = true
	}

	if len(colors) < 3 {
		t.Fatalf("a crew of ten has %d colors of hair, want several", len(colors))
	}
}

func TestPoolsAreUnique(t *testing.T) {
	for name, pool := range map[string][]string{"first names": FirstNames[:], "surnames": Surnames[:]} {
		seen := map[string]bool{}
		for _, word := range pool {
			if seen[word] {
				t.Fatalf("%q is in the %s twice", word, name)
			}
			seen[word] = true
		}
	}
}

func TestPoolsHoldNoNameOfTheFilm(t *testing.T) {
	film := []string{
		"macready", "childs", "blair", "garry", "copper", "palmer", "nauls", "bennings", "clark",
		"norris", "fuchs", "windows", "vance", "sanders", "george", "larry", "sam", "edgar", "peter",
		"richard", "charles", "donald", "dave", "bobby", "matthew", "robert", "john", "kurt", "wilford",
	}

	for _, word := range append(FirstNames[:], Surnames[:]...) {
		if slices.Contains(film, strings.ToLower(word)) {
			t.Fatalf("%q is a name of the crew of the film", word)
		}
	}
}

func TestInitial(t *testing.T) {
	if got := (Identity{First: "Ines", Surname: "Varga"}).Initial(); got != "I. Varga" {
		t.Fatalf("got %q", got)
	}
}
