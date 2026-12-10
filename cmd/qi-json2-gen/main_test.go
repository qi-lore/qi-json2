package main

// main_test.go is the unit test of the build-time generator: the golden output
// for the committed fixture, tag handling, the unsupported-type errors, the
// gofmt-clean invariant and idempotence. It never imports encoding/json and uses
// reflect only through the generator under test (constitution V, VI).

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureDir is the committed fixture package that proves the generated
// accessors compile and round-trip.
const fixtureDir = "example"

// TestGenerateGolden checks the generator against the committed fixture: the
// output for the fixture source must equal the committed generated file byte for
// byte, so `make generate` is idempotent.
func TestGenerateGolden(t *testing.T) {
	for _, tc := range []struct {
		typeName string
		out      string
	}{
		{"Model", "model_gen.go"},
		{"Item", "item_gen.go"},
		{"Fold", "fold_gen.go"},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			got, err := generate(filepath.Join(fixtureDir, "model.go"), tc.typeName)
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			want, err := os.ReadFile(filepath.Join(fixtureDir, tc.out))
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("generated %s differs from the committed golden:\n--- got ---\n%s\n--- want ---\n%s", tc.out, got, want)
			}
		})
	}
}

// TestGenerateUsesPublicPackage pins that generated accessors target the public
// json package only: the emitted source must import github.com/qi-lore/qi-json2
// and must contain no /internal/ import path. A generated file that reached into
// /internal/ could not compile for an external consumer, because Go forbids
// importing another module's internal tree.
func TestGenerateUsesPublicPackage(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tName string `json:\"name\"`\n" +
		"\tTags []string `json:\"tags\"`\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	out := string(got)
	if !strings.Contains(out, `"github.com/qi-lore/qi-json2"`) {
		t.Errorf("generated source does not import the public package:\n%s", out)
	}
	if strings.Contains(out, "/internal/") {
		t.Errorf("generated source imports an internal package:\n%s", out)
	}
}

// TestGenerateFoldFallback pins that the generated decoder carries
// encoding/json v1's case-insensitive object-key fallback: the outer switch has
// the exact names and its default dispatches through json.FoldKey(key), whose
// cases are the folded names. The first declared field wins a folded collision,
// so the later "ID" field's folded case is not emitted.
func TestGenerateFoldFallback(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tID    int64  `json:\"id\"`\n" +
		"\tUpper int64  `json:\"ID\"`\n" +
		"\tName  string `json:\"name\"`\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	out := string(got)
	for _, want := range []string{
		"switch string(json.FoldKey(key)) {",
		`case "id":`,
		`case "ID":`,
		`case "NAME":`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated decoder missing %q:\n%s", want, out)
		}
	}
	// The folded "ID" case is emitted once, mapped to the first declared field;
	// the second field tagged json:"ID" does not add a second folded case.
	if n := strings.Count(out, `case "ID":`); n != 2 { // one exact (Upper) + one folded (ID)
		t.Errorf("want 2 `case \"ID\":` labels (exact + folded), got %d:\n%s", n, out)
	}
}

// TestGenerateTags pins the json tag handling: `-` skips a field, a custom name
// renames it, an untagged field keeps its Go name, `,omitempty` guards the
// encode, and an unexported field is skipped.
func TestGenerateTags(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tSkipped string `json:\"-\"`\n" +
		"\tRenamed string `json:\"custom\"`\n" +
		"\tNoTag   string\n" +
		"\tOmit    string `json:\"omit,omitempty\"`\n" +
		"\thidden  string\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	out := string(got)
	if strings.Contains(out, "Skipped") {
		t.Error("field tagged json:\"-\" was emitted")
	}
	if strings.Contains(out, "hidden") {
		t.Error("unexported field was emitted")
	}
	if !strings.Contains(out, `w.Key("custom")`) {
		t.Error("custom json name was not emitted")
	}
	if !strings.Contains(out, `w.Key("NoTag")`) {
		t.Error("untagged field should keep its Go name")
	}
	if !strings.Contains(out, `if x.Omit != ""`) {
		t.Error("omitempty guard was not emitted")
	}
}

