// encode_test.go pins Marshal's output to encoding/json byte-for-byte across
// the covered Go type set and checks error parity for unsupported values. It is
// the differential contract for the encoder core.
package json_test

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"

	qi "github.com/qi-lore/qi-json2"
)

// v1EncodingJSON reports whether the installed encoding/json is the classic v1
// implementation. go1.27 enables the jsonv2 implementation by default, which
// diverges from v1 on invalid UTF-8 handling and on the type named in
// MarshalerError. qi-json2 implements the v1 contract, so the differential tests
// pin the v1 expectation for those cases and compare directly otherwise.
var v1EncodingJSON = func() bool {
	b, err := stdjson.Marshal(string([]byte{0xff}))
	return err == nil && bytes.Contains(b, []byte(`\ufffd`))
}()

// errBoom is the sentinel returned by failMarshaler so the wrapping can be
// inspected with errors.Is.
var errBoom = errors.New("boom")

type inner struct {
	A int    `json:"a"`
	B string `json:"b,omitempty"`
}

type embedded struct {
	inner
	C bool `json:"c"`
}

type tags struct {
	Name    string `json:"name"`
	Count   int    `json:"count,omitempty"`
	Skip    string `json:"-"`
	Dash    string `json:"-,"` //nolint:staticcheck // the "-," tag names the field "-" (encoding/json behaviour)
	NoTag   string
	QInt    int64   `json:"qi,string"`
	QUint   uint16  `json:"qu,string"`
	QFloat  float64 `json:"qf,string"`
	QBool   bool    `json:"qb,string"`
	QString string  `json:"qs,string"`
	hidden  int
}

type nested struct {
	Inner inner          `json:"inner"`
	Tags  *tags          `json:"tags,omitempty"`
	List  []inner        `json:"list"`
	M     map[string]int `json:"m"`
}

type marshaler struct{ V string }

func (m marshaler) MarshalJSON() ([]byte, error) {
	return []byte(`{"v":"<` + m.V + `>"}`), nil
}

type spacedMarshaler struct{}

func (spacedMarshaler) MarshalJSON() ([]byte, error) { return []byte("  [1,\n 2]  "), nil }

type textMarsh struct{ V string }

func (t textMarsh) MarshalText() ([]byte, error) { return []byte(t.V), nil }

type ptrMarshaler struct{ V int }

func (m *ptrMarshaler) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(m.V)), nil }

type failMarshaler struct{}

func (failMarshaler) MarshalJSON() ([]byte, error) { return nil, errBoom }

type textKey int

func (k textKey) MarshalText() ([]byte, error) { return []byte("k" + strconv.Itoa(int(k))), nil }

// checkParity asserts qi.Marshal and encoding/json.Marshal agree on both the
// encoded bytes and the error text.
func checkParity(t *testing.T, v any) {
	t.Helper()
	got, gotErr := qi.Marshal(v)
	want, wantErr := stdjson.Marshal(v)
	if (gotErr != nil) != (wantErr != nil) {
		t.Fatalf("error mismatch: qi=%v std=%v", gotErr, wantErr)
	}
	if gotErr != nil {
		if gotErr.Error() != wantErr.Error() {
			t.Fatalf("error text mismatch:\n qi=%q\nstd=%q", gotErr, wantErr)
		}
		return
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("output mismatch:\n got=%s\nwant=%s", got, want)
	}
}

