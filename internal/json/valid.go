// This file defines the syntax-validation surface: Valid. The implementation is
// the reflection-free single-pass validator in internal/scanner.

package json

import "github.com/qi-lore/qi-json2/internal/scanner"

// Valid reports whether data is a syntactically valid JSON encoding.
//
// Valid ignores surrounding whitespace and performs a single pass over data.
// Only JSON syntax is checked: input that is not valid UTF-8 may still be
// reported as valid.
func Valid(data []byte) bool {
	return scanner.Valid(data)
}
