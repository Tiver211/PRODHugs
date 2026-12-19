package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"
	tgmodels "github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go-service-template/internal/models"
)

type confirmUsers struct {
	botUserRepo
	logins, links int
}

func (u *confirmUsers) LoginViaTelegram(_ context.Context, info *TelegramUserInfo) (*models.User, error) {
	if info.TelegramID != 22 {
		panic("wrong sender")
	}
	u.logins++
	return &models.User{ID: uuid.New()}, nil
}
func (u *confirmUsers) IsTelegramIDTaken(context.Context, int64, uuid.UUID) (bool, error) {
	return false, nil
}
func (u *confirmUsers) SetTelegramID(context.Context, uuid.UUID, int64) (*models.User, error) {
	u.links++
	return nil, nil
}

func TestExplicitConfirmation(t *testing.T) {
	testConfirmation(t, nil)
	if addr := os.Getenv("TEST_VALKEY_ADDR"); addr != "" {
		db := redis.NewClient(&redis.Options{Addr: addr})
		defer func() { _ = db.Close() }()
		testConfirmation(t, db)
	}
}

func testConfirmation(t *testing.T, db *redis.Client) {
	t.Helper()
	ctx := t.Context()
	buttons := make(chan [][]tgmodels.InlineKeyboardButton, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/answerCallbackQuery") {
			_, _ = fmt.Fprint(w, `{"ok":true,"result":true}`)
			return
		}
		if raw := r.FormValue("reply_markup"); raw != "" {
			var keyboard tgmodels.InlineKeyboardMarkup
			if err := json.Unmarshal([]byte(raw), &keyboard); err != nil {
				t.Error(err)
			}
			buttons <- keyboard.InlineKeyboard
		}
		_, _ = fmt.Fprint(w, `{"ok":true,"result":{"message_id":42}}`)
	}))
	defer srv.Close()
	tg, err := tgbot.New("test", tgbot.WithSkipGetMe(), tgbot.WithServerURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	u := &confirmUsers{}
	b := &Bot{client: New("test"), loginStore: NewLoginStore(db), loginSvc: u, userRepo: u, linkStore: NewLinkStore(db), logger: slog.Default()}
	start := func(token string) (string, string) {
		b.handleStart(ctx, tg, &tgmodels.Message{Text: "/start " + token, Chat: tgmodels.Chat{ID: 22, Type: "private"}, From: &tgmodels.User{ID: 22}})
		select {
		case k := <-buttons:
			if len(k) != 2 || len(k[0][0].CallbackData) > 64 {
				t.Fatal("invalid buttons")
			}
			return k[0][0].CallbackData, k[1][0].CallbackData
		default:
			t.Fatal("no confirmation")
			return "", ""
		}
	}
	click := func(data string, id int64) {
		b.handleCallback(ctx, tg, &tgmodels.CallbackQuery{ID: "test", From: tgmodels.User{ID: id}, Data: data, Message: tgmodels.MaybeInaccessibleMessage{Message: &tgmodels.Message{ID: 42, Chat: tgmodels.Chat{ID: id, Type: "private"}}}})
	}
	for _, cancel := range []bool{true, false} {
		token, poll, err := b.loginStore.CreateSession()
		if err != nil {
			t.Fatal(err)
		}
		yes, no := start("login_" + token)
		click(yes, 33)
		click("tg:L"+no[4:], 22)
		if r, ok, e := b.loginStore.PollSession(poll); e != nil || !ok || r.Status != LoginSessionPending || u.logins != 0 {
			t.Fatal("premature login")
		}
		want := LoginSessionAuthenticated
		if cancel {
			click(no, 22)
			want = LoginSessionFailed
		}
		click(yes, 22)
		click(yes, 22)
		if r, ok, e := b.loginStore.PollSession(poll); e != nil || !ok || r.Status != want {
			t.Fatal("incorrect result", r.Status)
		}
		if cancel && u.logins != 0 {
			t.Fatal("cancelled login")
		}
		link, err := b.linkStore.GenerateToken(uuid.New())
		if err != nil {
			t.Fatal(err)
		}
		okLink, cancelLink := start(link)
		if u.links != 0 {
			t.Fatal("premature link")
		}
		if cancel {
			click(cancelLink, 22)
		}
		click(okLink, 22)
		click(okLink, 22)
		if cancel && u.links != 0 {
			t.Fatal("cancelled link")
		}
	}
	if db == nil {
		token, poll, err := b.loginStore.CreateSession()
		if err != nil {
			t.Fatal(err)
		}
		yes, _ := start("login_" + token)
		b.loginStore.sessions[poll].ExpiresAt = time.Now().Add(-time.Minute)
		click(yes, 22)
	}
	if u.logins != 1 || u.links != 1 {
		t.Fatalf("logins=%d links=%d", u.logins, u.links)
	}
}
