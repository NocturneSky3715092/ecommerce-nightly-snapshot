package snapshot

import "testing"

func TestStableKeyIsRepeatable(t *testing.T) {
	first := stableKey("object", "nightly", "orders/2026-07-31.json", "payload")
	second := stableKey("object", "nightly", "orders/2026-07-31.json", "payload")
	if first != second {
		t.Fatalf("idempotency key changed: %q != %q", first, second)
	}
}
