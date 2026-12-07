package bind

// accessor_test.go holds the hand-written reference accessors: the exact shape
// the build-time generator (cmd/qi-json2-gen, T016) emits, built on the bind
// helpers. It is the worked example of the binding layer and never imports
// encoding/json (constitution V).

import (
	"slices"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// item is the nested element of record; its pointer is a Marshaler and an
// Unmarshaler.
type item struct {
	SKU   string
	Qty   int64
	Price float64
}

// record is the representative bound struct: scalars, a []string, a slice of
// nested item values, and one ,omitempty-style string field.
type record struct {
	ID     int64
	Name   string
	Active bool
	Score  float64
	Tags   []string
	Items  []item
	Note   string
}

// EncodeJSON implements encode.Marshaler for *item.
func (it *item) EncodeJSON(w *encode.Writer) error {
	if err := w.BeginObject(); err != nil {
		return err
	}
	if err := w.Key("sku"); err != nil {
		return err
	}
	if err := w.WriteString(it.SKU); err != nil {
		return err
	}
	if err := w.Key("qty"); err != nil {
		return err
	}
	if err := w.WriteInt(it.Qty); err != nil {
		return err
	}
	if err := w.Key("price"); err != nil {
		return err
	}
	if err := w.WriteFloat64(it.Price); err != nil {
		return err
	}
	return w.EndObject()
}

// DecodeJSON implements decode.Unmarshaler for *item.
func (it *item) DecodeJSON(r *decode.Reader) error {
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
		case "sku":
			it.SKU, err = r.ReadString()
		case "qty":
			it.Qty, err = r.ReadInt()
		case "price":
			it.Price, err = r.ReadFloat64()
		default:
			switch string(FoldKey(key)) {
			case "SKU":
				it.SKU, err = r.ReadString()
			case "QTY":
				it.Qty, err = r.ReadInt()
			case "PRICE":
				it.Price, err = r.ReadFloat64()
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

// EncodeJSON implements encode.Marshaler for *record.
func (m *record) EncodeJSON(w *encode.Writer) error {
	if err := w.BeginObject(); err != nil {
		return err
	}
	if err := w.Key("id"); err != nil {
		return err
	}
	if err := w.WriteInt(m.ID); err != nil {
		return err
	}
	if err := w.Key("name"); err != nil {
		return err
	}
	if err := w.WriteString(m.Name); err != nil {
		return err
	}
	if err := w.Key("active"); err != nil {
		return err
	}
	if err := w.WriteBool(m.Active); err != nil {
		return err
	}
	if err := w.Key("score"); err != nil {
		return err
	}
	if err := w.WriteFloat64(m.Score); err != nil {
		return err
	}
	if err := w.Key("tags"); err != nil {
		return err
	}
	if err := WriteStringSlice(w, m.Tags); err != nil {
		return err
	}
	if err := w.Key("items"); err != nil {
		return err
	}
	if err := WriteStructSlice(w, m.Items == nil, len(m.Items), func(i int) encode.Marshaler { return &m.Items[i] }); err != nil {
		return err
	}
	if m.Note != "" { // the `,omitempty` option
		if err := w.Key("note"); err != nil {
			return err
		}
		if err := w.WriteString(m.Note); err != nil {
			return err
		}
	}
	return w.EndObject()
}

// DecodeJSON implements decode.Unmarshaler for *record. The id member goes
// through IfNotNull so a JSON null preserves a pre-populated value; the slice
// members go through the value helpers.
func (m *record) DecodeJSON(r *decode.Reader) error {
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
			err = IfNotNull(r, func(r *decode.Reader) error {
				var readErr error
				m.ID, readErr = r.ReadInt()
				return readErr
			})
		case "name":
			m.Name, err = r.ReadString()
		case "active":
			m.Active, err = r.ReadBool()
		case "score":
			m.Score, err = r.ReadFloat64()
		case "tags":
			m.Tags, err = ReadStringSlice(r)
		case "items":
			err = ReadStructSlice(r,
				func(null bool) {
					if null {
						m.Items = nil
					} else {
						m.Items = make([]item, 0, sliceInitCap)
					}
				},
				func() decode.Unmarshaler {
					m.Items = append(m.Items, item{})
					return &m.Items[len(m.Items)-1]
				},
			)
		case "note":
			m.Note, err = r.ReadString()
		default:
			switch string(FoldKey(key)) {
			case "ID":
				err = IfNotNull(r, func(r *decode.Reader) error {
					var readErr error
					m.ID, readErr = r.ReadInt()
					return readErr
				})
			case "NAME":
				m.Name, err = r.ReadString()
			case "ACTIVE":
				m.Active, err = r.ReadBool()
			case "SCORE":
				m.Score, err = r.ReadFloat64()
			case "TAGS":
				m.Tags, err = ReadStringSlice(r)
			case "ITEMS":
				err = ReadStructSlice(r,
					func(null bool) {
						if null {
							m.Items = nil
						} else {
							m.Items = make([]item, 0, sliceInitCap)
						}
					},
					func() decode.Unmarshaler {
						m.Items = append(m.Items, item{})
						return &m.Items[len(m.Items)-1]
					},
				)
			case "NOTE":
				m.Note, err = r.ReadString()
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

// The compile-time interface checks: the reference pointer types satisfy both
// compile-time-enforced interfaces.
var (
	_ encode.Marshaler   = (*item)(nil)
	_ decode.Unmarshaler = (*item)(nil)
	_ encode.Marshaler   = (*record)(nil)
	_ decode.Unmarshaler = (*record)(nil)
)

// recordsEqual reports whether two records carry the same values.
func recordsEqual(a, b record) bool {
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Active == b.Active &&
		a.Score == b.Score &&
		slices.Equal(a.Tags, b.Tags) &&
		slices.Equal(a.Items, b.Items) &&
		a.Note == b.Note
}

// TestRecordRoundTrip encodes a fully populated record and decodes it back,
// asserting both the exact wire bytes (HTML escaping on, as Marshal configures
// it) and the recovered value.
func TestRecordRoundTrip(t *testing.T) {
	in := record{
		ID:     5,
		Name:   "Ada <&> Lovelace",
		Active: true,
		Score:  9.75,
		Tags:   []string{"a", "b"},
		Items:  []item{{SKU: "A-1", Qty: 2, Price: 1.5}},
		Note:   "n < & >",
	}
	data, err := encode.Marshal(&in)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	want := `{"id":5,"name":"Ada \u003c\u0026\u003e Lovelace","active":true,"score":9.75,"tags":["a","b"],"items":[{"sku":"A-1","qty":2,"price":1.5}],"note":"n \u003c \u0026 \u003e"}`
	if string(data) != want {
		t.Fatalf("encode:\n got %s\nwant %s", data, want)
	}

	var out record
	if err := decode.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !recordsEqual(in, out) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", out, in)
	}
}

// TestRecordEncodeNilSlices pins that nil Tags and Items encode as JSON null and
// an empty Note (the ,omitempty path) is omitted.
func TestRecordEncodeNilSlices(t *testing.T) {
	data, err := encode.Marshal(&record{ID: 1})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	want := `{"id":1,"name":"","active":false,"score":0,"tags":null,"items":null}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

// TestRecordDecodeNullSlices pins that a JSON null for a slice member resets a
// pre-populated destination to nil.
func TestRecordDecodeNullSlices(t *testing.T) {
	m := record{Tags: []string{"x"}, Items: []item{{SKU: "y"}}}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"tags":null,"items":null}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.Tags != nil {
		t.Fatalf("Tags = %#v, want nil", m.Tags)
	}
	if m.Items != nil {
		t.Fatalf("Items = %#v, want nil", m.Items)
	}
}

// TestRecordDecodeNullScalarPreserved pins encoding/json's v1 null-vs-zero rule
// through the binding: a JSON null for the scalar id leaves a pre-populated
// target unchanged, while a value is decoded.
func TestRecordDecodeNullScalarPreserved(t *testing.T) {
	m := record{ID: 7}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"id":null}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.ID != 7 {
		t.Fatalf("ID = %d, want 7 (unchanged by null)", m.ID)
	}

	m = record{}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"id":3}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.ID != 3 {
		t.Fatalf("ID = %d, want 3", m.ID)
	}
}

// TestRecordDecodeCaseInsensitiveKey pins the reference accessor's fold fallback
// — the shape the generator emits — on keys that differ only in case, including
// a nested slice whose elements fold too.
func TestRecordDecodeCaseInsensitiveKey(t *testing.T) {
	var m record
	doc := `{"ID":7,"NAME":"Ada","ACTIVE":true,"SCORE":1.5,"TAGS":["x"],"ITEMS":[{"SKU":"A","QTY":2,"PRICE":1}],"NOTE":"n"}`
	if err := m.DecodeJSON(decode.NewReader([]byte(doc))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := record{
		ID:     7,
		Name:   "Ada",
		Active: true,
		Score:  1.5,
		Tags:   []string{"x"},
		Items:  []item{{SKU: "A", Qty: 2, Price: 1}},
		Note:   "n",
	}
	if !recordsEqual(m, want) {
		t.Fatalf("folded-key decode:\n got %+v\nwant %+v", m, want)
	}
}
