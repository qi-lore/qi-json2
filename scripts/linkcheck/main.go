//go:build ignore

// linkcheck is the representative program the forbidden-imports guard builds and
// inspects with `go tool nm` (see scripts/check-forbidden-imports.sh). It links
// the shipped runtime through the public facade and exercises the error paths
// that once used fmt, so a regression that reintroduces fmt — and with it the
// transitive reflect link through internal/fmtsort — surfaces as retained
// reflect.* symbols in the binary.
//
// The //go:build ignore tag keeps it out of ./..., go vet and golangci-lint; the
// guard builds it by explicit file path, so no test file (which may import fmt)
// can contaminate the check.
package main

import (
	"errors"
	"os"

	json "github.com/qi-lore/qi-json2"
)

func main() {
	out := os.Stdout

	// The encode error path: MarshalerError.Error renders a Type and an Err.
	me := &json.MarshalerError{Type: "example.T", Err: errors.New("boom")}
	_, _ = out.WriteString(me.Error())

	// The decode error paths: UnmarshalTypeError.Error and
	// InvalidUnmarshalError.Error render a Type.
	ute := &json.UnmarshalTypeError{Value: "string", Type: "int64"}
	_, _ = out.WriteString(ute.Error())
	iue := &json.InvalidUnmarshalError{Type: "chan int"}
	_, _ = out.WriteString(iue.Error())

	// The Number literal gate (Number.EncodeJSON) and a facade round-trip.
	if err := json.NewEncoder(out).Encode(json.Number("abc")); err != nil {
		_, _ = out.WriteString(err.Error())
	}
	if _, err := json.Marshal(json.RawMessage(`{"a":1}`)); err != nil {
		_, _ = out.WriteString(err.Error())
	}
}