func TestMarshalParity(t *testing.T) {
	i := 42
	f := 1.5
	var nilInt *int
	type local struct {
		X int
		Y string
	}
	cases := []struct {
		name string
		v    any
	}{
		{"nil", nil},
		{"true", true},
		{"false", false},
		{"int", 42},
		{"int-neg", -7},
		{"int8", int8(-8)},
		{"int16", int16(-16)},
		{"int32", int32(-32)},
		{"int64-max", int64(math.MaxInt64)},
		{"int64-min", int64(math.MinInt64)},
		{"uint", uint(42)},
		{"uint8", uint8(255)},
		{"uint16", uint16(65535)},
		{"uint32", uint32(math.MaxUint32)},
		{"uint64", uint64(math.MaxUint64)},
		{"uintptr", uintptr(42)},
		{"float-zero", 0.0},
		{"float", 1.5},
		{"float-neg", -1.5},
		{"float-1e-6", 1e-6},
		{"float-1e-7", 1e-7},
		{"float-1e-5", 1e-5},
		{"float-1e20", 1e20},
		{"float-1e21", 1e21},
		{"float-max", math.MaxFloat64},
		{"float-smallest", math.SmallestNonzeroFloat64},
		{"float32", float32(1.5)},
		{"float32-1e-7", float32(1e-7)},
		{"float32-1e-6", float32(1e-6)},
		{"float32-1e21", float32(1e21)},
		{"string-empty", ""},
		{"string", "hello"},
		{"string-html", `<script>alert("x")&</script>`},
		{"string-seps", "a\u2028b\u2029c"},
		{"string-ctrl", "\x00\x01\x1f\b\f\n\r\t"},
		{"string-unicode", "héllo→世界"},
		{"bytes-nil", []byte(nil)},
		{"bytes-empty", []byte{}},
		{"bytes", []byte("hello")},
		{"bytes-bin", []byte{0x00, 0xff, 0x10}},
		{"slice-nil", []int(nil)},
		{"slice-empty", []int{}},
		{"slice", []int{1, 2, 3}},
		{"slice-strings", []string{"a", "b"}},
		{"slice-nested", [][]int{{1}, {2, 3}}},
		{"slice-any", []any{1, "a", nil, true}},
		{"array", [3]int{1, 2, 3}},
		{"array-empty", [0]int{}},
		{"map-nil", map[string]int(nil)},
		{"map-empty", map[string]int{}},
		{"map-string", map[string]int{"b": 2, "a": 1, "c": 3}},
		{"map-int", map[int]string{3: "c", 1: "a", 2: "b"}},
		{"map-uint", map[uint8]int{2: 2, 1: 1}},
		{"map-textkey", map[textKey]int{2: 2, 1: 1}},
		{"map-any", map[string]any{"z": 1, "a": "x", "m": nil}},
		{"struct-empty", struct{}{}},
		{"struct-local", local{X: 1, Y: "y"}},
		{"struct-inner", inner{A: 1, B: "b"}},
		{"struct-inner-omit", inner{A: 0}},
		{"struct-embedded", embedded{inner: inner{A: 1}, C: true}},
		{"struct-tags", tags{
			Name: "n", Count: 0, Skip: "s", Dash: "d", NoTag: "t",
			QInt: -5, QUint: 7, QFloat: 2.5, QBool: true, QString: `a"b`, hidden: 9,
		}},
		{"struct-nested", nested{
			Inner: inner{A: 1, B: "b"},
			List:  []inner{{A: 1}},
			M:     map[string]int{"k": 1},
		}},
		{"ptr-nil", nilInt},
		{"ptr", &i},
		{"ptr-float", &f},
		{"iface-int", any(42)},
		{"iface-nil", any(nil)},
		{"marshaler", marshaler{V: "x"}},
		{"marshaler-spaced", spacedMarshaler{}},
		{"textmarshaler", textMarsh{V: "<a&b>"}},
		{"ptrmarshaler", &ptrMarshaler{V: 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkParity(t, tc.v) })
	}
}

func TestMarshalRawMessageParity(t *testing.T) {
	cases := []struct {
		name string
		qi   qi.RawMessage
		std  stdjson.RawMessage
	}{
		{"nil", qi.RawMessage(nil), stdjson.RawMessage(nil)},
		{"object", qi.RawMessage(`{"a":1}`), stdjson.RawMessage(`{"a":1}`)},
		{"spaced", qi.RawMessage("  [1, 2]  "), stdjson.RawMessage("  [1, 2]  ")},
		{"html", qi.RawMessage(`"<x>"`), stdjson.RawMessage(`"<x>"`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotErr := qi.Marshal(tc.qi)
			want, wantErr := stdjson.Marshal(tc.std)
			if (gotErr != nil) != (wantErr != nil) {
				t.Fatalf("error mismatch: qi=%v std=%v", gotErr, wantErr)
			}
			if gotErr != nil {
				return
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("output mismatch:\n got=%s\nwant=%s", got, want)
			}
		})
	}
}

// TestMarshalInvalidUTF8 pins the v1 contract for invalid UTF-8: the invalid
// bytes are escaped as \ufffd. The jsonv2 implementation that go1.27 enables by
// default substitutes the literal U+FFFD rune instead, so the direct
// differential is only asserted when v1 is the active implementation.
func TestMarshalInvalidUTF8(t *testing.T) {
	in := string([]byte{0xff, 0xfe, 'a'})
	got, err := qi.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte(`"\ufffd\ufffda"`); !bytes.Equal(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
	if !v1EncodingJSON {
		return
	}
	std, err := stdjson.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, std) {
		t.Fatalf("v1 differential mismatch:\n got=%s\nwant=%s", got, std)
	}
}

