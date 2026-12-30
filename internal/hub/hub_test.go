package hub

import (
	"encoding/json"
	"testing"
)

func TestHubBackpressureSignalsOverflow(t *testing.T) {
	h := NewHub()
	ch := h.SubscribeBuffer(4)
	defer h.Unsubscribe(ch)
	for i := 0; i < 20; i++ {
		h.Broadcast("session.delta", map[string]any{"i": i})
	}
	stats := h.Stats()
	if stats.Clients != 1 || stats.Dropped == 0 {
		t.Fatalf("stats = %+v, want dropped > 0", stats)
	}
	sawOverflow := false
	for len(ch) > 0 {
		raw := <-ch
		var msg struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		if msg.Type == "stream.overflow" {
			sawOverflow = true
		}
	}
	if !sawOverflow {
		t.Fatal("slow subscriber did not receive stream.overflow marker")
	}
	// Unsubscribe must close the channel and remove the client.
	h.Unsubscribe(ch)
	if stats := h.Stats(); stats.Clients != 0 {
		t.Fatalf("clients after unsubscribe = %d", stats.Clients)
	}
}
