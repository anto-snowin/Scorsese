// Package payments abstracts payment processing behind an interface so the
// development mock and a real provider are interchangeable. Real providers are
// server-side only; webhook payloads are signature-verified.
package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ChargeRequest is a request to charge for a booking.
type ChargeRequest struct {
	BookingID      string
	AmountCents    int
	Currency       string
	IdempotencyKey string
}

// ChargeResult is the provider's response.
type ChargeResult struct {
	ProviderRef string
	Status      string // "succeeded" | "failed"
	Raw         string
}

// Provider is the payment abstraction.
type Provider interface {
	Name() string
	Charge(req ChargeRequest) (ChargeResult, error)
	// VerifyWebhook checks a webhook payload signature.
	VerifyWebhook(payload []byte, signature string) bool
}

// MockProvider is a deterministic development provider. It succeeds for all
// amounts except a sentinel used to exercise the failure path in tests.
type MockProvider struct {
	webhookSecret string
}

// FailSentinelCents: a charge for exactly this amount simulates a decline.
const FailSentinelCents = 1

func NewMockProvider(webhookSecret string) *MockProvider {
	return &MockProvider{webhookSecret: webhookSecret}
}

func (m *MockProvider) Name() string { return "mock" }

func (m *MockProvider) Charge(req ChargeRequest) (ChargeResult, error) {
	if req.AmountCents == FailSentinelCents {
		return ChargeResult{
			ProviderRef: "mock_decline_" + req.IdempotencyKey,
			Status:      "failed",
			Raw:         "card_declined",
		}, nil
	}
	return ChargeResult{
		ProviderRef: "mock_ok_" + req.IdempotencyKey,
		Status:      "succeeded",
		Raw:         "approved",
	}, nil
}

// VerifyWebhook validates an HMAC-SHA256 signature over the payload.
func (m *MockProvider) VerifyWebhook(payload []byte, signature string) bool {
	if m.webhookSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(m.webhookSecret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// Sign is a helper (used by tests/tools) to produce a valid webhook signature.
func Sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// String renders a charge result for logs (no sensitive data).
func (r ChargeResult) String() string {
	return fmt.Sprintf("ChargeResult{ref=%s status=%s}", r.ProviderRef, r.Status)
}
