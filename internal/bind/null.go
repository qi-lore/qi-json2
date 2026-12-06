package bind

// null.go holds the null-vs-zero binding path: the helper that preserves a
// pre-populated scalar or struct member when the incoming JSON value is null,
// matching encoding/json's v1 treatment of null for non-pointer targets.

import "github.com/qi-lore/qi-json2/internal/decode"

// IfNotNull calls read when the next JSON value is not JSON null. When the value
// is null it consumes the null and returns nil without calling read, so the
// caller's pre-populated value is left unchanged.
//
// This is the binding path that matches encoding/json's v1 null semantics for a
// non-pointer scalar or struct member; a bare Reader.Read* differs, yielding the
// zero value on null (a documented, deliberate divergence of the decode core
// that this helper corrects at the binding layer). read must read exactly one
// JSON value.
func IfNotNull(r *decode.Reader, read func(r *decode.Reader) error) error {
	if ok, err := r.IsNull(); err != nil || ok {
		return err
	}
	return read(r)
}
