package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"go-service-template/internal/cache"
	"go-service-template/internal/config"
	"go-service-template/internal/telegram"

	"github.com/google/uuid"
	"golang.org/x/net/websocket"
)

// Requires disposable, isolated services. No Telegram requests leave the test.
func TestReplicas(t *testing.T) {
	url, addr := os.Getenv("TEST_POSTGRES_URL"), os.Getenv("TEST_VALKEY_ADDR")
	if url == "" || addr == "" {
		t.Skip("requires TEST_POSTGRES_URL and TEST_VALKEY_ADDR")
	}
	t.Setenv("AUTH_RATE_LIMIT_DISABLED", "false")
	ctx := t.Context()
	secret := uuid.NewString()
	testIP := uuid.New()
	clientIP := net.IP(testIP[:]).String()
	newApp := func(mode string) *App {
		t.Helper()
		var cfg config.Config
		cfg.Mode = mode
		cfg.Observation.Search = 1
		cfg.Observation.WS = 1
		cfg.HttpSrv.TrustedProxyCIDR = "127.0.0.1/32"
		cfg.Postgres.URL = url
		cfg.Postgres.MaxConns = 5
		cfg.Postgres.MaxConnLifetime = 600
		cfg.Valkey.Addr = addr
		cfg.JWT.Secret = secret
		cfg.JWT.AccessTokenDurationSec = 900
		cfg.JWT.RefreshTokenDurationSec = 604800
		cfg.Telegram.BotUsername = "test_bot"
		a, err := New(ctx, &cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			t.Fatal(err)
		}
		if mode != "migrate" {
			t.Cleanup(func() {
				if err := a.Stop(context.Background()); err != nil {
					t.Error(err)
				}
			})
		}
		return a
	}
	newApp("migrate")
	a := newApp("api")
	b := newApp("api")
	worker := newApp("worker")
	if worker.e != nil || a.runJobs != nil || b.runJobs != nil {
		t.Fatal("incorrect role wiring")
	}
	sa, sb := httptest.NewServer(a.e), httptest.NewServer(b.e)
	defer sa.Close()
	defer sb.Close()
	name := "test_" + uuid.NewString()[:10]
	firstCache, secondCache := cache.New[string, int](time.Minute), cache.New[string, int](time.Minute)
	firstCache.Share(a.valkey, name)
	secondCache.Share(b.valkey, name)
	load := func(c *cache.TTL[string, int], value, want int) {
		t.Helper()
		got, err := c.Load(ctx, "page", func() (int, error) { return value, nil })
		if err != nil || got != want {
			t.Fatalf("shared cache: got %d want %d, err %v", got, want, err)
		}
	}
	load(firstCache, 1, 1)
	load(secondCache, 2, 1)
	secondCache.Clear(ctx)
	load(firstCache, 3, 3)
	var id uuid.UUID
	if err := a.dbPool.QueryRow(ctx, "INSERT INTO users(username,password,role) VALUES($1,'unused','user') RETURNING id", name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := a.dbPool.Exec(ctx, "DELETE FROM users WHERE id=$1", id); err != nil {
			t.Error(err)
		}
	}()

	post := func(server, path, body string, want int) map[string]any {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "POST", server+"/api/v1/auth/telegram/"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Real-IP", clientIP)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				t.Error(err)
			}
		}()
		if resp.StatusCode != want {
			t.Fatalf("%s: got %d want %d", path, resp.StatusCode, want)
		}
		var result map[string]any
		if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	init := post(sa.URL, "init", "{}", 200)
	poll := fmt.Sprintf(`{"poll_token":%q}`, init["poll_token"])
	post(sb.URL, "poll", poll, 202)
	_, botToken, ok := strings.Cut(init["bot_url"].(string), "login_")
	login := telegram.NewLoginStore(worker.valkey)
	token, found := login.ConsumeBotToken(botToken)
	if !ok || !found || !login.AuthenticateSession(token, id) {
		t.Fatal("worker could not finish login")
	}
	if login.AuthenticateSession(token, uuid.New()) {
		t.Fatal("terminal result overwritten")
	}
	if _, ok := login.ConsumeBotToken(botToken); ok {
		t.Fatal("replayed bot token")
	}
	result := post(sb.URL, "poll", poll, 200)
	post(sa.URL, "poll", poll, 404)
	// The same account can exceed a shared rule and still get normal responses.
	for _, endpoint := range []string{sa.URL + "/api/v1/users/search", sb.URL + "/api/v2/users/search", sa.URL + "/api/v2/users/search"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+result["token"].(string))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("observed search returned %d", resp.StatusCode)
		}
	}
	waitMetric := func(expected string) {
		pattern := regexp.MustCompile(expected)
		t.Helper()
		until := time.Now().Add(4 * time.Second)
		for {
			rec := httptest.NewRecorder()
			a.metricsSrv.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
			if pattern.Match(rec.Body.Bytes()) {
				return
			}
			if time.Now().After(until) {
				t.Fatalf("missing metric %s", expected)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitMetric(`prodhugs_shadow_requests_total{result="over",rule="search"} [1-9]`)
	link, err := telegram.NewLinkStore(a.valkey).GenerateToken(id)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := telegram.NewLinkStore(worker.valkey).ConsumeToken(link); !ok || got != id {
		t.Fatal("link unavailable")
	}
	if _, ok := telegram.NewLinkStore(b.valkey).ConsumeToken(link); ok {
		t.Fatal("link replay")
	}
	for _, srv := range []string{sb.URL, sa.URL, sb.URL, sa.URL} {
		post(srv, "init", "{}", 200)
	}
	post(sb.URL, "init", "{}", 429)
	otherIP := uuid.New()
	clientIP = net.IP(otherIP[:]).String()
	post(sb.URL, "init", "{}", 200)

	connect := func(url string) *websocket.Conn {
		t.Helper()
		c, err := websocket.Dial("ws"+strings.TrimPrefix(url, "http")+"/api/v1/ws", "", url)
		if err != nil {
			t.Fatal(err)
		}
		if err = websocket.JSON.Send(c, map[string]any{"type": "auth", "token": result["token"]}); err != nil {
			t.Fatal(err)
		}
		return c
	}
	read := func(c *websocket.Conn, want string) {
		t.Helper()
		_ = c.SetDeadline(time.Now().Add(4 * time.Second))
		for {
			var msg struct {
				Type string
				Data struct {
					IDs []string `json:"user_ids"`
				}
			}
			if err := websocket.JSON.Receive(c, &msg); err != nil {
				t.Fatalf("waiting for %s: %v", want, err)
			}
			if msg.Type == want && (want != "online_users" || len(msg.Data.IDs) == 1 && msg.Data.IDs[0] == id.String()) {
				return
			}
		}
	}
	first := connect(sa.URL)
	defer func() { _ = first.Close() }() // Also closed early to test disconnects.
	read(first, "online_users")
	second := connect(sb.URL)
	defer func() { _ = second.Close() }() // Also closed early to test disconnects.
	read(second, "online_users")
	waitMetric("prodhugs_shadow_ws_users_over_limit 1")
	worker.hub.SendToUser(id, "private", nil)
	read(first, "private")
	read(second, "private")
	a.hub.Broadcast("public", nil)
	read(first, "public")
	read(second, "public")
	if a.hub.UniqueUserCount() != 1 || b.hub.UniqueUserCount() != 1 {
		t.Fatal("duplicate online user")
	}
	_ = first.Close()
	_ = second.Close()
	deadline := time.Now().Add(4 * time.Second)
	for a.hub.UniqueUserCount() != 0 || b.hub.UniqueUserCount() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("presence not cleared")
		}
		time.Sleep(10 * time.Millisecond)
	}

	waitMetric("prodhugs_shadow_ws_users_over_limit 0")
	// A standby must wait for the active PostgreSQL session to release its lock.
	leader, stop := context.WithCancel(ctx)
	defer stop()
	started := make(chan string, 2)
	run := func(c context.Context, n string) {
		err := worker.runWorker(c, func(c context.Context) { started <- n; <-c.Done() }, nil)
		if err != nil && c.Err() == nil {
			t.Error(err)
		}
	}
	go run(leader, "first")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no leader")
	}
	standby, stopStandby := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); run(standby, "standby") }()
	defer func() { stopStandby(); <-done }()
	select {
	case <-started:
		t.Fatal("two leaders")
	case <-time.After(100 * time.Millisecond):
	}
	stop()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("standby did not acquire lock")
	}
}
