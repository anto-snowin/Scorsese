package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	p := DefaultParams()
	hash, err := Hash("correct horse battery", p)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	ok, err := Verify("correct horse battery", hash)
	if err != nil || !ok {
		t.Fatalf("expected verify true, got ok=%v err=%v", ok, err)
	}
	bad, err := Verify("wrong password", hash)
	if err != nil {
		t.Fatalf("verify wrong: unexpected err %v", err)
	}
	if bad {
		t.Fatal("expected verify false for wrong password")
	}
}

func TestHash_Unique(t *testing.T) {
	p := DefaultParams()
	h1, _ := Hash("same-password", p)
	h2, _ := Hash("same-password", p)
	if h1 == h2 {
		t.Fatal("hashes should differ due to random salt")
	}
}

func TestVerify_RejectsMalformed(t *testing.T) {
	for _, bad := range []string{"", "notahash", "$argon2id$bad"} {
		if _, err := Verify("x", bad); err == nil {
			t.Errorf("expected error for malformed hash %q", bad)
		}
	}
}

func TestHash_PHCFormat(t *testing.T) {
	h, _ := Hash("abc", DefaultParams())
	if len(h) < 20 || h[:10] != "$argon2id$" {
		t.Errorf("unexpected PHC prefix: %q", h)
	}
}
