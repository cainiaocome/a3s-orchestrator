package hub

import (
	"encoding/json"
	"sync"
	"sync/atomic"
)

type hubMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type subscriber struct {
	ch      chan []byte
	dropped uint64
}

// Stats describes SSE backpressure for observability.
type Stats struct {
	Clients int
	Dropped uint64
}

// Hub is a bounded in-process fanout used by the web UI's SSE stream.
// Slow clients never stall message execution or other clients: their oldest
// buffered events are dropped and replaced by a stream.overflow marker so the
// client can reload state.
type Hub struct {
	mu      sync.Mutex
	clients map[chan []byte]*subscriber
	dropped uint64
}

var overflowPayload = []byte(`{"type":"stream.overflow","data":{}}`)

func NewHub() *Hub {
	return &Hub{clients: make(map[chan []byte]*subscriber)}
}

func (h *Hub) Subscribe() chan []byte {
	return h.SubscribeBuffer(256)
}

func (h *Hub) SubscribeBuffer(size int) chan []byte {
	if size < 4 {
		size = 4
	}
	ch := make(chan []byte, size)
	h.mu.Lock()
	h.clients[ch] = &subscriber{ch: ch}
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(ch chan []byte) {
	h.mu.Lock()
	if _, ok := h.clients[ch]; ok {
		delete(h.clients, ch)
		close(ch)
	}
	h.mu.Unlock()
}

func (h *Hub) Broadcast(eventType string, data any) {
	payload, err := json.Marshal(hubMessage{Type: eventType, Data: data})
	if err != nil {
		return
	}
	h.broadcastRaw(payload)
}

func (h *Hub) broadcastRaw(payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch, sub := range h.clients {
		select {
		case ch <- payload:
			continue
		default:
		}
		sub.dropped++
		atomic.AddUint64(&h.dropped, 1)
		// Make room for an overflow marker plus the newest event, dropping
		// oldest queued events. This bounds memory per subscriber at its buffer.
		for len(ch) > cap(ch)-2 {
			select {
			case <-ch:
			default:
			}
			if len(ch) == 0 {
				break
			}
		}
		select {
		case ch <- overflowPayload:
		default:
		}
		select {
		case ch <- payload:
		default:
			// Extremely tiny buffer or concurrent drain: best effort.
		}
	}
}

func (h *Hub) Stats() Stats {
	h.mu.Lock()
	defer h.mu.Unlock()
	var dropped uint64
	for _, sub := range h.clients {
		dropped += sub.dropped
	}
	return Stats{Clients: len(h.clients), Dropped: dropped}
}
