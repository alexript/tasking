package state

import (
	"sync"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

type GroupEventKind string

const (
	GroupEventCreated    GroupEventKind = "group.created"
	GroupEventRenamed    GroupEventKind = "group.renamed"
	GroupEventDeleted    GroupEventKind = "group.deleted"
	GroupEventRestored   GroupEventKind = "group.restored"
	GroupEventAssigned   GroupEventKind = "epic.assigned"
	GroupEventUnassigned GroupEventKind = "epic.unassigned"
	GroupEventMoved      GroupEventKind = "epic.moved"
)

type GroupEvent struct {
	Kind        GroupEventKind
	ProjectHash string
	GroupID     GroupID
	EpicID      domain.ID
	At          time.Time
}

// GroupEvents is a process-wide pub/sub bus for user state changes.
type GroupEvents struct {
	mutex       sync.Mutex
	subscribers []func(GroupEvent)
}

var userGroupEvents = &GroupEvents{}

// SubscribeGroupEvents registers a subscriber and returns an unsubscribe
// function. Subscribers are invoked synchronously on the publishing
// goroutine and must not call back into the bus.
func SubscribeGroupEvents(subscriber func(GroupEvent)) func() {
	userGroupEvents.mutex.Lock()
	defer userGroupEvents.mutex.Unlock()
	userGroupEvents.subscribers = append(userGroupEvents.subscribers, subscriber)
	index := len(userGroupEvents.subscribers) - 1
	return func() {
		userGroupEvents.mutex.Lock()
		defer userGroupEvents.mutex.Unlock()
		userGroupEvents.subscribers[index] = nil
	}
}

// PublishGroupEvent notifies every subscriber; a nil or unsubscribed slot is
// skipped. Panics from subscribers are not caught.
func PublishGroupEvent(event GroupEvent) {
	userGroupEvents.mutex.Lock()
	subscribers := make([]func(GroupEvent), len(userGroupEvents.subscribers))
	copy(subscribers, userGroupEvents.subscribers)
	userGroupEvents.mutex.Unlock()
	for _, subscriber := range subscribers {
		if subscriber != nil {
			subscriber(event)
		}
	}
}
