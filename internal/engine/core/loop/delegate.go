package loop

// Delegate is what a game loop drives: it is initialized once, updated and rendered until the
// loop is stopped, and then released.
type Delegate interface {
	Init()
	Exit()
	Update(elapsedMs int64)
	Render(elapsedMs int64)
}
