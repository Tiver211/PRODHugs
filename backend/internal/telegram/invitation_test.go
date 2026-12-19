package telegram

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go-service-template/internal/models"

	tgbot "github.com/go-telegram/bot"
	tgmodels "github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type testUsers struct {
	botUserRepo
	giver, receiver *models.User
}

func (u testUsers) GetByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	if id == u.giver.ID {
		return u.giver, nil
	}
	return u.receiver, nil
}

func (u testUsers) GetTelegramID(ctx context.Context, id uuid.UUID) (*int64, error) {
	user, _ := u.GetByID(ctx, id)
	return user.TelegramID, nil
}

func (u testUsers) GetByTelegramID(context.Context, int64) (*models.User, error) {
	return u.receiver, nil
}

type acceptFunc func(context.Context, uuid.UUID, uuid.UUID) (*models.Hug, error)

func (f acceptFunc) AcceptHug(c context.Context, h, u uuid.UUID) (*models.Hug, error) {
	return f(c, h, u)
}

func (f acceptFunc) DeclineHug(context.Context, uuid.UUID, uuid.UUID) error {
	panic("unexpected decline")
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestInvitationEdit(t *testing.T) {
	for _, scenario := range []string{"telegram without stored ID", "website", "website before send returns", "edit unavailable", "shared Valkey"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := t.Context()
			giverChat, receiverChat := int64(11), int64(22)
			users := testUsers{
				giver:    &models.User{ID: uuid.New(), Username: "A&B", TelegramID: &giverChat},
				receiver: &models.User{ID: uuid.New(), Username: "B", TelegramID: &receiverChat},
			}
			hugID := uuid.New()
			comment := "<hello>"
			const original = "🤗 <b>A&amp;B</b> хочет тепло тебя обнять!\n\n💬 <i>&lt;hello&gt;</i>"
			client := New("test")
			var sends, edits, answers, notices int
			client.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				notices++
				if r.FormValue("chat_id") != "11" || !strings.Contains(r.FormValue("text"), "принял") {
					t.Errorf("unexpected completion notification: %v", r.Form)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
			})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/sendMessage"):
					sends++
					if got := r.FormValue("text"); got != original {
						t.Errorf("unexpected invitation %q", got)
					}
					if r.FormValue("chat_id") != "22" || r.FormValue("reply_markup") == "" {
						t.Error("missing invitation buttons")
					}
				case strings.HasSuffix(r.URL.Path, "/editMessageText"):
					edits++
					if r.FormValue("chat_id") != "22" || r.FormValue("message_id") != "42" || r.FormValue("reply_markup") != "" {
						t.Error("wrong edit target or stale buttons")
					}
					want := original + "\n\n✅ <b>Принято</b> · +3 обнимани (бонус +2)"
					if got := r.FormValue("text"); got != want {
						t.Errorf("edited invitation = %q, want %q", got, want)
					}
					if scenario == "edit unavailable" {
						_, _ = fmt.Fprint(w, `{"ok":false,"error_code":400,"description":"message deleted"}`)
						return
					}
				case strings.HasSuffix(r.URL.Path, "/answerCallbackQuery"):
					answers++
					_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
					return
				default:
					t.Error("unexpected Telegram request")
				}
				_, _ = fmt.Fprint(w, `{"ok":true,"result":{"message_id":42}}`)
			}))
			defer srv.Close()
			tg, err := tgbot.New("test", tgbot.WithSkipGetMe(), tgbot.WithServerURL(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			newBot := func() *Bot {
				b := &Bot{tg: tg, enabled: true, userRepo: users, logger: slog.Default()}
				if scenario == "shared Valkey" {
					addr := os.Getenv("TEST_VALKEY_ADDR")
					if addr == "" {
						t.Skip("requires disposable Valkey")
					}
					db := redis.NewClient(&redis.Options{Addr: addr})
					t.Cleanup(func() {
						if err := db.Close(); err != nil {
							t.Error(err)
						}
					})
					b.invitations.db = db
				}
				return b
			}
			b := newBot()
			n := NewNotifier(client, b, users, slog.Default())
			complete := func(ctx context.Context) {
				n.NotifyHugCompleted(ctx, hugID, users.giver.ID, users.receiver.ID, "warm", 2, &comment)
			}
			if scenario == "telegram without stored ID" {
				b.hugSvc = acceptFunc(func(c context.Context, h, u uuid.UUID) (*models.Hug, error) {
					if h != hugID || u != users.receiver.ID {
						t.Error("wrong hug")
					}
					complete(context.WithoutCancel(c))
					return &models.Hug{}, nil
				})
				b.handleCallback(ctx, tg, &tgmodels.CallbackQuery{
					ID:   "test",
					Data: "accept:" + hugID.String(),
					Message: tgmodels.MaybeInaccessibleMessage{
						Message: &tgmodels.Message{ID: 42, Chat: tgmodels.Chat{ID: 22, Type: "private"}, From: &tgmodels.User{ID: 22}},
					},
					From: tgmodels.User{ID: 22},
				})
				if answers != 1 || sends != 0 {
					t.Error("expected only callback acknowledgement and edit")
				}
			} else {
				if scenario == "website before send returns" {
					complete(ctx)
				}
				n.NotifyHugSuggestion(ctx, users.receiver.ID, hugID, users.giver.ID, "warm", &comment)
				if scenario == "shared Valkey" {
					n.bot = newBot()
				}
				if scenario != "website before send returns" {
					complete(ctx)
				}
				if sends != 1 {
					t.Errorf("sent %d invitations", sends)
				}
			}
			if edits != 1 || notices != 1 {
				t.Errorf("edits=%d notices=%d", edits, notices)
			}
		})
	}
}

func TestHugNotificationText(t *testing.T) {
	ctx := t.Context()
	chatA, chatB := int64(11), int64(22)
	name := "<b>Тест</b> & имя"
	comment := "<i>Текст</i> & объятия"
	users := testUsers{
		giver:    &models.User{ID: uuid.New(), DisplayName: &name, TelegramID: &chatA},
		receiver: &models.User{ID: uuid.New(), Username: name, TelegramID: &chatB},
	}
	client := New("test")
	count := 0
	client.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		count++
		text := r.FormValue("text")
		if !strings.Contains(text, "<b>&lt;b&gt;Тест&lt;/b&gt; &amp; имя</b>") {
			t.Errorf("name was not escaped exactly once: %q", text)
		}
		if count == 1 && !strings.Contains(text, "&lt;i&gt;Текст&lt;/i&gt; &amp; объятия") {
			t.Errorf("comment was not escaped exactly once: %q", text)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})
	n := NewNotifier(client, nil, users, slog.Default())
	n.NotifyHugSuggestion(ctx, users.receiver.ID, uuid.New(), users.giver.ID, "standard", &comment)
	n.NotifyHugDeclined(ctx, users.giver.ID, users.receiver.ID)
	n.NotifyHugCancelled(ctx, users.receiver.ID, users.giver.ID)
	if count != 3 {
		t.Fatalf("got %d notifications", count)
	}
}
