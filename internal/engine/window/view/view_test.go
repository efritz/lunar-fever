package view

import (
	"fmt"
	"strings"
)

// fakeView records the calls made to it into a shared log.
type fakeView struct {
	name     string
	overlay  bool
	log      *[]string
	onUpdate func()

	inits      int
	exits      int
	updates    int
	renders    int
	lastFocus  bool
	lastUpdate int64
}

func newFakeView(name string, overlay bool, log *[]string) *fakeView {
	return &fakeView{name: name, overlay: overlay, log: log}
}

func (v *fakeView) record(event string, args ...any) {
	if v.log != nil {
		*v.log = append(*v.log, strings.TrimSpace(fmt.Sprintf("%s.%s %s", v.name, event, fmt.Sprint(args...))))
	}
}

func (v *fakeView) Init() { v.inits++; v.record("init") }
func (v *fakeView) Exit() { v.exits++; v.record("exit") }

func (v *fakeView) Update(elapsedMs int64, hasFocus bool) {
	v.updates++
	v.lastFocus = hasFocus
	v.lastUpdate = elapsedMs
	v.record("update", hasFocus)

	if v.onUpdate != nil {
		v.onUpdate()
	}
}

func (v *fakeView) Render(elapsedMs int64) { v.renders++; v.record("render", elapsedMs) }
func (v *fakeView) IsOverlay() bool        { return v.overlay }
