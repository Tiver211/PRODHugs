package app

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go-service-template/internal/config"
	tokenrepo "go-service-template/internal/repository/token"
	v1 "go-service-template/internal/transport/http/v1"
	"go-service-template/pkg/crypto"
	"golang.org/x/net/websocket"
)

func TestSessionControls(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	t.Setenv("AUTH_RATE_LIMIT_DISABLED", "true")
	var cfg config.Config
	cfg.Mode = "all"
	cfg.Valkey.Addr = os.Getenv("TEST_VALKEY_ADDR")
	cfg.Postgres.URL = url
	cfg.Postgres.MaxConns = 5
	cfg.Postgres.MaxConnLifetime = 600
	cfg.JWT.Secret = uuid.NewString()
	cfg.JWT.AccessTokenDurationSec = 900
	cfg.JWT.RefreshTokenDurationSec = 604800
	ctx := t.Context()
	a, err := New(ctx, &cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Stop(ctx) }()
	server := httptest.NewServer(a.e)
	defer server.Close()
	pass := "local-test-password"
	hash, err := crypto.GenerateHash(ctx, pass)
	if err != nil {
		t.Fatal(err)
	}
	create := func() string {
		name := "qa_" + uuid.NewString()[:10]
		if _, e := a.dbPool.Exec(ctx, "INSERT INTO users(username,password,role) VALUES($1,$2,'user')", name, hash); e != nil {
			t.Fatal(e)
		}
		return name
	}
	first, second := create(), create()
	defer func() { _, _ = a.dbPool.Exec(ctx, "DELETE FROM users WHERE username IN ($1,$2)", first, second) }()
	call := func(method, path, bearer, body string, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("User-Agent", "Mozilla/5.0 (Android) Chrome/120.0 private-marker")
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		a.e.ServeHTTP(rec, r)
		if rec.Code != status {
			t.Fatalf("%s %s got %d want %d", method, path, rec.Code, status)
		}
		return rec
	}
	token := func(rec *httptest.ResponseRecorder) (string, *http.Cookie) {
		var data struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil || data.Token == "" {
			t.Fatal("missing token")
		}
		res := rec.Result()
		defer func() { _ = res.Body.Close() }()
		return data.Token, res.Cookies()[0]
	}
	login := func(name string) (string, *http.Cookie) {
		return token(call("POST", "auth/login", "", fmt.Sprintf(`{"username":%q,"password":%q}`, name, pass), nil, 200))
	}
	list := func(bearer string, n int) uuid.UUID {
		t.Helper()
		r := call("GET", "auth/sessions", bearer, "", nil, 200)
		var items []v1.AccountSession
		if err := json.Unmarshal(r.Body.Bytes(), &items); err != nil || len(items) != n || strings.Contains(r.Body.String(), "private-marker") {
			t.Fatal("invalid list")
		}
		var id uuid.UUID
		for _, s := range items {
			if s.Device != "Chrome · Android" || s.LoginMethod != "password" {
				t.Fatal("incorrect device or login type")
			}
			if s.Current {
				if id != uuid.Nil {
					t.Fatal("multiple current sessions")
				}
				id = s.Id
			}
		}
		if id == uuid.Nil {
			t.Fatal("missing current session")
		}
		return id
	}
	one, c1 := login(first)
	two, c2 := login(first)
	other, _ := login(second)
	id := list(two, 2)
	list(other, 1)
	call("DELETE", "auth/sessions/"+id.String(), other, "", nil, 204)
	two, c2 = token(call("POST", "auth/refresh", "", "", c2, 200))
	if list(two, 2) != id {
		t.Fatal("rotation changed session ID")
	}
	ws, err := websocket.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/api/v1/ws", "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ws.Close() }()
	_ = ws.SetDeadline(time.Now().Add(10 * time.Second))
	if err = websocket.JSON.Send(ws, map[string]string{"type": "auth", "token": two}); err != nil {
		t.Fatal(err)
	}
	var frame string
	if err = websocket.Message.Receive(ws, &frame); err != nil || frame != `{"type":"connected"}` {
		t.Fatal("WS auth failed")
	}
	call("DELETE", "auth/sessions/"+id.String(), one, "", nil, 204)
	call("GET", "users/me", two, "", nil, 401)
	call("POST", "auth/refresh", "", "", c2, 401)
	// Registration queues presence snapshots before the session is revoked.
	for {
		err = websocket.Message.Receive(ws, &frame)
		if err != nil {
			break
		}
		if !strings.Contains(frame, "online_") {
			t.Fatal("unexpected application message")
		}
	}
	if err != io.EOF {
		t.Fatalf("expected revoked WS to close, got %v", err)
	}
	list(one, 1)
	three, c3 := login(first)
	call("DELETE", "auth/sessions", one, "", nil, 204)
	call("GET", "users/me", one, "", nil, 401)
	call("GET", "users/me", three, "", nil, 401)
	call("POST", "auth/refresh", "", "", c1, 401)
	call("POST", "auth/refresh", "", "", c3, 401)
	list(other, 1)

	// Tokens created before the migration have no device metadata. Simulate
	// the previous writer and race a rotation against account-wide logout.
	repo := tokenrepo.New(a.dbPool, a.valkey)
	var owner uuid.UUID
	if err := a.dbPool.QueryRow(ctx, "SELECT id FROM users WHERE username=$1", first).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		old := uuid.NewString()
		if _, err := a.dbPool.Exec(ctx, `INSERT INTO refresh_tokens(jti,user_id,expires_at) VALUES($1,$2,now()+interval '1 hour')`, old, owner); err != nil {
			t.Fatal(err)
		}
		result := make(chan error, 1)
		go func() {
			_, e := repo.RotateRefreshToken(ctx, old, uuid.NewString(), owner, time.Now().Add(time.Hour).Unix())
			result <- e
		}()
		if err := repo.RevokeAllUserRefreshTokens(ctx, owner); err != nil {
			t.Fatal(err)
		}
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		if rows, e := repo.ListSessions(ctx, owner); e != nil || len(rows) != 0 {
			t.Fatal("session survived concurrent logout")
		}
	}
}
