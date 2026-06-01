package coherence

import (
	"log/slog"
	"sync"
	"sync/atomic"
)

// EventType identifies the type of coherence event.
type EventType int

const (
	EventInvalidate EventType = iota
	EventUpdate
	EventFlush
)

// Event is a cache coherence event.
type Event struct {
	Type  EventType `json:"type"`
	Key   string    `json:"key"`
	Value []byte    `json:"value,omitempty"`
	From  string    `json:"from"`
}

// EventBus is an in-process pub/sub bus for coherence events.
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string]chan Event
	dropped     atomic.Int64
}

// NewBus creates a new EventBus.
func NewBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string]chan Event),
	}
}

// Subscribe returns a channel that receives events for the given nodeID.
func (b *EventBus) Subscribe(nodeID string) chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan Event, 1000)
	b.subscribers[nodeID] = ch
	return ch
}

// Unsubscribe removes the subscription.
func (b *EventBus) Unsubscribe(nodeID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[nodeID]; ok {
		close(ch)
		delete(b.subscribers, nodeID)
	}
}

// Publish sends an event to all subscribers except the sender.
func (b *EventBus) Publish(e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for nodeID, ch := range b.subscribers {
		if nodeID == e.From {
			continue
		}
		// Non-blocking: drop the event if the subscriber buffer is full. We
		// log the first drop per minute so a stuck consumer is observable in
		// production logs without flooding them.
		select {
		case ch <- e:
		default:
			if dropped := b.dropped.Add(1); dropped == 1 || dropped%1000 == 0 {
				slog.Warn("coherence_event_dropped",
					slog.String("from", e.From),
					slog.String("subscriber", nodeID),
					slog.Int64("total_dropped", dropped))
			}
		}
	}
}

// Dropped returns the total number of events dropped because subscriber
// buffers were full. Useful for tests and operational telemetry.
func (b *EventBus) Dropped() int64 { return b.dropped.Load() }
