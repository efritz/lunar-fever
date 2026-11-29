package tag

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity/group"
)

// groupPrefix sets the groups that hold tags apart from every other group, so that a tag and
// a group may have the same name.
const groupPrefix = "tag:"

// Manager keeps the tag of each entity. A tag is a group that holds at most one entity, and
// an entity has at most one tag: membership, the events that announce a change, and
// forgetting an entity that is removed are all the group manager's. What is kept here is who
// holds each tag, which is what makes it unique.
type Manager struct {
	groups        *group.Manager
	tagByEntityID map[int64]string
	holderByTag   map[string]entity.Entity
}

func NewManager(entities *entity.Manager, groups *group.Manager) *Manager {
	m := &Manager{
		groups:        groups,
		tagByEntityID: map[int64]string{},
		holderByTag:   map[string]entity.Entity{},
	}

	entities.Removed.Subscribe(m.onEntityRemoved)
	return m
}

func (m *Manager) HasTag(e entity.Entity, tag string) bool {
	return m.groups.HasGroup(e, groupPrefix+tag)
}

// SetTag gives an entity a tag in place of the one it has. It panics if another entity holds
// the tag.
func (m *Manager) SetTag(e entity.Entity, tag string) {
	if m.HasTag(e, tag) {
		return
	}
	if _, ok := m.holderByTag[tag]; ok {
		panic("tag already set")
	}

	m.forget(e)
	m.tagByEntityID[e.ID] = tag
	m.holderByTag[tag] = e
	m.groups.AddGroup(e, groupPrefix+tag)
}

// RemoveTag takes the tag from an entity, leaving it free for another.
func (m *Manager) RemoveTag(e entity.Entity) {
	m.forget(e)
}

// forget drops the tag an entity has, if it has one, here and in its group.
func (m *Manager) forget(e entity.Entity) {
	tag, ok := m.tagByEntityID[e.ID]
	if !ok {
		return
	}

	delete(m.tagByEntityID, e.ID)
	delete(m.holderByTag, tag)
	m.groups.RemoveGroup(e, groupPrefix+tag)
}

func (m *Manager) onEntityRemoved(e entity.RemovedEvent) {
	// The group manager drops the entity's groups itself, in whichever order the two hear
	if tag, ok := m.tagByEntityID[e.Entity.ID]; ok {
		delete(m.tagByEntityID, e.Entity.ID)
		delete(m.holderByTag, tag)
	}
}
