// Package events provides a tiny in-process publish/subscribe bus.
// Handlers (webhooks, HA notifications, indexers) subscribe by topic; the
// interface can later be backed by Redis / NATS / MQTT without touching callers.
package events

import (
	"sync"
	"time"
)

const (
	TopicScanStarted  = "scan.started"
	TopicScanFinished = "scan.finished"
	TopicAssetUpdated = "asset.updated"
	TopicNodeOnline   = "node.online"
)

type Event struct {
	Topic     string         `json:"topic"`
	Payload   map[string]any `json:"payload"`
	Timestamp string         `json:"timestamp"`
}

type Handler func(Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func NewBus() *Bus {
	return &Bus{handlers: make(map[string][]Handler)}
}

func (b *Bus) Subscribe(topic string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], h)
}

func (b *Bus) Publish(topic string, payload map[string]any) {
	e := Event{Topic: topic, Payload: payload, Timestamp: time.Now().Format(time.RFC3339)}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, h := range append(b.handlers[topic], b.handlers["*"]...) {
		go h(e)
	}
}
