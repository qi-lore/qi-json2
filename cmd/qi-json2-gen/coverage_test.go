package main

// coverage_test.go drives the generator arms that the golden and unsupported
// tests do not reach: the uint/uint64/float32 scalars and the bool/int64/uint64/
// float64 slices (so each emit arm runs), a non-type declaration and a
// multi-name field, a tag without a json key, the filesystem and parse errors,
// and a slice whose element is not a plain identifier. It never imports
// encoding/json and uses reflect only through the generator under test.

import (
	"strings"
	"testing"
)

// TestGenerateAllFieldKinds drives the generator over one field of every
// supported kind so the encodeCall, emitDecodeCase and emitScalarRead arms for
// uint, uint64, float32 and the non-string slices are all exercised. It also
// pins that a non-type declaration before the struct is skipped and that the
// unexported half of a multi-name field is dropped.
func TestGenerateAllFieldKinds(t *testing.T) {
	const src = "package example\n\n" +
		"var x = 1\n\n" +
		"type T struct {\n" +
		"\tA, b  int\n" +
		"\tP     uint\n" +
		"\tQ     uint64\n" +
		"\tR     float32\n" +
		"\tTagged string `protobuf:\"x\"`\n" +
		"\tBoolS []bool\n" +
		"\tIntS  []int64\n" +
		"\tUintS []uint64\n" +
		"\tFltS  []float64\n" +
		"\tStrS  []string\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	out := string(got)
	for _, want := range []string{
		"w.WriteInt(int64(x.A))",
		"w.WriteUint(uint64(x.P))",
		"w.WriteUint(x.Q)",
		"w.WriteFloat32(x.R)",
		`w.Key("Tagged")`,
		"json.WriteBoolSlice(w, x.BoolS)",
		"json.WriteInt64Slice(w, x.IntS)",
		"json.WriteUint64Slice(w, x.UintS)",
		"json.WriteFloat64Slice(w, x.FltS)",
		"n, readErr = r.ReadUint()",
		"x.P = uint(n)",
		"x.Q, readErr = r.ReadUint()",
		"x.R, readErr = r.ReadFloat32()",
		"x.BoolS, err = json.ReadBoolSlice(r)",
		"x.IntS, err = json.ReadInt64Slice(r)",
		"x.UintS, err = json.ReadUint64Slice(r)",
		"x.FltS, err = json.ReadFloat64Slice(r)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated output missing %q", want)
		}
	}
	if strings.Contains(out, "x.b") {
		t.Error("unexported field name b was emitted")
	}
}

// TestGenerateReadFileError pins that a missing source file is reported.
func TestGenerateReadFileError(t *testing.T) {
	if _, err := generate("does-not-exist-t023.go", "T"); err == nil {
		t.Fatal("generate on a missing file = nil, want an error")
	}
}

// TestGenerateSourceParseError pins that invalid Go source is a parse error.
func TestGenerateSourceParseError(t *testing.T) {
	if _, err := generateSource("bad.go", []byte("this is not go"), "T"); err == nil {
		t.Fatal("generateSource on invalid Go = nil, want a parse error")
	}
}

// TestGenerateSliceElementErrors pins that a slice whose element is not a plain
// identifier is a clear error.
func TestGenerateSliceElementErrors(t *testing.T) {
	const src = "package example\n\ntype T struct {\n\tP []*int\n}\n"
	if _, err := generateSource("src.go", []byte(src), "T"); err == nil {
		t.Fatal("generateSource([]*int) = nil, want an error")
	}
}
