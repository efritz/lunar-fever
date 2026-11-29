package state

type table struct{ rows []int }

const cooldown = 0.5

var (
	traits = map[string]int{"reroute": 1}
	sizes  = []int{1, 2, 3}
	limit  = 4

	nextID   int
	seen     = map[int]bool{}
	scratch  []int
	shared   table
	debug    bool
	position [2]float32
)

type world struct {
	nextID int
	seen   map[int]bool
}

func (w *world) read() int {
	total := limit + traits["reroute"]
	for _, size := range sizes {
		total += size
	}

	// Writes to the world and to locals are what the rule asks for.
	w.nextID++
	w.seen[total] = true
	local := sizes
	_ = local
	limit := 5
	limit++

	return total + limit
}

func write() *bool {
	nextID++            // want `package-level variable nextID is written to`
	nextID += 2         // reported once per variable
	seen[nextID] = true // want `package-level variable seen is written to`
	delete(seen, 1)

	return &debug // want `package-level variable debug is written to`
}

func writeNested() {
	func() {
		scratch = append(scratch, 1) // want `package-level variable scratch is written to`
	}()

	shared.rows = nil // want `package-level variable shared is written to`
	position[0] = 1   // want `package-level variable position is written to`
}
