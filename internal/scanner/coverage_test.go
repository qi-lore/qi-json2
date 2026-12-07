package scanner

// coverage_test.go drives the validator and tokenizer branches the main tests do
// not reach: a malformed object key in both key positions, a key not followed by
// a colon, a truncated key position, grow from an empty stack and the
// tokenizer's sticky error accessor. It never imports encoding/json, reflect or
// unsafe.

import "testing"

// TestValidateMalformedObjectKeys pins the two "scan the key and the ':'
// that follows" positions: a malformed key string as the first member and after
// a comma, and a key that is not followed by a colon.
func TestValidateMalformedObjectKeys(t *testing.T) {
	// Each entry must be rejected; the exact offset is asserted by
	// TestValidateRejectsInvalidDocuments for the shared table, so here we only
	// pin that these specific shapes fail.
	for _, in := range []string{
		`{"\q":1}`,       // malformed first key
		`{"a":1,"\q":2}`, // malformed key after a comma
		`{"a":1,"b"`,     // end of input after a key
		`{"a":1,"b"}`,    // key not followed by ':'
	} {
		if _, failed := validate([]byte(in)); !failed {
			t.Errorf("validate(%q) succeeded, want a syntax error", in)
		}
	}
}

// TestValidatorGrowFromEmptyStack pins that grow restores the inline size when
// the stack is empty.
func TestValidatorGrowFromEmptyStack(t *testing.T) {
	v := validator{}
	v.grow()
	if len(v.stack) != nestingInline {
		t.Fatalf("grow from empty = len %d, want %d", len(v.stack), nestingInline)
	}
}

// TestTokenizerErrSticky pins that Err reports the recorded failure.
func TestTokenizerErrSticky(t *testing.T) {
	tok := NewTokenizer(nil)
	if _, err := tok.Peek(); err == nil {
		t.Fatal("Peek on empty input = nil, want an error")
	}
	if tok.Err() == nil {
		t.Fatal("Err() after a failure = nil, want the recorded error")
	}
}

// TestTokenizerErrBeforeFailure pins that Err is nil before any failure.
func TestTokenizerErrBeforeFailure(t *testing.T) {
	if err := NewTokenizer([]byte("1")).Err(); err != nil {
		t.Fatalf("Err() before any failure = %v, want nil", err)
	}
}
