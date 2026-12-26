package parinfinity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

// VerifyWebhook reports whether a webhook request really comes from PAR Infinity and is at most tolerance old
// (5 minutes when 0). rawBody is the body as received, before parsing JSON. Events can arrive more than once:
// ignore an event_id you already processed.
func VerifyWebhook(secret string, headers http.Header, rawBody []byte, tolerance time.Duration) bool {
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	timestamp := headers.Get("X-Webhook-Timestamp")
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if secret == "" || err != nil || time.Since(time.Unix(seconds, 0)).Abs() > tolerance {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(rawBody)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(headers.Get("X-Webhook-Signature")))
}
