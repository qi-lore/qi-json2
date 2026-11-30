// encode_gen_test.go verifies the build-time codegen specialization: that it is
// registered, that typeEncoder selects it ahead of the reflection fallback, and
// that its output is byte-identical to both the reflection encoder and
// encoding/json for the target type. It lives in package json because
// codegenTarget and the generated function are unexported.
package json

import (
	"bytes"
	stdjson "encoding/json"
	"reflect"
	"testing"
)

func TestGeneratedEncoderRegistered(t *testing.T) {
	typ := reflect.TypeFor[*codegenTarget]()
	if _, ok := generatedEncoders[typ]; !ok {
		t.Fatalf("no generated encoder registered for %v", typ)
	}
}

func TestGeneratedEncoderSelected(t *testing.T) {
	typ := reflect.TypeFor[*codegenTarget]()
	want := generatedEncoders[typ]
	if want == nil {
		t.Fatalf("no generated encoder registered for %v", typ)
	}
	got := typeEncoder(typ)
	if reflect.ValueOf(got).Pointer() != reflect.ValueOf(want).Pointer() {
		t.Fatal("typeEncoder did not select the generated encoder")
	}
}

// encodeReflection encodes v through the reflection-only path, bypassing the
// generated registry, so its output can be compared with the specialization.
func encodeReflection(t *testing.T, v any) []byte {
	t.Helper()
	e := newEncodeState()
	defer encodeStatePool.Put(e)
	f := newTypeEncoder(reflect.TypeFor[*codegenTarget](), true)
	f(e, reflect.ValueOf(v), encOpts{escapeHTML: true})
	out := make([]byte, len(e.buf))
	copy(out, e.buf)
	return out
}

func TestGeneratedEncoderParity(t *testing.T) {
	cases := []codegenTarget{
		{Name: "ada", Count: 3, Active: true, Score: 9.75, Tags: []string{"a", "b"}},
		{Name: "", Count: 0, Active: false, Score: 0, Tags: nil},
		{Name: "<x>&\u2028", Count: -1, Active: true, Score: 1e21, Tags: []string{}},
		{Name: "héllo→世界", Count: 1 << 40, Active: false, Score: 1e-7, Tags: []string{"<", ">"}},
	}
	for i, c := range cases {
		got, err := Marshal(&c)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		want, err := stdjson.Marshal(&c)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("case %d: encoding/json mismatch:\n got=%s\nwant=%s", i, got, want)
		}
		if refl := encodeReflection(t, &c); !bytes.Equal(got, refl) {
			t.Fatalf("case %d: reflection mismatch:\n gen=%s\nrefl=%s", i, got, refl)
		}
	}
}
