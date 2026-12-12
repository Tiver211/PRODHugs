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

const linkTokenTTL = 5 * time.Minute

type linkEntry struct {
	UserID    uuid.UUID
	ExpiresAt time.Time
}

// LinkStore holds pending deep-link tokens for Telegram account linking.
// Tokens expire after 5 minutes. Thread-safe.
type LinkStore struct {
	db      *redis.Client
	mu      sync.Mutex
	entries map[string]linkEntry
}

// NewLinkStore creates a new link token store.
func NewLinkStore(db *redis.Client) *LinkStore {
	return &LinkStore{
		db:      db,
		entries: make(map[string]linkEntry),
	}
}

// GenerateToken creates a new opaque token that maps to the given userID.
// Returns a URL-safe base64 string (32 bytes of randomness).
func (s *LinkStore) GenerateToken(userID uuid.UUID) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	if s.db != nil {
		return token, s.db.Set(context.Background(), linkPrefix+token, userID.String(), linkTokenTTL).Err()
	}

	s.mu.Lock()
	s.entries[token] = linkEntry{
		UserID:    userID,
		ExpiresAt: time.Now().Add(linkTokenTTL),
	}
	s.mu.Unlock()

	return token, nil
}

// ConsumeToken looks up the token, returns the associated userID if valid
// and not expired, and deletes the entry (one-shot). Returns false if the
// token is unknown or expired.
func (s *LinkStore) ConsumeToken(token string) (uuid.UUID, bool) {
	if s.db != nil {
		raw, err := s.db.GetDel(context.Background(), linkPrefix+token).Result()
		if err != nil {
			return uuid.Nil, false
		}
		id, err := uuid.Parse(raw)
		return id, err == nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, exists := s.entries[token]
	if !exists {
		return uuid.Nil, false
	}

	delete(s.entries, token)

	if time.Now().After(entry.ExpiresAt) {
		return uuid.Nil, false
	}

	return entry.UserID, true
}
