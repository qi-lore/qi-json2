package decode

// unquote_coverage_test.go drives the getu4 escape decoder over an uppercase
// hexadecimal escape, the one digit arm the main unquote tests do not reach.
// It never imports encoding/json, reflect or unsafe.

import "testing"

// TestGetu4UppercaseHex pins that getu4 accepts uppercase hexadecimal digits.
func TestGetu4UppercaseHex(t *testing.T) {
	if got := getu4([]byte(`\uABCD`)); got != 0xABCD {
		t.Fatalf("getu4(\\uABCD) = %#x, want 0xABCD", got)
	}
	if got := getu4([]byte(`\uabcd`)); got != 0xabcd {
		t.Fatalf("getu4(\\uabcd) = %#x, want 0xabcd", got)
	}
}
