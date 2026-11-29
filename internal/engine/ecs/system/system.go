package system

// System is something that runs on every update or every frame.
type System interface {
	Process(elapsedMs int64)
}

// Initializer is a system with something to set up before its first Process: textures to
// load, events to listen for. A system manager calls Init when it is initialized, or as soon
// as the system is added if that has already happened.
type Initializer interface {
	Init()
}

// Exiter is a system with something to release once it will not be processed again.
type Exiter interface {
	Exit()
}

// Init initializes a system that asks to be.
func Init(s System) {
	if s, ok := s.(Initializer); ok {
		s.Init()
	}
}

// Exit releases a system that asks to be.
func Exit(s System) {
	if s, ok := s.(Exiter); ok {
		s.Exit()
	}
}
