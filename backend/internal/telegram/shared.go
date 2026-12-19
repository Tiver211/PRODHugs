package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

// Bot and browser tokens are independent capabilities. Only the worker can
// exchange the former for the latter. Pending polls must not consume a login.
const (
	botPrefix  = "prodhugs:telegram:bot:"
	pollPrefix = "prodhugs:telegram:poll:"
	linkPrefix = "prodhugs:telegram:link:"
)

var pollLogin = redis.NewScript(`
local result = redis.call('GET', KEYS[1])
if result and result ~= 'pending' then redis.call('DEL', KEYS[1]) end
return result
`)

func (s *LoginStore) sharedPoll(token string) (PollResult, bool, error) {
	ctx := context.Background()
	raw, err := pollLogin.Run(ctx, s.db, []string{pollPrefix + token}).Text()
	if errors.Is(err, redis.Nil) {
		return PollResult{}, false, nil
	}
	if err != nil {
		return PollResult{}, false, err
	}
	if raw == "pending" {
		return PollResult{Status: LoginSessionPending}, true, nil
	}
	var result PollResult
	err = json.Unmarshal([]byte(raw), &result)
	return result, err == nil, err
}

var finishLogin = redis.NewScript(`
if redis.call('GET', KEYS[1]) ~= 'pending' then return 0 end
redis.call('SET', KEYS[1], ARGV[1], 'KEEPTTL')
return 1
`)

func (s *LoginStore) finish(token string, result PollResult) bool {
	if s.db != nil {
		data, err := json.Marshal(result)
		if err != nil {
			return false
		}
		n, err := finishLogin.Run(context.Background(), s.db, []string{pollPrefix + token}, data).Int()
		if err != nil {
			slog.Error("cannot complete Telegram session", "component", "telegram", "error_kind", telegramErrorKind(err))
		}
		return err == nil && n == 1
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	if !ok || session.Status != LoginSessionPending {
		return false
	}
	session.PollResult = result
	return true
}
