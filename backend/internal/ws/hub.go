package ws

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"go-service-template/internal/jwt"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

const (
	// How often the server sends a keepalive ping to clients.
	pingInterval = 20 * time.Second
	// How long to wait for any data from the client before considering it dead.
	readTimeout  = 60 * time.Second
	writeTimeout = 10 * time.Second
)

// WSMessage is the typed envelope for all outgoing WebSocket messages.
type WSMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type wsAuthMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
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
		authBuf := make([]byte, 4096)
		n, err := ws.Read(authBuf)
		if err != nil {
			return
		}

		var authMsg wsAuthMessage
		if err := json.Unmarshal(authBuf[:n], &authMsg); err != nil || authMsg.Type != "auth" || authMsg.Token == "" {
			return
		}

		userID, role, tokenType, _, _, err := h.jwtManager.ParseToken(authMsg.Token)
		if err != nil || tokenType != "access" {
			return
		}

		_ = ws.SetReadDeadline(time.Time{})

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
			h.unregister(cl)
			return
		}

		// Write pump: sends queued messages and periodic keepalive pings.
		done := make(chan struct{})
		writerFailed := make(chan struct{})
		go func() {
			defer close(done)
			defer close(writerFailed)
			defer func() { _ = ws.Close() }()
			pingTicker := time.NewTicker(pingInterval)
			defer pingTicker.Stop()
			pingPayload := []byte(`{"type":"ping"}`)

			for {
				select {
				case msg, ok := <-cl.send:
					if !ok {
						return // channel closed
					}
					if err := writeWS(ws, msg); err != nil {
						return
					}
				case <-pingTicker.C:
					if err := writeWS(ws, pingPayload); err != nil {
						return
					}
				}
			}
		}()

		// Read pump: keeps the connection alive and detects dead clients via deadline.
		buf := make([]byte, 4096)
		for {
			select {
			case <-writerFailed:
				_ = ws.Close()
				<-done
				return
			default:
			}
			_ = ws.SetReadDeadline(time.Now().Add(readTimeout))
			n, err := ws.Read(buf)
			if err != nil {
				break
			}
			var heartbeat wsHeartbeatMessage
			if json.Unmarshal(buf[:n], &heartbeat) == nil && heartbeat.Type == "pong" {
				continue
			}
		}

		// Unregister BEFORE closing the channel to prevent Broadcast/SendToUser
		// from sending on a closed channel (which would panic).
		h.unregister(cl)
		close(cl.send)
		<-done
	}).ServeHTTP(c.Response(), c.Request())

	return nil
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
