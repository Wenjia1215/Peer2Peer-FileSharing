package sec

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
)

const defaultPasswordSecret = "development-secret-change-me"

// EncryptPass returns an HMAC-SHA256 password digest.
// Set PASSWORD_SECRET in production instead of relying on the development fallback.
func EncryptPass(password string) string {
	secretKey := os.Getenv("PASSWORD_SECRET")
	if secretKey == "" {
		secretKey = defaultPasswordSecret
	}

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(password))
	return hex.EncodeToString(mac.Sum(nil))
}
