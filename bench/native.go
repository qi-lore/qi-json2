package bench

// native.go supplies the reflect-free encoders of the benchmark model types for
// the T013 native encoder core. They are hand-written compile-time accessors —
// the shape the build-time generator (cmd/qi-json2-gen, T016) emits — so the
// benchmark measures the new encoder against encoding/json and easyjson on the
// same inputs. The methods are named EncodeJSON with a *encode.Writer parameter,
// a different signature from encoding/json's Marshaler, so encoding/json and
// easyjson still encode these types their own way.

import "github.com/qi-lore/qi-json2/internal/encode"

// EncodeJSON implements encode.Marshaler for Message. The Writer is sticky, so
// an intermediate failure is surfaced by the final EndObject and by
// encode.Marshal; the returned errors would otherwise each need a check.
func (m *Message) EncodeJSON(w *encode.Writer) error {
	w.BeginObject()
	w.Key("id")
	w.WriteInt(m.ID)
	w.Key("name")
	w.WriteString(m.Name)
	w.Key("email")
	w.WriteString(m.Email)
	w.Key("active")
	w.WriteBool(m.Active)
	w.Key("score")
	w.WriteFloat64(m.Score)
	w.Key("tags")
	if m.Tags == nil {
		w.WriteNull()
	} else {
		w.BeginArray()
		for i := range m.Tags {
			w.WriteString(m.Tags[i])
		}
		w.EndArray()
	}
	w.Key("items")
	if m.Items == nil {
		w.WriteNull()
	} else {
		w.BeginArray()
		for i := range m.Items {
			m.Items[i].EncodeJSON(w)
		}
		w.EndArray()
	}
	if m.Note != "" { // the `,omitempty` option
		w.Key("note")
		w.WriteString(m.Note)
	}
	return w.EndObject()
}

// EncodeJSON implements encode.Marshaler for Item.
func (it *Item) EncodeJSON(w *encode.Writer) error {
	w.BeginObject()
	w.Key("sku")
	w.WriteString(it.SKU)
	w.Key("qty")
	w.WriteInt(int64(it.Qty))
	w.Key("price")
	w.WriteFloat64(it.Price)
	return w.EndObject()
}

// EncodeJSON implements encode.Marshaler for Small.
func (s *Small) EncodeJSON(w *encode.Writer) error {
	w.BeginObject()
	w.Key("a")
	w.WriteInt(int64(s.A))
	w.Key("b")
	w.WriteString(s.B)
	w.Key("c")
	w.WriteBool(s.C)
	return w.EndObject()
}

// The compile-time interface checks: the pointer types are encode.Marshaler.
var (
	_ encode.Marshaler = (*Message)(nil)
	_ encode.Marshaler = (*Item)(nil)
	_ encode.Marshaler = (*Small)(nil)
)
