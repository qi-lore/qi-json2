package bench

// fold_test.go is the T026 differential gate for the case-insensitive object-key
// fallback: it decodes the same document through the generated-accessor pattern
// (an exact switch plus a json.FoldKey fallback, hand-written here exactly as
// cmd/qi-json2-gen emits it) and through encoding/json v1, and asserts the
// results agree. It lives in the nested, non-shipped bench module — the sole
// carve-out of constitution V — because the comparison needs encoding/json.
//
// The cases pin the EXACT folding rule read from encoding/json/fold.go:
// foldName folds ASCII letters to upper case and a non-ASCII rune to the
// smallest rune in its unicode.SimpleFold orbit (not unicode.ToLower). The
// Kelvin sign U+212A folds to "K" and matches; U+0130 folds to itself and does
// not match "i", where a unicode.ToLower fold would.

import (
	stdjson "encoding/json"
	"testing"

	"github.com/qi-lore/qi-json2/internal/bind"
	"github.com/qi-lore/qi-json2/internal/decode"
)

// foldModel mirrors the generated fixture: two JSON names that differ only in
// case (the first declared wins a folded match) and one name in the Kelvin
// sign's fold orbit.
type foldModel struct {
	ID     int64  `json:"id"`
	Upper  int64  `json:"ID"`
	Name   string `json:"name"`
	Kelvin int64  `json:"k"`
}

// foldBind mirrors the generator's output for foldModel: an exact-name switch
// whose default is a json.FoldKey fallback.
type foldBind foldModel

// DecodeJSON implements decode.Unmarshaler for *foldBind.
func (x *foldBind) DecodeJSON(r *decode.Reader) error {
	if err := r.BeginObject(); err != nil {
		return err
	}
	for {
		more, err := r.More()
		if err != nil {
			return err
		}
		if !more {
			break
		}
		key, err := r.Key()
		if err != nil {
			return err
		}
		switch string(key) {
		case "id":
			x.ID, err = r.ReadInt()
		case "ID":
			x.Upper, err = r.ReadInt()
		case "name":
			x.Name, err = r.ReadString()
		case "k":
			x.Kelvin, err = r.ReadInt()
		default:
			switch string(bind.FoldKey(key)) {
			case "ID":
				x.ID, err = r.ReadInt()
			case "NAME":
				x.Name, err = r.ReadString()
			case "K":
				x.Kelvin, err = r.ReadInt()
			default:
				err = r.Skip()
			}
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// TestFoldMatchesEncodingJSON decodes each document through both codecs and
// asserts identical results. Any divergence — a missing folded match, wrong
// exact-precedence, wrong first-wins on a folded collision, or a folding rule
// that differs from encoding/json — fails here.
func TestFoldMatchesEncodingJSON(t *testing.T) {
	docs := []string{
		`{}`,
		`{"id":1,"name":"a","k":2}`,         // all exact
		`{"ID":9}`,                          // exact "ID" takes precedence -> Upper
		`{"Id":9}`,                          // folded "ID" -> ID (first declared)
		`{"iD":9}`,                          // folded "ID" -> ID
		`{"NAME":"b"}`,                      // folded name
		`{"\u212a":5}`,                      // KELVIN SIGN folds to "K" -> k
		`{"\u0130":5}`,                      // U+0130 folds to itself: no match
		`{"unknown":[1,2],"Id":3}`,          // unknown key skipped
		`{"ID":1,"Id":2,"id":3,"\u212a":4}`, // exact-precedence and folding together
	}
	for _, doc := range docs {
		t.Run(doc, func(t *testing.T) {
			var want foldModel
			if err := stdjson.Unmarshal([]byte(doc), &want); err != nil {
				t.Fatalf("encoding/json: %v", err)
			}
			var got foldBind
			if err := got.DecodeJSON(decode.NewReader([]byte(doc))); err != nil {
				t.Fatalf("qi-json2: %v", err)
			}
			if foldModel(got) != want {
				t.Fatalf("decode mismatch for %s:\n qi=%+v\nstd=%+v", doc, foldModel(got), want)
			}
		})
	}
}

// TestFoldRuleIsSimpleFoldNotToLower is the explicit pin of the rule: the Kelvin
// sign matches "k" (both codecs), while U+0130 does not (both codecs). A
// unicode.ToLower-based fold would match U+0130 to "i" and fail the second case.
func TestFoldRuleIsSimpleFoldNotToLower(t *testing.T) {
	if string(bind.FoldKey([]byte("\u212a"))) != "K" {
		t.Fatalf("FoldKey(U+212A) = %q, want %q (SimpleFold-smaller)", bind.FoldKey([]byte("\u212a")), "K")
	}
	if string(bind.FoldKey([]byte("\u0130"))) != "\u0130" {
		t.Fatalf("FoldKey(U+0130) = %q, want itself (not unicode.ToLower)", bind.FoldKey([]byte("\u0130")))
	}
}
