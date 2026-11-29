package system

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeSystem struct {
	name string
	log  *[]string
}

func (s *fakeSystem) Init() { *s.log = append(*s.log, "init "+s.name) }
func (s *fakeSystem) Exit() { *s.log = append(*s.log, "exit "+s.name) }
func (s *fakeSystem) Process(elapsedMs int64) {
	*s.log = append(*s.log, fmt.Sprintf("process %s %d", s.name, elapsedMs))
}

func TestManagerOrdersByLayerThenInsertion(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(&fakeSystem{"c", &log}, 5)
	m.Add(&fakeSystem{"a", &log}, 1)
	m.Add(&fakeSystem{"d", &log}, 5)
	m.Add(&fakeSystem{"b", &log}, 3)
	m.Add(&fakeSystem{"neg", &log}, -2)
	assert.Empty(t, log, "systems are not initialized until Init")

	m.Init()
	assert.Equal(t, []string{"init neg", "init a", "init b", "init c", "init d"}, log)

	log = nil
	m.Process(16)
	assert.Equal(t, []string{"process neg 16", "process a 16", "process b 16", "process c 16", "process d 16"}, log)

	log = nil
	m.Exit()
	assert.Equal(t, []string{"exit neg", "exit a", "exit b", "exit c", "exit d"}, log)
}

func TestManagerAddAfterInitInitializesImmediately(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(&fakeSystem{"a", &log}, 2)
	m.Init()

	log = nil
	m.Add(&fakeSystem{"b", &log}, 1)
	assert.Equal(t, []string{"init b"}, log)

	log = nil
	m.Process(1)
	assert.Equal(t, []string{"process b 1", "process a 1"}, log)
}

func TestManagerExitRemovesSystems(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(&fakeSystem{"a", &log}, 1)
	m.Init()
	m.Exit()

	log = nil
	m.Process(1)
	m.Exit()
	assert.Empty(t, log)
}

type processOnly struct{ processed int }

func (s *processOnly) Process(elapsedMs int64) { s.processed++ }

func TestManagerRunsASystemWithoutInitOrExit(t *testing.T) {
	s := &processOnly{}
	m := NewManager()
	m.Add(s, 0)

	assert.NotPanics(t, func() {
		m.Init()
		m.Process(1)
		m.Add(&processOnly{}, 0)
		m.Exit()
	})
	assert.Equal(t, 1, s.processed)
}

func TestManagerEmpty(t *testing.T) {
	m := NewManager()
	assert.NotPanics(t, func() {
		m.Init()
		m.Process(1)
		m.Exit()
	})
}
