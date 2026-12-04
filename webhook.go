package yovo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// DefaultTolerance is the max clock skew for webhook signatures (seconds).
const DefaultTolerance = 300

// Event is a webhook event envelope (camelCase on the wire).
type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt UnixTime        `json:"createdAt"`
	Data      json.RawMessage `json:"data"`
}

// UnmarshalData decodes event.Data into v.
func (e *Event) UnmarshalData(v any) error {
	if e == nil || len(e.Data) == 0 {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(string(e.Data)))
	dec.UseNumber()
	return dec.Decode(v)
}

// WebhookOption configures ConstructEvent / VerifySignature.
type WebhookOption func(*webhookConfig)

type webhookConfig struct {
	tolerance int64
	now       func() time.Time
}

// WithTolerance sets allowed clock skew in seconds (default 300).
func WithTolerance(seconds int64) WebhookOption {
	return func(c *webhookConfig) {
		if seconds >= 0 {
			c.tolerance = seconds
		}
	}
}

func withNow(now func() time.Time) WebhookOption {
	return func(c *webhookConfig) {
		if now != nil {
			c.now = now
		}
	}
}

func applyWebhookOptions(opts []WebhookOption) webhookConfig {
	cfg := webhookConfig{
		tolerance: DefaultTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// ComputeSignature returns the hex HMAC-SHA256 of "{timestamp}.{payload}".
func ComputeSignature(secret string, timestamp int64, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "."))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature validates a Yovo-Signature header against the raw body.
func VerifySignature(payload []byte, header, secret string, opts ...WebhookOption) error {
	cfg := applyWebhookOptions(opts)
	if strings.TrimSpace(header) == "" {
		return &SignatureVerificationError{Message: "missing Yovo-Signature header"}
	}
	var t int64
	var v1s []string
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			parsed, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return &SignatureVerificationError{Message: "invalid timestamp in Yovo-Signature"}
			}
			t = parsed
		case "v1":
			v1s = append(v1s, v)
		}
	}
	if t == 0 || len(v1s) == 0 {
		return &SignatureVerificationError{Message: "incomplete Yovo-Signature header"}
	}
	now := cfg.now().Unix()
	delta := now - t
	if delta > cfg.tolerance || delta < -cfg.tolerance {
		return &SignatureVerificationError{Message: "timestamp outside tolerance"}
	}
	expected := ComputeSignature(secret, t, payload)
	for _, sig := range v1s {
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return nil
		}
	}
	return &SignatureVerificationError{Message: "no matching v1 signature"}
}

// ConstructEvent verifies the signature and parses the webhook event.
func ConstructEvent(payload []byte, header, secret string, opts ...WebhookOption) (*Event, error) {
	if err := VerifySignature(payload, header, secret, opts...); err != nil {
		return nil, err
	}
	var event Event
	dec := json.NewDecoder(strings.NewReader(string(payload)))
	dec.UseNumber()
	if err := dec.Decode(&event); err != nil {
		return nil, &SignatureVerificationError{Message: "invalid JSON payload"}
	}
	if event.ID == "" || event.Type == "" {
		return nil, &SignatureVerificationError{Message: "payload is not an event object"}
	}
	return &event, nil
}
