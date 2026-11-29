// Package event delivers events to whoever asked for them.
package event

// Topic is where events of one type are published. Whatever owns the thing the events are
// about holds the topic as a field, so a subscriber says which events it wants by which
// topic it subscribes to, and the compiler checks that its function takes that event.
//
// The zero value is a topic with no subscribers. A topic is held by pointer or as a field of
// something that is: copying one copies its subscribers at that moment.
type Topic[E any] struct {
	subscribers []func(E)
}

// Subscribe has a function called with every event published from now on.
func (t *Topic[E]) Subscribe(subscriber func(E)) {
	t.subscribers = append(t.subscribers, subscriber)
}

// Publish calls every subscriber with an event, in the order they subscribed. A subscriber
// added while an event is being published first hears the next one.
func (t *Topic[E]) Publish(event E) {
	for _, subscriber := range t.subscribers {
		subscriber(event)
	}
}
