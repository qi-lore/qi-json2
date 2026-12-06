package json

// stream.go defines the streaming surface: Encoder, Decoder and RawMessage,
// built on the reflection-free encode/decode cores.

import (
	"errors"
	"io"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/scanner"
)

// RawMessage is a raw encoded JSON value. It implements Marshaler and
// Unmarshaler and can be used to delay JSON decoding or precompute a JSON
// encoding.
type RawMessage []byte

// EncodeJSON implements Marshaler: it writes the raw bytes as a JSON value. A
// nil RawMessage writes null; a non-nil RawMessage that is not a single valid
// JSON value is an error.
func (m RawMessage) EncodeJSON(w *Writer) error {
	if m == nil {
		return w.WriteNull()
	}
	if !scanner.Valid(m) {
		return errors.New("invalid JSON")
	}
	return w.WriteRaw(m)
}

// DecodeJSON implements Unmarshaler: it sets *m to a copy of the raw bytes of
// the next JSON value.
func (m *RawMessage) DecodeJSON(r *Reader) error {
	raw, err := r.ReadRaw()
	if err != nil {
		return err
	}
	*m = append((*m)[:0], raw...)
	return nil
}

// An Encoder writes JSON values to an output stream.
type Encoder struct {
	w      io.Writer
	prefix string
	indent string
	err    error
}

// NewEncoder returns a new encoder that writes to w.
func NewEncoder(w io.Writer) *Encoder { return &Encoder{w: w} }

// SetIndent instructs the encoder to format each subsequent encoded value with
// the given prefix and indent, as MarshalIndent would. Calling
// SetIndent("", "") disables indentation (the default).
func (enc *Encoder) SetIndent(prefix, indent string) {
	enc.prefix = prefix
	enc.indent = indent
}

// Encode writes the JSON encoding of v to the stream, followed by a newline
// character. A write error is remembered, so every later call reports it.
func (enc *Encoder) Encode(v Marshaler) error {
	if enc.err != nil {
		return enc.err
	}
	b, err := Marshal(v)
	if err != nil {
		return err
	}
	if enc.prefix != "" || enc.indent != "" {
		b = indentBytes(b, enc.prefix, enc.indent)
	}
	b = append(b, '\n')
	if _, err := enc.w.Write(b); err != nil {
		enc.err = err
		return err
	}
	return nil
}

// A Decoder reads and decodes JSON values from an input stream.
type Decoder struct {
	r   io.Reader
	buf []byte
	eof bool
	err error
}

// NewDecoder returns a new decoder that reads from r. The decoder introduces its
// own buffering and may read data from r beyond the JSON value requested.
func NewDecoder(r io.Reader) *Decoder { return &Decoder{r: r} }

// Decode reads the next JSON-encoded value from its input and stores it in v.
// It returns io.EOF when no more values are available. A syntax error is
// reported as a *SyntaxError and a value of the wrong type as an
// *UnmarshalTypeError.
func (dec *Decoder) Decode(v Unmarshaler) error {
	if dec.err != nil {
		return dec.err
	}
	if v == nil {
		return &InvalidUnmarshalError{}
	}
	for {
		dec.buf = dec.buf[skipJSONSpace(dec.buf):]
		if len(dec.buf) == 0 {
			if dec.eof {
				return io.EOF
			}
			if err := dec.refill(); err != nil {
				dec.err = err
				return err
			}
			continue
		}
		raw, end, truncated, err := scanValue(dec.buf)
		if err == nil {
			dec.buf = dec.buf[end:]
			return mapError(decode.Unmarshal(raw, v))
		}
		if truncated && !dec.eof {
			if rerr := dec.refill(); rerr != nil {
				dec.err = rerr
				return rerr
			}
			continue
		}
		dec.err = mapError(err)
		return dec.err
	}
}

// refill reads more data from the underlying reader into the buffer, recording
// end of input.
func (dec *Decoder) refill() error {
	if dec.eof {
		return nil
	}
	var tmp [4096]byte
	n, err := dec.r.Read(tmp[:])
	if n > 0 {
		dec.buf = append(dec.buf, tmp[:n]...)
	}
	if errors.Is(err, io.EOF) {
		dec.eof = true
		return nil
	}
	return err
}

// scanValue returns the raw bytes and end offset of the first complete JSON
// value in buf. It reports truncated=true when the value is cut off by the end
// of buf, so the caller can read more input; err is then the provisional syntax
// error to report if no more input arrives.
func scanValue(buf []byte) (raw []byte, end int, truncated bool, err error) {
	tok := scanner.NewTokenizer(buf)
	raw, err = tok.ReadRaw()
	if err == nil {
		return raw, int(tok.Offset()), false, nil
	}
	var se scanner.Error
	if errors.As(err, &se) && se.Offset == int64(len(buf)) {
		return nil, 0, true, err
	}
	return nil, 0, false, err
}

// skipJSONSpace returns the index of the first byte in b that is not JSON
// whitespace.
func skipJSONSpace(b []byte) int {
	i := 0
	for i < len(b) {
		switch b[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}