// TestMarshalRawMessageEmpty pins the v1 error for an empty RawMessage. The
// jsonv2 implementation reports a different type in the wrapped MarshalerError.
func TestMarshalRawMessageEmpty(t *testing.T) {
	_, err := qi.Marshal(qi.RawMessage(""))
	if err == nil {
		t.Fatal("expected an error for an empty RawMessage")
	}
	const wantV1 = "json: error calling MarshalJSON for type json.RawMessage: unexpected end of JSON input"
	if err.Error() != wantV1 {
		t.Fatalf("got %q, want %q", err, wantV1)
	}
	if !v1EncodingJSON {
		return
	}
	_, wantErr := stdjson.Marshal(stdjson.RawMessage(""))
	if wantErr == nil || wantErr.Error() != err.Error() {
		t.Fatalf("v1 differential mismatch: qi=%v std=%v", err, wantErr)
	}
}

func TestMarshalNumberParity(t *testing.T) {
	cases := []struct {
		name string
		qi   qi.Number
		std  stdjson.Number
	}{
		{"int", qi.Number("123"), stdjson.Number("123")},
		{"float", qi.Number("123.45"), stdjson.Number("123.45")},
		{"empty", qi.Number(""), stdjson.Number("")},
		{"exp", qi.Number("1e10"), stdjson.Number("1e10")},
		{"neg", qi.Number("-0.5"), stdjson.Number("-0.5")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotErr := qi.Marshal(tc.qi)
			want, wantErr := stdjson.Marshal(tc.std)
			if (gotErr != nil) != (wantErr != nil) {
				t.Fatalf("error mismatch: qi=%v std=%v", gotErr, wantErr)
			}
			if gotErr != nil {
				if gotErr.Error() != wantErr.Error() {
					t.Fatalf("error text mismatch:\n qi=%q\nstd=%q", gotErr, wantErr)
				}
				return
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("output mismatch:\n got=%s\nwant=%s", got, want)
			}
		})
	}
}

func TestMarshalErrorParity(t *testing.T) {
	ch := make(chan int)
	fn := func() {}
	cases := []struct {
		name string
		v    any
	}{
		{"nan", math.NaN()},
		{"inf", math.Inf(1)},
		{"neg-inf", math.Inf(-1)},
		{"float32-nan", float32(math.NaN())},
		{"chan", ch},
		{"func", fn},
		{"complex", complex(1, 2)},
		{"struct-with-chan", struct{ C chan int }{ch}},
		{"slice-of-chan", []chan int{ch}},
		{"map-chan-value", map[string]chan int{"c": ch}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, gotErr := qi.Marshal(tc.v)
			_, wantErr := stdjson.Marshal(tc.v)
			if gotErr == nil || wantErr == nil {
				t.Fatalf("expected both to error: qi=%v std=%v", gotErr, wantErr)
			}
			if gotErr.Error() != wantErr.Error() {
				t.Fatalf("error text mismatch:\n qi=%q\nstd=%q", gotErr, wantErr)
			}
		})
	}
}

func TestMarshalerErrorWrapping(t *testing.T) {
	_, err := qi.Marshal(failMarshaler{})
	if err == nil {
		t.Fatal("expected an error")
	}
	var me *qi.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("expected *MarshalerError, got %T", err)
	}
	if !errors.Is(err, errBoom) {
		t.Fatalf("expected errors.Is(err, errBoom) to hold, got %v", err)
	}
	const wantV1 = "json: error calling MarshalJSON for type json_test.failMarshaler: boom"
	if err.Error() != wantV1 {
		t.Fatalf("got %q, want %q", err, wantV1)
	}
	if !v1EncodingJSON {
		return
	}
	_, wantErr := stdjson.Marshal(failMarshaler{})
	if wantErr == nil {
		t.Fatal("encoding/json unexpectedly succeeded")
	}
	if err.Error() != wantErr.Error() {
		t.Fatalf("message mismatch:\n qi=%q\nstd=%q", err, wantErr)
	}
}

func TestMarshalReturnsFreshSlice(t *testing.T) {
	v := inner{A: 1, B: "b"}
	first, err := qi.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	second, err := qi.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if &first[0] == &second[0] {
		t.Fatal("Marshal returned aliased buffers")
	}
}
