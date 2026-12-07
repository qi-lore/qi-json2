package bench

// bind.go supplies the internal/bind-based codecs of the benchmark model types
// — the shape the build-time generator (cmd/qi-json2-gen, T016) emits — so the
// harness can measure the binding helper layer against encoding/json and
// `mailru/easyjson` on the same inputs and assert it agrees. The wrapper types
// carry the same fields and json tags as the model types, so all three codecs
// interpret the shared input identically.
//
// This file lives in the nested, non-shipped bench module, the sole carve-out of
// constitution V; the bind package itself imports only internal/encode and
// internal/decode.

import (
	"github.com/qi-lore/qi-json2/internal/bind"
	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// bindItem is Item, encoded and decoded through internal/bind.
type bindItem Item

// bindMessage is Message, encoded and decoded through internal/bind.
type bindMessage Message

// bindSmall is Small, encoded and decoded through internal/bind.
type bindSmall Small

// EncodeJSON implements encode.Marshaler for *bindItem.
func (it *bindItem) EncodeJSON(w *encode.Writer) error {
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
	if err := w.WriteInt(int64(it.Qty)); err != nil {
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

// DecodeJSON implements decode.Unmarshaler for *bindItem.
func (it *bindItem) DecodeJSON(r *decode.Reader) error {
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
			var n int64
			n, err = r.ReadInt()
			it.Qty = int(n)
		case "price":
			it.Price, err = r.ReadFloat64()
		default:
			switch string(bind.FoldKey(key)) {
			case "SKU":
				it.SKU, err = r.ReadString()
			case "QTY":
				var n int64
				n, err = r.ReadInt()
				it.Qty = int(n)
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

// EncodeJSON implements encode.Marshaler for *bindMessage. The tags and items
// members use the bind value helpers; the shape is what T016 emits.
func (m *bindMessage) EncodeJSON(w *encode.Writer) error {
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
	if err := w.Key("email"); err != nil {
		return err
	}
	if err := w.WriteString(m.Email); err != nil {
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
	if err := bind.WriteStringSlice(w, m.Tags); err != nil {
		return err
	}
	if err := w.Key("items"); err != nil {
		return err
	}
	if err := bind.WriteStructSlice(w, m.Items == nil, len(m.Items), func(i int) encode.Marshaler {
		return (*bindItem)(&m.Items[i])
	}); err != nil {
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

// DecodeJSON implements decode.Unmarshaler for *bindMessage.
func (m *bindMessage) DecodeJSON(r *decode.Reader) error {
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
			m.ID, err = r.ReadInt()
		case "name":
			m.Name, err = r.ReadString()
		case "email":
			m.Email, err = r.ReadString()
		case "active":
			m.Active, err = r.ReadBool()
		case "score":
			m.Score, err = r.ReadFloat64()
		case "tags":
			m.Tags, err = bind.ReadStringSlice(r)
		case "items":
			err = bind.ReadStructSlice(r,
				func(null bool) {
					if null {
						m.Items = nil
					} else {
						m.Items = make([]Item, 0, sliceInitCap)
					}
				},
				func() decode.Unmarshaler {
					m.Items = append(m.Items, Item{})
					return (*bindItem)(&m.Items[len(m.Items)-1])
				},
			)
		case "note":
			m.Note, err = r.ReadString()
		default:
			switch string(bind.FoldKey(key)) {
			case "ID":
				m.ID, err = r.ReadInt()
			case "NAME":
				m.Name, err = r.ReadString()
			case "EMAIL":
				m.Email, err = r.ReadString()
			case "ACTIVE":
				m.Active, err = r.ReadBool()
			case "SCORE":
				m.Score, err = r.ReadFloat64()
			case "TAGS":
				m.Tags, err = bind.ReadStringSlice(r)
			case "ITEMS":
				err = bind.ReadStructSlice(r,
					func(null bool) {
						if null {
							m.Items = nil
						} else {
							m.Items = make([]Item, 0, sliceInitCap)
						}
					},
					func() decode.Unmarshaler {
						m.Items = append(m.Items, Item{})
						return (*bindItem)(&m.Items[len(m.Items)-1])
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

// EncodeJSON implements encode.Marshaler for *bindSmall.
func (s *bindSmall) EncodeJSON(w *encode.Writer) error {
	if err := w.BeginObject(); err != nil {
		return err
	}
	if err := w.Key("a"); err != nil {
		return err
	}
	if err := w.WriteInt(int64(s.A)); err != nil {
		return err
	}
	if err := w.Key("b"); err != nil {
		return err
	}
	if err := w.WriteString(s.B); err != nil {
		return err
	}
	if err := w.Key("c"); err != nil {
		return err
	}
	if err := w.WriteBool(s.C); err != nil {
		return err
	}
	return w.EndObject()
}

// DecodeJSON implements decode.Unmarshaler for *bindSmall.
func (s *bindSmall) DecodeJSON(r *decode.Reader) error {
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
		case "a":
			var n int64
			n, err = r.ReadInt()
			s.A = int(n)
		case "b":
			s.B, err = r.ReadString()
		case "c":
			s.C, err = r.ReadBool()
		default:
			switch string(bind.FoldKey(key)) {
			case "A":
				var n int64
				n, err = r.ReadInt()
				s.A = int(n)
			case "B":
				s.B, err = r.ReadString()
			case "C":
				s.C, err = r.ReadBool()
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

// The compile-time interface checks: the wrapper pointer types satisfy both
// compile-time-enforced interfaces.
var (
	_ encode.Marshaler   = (*bindItem)(nil)
	_ decode.Unmarshaler = (*bindItem)(nil)
	_ encode.Marshaler   = (*bindMessage)(nil)
	_ decode.Unmarshaler = (*bindMessage)(nil)
	_ encode.Marshaler   = (*bindSmall)(nil)
	_ decode.Unmarshaler = (*bindSmall)(nil)
)
