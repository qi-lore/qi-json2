package bind

// fold.go holds the case-folding rule behind the generated decoders'
// case-insensitive object-key fallback: when a JSON object key is not byte-equal
// to any field's name, the decoder folds the key and retries. The rule mirrors
// encoding/json v1's foldName so the two libraries accept and reject the same
// keys: two keys fold to the same bytes exactly when bytes.EqualFold reports them
// equal.

import (
	"unicode"
	"unicode/utf8"
)

// FoldKey returns the case-folded form of a JSON object key. It matches
// encoding/json v1's foldName: for every pair of keys x and y, FoldKey(x) equals
// FoldKey(y) exactly when bytes.EqualFold(x, y). ASCII letters are folded to
// upper case and a non-ASCII rune is folded to the smallest rune in its
// unicode.SimpleFold orbit — the Unicode simple case fold, not unicode.ToLower
// (so the Kelvin sign U+212A folds to "K", and U+0130 folds to itself).
//
// A generated decoder folds only a key that did not match a field name exactly,
// so this is not on the exact-match path and its allocation does not affect it.
// The result aliases no input.
func FoldKey(key []byte) []byte {
	var arr [32]byte // large enough for most JSON names
	return appendFoldedKey(arr[:0], key)
}

// appendFoldedKey appends the folded form of in to out.
func appendFoldedKey(out, in []byte) []byte {
	for i := 0; i < len(in); {
		// ASCII: fold 'a'..'z' to 'A'..'Z' and copy any other byte unchanged.
		if c := in[i]; c < utf8.RuneSelf {
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			out = append(out, c)
			i++
			continue
		}
		r, n := utf8.DecodeRune(in[i:])
		out = utf8.AppendRune(out, foldRune(r))
		i += n
	}
	return out
}

// foldRune returns the smallest rune in r's unicode.SimpleFold orbit, so all the
// runes that fold together map to one canonical rune.
func foldRune(r rune) rune {
	for {
		r2 := unicode.SimpleFold(r)
		if r2 <= r {
			return r2
		}
		r = r2
	}
}
