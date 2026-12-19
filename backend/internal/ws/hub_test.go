package ws

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-service-template/internal/jwt"
	"go-service-template/internal/logging"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

func dialTestWS(t *testing.T, handler http.Handler) *websocket.Conn {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	conn, err := websocket.Dial("ws"+strings.TrimPrefix(server.URL, "http"), "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestAccessExpiryClosesRegisteredSocket(t *testing.T) {
	t.Parallel()
	manager := jwt.NewManager("test", 2*time.Second, time.Hour)
	hub := NewHub(manager)
	e := echo.New()
	e.GET("/", hub.HandleWS)
	conn := dialTestWS(t, e)
	token, _, err := manager.GenerateAccessToken(uuid.New(), "user")
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, _, exp, err := manager.ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if err := websocket.JSON.Send(conn, wsAuthMessage{Type: "auth", Token: token}); err != nil {
		t.Fatal(err)
	}
	var frame string
	if err := websocket.Message.Receive(conn, &frame); err != nil || frame != `{"type":"connected"}` {
		t.Fatalf("expected connected, got %q (%v)", frame, err)
	}
	if hub.UniqueUserCount() != 1 {
		t.Fatal("connected before registration")
	}
	if err := websocket.Message.Send(conn, `{"type":"pong"}`); err != nil {
		t.Fatal(err)
	}
	for {
		err := websocket.Message.Receive(conn, &frame)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if time.Now().Unix() < exp {
		t.Fatal("connection closed before access expiry")
	}
	if hub.UniqueUserCount() != 0 {
		t.Fatal("expired connection still registered")
	}
}

func TestOnlyPongsExtendDeadline(t *testing.T) {
	for _, payload := range []string{`{"type":"pong"}`, `{"type":"other"}`, "invalid"} {
		t.Run(payload, func(t *testing.T) {
			t.Parallel()
			const timeout = 300 * time.Millisecond
			elapsed := make(chan time.Duration, 1)
			conn := dialTestWS(t, websocket.Handler(func(ws *websocket.Conn) {
				start := time.Now()
				reason, count := readPongs(ws, start.Add(3*timeout), timeout)
				if payload == `{"type":"pong"}` {
					if reason != "access_expired" || count == 0 {
						t.Errorf("valid heartbeat: %s (%d)", reason, count)
					}
				} else if reason != "pong_timeout" || count != 0 {
					t.Errorf("invalid heartbeat: %s (%d)", reason, count)
				}
				elapsed <- time.Since(start)
			}))
			tick := time.NewTicker(40 * time.Millisecond)
			defer tick.Stop()
			limit := time.After(3 * time.Second)
			for {
				select {
				case <-limit:
					t.Fatal("read loop did not stop at token expiry")
				case <-tick.C:
					_ = websocket.Message.Send(conn, payload)
				case d := <-elapsed:
					wantExtended := payload == `{"type":"pong"}`
					if (d >= 2*timeout) != wantExtended {
						t.Fatalf("unexpected lifetime %v", d)
					}
					return
				}
			}
		})
	}
}

func TestOneLogPerSocket(t *testing.T) {
	manager := jwt.NewManager("test", time.Minute, time.Hour)
	hub := NewHub(manager)
	e := echo.New()
	var buf bytes.Buffer
	done := make(chan struct{})
	e.Use(logging.Access(slog.New(slog.NewJSONHandler(&buf, nil))))
	e.GET("/", hub.HandleWS)
	conn := dialTestWS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { defer close(done); e.ServeHTTP(w, r) }))
	token, _, err := manager.GenerateAccessToken(uuid.New(), "user")
	if err != nil {
		t.Fatal(err)
	}
	if err = websocket.JSON.Send(conn, wsAuthMessage{Type: "auth", Token: token, Client: "telegram/abcdef123456"}); err != nil {
		t.Fatal(err)
	}
	var frame string
	if err = websocket.Message.Receive(conn, &frame); err != nil {
		t.Fatal(err)
	}
	if err = websocket.Message.Send(conn, `{"type":"pong"}`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return")
	}
	var event map[string]any
	if err = json.Unmarshal(buf.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	if event["component"] != "ws" || event["client_type"] != "telegram" || event["client_version"] != "abcdef123456" || event["pong_count"] != float64(1) || event["request_id"] == "" || event["request_id"] == nil || event["duration_ms"] == nil || strings.Contains(buf.String(), token) {
		t.Fatal("unexpected socket event")
	}
}
