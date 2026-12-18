package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"go-service-template/internal/metrics"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const events = "prodhugs:ws:v1"
const presence = "prodhugs:presence:"

// Each API owns one expiring snapshot. Removing one replica must not mark a
// user offline while another tab is still connected to a different replica.
var snapshots = redis.NewScript(`
local result = {}
for _,k in ipairs(redis.call('SMEMBERS',KEYS[1])) do
 local data = redis.call('GET',k)
 if data then table.insert(result,data) else redis.call('SREM',KEYS[1],k) end
end
return result
`)

type event struct {
	Target  *uuid.UUID      `json:"target,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (h *Hub) Connect(ctx context.Context, db *redis.Client, subscribe bool) error {
	h.db = db
	if !subscribe {
		return nil
	}
	h.changed = make(chan struct{}, 1)
	sub := db.Subscribe(ctx, events)
	if _, err := sub.Receive(ctx); err != nil {
		_ = sub.Close()
		return fmt.Errorf("subscribe to WebSocket events: %w", err)
	}
	h.done = make(chan struct{})
	go h.run(ctx, sub)
	return nil
}

func (h *Hub) run(ctx context.Context, sub *redis.PubSub) {
	defer close(h.done)
	defer func() {
		if err := sub.Close(); err != nil {
			slog.Warn("close WebSocket subscription", "error", err)
		}
	}()
	key := presence + uuid.NewString()
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		h.db.Del(cleanup, key)
		h.db.Publish(cleanup, events, "{}")
	}()
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	messages := sub.Channel()
	h.refresh(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.changed:
			h.update(ctx, key, true)
		case <-tick.C:
			h.update(ctx, key, false)
		case m, ok := <-messages:
			if !ok {
				return
			}
			var e event
			if json.Unmarshal([]byte(m.Payload), &e) != nil {
				continue
			}
			if len(e.Payload) == 0 {
				h.refresh(ctx)
			} else {
				h.deliver(e.Target, e.Payload)
			}
		}
	}
}

func (h *Hub) update(ctx context.Context, key string, notify bool) {
	h.mu.RLock()
	// Keep the existing snapshot format. Include one entry per connection
	// for observation, then deduplicate before sending presence to clients.
	ids := make([]string, 0, len(h.clients))
	for id, tabs := range h.userIndex {
		key := id.String()
		for range tabs {
			ids = append(ids, key)
		}
	}
	h.mu.RUnlock()
	data, _ := json.Marshal(ids)
	_, err := h.db.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, key, data, 35*time.Second)
		p.SAdd(ctx, presence+"pods", key)
		if notify {
			p.Publish(ctx, events, "{}")
		}
		return nil
	})
	if err == nil {
		h.refresh(ctx)
	}
}

func (h *Hub) refresh(ctx context.Context) {
	rows, err := snapshots.Run(ctx, h.db, []string{presence + "pods"}).StringSlice()
	if err != nil {
		return
	}
	var ids []string
	for _, row := range rows {
		var local []string
		if json.Unmarshal([]byte(row), &local) == nil {
			ids = append(ids, local...)
		}
	}
	slices.Sort(ids)
	metrics.SetAboveWS(overLimit(ids, h.ObservationLimit))
	ids = slices.Compact(ids)
	h.mu.Lock()
	defer h.mu.Unlock()
	if slices.Equal(ids, h.online) {
		return
	}
	h.online = ids
	h.broadcastPresence()
}

func overLimit(sortedIDs []string, limit int) int {
	if limit <= 0 {
		return 0
	}
	count, run := 0, 0
	for i, id := range sortedIDs {
		if i == 0 || sortedIDs[i-1] != id {
			run = 0
		}
		run++
		if run == limit+1 {
			count++
		}
	}
	return count
}

func (h *Hub) emit(target *uuid.UUID, typ string, data any) {
	payload, err := json.Marshal(WSMessage{Type: typ, Data: data})
	if err != nil {
		slog.Error("marshal websocket event", "error", err)
		return
	}
	if h.db != nil {
		raw, _ := json.Marshal(event{Target: target, Payload: payload})
		// Receive our own publication through the subscription exactly like peers.
		if err := h.db.Publish(context.Background(), events, raw).Err(); err == nil {
			return
		}
		slog.Warn("WebSocket event distribution unavailable")
	}
	h.deliver(target, payload)
}

func (h *Hub) deliver(target *uuid.UUID, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	recipients := h.clients
	if target != nil {
		recipients = h.userIndex[*target]
	}
	for cl := range recipients {
		cl.enqueue(payload)
	}
}

func (cl *client) enqueue(payload []byte) {
	select {
	case cl.send <- payload:
	default:
	}
}

// Called with the hub locked, including when a second tab joins without
// changing the global number of users.
func (h *Hub) presenceChanged(joined *client) {
	metrics.SetConnections(len(h.clients))
	if h.db == nil {
		h.online = h.localIDs()
		h.broadcastPresence()
		return
	}
	if joined != nil {
		h.sendPresence(joined)
	}
	select {
	case h.changed <- struct{}{}:
	default:
	}
}

func (h *Hub) broadcastPresence() {
	metrics.SetWSUniqueUserCount(len(h.online))
	users, count := h.presenceMessages()
	for cl := range h.clients {
		cl.enqueue(users)
		if cl.role == "admin" {
			cl.enqueue(count)
		}
	}
}
func (h *Hub) sendPresence(cl *client) {
	users, count := h.presenceMessages()
	cl.enqueue(users)
	if cl.role == "admin" {
		cl.enqueue(count)
	}
}
func (h *Hub) presenceMessages() ([]byte, []byte) {
	users, _ := json.Marshal(WSMessage{Type: "online_users", Data: map[string][]string{"user_ids": append([]string{}, h.online...)}})
	count, _ := json.Marshal(WSMessage{Type: "online_count", Data: map[string]int{"count": len(h.online)}})
	return users, count
}
func (h *Hub) Close(ctx context.Context) {
	h.mu.RLock()
	for cl := range h.clients {
		if cl.ws != nil {
			_ = cl.ws.Close()
		}
	}
	h.mu.RUnlock()
	if h.done != nil {
		select {
		case <-h.done:
		case <-ctx.Done():
		}
	}
}
