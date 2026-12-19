package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"go-service-template/internal/models"

	tgbot "github.com/go-telegram/bot"
	"github.com/google/uuid"
)

func TestSDKLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	b := NewBot(New(""), nil, nil, nil, logger, nil)
	report := sdkErrorHandler(b.logger)
	report(context.Canceled)
	for range 5 {
		report(fmt.Errorf("https://example.test/botPRIVATE?initData=PRIVATE: %w", tgbot.ErrorUnauthorized))
	}
	var event map[string]any
	if json.Unmarshal(buf.Bytes(), &event) != nil || strings.Contains(buf.String(), "PRIVATE") || event["error_kind"] != "unauthorized" || event["component"] != "telegram" || event["level"] != "WARN" {
		t.Fatal(buf.String())
	}
}

func TestNotificationLogOmitsRecipientAndPayload(t *testing.T) {
	var buf bytes.Buffer
	chat := int64(987654321)
	user := &models.User{ID: uuid.New(), TelegramID: &chat}
	client := New("PRIVATE")
	client.httpClient.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(`{"ok":false,"description":"PRIVATE"}`))}, nil
	})
	n := NewNotifier(client, nil, testUsers{giver: user}, slog.New(slog.NewJSONHandler(&buf, nil)))
	n.sendToUser(t.Context(), user.ID, "PRIVATE")
	for _, marker := range []string{"PRIVATE", "987654321", user.ID.String()} {
		if strings.Contains(buf.String(), marker) {
			t.Fatal(buf.String())
		}
	}
	var event map[string]any
	if json.Unmarshal(buf.Bytes(), &event) != nil || event["error_kind"] != "api_rejected" || event["component"] != "telegram" {
		t.Fatal(buf.String())
	}
}
