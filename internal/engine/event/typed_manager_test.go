package event

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	pingEventType struct{}
	pongEventType struct{}

	pingListener interface{ OnPing(e pingEvent) }
	pongListener interface{ OnPong(e pongEvent) }

	pingEvent struct{ Value int }
	pongEvent struct{ Value int }

	// otherPingEvent shares pingEventType with pingEvent but has a different listener type.
	otherPingListener interface{ OnOtherPing(e otherPingEvent) }
	otherPingEvent    struct{}
)

func (pingEvent) EventType() pingEventType          { return pingEventType{} }
func (e pingEvent) Notify(l pingListener)           { l.OnPing(e) }
func (pongEvent) EventType() pongEventType          { return pongEventType{} }
func (e pongEvent) Notify(l pongListener)           { l.OnPong(e) }
func (otherPingEvent) EventType() pingEventType     { return pingEventType{} }
func (e otherPingEvent) Notify(l otherPingListener) { l.OnOtherPing(e) }

type recorder struct {
	name  string
	log   *[]string
	pings []int
	pongs []int
}

func (r *recorder) OnPing(e pingEvent) {
	r.pings = append(r.pings, e.Value)
	*r.log = append(*r.log, r.name)
}
func (r *recorder) OnPong(e pongEvent) { r.pongs = append(r.pongs, e.Value) }

func TestDispatchWithoutListeners(t *testing.T) {
	m := NewTypedManager[pingEvent, pingEventType, pingListener](NewManager())
	assert.NotPanics(t, func() { m.Dispatch(pingEvent{Value: 1}) })
}

func TestDispatchNotifiesListenersInOrder(t *testing.T) {
	var log []string
	a := &recorder{name: "a", log: &log}
	b := &recorder{name: "b", log: &log}

	m := NewTypedManager[pingEvent, pingEventType, pingListener](NewManager())
	m.AddListener(a)
	m.AddListener(b)
	m.Dispatch(pingEvent{Value: 1})
	m.Dispatch(pingEvent{Value: 2})

	assert.Equal(t, []int{1, 2}, a.pings)
	assert.Equal(t, []int{1, 2}, b.pings)
	assert.Equal(t, []string{"a", "b", "a", "b"}, log)
}

func TestDispatchSeparatesEventTypes(t *testing.T) {
	var log []string
	r := &recorder{log: &log}

	manager := NewManager()
	pings := NewTypedManager[pingEvent, pingEventType, pingListener](manager)
	pongs := NewTypedManager[pongEvent, pongEventType, pongListener](manager)
	pings.AddListener(r)

	pongs.Dispatch(pongEvent{Value: 7})
	assert.Empty(t, r.pongs)
	assert.Empty(t, r.pings)

	pongs.AddListener(r)
	pongs.Dispatch(pongEvent{Value: 8})
	pings.Dispatch(pingEvent{Value: 9})
	assert.Equal(t, []int{8}, r.pongs)
	assert.Equal(t, []int{9}, r.pings)
}

func TestTypedManagersShareListeners(t *testing.T) {
	var log []string
	r := &recorder{log: &log}

	manager := NewManager()
	NewTypedManager[pingEvent, pingEventType, pingListener](manager).AddListener(r)
	NewTypedManager[pingEvent, pingEventType, pingListener](manager).Dispatch(pingEvent{Value: 3})

	assert.Equal(t, []int{3}, r.pings)
}

func TestSeparateManagersAreIsolated(t *testing.T) {
	var log []string
	r := &recorder{log: &log}

	NewTypedManager[pingEvent, pingEventType, pingListener](NewManager()).AddListener(r)
	NewTypedManager[pingEvent, pingEventType, pingListener](NewManager()).Dispatch(pingEvent{Value: 3})

	assert.Empty(t, r.pings)
}

func TestDispatchListenerTypeMismatchPanics(t *testing.T) {
	var log []string
	manager := NewManager()
	NewTypedManager[pingEvent, pingEventType, pingListener](manager).AddListener(&recorder{log: &log})

	other := NewTypedManager[otherPingEvent, pingEventType, otherPingListener](manager)
	require.PanicsWithValue(t, "Listener type mismatch", func() { other.Dispatch(otherPingEvent{}) })
}
