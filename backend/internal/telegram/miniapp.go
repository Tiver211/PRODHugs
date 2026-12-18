package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidMiniAppInitData = errors.New("invalid Telegram Mini App init data")

// ValidateMiniAppInitData verifies the signed initData string sent by the
// Telegram Web App SDK and returns the Telegram user contained in it.
// botToken must remain server-side and must never be sent to the frontend.
func ValidateMiniAppInitData(initData, botToken string, now time.Time, maxAge time.Duration) (*TelegramUserInfo, error) {
	if strings.TrimSpace(initData) == "" || botToken == "" {
		return nil, ErrInvalidMiniAppInitData
	}
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, fmt.Errorf("%w: malformed query", ErrInvalidMiniAppInitData)
	}
	receivedHash := values.Get("hash")
	if len(receivedHash) != sha256.Size*2 {
		return nil, ErrInvalidMiniAppInitData
	}
	if _, err := hex.DecodeString(receivedHash); err != nil {
		return nil, ErrInvalidMiniAppInitData
	}
	values.Del("hash")
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values.Get(key))
	}
	dataCheckString := strings.Join(parts, "\n")

	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secretMAC.Write([]byte(botToken))
	checkMAC := hmac.New(sha256.New, secretMAC.Sum(nil))
	_, _ = checkMAC.Write([]byte(dataCheckString))
	if subtle.ConstantTimeCompare(checkMAC.Sum(nil), mustDecodeHex(receivedHash)) != 1 {
		return nil, ErrInvalidMiniAppInitData
	}

	authDate, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil || authDate <= 0 {
		return nil, ErrInvalidMiniAppInitData
	}
	if maxAge <= 0 {
		maxAge = 5 * time.Minute
	}
	if age := now.Sub(time.Unix(authDate, 0)); age < -time.Minute || age > maxAge {
		return nil, ErrInvalidMiniAppInitData
	}

	var tgUser struct {
		ID        int64  `json:"id"`
		Username  string `json:"username"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := json.Unmarshal([]byte(values.Get("user")), &tgUser); err != nil || tgUser.ID == 0 {
		return nil, ErrInvalidMiniAppInitData
	}
	return &TelegramUserInfo{
		TelegramID: tgUser.ID,
		Username:   tgUser.Username,
		FirstName:  tgUser.FirstName,
		LastName:   tgUser.LastName,
	}, nil
}

func mustDecodeHex(value string) []byte {
	decoded, _ := hex.DecodeString(value)
	return decoded
}
