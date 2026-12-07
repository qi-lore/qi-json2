package bench

// native_decode.go supplies the reflect-free decoders of the benchmark model
// types for the T014 native decoder core. They are hand-written compile-time
// accessors — the shape the build-time generator (cmd/qi-json2-gen, T016) emits
// — so the benchmark measures the new decoder against encoding/json and
// easyjson on the same inputs. The methods are named DecodeJSON with a
// *decode.Reader parameter, a different signature from encoding/json's
// Unmarshaler, so encoding/json and easyjson still decode these types their own
// way.

import "github.com/qi-lore/qi-json2/internal/decode"

// sliceInitCap is the capacity a decoded slice starts with; it mirrors the
// generator's sliceInitCap so the hand-written fixture allocates the same way.
const sliceInitCap = 4

// DecodeJSON implements decode.Unmarshaler for Message.
func (m *Message) DecodeJSON(r *decode.Reader) error {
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
			m.Tags, err = decodeStringSlice(r)
		case "items":
			m.Items, err = decodeItemSlice(r)
		case "note":
			m.Note, err = r.ReadString()
		default:
			err = r.Skip()
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// DecodeJSON implements decode.Unmarshaler for Item.
func (it *Item) DecodeJSON(r *decode.Reader) error {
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
			err = r.Skip()
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// DecodeJSON implements decode.Unmarshaler for Small.
func (s *Small) DecodeJSON(r *decode.Reader) error {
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
			err = r.Skip()
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// decodeStringSlice decodes a JSON array of strings, or null as a nil slice.
func decodeStringSlice(r *decode.Reader) ([]string, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]string, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		s, err := r.ReadString()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// decodeItemSlice decodes a JSON array of Item, or null as a nil slice.
func decodeItemSlice(r *decode.Reader) ([]Item, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]Item, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		var it Item
		if err := it.DecodeJSON(r); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// The compile-time interface checks: the pointer types are decode.Unmarshaler.
var (
	_ decode.Unmarshaler = (*Message)(nil)
	_ decode.Unmarshaler = (*Item)(nil)
	_ decode.Unmarshaler = (*Small)(nil)
)
