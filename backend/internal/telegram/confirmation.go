package telegram

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	tgmodels "github.com/go-telegram/bot/models"
)

// 4 bytes of action, 43 of token and 16 of MAC fit Telegram's 64-byte limit.
// Bind the button to the private chat and action, without extending the link TTL.
func (b *Bot) buttonData(chatID int64, action, token string) string {
	mac := hmac.New(sha256.New, []byte(b.client.token))
	_, _ = fmt.Fprintf(mac, "prodhugs:confirmation:v1:%d:%s:%s", chatID, action, token)
	return "tg:" + action + token + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:12])
}

func (b *Bot) pending(ctx context.Context, login bool, token string) bool {
	if login {
		s := b.loginStore
		if s == nil || b.loginSvc == nil {
			return false
		}
		if s.db != nil {
			return s.db.Get(ctx, botPrefix+token).Err() == nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		session := s.sessions[s.botIndex[token]]
		return session != nil && time.Now().Before(session.ExpiresAt)
	}
	s := b.linkStore
	if s == nil {
		return false
	}
	if s.db != nil {
		return s.db.Get(ctx, linkPrefix+token).Err() == nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.entries[token].ExpiresAt)
}

func (b *Bot) askConfirmation(ctx context.Context, bot *tgbot.Bot, chatID int64, raw string) {
	token, login := strings.CutPrefix(raw, "login_")
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || !b.pending(ctx, login, token) {
		b.reply(ctx, bot, chatID, "Ссылка недействительна или истекла. Запроси новую на сайте.")
		return
	}
	yes, no, label := "B", "b", "Привязать Telegram"
	text := "Привязать Telegram к аккаунту в Проднимашках?\n\nПодтверждай, только если сам открыл настройки своего аккаунта. Если ссылку прислали в чате, нажми «Отмена»."
	if login {
		yes, no, label = "L", "l", "Подтвердить вход"
		text = "Войти в Проднимашки?\n\nДоступ к твоему аккаунту получит тот, кто запросил вход на сайте. Если ссылку прислали в чате или ты не начинал вход, нажми «Отмена»."
	}
	_, err = bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: chatID, Text: text, ReplyMarkup: &tgmodels.InlineKeyboardMarkup{InlineKeyboard: [][]tgmodels.InlineKeyboardButton{
		{{Text: label, CallbackData: b.buttonData(chatID, yes, token)}},
		{{Text: "Отмена", CallbackData: b.buttonData(chatID, no, token)}},
	}}})
	if err != nil {
		b.logger.Error("telegram confirmation unavailable", "error_kind", telegramErrorKind(err))
	}
}

// Called only after handleCallback verifies the sender and private chat.
func (b *Bot) confirm(ctx context.Context, bot *tgbot.Bot, cb *tgmodels.CallbackQuery) {
	chatID := cb.From.ID
	data := cb.Data
	if len(data) != 63 || !strings.Contains("LlBb", data[3:4]) || !hmac.Equal([]byte(data), []byte(b.buttonData(chatID, data[3:4], data[4:47]))) {
		b.answerCallback(ctx, bot, cb.ID, "Недействительная кнопка")
		return
	}
	token := data[4:47]
	expired := func() {
		b.answerCallback(ctx, bot, cb.ID, "Ссылка истекла или уже использована")
	}
	finish := func(text string) {
		b.answerCallback(ctx, bot, cb.ID, text)
		b.editMessageText(ctx, bot, chatID, cb.Message.Message.ID, text)
	}
	if data[3] == 'L' || data[3] == 'l' {
		if b.loginStore == nil || b.loginSvc == nil {
			expired()
			return
		}
		poll, ok := b.loginStore.ConsumeBotToken(token)
		if !ok {
			expired()
			return
		}
		if data[3] == 'l' {
			b.loginStore.FailSession(poll, "Вход отменён")
			finish("Вход отменён")
			return
		}
		finish("Запрос на вход подтверждён")
		b.loginConfirmed(ctx, bot, cb.From, poll)
		return
	}
	if b.linkStore == nil {
		expired()
		return
	}
	id, ok := b.linkStore.ConsumeToken(token)
	if !ok {
		expired()
		return
	}
	if data[3] == 'b' {
		finish("Привязка отменена")
		return
	}
	finish("Запрос на привязку подтверждён")
	b.linkConfirmed(ctx, bot, chatID, id)
}
