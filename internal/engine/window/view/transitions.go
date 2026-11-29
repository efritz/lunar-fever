package view

// transitionMs is how long a view takes to fade in when it is added and to fade out once
// it is closed.
const transitionMs = 150

// Transition is the handle a view has on its own fade when it is shown through a
// TransitionView: how visible it is, and the way to dismiss itself.
type Transition struct {
	position float32
	closing  bool
}

// Alpha returns how visible the view is, from 0 when it has just been added or has faded
// out to 1 when it is fully shown. A view multiplies the alpha of what it draws by it.
func (t *Transition) Alpha() float32 {
	return t.position
}

// Close begins fading the view out. It is removed from its manager once it is invisible.
func (t *Transition) Close() {
	t.closing = true
}

// TransitionView fades the view it wraps in when it is added to a manager and out when it
// is closed, and removes it once it has faded out.
type TransitionView struct {
	view        View
	viewManager *Manager
	transition  *Transition
}

// NewTransitionView returns a view that fades in and out around the one build returns.
// build is given the transition so that the view can draw with its alpha and close itself.
func NewTransitionView(viewManager *Manager, build func(transition *Transition) View) View {
	transition := &Transition{}

	return &TransitionView{
		view:        build(transition),
		viewManager: viewManager,
		transition:  transition,
	}
}

func (v *TransitionView) InnerView() View {
	return v.view
}

// Close begins fading the view out, as the wrapped view does through its transition.
func (v *TransitionView) Close() {
	v.transition.Close()
}

func (v *TransitionView) Init() {
	v.view.Init()
}

func (v *TransitionView) Exit() {
	v.view.Exit()
}

func (v *TransitionView) Update(elapsedMs int64, hasFocus bool) {
	step := float32(elapsedMs) / transitionMs

	// A view that is closing no longer acts on input; it only fades.
	if v.transition.closing {
		v.transition.position = max(v.transition.position-step, 0)
		if v.transition.position == 0 {
			v.viewManager.Remove(v)
		}

		return
	}

	v.transition.position = min(v.transition.position+step, 1)

	if hasFocus {
		v.view.Update(elapsedMs, hasFocus)
	}
}

func (v *TransitionView) Render(elapsedMs int64) {
	v.view.Render(elapsedMs)
}

// IsOverlay reports whether the views beneath keep the focus. They do beneath a view that
// is closing, whatever it wraps, so that the game resumes as its pause menu fades and does
// not wait for it to be gone.
func (v *TransitionView) IsOverlay() bool {
	return v.transition.closing || v.view.IsOverlay()
}