// TestGenerateTopLevelNullGuard pins that every generated decoder treats a
// top-level JSON null as a no-op, matching encoding/json v1: the guard runs
// before BeginObject and before the receiver is touched, so a pre-populated
// value survives a null document. The document guard is what makes
// Unmarshal([]byte("null"), &x) succeed instead of failing with "expected
// object".
func TestGenerateTopLevelNullGuard(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tName string `json:\"name\"`\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	out := string(got)
	guard := "\tnull, err := r.BeginObjectOrNull()\n" +
		"\tif err != nil {\n\t\treturn err\n\t}\n" +
		"\tif null {\n\t\treturn nil\n\t}\n"
	if !strings.Contains(out, guard) {
		t.Errorf("generated decoder is missing the top-level null guard:\n%s", out)
	}
	if strings.Contains(out, "r.BeginObject()") {
		t.Errorf("the generated decoder must begin through BeginObjectOrNull only:\n%s", out)
	}
}

// TestGenerateUnsupported pins that every construct the generator cannot express
// is a clear error rather than silently wrong code.
func TestGenerateUnsupported(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"map", "\tM map[string]int\n"},
		{"array", "\tA [3]int\n"},
		{"pointer", "\tP *int\n"},
		{"interface", "\tI any\n"},
		{"embedded", "\tBase\n"},
		{"string option", "\tS string `json:\"s,string\"`\n"},
		{"nested struct", "\tN Item\n"},
		{"int slice", "\tIS []int\n"},
		{"byte slice", "\tB []byte\n"},
		{"omitempty non-string", "\tN int `json:\"n,omitempty\"`\n"},
		{"unknown option", "\tS string `json:\"s,unknown\"`\n"},
		{"complex", "\tC complex64\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "package example\n\ntype T struct {\n" + tc.body + "}\n"
			if _, err := generateSource("src.go", []byte(src), "T"); err == nil {
				t.Fatalf("generateSource(%s) = nil error, want a clear error", tc.name)
			}
		})
	}
}

// TestGenerateTypeErrors pins the errors for a missing or non-struct type.
func TestGenerateTypeErrors(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		const src = "package example\n\ntype T struct{}\n"
		if _, err := generateSource("src.go", []byte(src), "Missing"); err == nil {
			t.Fatal("want an error for a missing type")
		}
	})
	t.Run("not a struct", func(t *testing.T) {
		const src = "package example\n\ntype T int\n"
		if _, err := generateSource("src.go", []byte(src), "T"); err == nil {
			t.Fatal("want an error for a non-struct type")
		}
	})
}

// TestGenerateIdempotent pins that generating twice from the same source yields
// identical bytes.
func TestGenerateIdempotent(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tName string `json:\"name\"`\n" +
		"\tN    int    `json:\"n\"`\n" +
		"\tTags []string `json:\"tags\"`\n" +
		"}\n"
	first, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("first generateSource: %v", err)
	}
	second, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("second generateSource: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("generation is not idempotent:\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
}

// TestGenerateGofmtClean pins that the emitted source is already gofmt-clean.
func TestGenerateGofmtClean(t *testing.T) {
	const src = "package example\n\ntype T struct {\n" +
		"\tName string `json:\"name\"`\n" +
		"\tN    int    `json:\"n\"`\n" +
		"\tTags []string `json:\"tags\"`\n" +
		"}\n"
	got, err := generateSource("src.go", []byte(src), "T")
	if err != nil {
		t.Fatalf("generateSource: %v", err)
	}
	formatted, err := format.Source(got)
	if err != nil {
		t.Fatalf("format.Source: %v", err)
	}
	if !bytes.Equal(got, formatted) {
		t.Fatalf("generated source is not gofmt-clean:\n--- got ---\n%s\n--- formatted ---\n%s", got, formatted)
	}
}
