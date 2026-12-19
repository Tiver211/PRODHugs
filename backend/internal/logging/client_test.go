package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestClientContext(t *testing.T) {
	for _, tc := range []struct{ host, hint, kind, version string }{
		{"example.test", "web/abcdef123456", "web", "abcdef123456"},
		{"example.test", "telegram", "telegram", ""},
		{"old.xn--80ahmbjkfgik8g.xn--p1ai:443", "", "classic", ""},
		{"example.test", "", "unknown", ""},
		{"example.test", "web/PRIVATE", "web", ""},
		{"example.test", "PRIVATE/abcdef123456", "unknown", ""},
	} {
		var b bytes.Buffer
		e := echo.New()
		e.Use(Access(slog.New(slog.NewJSONHandler(&b, nil))))
		e.GET("/people/:id", func(c echo.Context) error { return c.NoContent(200) })
		r := httptest.NewRequest("GET", "https://"+tc.host+"/people/PRIVATE", nil)
		r.Header.Set(ClientHeader, tc.hint)
		e.ServeHTTP(httptest.NewRecorder(), r)
		var entry struct {
			Type    string `json:"client_type"`
			Version string `json:"client_version"`
		}
		if json.Unmarshal(b.Bytes(), &entry) != nil || entry.Type != tc.kind || entry.Version != tc.version || strings.Contains(b.String(), "PRIVATE") {
			t.Fatal(b.String())
		}
	}
}
