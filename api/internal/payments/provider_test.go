package payments

import "testing"

func TestMockProvider_Succeeds(t *testing.T) {
	p := NewMockProvider("whsec")
	res, err := p.Charge(ChargeRequest{BookingID: "b1", AmountCents: 50000, IdempotencyKey: "k1"})
	if err != nil {
		t.Fatalf("charge: %v", err)
	}
	if res.Status != "succeeded" {
		t.Errorf("status = %q, want succeeded", res.Status)
	}
}

func TestMockProvider_DeclinesSentinel(t *testing.T) {
	p := NewMockProvider("whsec")
	res, _ := p.Charge(ChargeRequest{BookingID: "b1", AmountCents: FailSentinelCents, IdempotencyKey: "k2"})
	if res.Status != "failed" {
		t.Errorf("status = %q, want failed for sentinel amount", res.Status)
	}
}

func TestVerifyWebhook(t *testing.T) {
	secret := "whsec_abc"
	p := NewMockProvider(secret)
	payload := []byte(`{"event":"payment.succeeded"}`)
	sig := Sign(secret, payload)

	if !p.VerifyWebhook(payload, sig) {
		t.Error("valid signature should verify")
	}
	if p.VerifyWebhook(payload, "deadbeef") {
		t.Error("invalid signature must not verify")
	}
	if p.VerifyWebhook([]byte("tampered"), sig) {
		t.Error("tampered payload must not verify")
	}
}

func TestVerifyWebhook_NoSecretFails(t *testing.T) {
	p := NewMockProvider("")
	if p.VerifyWebhook([]byte("x"), "y") {
		t.Error("verification must fail when no secret is configured")
	}
}
