package json_test

// valid_test.go is the boundary test for the public Valid entry point: it
// exercises the reflection-free syntax layer through the root facade.

import (
	"testing"

	qi "github.com/qi-lore/qi-json2"
)

func TestValidThroughFacade(t *testing.T) {
	valid := []string{`{}`, `[]`, `null`, `true`, `false`, `123`, `-1.5e3`, `"x"`, `{"a":[1,2,3]}`, " \t\r\n1 "}
	for _, in := range valid {
		if !qi.Valid([]byte(in)) {
			t.Errorf("Valid(%q) = false, want true", in)
		}
	}

	invalid := []string{``, `{`, `[1,]`, `tru`, `01`, `{"a":}`, `{}x`, `1.2.3`}
	for _, in := range invalid {
		if qi.Valid([]byte(in)) {
			t.Errorf("Valid(%q) = true, want false", in)
		}
	}
}
