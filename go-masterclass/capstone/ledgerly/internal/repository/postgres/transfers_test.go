package postgres

import "testing"

func TestRequestFingerprintIsStableAndPayloadSpecific(t *testing.T) {
	a := RequestFingerprint("from", "to", "USD", 10)
	same := RequestFingerprint("from", "to", "USD", 10)
	different := RequestFingerprint("from", "to", "USD", 11)
	if a != same {
		t.Fatal("same request fingerprint differs")
	}
	if a == different {
		t.Fatal("different request fingerprint collides")
	}
}
