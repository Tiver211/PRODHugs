package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type callbackMessageKey struct{}
type callbackMessage struct {
	chatID    int64
	messageID int
}

// The website can accept a hug before Telegram returns its message ID.
// Whichever arrives second edits the invitation, even on a different replica.
type invitation struct {
	MessageID int    `json:"id,omitempty"`
	Text      string `json:"text,omitempty"`
}

type invitationStore struct {
	db    *redis.Client
	local sync.Map
}

func (s *invitationStore) exchange(ctx context.Context, key string, value invitation) (invitation, error) {
	ttl := 24 * time.Hour
	if value.Text != "" {
		// Only retain a pending edit long enough for an in-flight send to finish.
		ttl = time.Minute
	}
	if s.db == nil {
		old, loaded := s.local.LoadOrStore(key, value)
		if !loaded {
			time.AfterFunc(ttl, func() { s.local.CompareAndDelete(key, value) })
			return invitation{}, nil
		}
		s.local.Delete(key)
		return old.(invitation), nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return invitation{}, err
	}
	// SET NX GET atomically stores the first half or returns the existing one.
	raw, err := s.db.SetArgs(ctx, key, data, redis.SetArgs{Mode: "NX", Get: true, TTL: ttl}).Bytes()
	if errors.Is(err, redis.Nil) {
		return invitation{}, nil
	}
	if err != nil {
		return invitation{}, err
	}
	var old invitation
	if err := json.Unmarshal(raw, &old); err != nil {
		return invitation{}, err
	}
	s.db.Del(ctx, key)
	return old, nil
}

func (b *Bot) matchInvitation(ctx context.Context, hugID uuid.UUID, chatID int64, value invitation) {
	key := fmt.Sprintf("prodhugs:telegram:invitation:%s:%d", hugID, chatID)
	old, err := b.invitations.exchange(ctx, key, value)
	if err != nil {
		b.logger.Warn("telegram: invitation lookup failed", "error_kind", telegramErrorKind(err))
		return
	}
	if value.MessageID == 0 {
		value.MessageID = old.MessageID
	} else {
		value.Text = old.Text
	}
	if value.MessageID != 0 && value.Text != "" {
		b.editMessageText(ctx, b.tg, chatID, value.MessageID, value.Text)
	}
}
