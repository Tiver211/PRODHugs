package telegram

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/google/uuid"
)

const loginTokenTTL = 5 * time.Minute

// LoginSessionStatus represents the state of a Telegram login session.
type LoginSessionStatus string

const (
	LoginSessionPending       LoginSessionStatus = "pending"
	LoginSessionAuthenticated LoginSessionStatus = "authenticated"
	LoginSessionFailed        LoginSessionStatus = "failed"
)

// TelegramUserInfo holds Telegram user data received during the login flow.
type TelegramUserInfo struct {
	TelegramID int64
	Username   string // may be empty
	FirstName  string
	LastName   string
}

// loginSession represents a pending or completed Telegram login session.
type loginSession struct {
	PollResult
	ExpiresAt time.Time
}

// LoginStore manages Telegram login sessions. Thread-safe.
// Two tokens per session:
//   - botToken: embedded in the deep-link, consumed by the bot
//   - pollToken: returned to the frontend for polling the result
type LoginStore struct {
	db *redis.Client
	mu sync.Mutex
	// keyed by pollToken
	sessions map[string]*loginSession
	// maps botToken -> pollToken for bot-side lookup
	botIndex map[string]string
}

// NewLoginStore creates a new Telegram login session store.
func NewLoginStore(db *redis.Client) *LoginStore {
	return &LoginStore{
		db:       db,
		sessions: make(map[string]*loginSession),
		botIndex: make(map[string]string),
	}
}

// CreateSession starts a new login session. Returns (botToken, pollToken, error).
// The botToken is embedded in the Telegram deep-link (login_{botToken}).
// The pollToken is returned to the frontend for polling.
func (s *LoginStore) CreateSession() (botToken string, pollToken string, err error) {
	botToken, err = generateRandomToken()
	if err != nil {
		return "", "", err
	}
	pollToken, err = generateRandomToken()
	if err != nil {
		return "", "", err
	}

	if s.db != nil {
		ctx := context.Background()
		_, err = s.db.TxPipelined(ctx, func(p redis.Pipeliner) error {
			p.Set(ctx, pollPrefix+pollToken, "pending", loginTokenTTL)
			p.Set(ctx, botPrefix+botToken, pollToken, loginTokenTTL)
			return nil
		})
		return botToken, pollToken, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[pollToken] = &loginSession{
		PollResult: PollResult{Status: LoginSessionPending},
		ExpiresAt:  time.Now().Add(loginTokenTTL),
	}
	s.botIndex[botToken] = pollToken

	return botToken, pollToken, nil
}

// ConsumeBotToken is called by the bot after explicit confirmation or cancellation.
// Returns the pollToken if valid and not expired. One-shot: removes from botIndex.
func (s *LoginStore) ConsumeBotToken(botToken string) (pollToken string, ok bool) {
	if s.db != nil {
		token, err := s.db.GetDel(context.Background(), botPrefix+botToken).Result()
		return token, err == nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	pollToken, exists := s.botIndex[botToken]
	if !exists {
		return "", false
	}
	delete(s.botIndex, botToken)

	session, exists := s.sessions[pollToken]
	if !exists || time.Now().After(session.ExpiresAt) {
		return "", false
	}

	return pollToken, true
}

func (s *LoginStore) AuthenticateSession(token string, id uuid.UUID) bool {
	return s.finish(token, PollResult{Status: LoginSessionAuthenticated, UserID: id})
}

func (s *LoginStore) FailSession(token, reason string) {
	s.finish(token, PollResult{Status: LoginSessionFailed, FailReason: reason})
}

// PollResult holds the result of polling a login session.
type PollResult struct {
	Status     LoginSessionStatus
	UserID     uuid.UUID
	FailReason string
}

// PollSession checks the current state of a login session.
// A terminal result is consumed exactly once.
func (s *LoginStore) PollSession(pollToken string) (PollResult, bool, error) {
	if s.db != nil {
		return s.sharedPoll(pollToken)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[pollToken]
	if !exists {
		return PollResult{}, false, nil
	}

	if time.Now().After(session.ExpiresAt) {
		delete(s.sessions, pollToken)
		return PollResult{}, false, nil
	}

	result := PollResult{
		Status:     session.Status,
		UserID:     session.UserID,
		FailReason: session.FailReason,
	}

	// Clean up terminal sessions
	if session.Status == LoginSessionAuthenticated || session.Status == LoginSessionFailed {
		delete(s.sessions, pollToken)
	}

	return result, true, nil
}

func generateRandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
