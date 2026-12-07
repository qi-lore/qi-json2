package decode

// unquote_test.go is the white-box unit test of the string decoder: the
// two-character escapes, \u escapes with surrogate pairs, lone and unpaired
// surrogates, invalid UTF-8 and the plain-string fast path. It matches
// encoding/json's unquote behaviour; the cross-library parity check lives in the
// bench module.

import (
	"strings"
	"testing"
)

func TestUnquote(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", ``, ``},
		{"plain", `hello`, `hello`},
		{"unicode_plain", `héllo ☃`, `héllo ☃`},
		{"quote", `a\"b`, `a"b`},
		{"backslash", `a\\b`, `a\b`},
		{"solidus", `a\/b`, `a/b`},
		{"newline", `a\nb`, "a\nb"},
		{"tab", `a\tb`, "a\tb"},
		{"cr", `a\rb`, "a\rb"},
		{"backspace", `a\bb`, "a\bb"},
		{"formfeed", `a\fb`, "a\fb"},
		{"bmp_escape", `\u00e9`, "é"},
		{"ascii_escape", `\u0041`, "A"},
		{"nul_escape", `\u0000`, "\x00"},
		{"line_separator", `x\u2028y`, "x\u2028y"},
		{"surrogate_pair", `\ud834\udd1e`, "\U0001D11E"},
		{"lone_high_surrogate", `\ud800`, "\uFFFD"},
		{"lone_low_surrogate", `\udd1e`, "\uFFFD"},
		{"unpaired_high_then_char", `\ud800\u0041`, "\uFFFDA"},
		{"invalid_utf8", "a\xffb", "a\uFFFDb"},
		{"invalid_utf8_leading", "\xc3\x28", "\uFFFD("},
		{"escape_then_plain", `x\nyz`, "x\nyz"},
		{"malformed_unicode_escape", `\uZZZZ`, `\uZZZZ`},
		{"malformed_escape", `\x`, `\x`},
		{"grow_many_invalid_utf8", strings.Repeat("\xff", 40), strings.Repeat("\uFFFD", 40)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := unquote([]byte(tc.in)); got != tc.want {
				t.Fatalf("unquote(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
