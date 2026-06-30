package featureflags

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// HashUserID returns the bucketing id sent to GrowthBook. Raw UUIDs never
// leave the backend.
func HashUserID(uuid, secret string) string {
	if uuid == "" || secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(uuid))
	return hex.EncodeToString(mac.Sum(nil))
}
