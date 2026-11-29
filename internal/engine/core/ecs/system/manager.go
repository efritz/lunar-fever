package system

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

type Manager struct {
	initialized bool
	layers      []int
	systems     map[int][]System
}

func NewManager() *Manager {
	return &Manager{
		systems: map[int][]System{},
	}
}

func (m *Manager) Add(system System, layer int) {
	if m.initialized {
		Init(system)
	}

	if _, ok := m.systems[layer]; !ok {
		m.layers = append(m.layers, layer)
		slices.Sort(m.layers)
	}

	m.systems[layer] = append(m.systems[layer], system)
}

func (m *Manager) Init() {
	for _, layer := range m.layers {
		for _, s := range m.systems[layer] {
			Init(s)
		}
	}

	m.initialized = true
}

func (m *Manager) Exit() {
	for _, layer := range m.layers {
		for _, s := range m.systems[layer] {
			Exit(s)
		}
	}

	clear(m.systems)
	m.layers = nil
}

func (m *Manager) Process(elapsedMs int64) {
	systems := telemetry.Start("systems")
	defer systems.End()

	for _, layer := range m.layers {
		for _, s := range m.systems[layer] {
			span := telemetry.StartFor(s)
			s.Process(elapsedMs)
			span.End()
		}
	}
}
