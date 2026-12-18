package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
)

func signedInitData(t *testing.T, botToken string, authDate time.Time) string {
	t.Helper()
	values := url.Values{}
	values.Set("auth_date", fmtInt(authDate.Unix()))
	values.Set("query_id", "AAEAAAE")
	values.Set("user", `{"id":12345,"username":"test_user","first_name":"Test","last_name":"User"}`)
	keys := []string{"auth_date", "query_id", "user"}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values.Get(key))
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(botToken))
	check := hmac.New(sha256.New, secret.Sum(nil))
	_, _ = check.Write([]byte(strings.Join(parts, "\n")))
	values.Set("hash", hex.EncodeToString(check.Sum(nil)))
	return values.Encode()
}

func fmtInt(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestValidateMiniAppInitData(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	data := signedInitData(t, "test-bot-token", now)
	user, err := ValidateMiniAppInitData(data, "test-bot-token", now, 5*time.Minute)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if user.TelegramID != 12345 || user.Username != "test_user" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestValidateMiniAppInitDataRejectsTamperingAndStaleData(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	data := signedInitData(t, "test-bot-token", now)
	if _, err := ValidateMiniAppInitData(data+"x", "test-bot-token", now, 5*time.Minute); err == nil {
		t.Fatal("tampered init data was accepted")
	}
	stale := signedInitData(t, "test-bot-token", now.Add(-6*time.Minute))
	if _, err := ValidateMiniAppInitData(stale, "test-bot-token", now, 5*time.Minute); err == nil {
		t.Fatal("stale init data was accepted")
	}
}
