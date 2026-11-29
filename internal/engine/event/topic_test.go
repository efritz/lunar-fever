package event

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type ping struct{ Value int }

func TestTopicPublishesToSubscribersInOrder(t *testing.T) {
	var topic Topic[ping]
	topic.Publish(ping{1}) // no subscribers

	var log []string
	topic.Subscribe(func(e ping) { log = append(log, "first") })
	topic.Subscribe(func(e ping) { log = append(log, "second") })

	var got []int
	topic.Subscribe(func(e ping) { got = append(got, e.Value) })

	topic.Publish(ping{2})
	topic.Publish(ping{3})
	assert.Equal(t, []string{"first", "second", "first", "second"}, log)
	assert.Equal(t, []int{2, 3}, got)
}

func TestTopicSubscriberAddedWhilePublishingHearsTheNextEvent(t *testing.T) {
	var topic Topic[ping]

	late := 0
	added := false
	topic.Subscribe(func(e ping) {
		if !added {
			added = true
			topic.Subscribe(func(ping) { late++ })
		}
	})

	topic.Publish(ping{1})
	assert.Equal(t, 0, late)
	topic.Publish(ping{2})
	assert.Equal(t, 1, late)
}

func TestTopicsAreIndependent(t *testing.T) {
	var a, b Topic[ping]

	heard := 0
	a.Subscribe(func(ping) { heard++ })
	b.Publish(ping{1})
	assert.Equal(t, 0, heard)
}
