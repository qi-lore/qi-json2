package bind

// fold_test.go pins the case-folding rule of FoldKey: the object-key fallback
// that the generated decoders use to match encoding/json v1's case-insensitive
// field lookup. The rule is ASCII letters folded to upper case and a non-ASCII
// rune folded to the smallest rune in its unicode.SimpleFold orbit — NOT
// unicode.ToLower. It never imports encoding/json, reflect or unsafe
// (constitution V, VI); the differential comparison against encoding/json lives
// in the non-shipped bench/ module.c

import (
	"bytes"
	"testing"
)

// TestFoldKey pins the folded form of representative keys, including the runes
// where SimpleFold-smaller differs from unicode.ToLower: the Kelvin sign folds to
// "K" and U+0130 folds to itself.
func TestFoldKey(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"id", "ID"},
		{"ID", "ID"},
		{"Id", "ID"},
		{"name", "NAME"},
		{"café", "CAFÉ"},
		{"k", "K"},
		{"\u212a", "K"},      // KELVIN SIGN folds into the 'K' orbit
		{"\u0130", "\u0130"}, // LATIN CAPITAL I WITH DOT ABOVE folds to itself
	}
	for _, tc := range cases {
		if got := string(FoldKey([]byte(tc.in))); got != tc.want {
			t.Errorf("FoldKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestFoldKeyEqualFold pins the defining property: FoldKey(x) == FoldKey(y)
// exactly when bytes.EqualFold(x, y). The U+0130 pair is the counterexample that
// distinguishes this rule from a unicode.ToLower-based fold, which would wrongly
// fold U+0130 to "i".
func TestFoldKeyEqualFold(t *testing.T) {
	pairs := [][2]string{
		{"k", "\u212a"},
		{"K", "\u212a"},
		{"id", "ID"},
		{"id", "iD"},
		{"café", "CAFÉ"},
	}
	for _, p := range pairs {
		if !bytes.EqualFold([]byte(p[0]), []byte(p[1])) {
			t.Fatalf("test fixture %q/%q is not EqualFold", p[0], p[1])
		}
		if !bytes.Equal(FoldKey([]byte(p[0])), FoldKey([]byte(p[1]))) {
			t.Errorf("FoldKey(%q)=%q != FoldKey(%q)=%q", p[0], FoldKey([]byte(p[0])), p[1], FoldKey([]byte(p[1])))
		}
	}
	if bytes.Equal(FoldKey([]byte("i")), FoldKey([]byte("\u0130"))) {
		t.Error("FoldKey folded 'i' and U+0130 together, but they are not EqualFold")
	}
}
