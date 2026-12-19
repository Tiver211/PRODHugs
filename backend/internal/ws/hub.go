package ws

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"go-service-template/internal/jwt"
	"go-service-template/internal/logging"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

const (
	// How often the server sends a keepalive ping to clients.
	pingInterval = 20 * time.Second
	// How long to wait for a JSON pong before considering it dead.
	readTimeout  = 60 * time.Second
	writeTimeout = 10 * time.Second
)

// WSMessage is the typed envelope for all outgoing WebSocket messages.
type WSMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type wsAuthMessage struct {
	Client string `json:"client,omitempty"`
	Type   string `json:"type"`
	Token  string `json:"token"`
}

type wsHeartbeatMessage struct {
	Type string `json:"type"`
}

// Hub manages WebSocket clients and broadcasts messages
type Hub struct {
	ObservationLimit int
	db               *redis.Client
	online           []string
	changed          chan struct{}
	done             chan struct{}
	mu               sync.RWMutex
	clients          map[*client]struct{}
	userIndex        map[uuid.UUID]map[*client]struct{} // user -> clients
	jwtManager       *jwt.Manager
}

type client struct {
	userID uuid.UUID
	role   string
	ws     *websocket.Conn
	send   chan []byte
}

func NewHub(jwtManager *jwt.Manager) *Hub {
	return &Hub{
		clients:    make(map[*client]struct{}),
		userIndex:  make(map[uuid.UUID]map[*client]struct{}),
		jwtManager: jwtManager,
	}
}

// HandleWS is the Echo handler for WebSocket connections.
// Authenticates via the first client message: {"type":"auth","token":"..."}.
func (h *Hub) HandleWS(c echo.Context) error {
	websocket.Handler(func(ws *websocket.Conn) {
		defer func() { _ = ws.Close() }()

		// Require auth as the very first client message to avoid leaking JWT in URL.
		_ = ws.SetReadDeadline(time.Now().Add(10 * time.Second))
		ws.MaxPayloadBytes = 4096

		var authMsg wsAuthMessage
		reason, pongs := "invalid_auth_frame", 0
		defer func() { logging.SocketClosed(c, authMsg.Client, reason, pongs) }()
		if err := websocket.JSON.Receive(ws, &authMsg); err != nil || authMsg.Type != "auth" || authMsg.Token == "" {
			return
		}

		userID, role, tokenType, session, exp, err := h.jwtManager.ParseToken(authMsg.Token)
		if err != nil || tokenType != "access" {
			reason = "auth_rejected"
			return
		}

		sid, parseErr := uuid.Parse(session)
		valid := func() bool {
			if h.jwtManager.SessionActive == nil {
				return true
			}
			if parseErr != nil {
				return false
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			ok, err := h.jwtManager.SessionActive(ctx, userID, sid)
			return err == nil && ok
		}
		if !valid() {
			reason = "session_inactive"
			return
		}
		expires := time.Unix(exp, 0)

		cl := &client{
			userID: userID,
			role:   role,
			ws:     ws,
			send:   make(chan []byte, 256),
		}

		h.register(cl)
		// Auth is complete only after the client has been registered. The client
		// uses this message as the authoritative connected signal.
		if err := writeWS(ws, []byte(`{"type":"connected"}`)); err != nil {
			reason = "write_error"
			h.unregister(cl)
			return
		}

		// Write pump: sends queued messages and periodic keepalive pings.
		done := make(chan struct{})
		// Read after done is closed, so the two pumps never race on reason.
		var writerReason string
		go func() {
			defer close(done)
			defer func() { _ = ws.Close() }()
			pingTicker := time.NewTicker(pingInterval)
			defer pingTicker.Stop()
			check := time.NewTicker(5 * time.Second)
			defer check.Stop()
			pingPayload := []byte(`{"type":"ping"}`)

			for {
				select {
				case <-check.C:
					if !valid() {
						writerReason = "session_inactive"
						return
					}
				case msg, ok := <-cl.send:
					if !ok {
						return // channel closed
					}
					if !time.Now().Before(expires) {
						writerReason = "access_expired"
						return
					}
					if err := writeWS(ws, msg); err != nil {
						writerReason = "write_error"
						return
					}
				case <-pingTicker.C:
					if err := writeWS(ws, pingPayload); err != nil {
						writerReason = "write_error"
						return
					}
				}
			}
		}()

		// Only application pongs renew liveness. A live socket must still
		// reauthenticate when its access token expires.
		reason, pongs = readPongs(ws, expires, readTimeout)

		// Unregister BEFORE closing the channel to prevent Broadcast/SendToUser
		// from sending on a closed channel (which would panic).
		h.unregister(cl)
		close(cl.send)
		<-done
		if writerReason != "" {
			reason = writerReason
		}
	}).ServeHTTP(c.Response(), c.Request())

	return nil
}

func readPongs(ws *websocket.Conn, expires time.Time, timeout time.Duration) (string, int) {
	deadline := time.Now().Add(timeout)
	pongs := 0
	for {
		reason := "pong_timeout"
		if !expires.After(deadline) {
			deadline = expires
			reason = "access_expired"
		}
		if !time.Now().Before(deadline) {
			return reason, pongs
		}
		if ws.SetReadDeadline(deadline) != nil {
			return "deadline_error", pongs
		}
		var payload []byte
		if err := websocket.Message.Receive(ws, &payload); err != nil {
			switch {
			case errors.Is(err, os.ErrDeadlineExceeded):
				return reason, pongs
			case errors.Is(err, io.EOF):
				return "peer_closed", pongs
			default:
				return "read_error", pongs
			}
		}
		var heartbeat wsHeartbeatMessage
		if json.Unmarshal(payload, &heartbeat) == nil && heartbeat.Type == "pong" {
			pongs++
			deadline = time.Now().Add(timeout)
		}
	}
}

func writeWS(ws *websocket.Conn, payload []byte) error {
	_ = ws.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err := ws.Write(payload)
	return err
}

func (h *Hub) register(cl *client) {
	h.mu.Lock()
	h.clients[cl] = struct{}{}
	if h.userIndex[cl.userID] == nil {
		h.userIndex[cl.userID] = make(map[*client]struct{})
	}
	h.userIndex[cl.userID][cl] = struct{}{}
	h.presenceChanged(cl)
	h.mu.Unlock()
}

func (h *Hub) unregister(cl *client) {
	h.mu.Lock()
	delete(h.clients, cl)
	if uClients, ok := h.userIndex[cl.userID]; ok {
		delete(uClients, cl)
		if len(uClients) == 0 {
			delete(h.userIndex, cl.userID)
		}
	}
	h.presenceChanged(nil)
	h.mu.Unlock()
}

func (h *Hub) Broadcast(typ string, data any)                { h.emit(nil, typ, data) }
func (h *Hub) SendToUser(id uuid.UUID, typ string, data any) { h.emit(&id, typ, data) }

func (h *Hub) localIDs() []string {
	ids := make([]string, 0, len(h.userIndex))
	for id := range h.userIndex {
		ids = append(ids, id.String())
	}
	return ids
}

func (h *Hub) UniqueUserCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.online)
}
