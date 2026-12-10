// Command qi-json2-gen generates reflection-free EncodeJSON and DecodeJSON
// accessors for a named struct type, built on the public
// github.com/qi-lore/qi-json2 package (its Writer/Reader/Marshaler/Unmarshaler
// aliases and its binding helpers), so a generated file imports only the public
// package and compiles for an external consumer. It is a build-time tool: it
// uses go/parser, go/format and
// reflect (for struct-tag parsing only) and is never imported by the runtime
// path, so constitution VI's ban on reflection in the runtime does not apply to
// it. It replaces the legacy reflection-based generator.
//
// Usage:
//
//	qi-json2-gen -src FILE -type NAME -out FILE
//
// The generated file carries the source file's package and reproduces the shape
// of the hand-written reference accessors in internal/bind/accessor_test.go and
// bench/bind.go. A construct the generator cannot express is a clear error and a
// non-zero exit; there is no silent fallback.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/qi-lore/qi-json2/internal/bind"
)

func main() {
	src := flag.String("src", "", "source file declaring the struct type")
	typeName := flag.String("type", "", "name of the struct type to generate accessors for")
	out := flag.String("out", "", "output file")
	flag.Parse()
	if *src == "" || *typeName == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: qi-json2-gen -src FILE -type NAME -out FILE")
		os.Exit(2)
	}
	code, err := generate(*src, *typeName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "qi-json2-gen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, code, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "qi-json2-gen:", err)
		os.Exit(1)
	}
}

// generate parses the Go source at srcPath, finds the struct type named
// typeName, and returns the formatted accessor source.
func generate(srcPath, typeName string) ([]byte, error) {
	src, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, err
	}
	return generateSource(srcPath, src, typeName)
}

// generateSource is generate on an in-memory source, so the generator can be
// tested without touching the filesystem. filename is used only for parser
// positions and error messages.
func generateSource(filename string, src []byte, typeName string) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	st, err := findStruct(file, typeName)
	if err != nil {
		return nil, err
	}
	fields, err := collectFields(st)
	if err != nil {
		return nil, err
	}
	raw := emit(file.Name.Name, typeName, fields)
	formatted, err := format.Source(raw)
	if err != nil {
		return nil, fmt.Errorf("format generated source: %w", err)
	}
	return formatted, nil
}

// findStruct returns the struct type named name declared in file.
func findStruct(file *ast.File, name string) (*ast.StructType, error) {
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return nil, fmt.Errorf("%s is not a struct type", name)
			}
			return st, nil
		}
	}
	return nil, fmt.Errorf("struct type %q not found in %s", name, file.Name.Name)
}

// fieldKind classifies a supported struct field.
type fieldKind int

const (
	kindString fieldKind = iota
	kindBool
	kindInt     // int, int8, int16, int32, rune
	kindInt64   // int64
	kindUint    // uint, uint8, uint16, uint32, uintptr, byte
	kindUint64  // uint64
	kindFloat32 // float32
	kindFloat64 // float64
	kindStringSlice
	kindBoolSlice
	kindInt64Slice
	kindUint64Slice
	kindFloat64Slice
	kindStructSlice // []T whose *T implements the interfaces
)

// field is one emitted struct member.
type field struct {
	name     string // Go field name
	jsonName string // JSON member name
	goType   string // scalar Go type name, or the element type name of a struct slice
	kind     fieldKind
	omit     bool // the `,omitempty` option
}

// sliceInitCap is the capacity the generated struct-slice reset gives a decoded
// slice. It matches internal/bind's sliceInitCap so the generated accessors and
// the bind helpers allocate the same way; a non-nil empty array still decodes to
// a non-nil empty slice.
const sliceInitCap = 4

// collectFields returns the exported fields of st in declaration order. An
// unexported field is skipped; a construct the generator cannot express is an
// error.
func collectFields(st *ast.StructType) ([]field, error) {
	var out []field
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			return nil, fmt.Errorf("embedded fields are not supported")
		}
		if !anyExported(f.Names) {
			continue
		}
		jsonName, omit, skip, err := parseTag(f)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Names[0].Name, err)
		}
		if skip {
			continue
		}
		kind, goType, err := classify(f.Type)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Names[0].Name, err)
		}
		if omit && kind != kindString {
			return nil, fmt.Errorf("field %s: ,omitempty is only supported on string fields", f.Names[0].Name)
		}
		for _, n := range f.Names {
			if !ast.IsExported(n.Name) {
				continue
			}
			jn := jsonName
			if jn == "" {
				jn = n.Name
			}
			out = append(out, field{name: n.Name, jsonName: jn, goType: goType, kind: kind, omit: omit})
		}
	}
	return out, nil
}

// anyExported reports whether at least one of names is exported.
func anyExported(names []*ast.Ident) bool {
	for _, n := range names {
		if ast.IsExported(n.Name) {
			return true
		}
	}
	return false
}

// parseTag reads the json struct tag of f. It returns the custom name (empty
// when the tag has none), whether `,omitempty` is set, and whether the field is
// skipped with `json:"-"`.
func parseTag(f *ast.Field) (name string, omit, skip bool, err error) {
	if f.Tag == nil {
		return "", false, false, nil
	}
	tag, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		return "", false, false, err
	}
	spec := reflect.StructTag(tag).Get("json")
	if spec == "" {
		return "", false, false, nil
	}
	if spec == "-" {
		return "", false, true, nil
	}
	rest := spec
	name, rest, _ = strings.Cut(rest, ",")
	for rest != "" {
		var opt string
		opt, rest, _ = strings.Cut(rest, ",")
		switch opt {
		case "":
			// tolerate a trailing or doubled comma
		case "omitempty":
			omit = true
		default:
			return "", false, false, fmt.Errorf("unsupported json tag option %q", opt)
		}
	}
	return name, omit, false, nil
}

// classify maps a field's AST type to a supported fieldKind and its Go type
// name. Anything the generator cannot express is an error.
func classify(expr ast.Expr) (fieldKind, string, error) {
	switch t := expr.(type) {
	case *ast.ArrayType:
		if t.Len != nil {
			return 0, "", fmt.Errorf("array types are not supported")
		}
		return classifySliceElem(t.Elt)
	case *ast.Ident:
		return classifyScalar(t.Name)
	default:
		return 0, "", fmt.Errorf("unsupported field type %s", exprString(expr))
	}
}

// classifyScalar maps a scalar Go type name to its fieldKind.
func classifyScalar(name string) (fieldKind, string, error) {
	switch name {
	case "string":
		return kindString, name, nil
	case "bool":
		return kindBool, name, nil
	case "int", "int8", "int16", "int32", "rune":
		return kindInt, name, nil
	case "int64":
		return kindInt64, name, nil
	case "uint", "uint8", "uint16", "uint32", "uintptr", "byte":
		return kindUint, name, nil
	case "uint64":
		return kindUint64, name, nil
	case "float32":
		return kindFloat32, name, nil
	case "float64":
		return kindFloat64, name, nil
	}
	return 0, "", fmt.Errorf("unsupported field type %q", name)
}

// classifySliceElem maps a slice element type to a fieldKind. The scalar
// elements the bind helpers support map to their helper; any other predeclared
// type is unsupported; a named type is a nested struct slice whose pointer type
// must implement the interfaces.
func classifySliceElem(expr ast.Expr) (fieldKind, string, error) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return 0, "", fmt.Errorf("unsupported slice element type %s", exprString(expr))
	}
	switch ident.Name {
	case "string":
		return kindStringSlice, "", nil
	case "bool":
		return kindBoolSlice, "", nil
	case "int64":
		return kindInt64Slice, "", nil
	case "uint64":
		return kindUint64Slice, "", nil
	case "float64":
		return kindFloat64Slice, "", nil
	}
	if predeclared(ident.Name) {
		return 0, "", fmt.Errorf("unsupported slice element type %q", ident.Name)
	}
	return kindStructSlice, ident.Name, nil
}

// predeclared reports whether name is a Go predeclared type identifier, which
// cannot name a user struct element type.
func predeclared(name string) bool {
	switch name {
	case "bool", "byte", "complex64", "complex128", "error", "float32", "float64",
		"int", "int8", "int16", "int32", "int64", "rune", "string",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "any", "comparable":
		return true
	}
	return false
}

// exprString renders expr for an error message.
func exprString(expr ast.Expr) string {
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), expr); err != nil {
		return "?"
	}
	return b.String()
}

// emit renders the unformatted accessor source for the named type.
func emit(pkg, typeName string, fields []field) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by cmd/qi-json2-gen; DO NOT EDIT.\n\npackage %s\n\n", pkg)
	b.WriteString("import json \"github.com/qi-lore/qi-json2\"\n\n")
	emitEncode(&b, typeName, fields)
	b.WriteString("\n")
	emitDecode(&b, typeName, fields)
	return b.Bytes()
}

// emitEncode renders the EncodeJSON method.
func emitEncode(b *bytes.Buffer, typeName string, fields []field) {
	fmt.Fprintf(b, "// EncodeJSON implements json.Marshaler for *%s.\n", typeName)
	fmt.Fprintf(b, "func (x *%s) EncodeJSON(w *json.Writer) error {\n", typeName)
	b.WriteString("\tif err := w.BeginObject(); err != nil {\n\t\treturn err\n\t}\n")
	for _, f := range fields {
		if f.omit {
			fmt.Fprintf(b, "\tif x.%s != \"\" {\n", f.name)
			emitMember(b, "\t\t", f)
			b.WriteString("\t}\n")
			continue
		}
		emitMember(b, "\t", f)
	}
	b.WriteString("\treturn w.EndObject()\n}\n")
}

// emitMember renders one object member: the key and its value.
func emitMember(b *bytes.Buffer, indent string, f field) {
	fmt.Fprintf(b, "%sif err := w.Key(%q); err != nil {\n%s\treturn err\n%s}\n", indent, f.jsonName, indent, indent)
	fmt.Fprintf(b, "%sif err := %s; err != nil {\n%s\treturn err\n%s}\n", indent, encodeCall(f), indent, indent)
}

// encodeCall renders the Writer call that writes f's value.
func encodeCall(f field) string {
	switch f.kind {
	case kindString:
		return fmt.Sprintf("w.WriteString(x.%s)", f.name)
	case kindBool:
		return fmt.Sprintf("w.WriteBool(x.%s)", f.name)
	case kindInt:
		return fmt.Sprintf("w.WriteInt(int64(x.%s))", f.name)
	case kindInt64:
		return fmt.Sprintf("w.WriteInt(x.%s)", f.name)
	case kindUint:
		return fmt.Sprintf("w.WriteUint(uint64(x.%s))", f.name)
	case kindUint64:
		return fmt.Sprintf("w.WriteUint(x.%s)", f.name)
	case kindFloat32:
		return fmt.Sprintf("w.WriteFloat32(x.%s)", f.name)
	case kindFloat64:
		return fmt.Sprintf("w.WriteFloat64(x.%s)", f.name)
	case kindStringSlice:
		return fmt.Sprintf("json.WriteStringSlice(w, x.%s)", f.name)
	case kindBoolSlice:
		return fmt.Sprintf("json.WriteBoolSlice(w, x.%s)", f.name)
	case kindInt64Slice:
		return fmt.Sprintf("json.WriteInt64Slice(w, x.%s)", f.name)
	case kindUint64Slice:
		return fmt.Sprintf("json.WriteUint64Slice(w, x.%s)", f.name)
	case kindFloat64Slice:
		return fmt.Sprintf("json.WriteFloat64Slice(w, x.%s)", f.name)
	case kindStructSlice:
		return fmt.Sprintf("json.WriteStructSlice(w, x.%s == nil, len(x.%s), func(i int) json.Marshaler { return &x.%s[i] })", f.name, f.name, f.name)
	}
	return ""
}

// emitDecode renders the DecodeJSON method.
func emitDecode(b *bytes.Buffer, typeName string, fields []field) {
	fmt.Fprintf(b, "// DecodeJSON implements json.Unmarshaler for *%s.\n", typeName)
	fmt.Fprintf(b, "func (x *%s) DecodeJSON(r *json.Reader) error {\n", typeName)
	// encoding/json v1 treats a top-level null as a no-op: the destination is
	// left untouched instead of being decoded or reported as a type error.
	// BeginObjectOrNull reports the null after consuming it, so the object path
	// pays no extra peek.
	b.WriteString("\tnull, err := r.BeginObjectOrNull()\n")
	b.WriteString("\tif err != nil {\n\t\treturn err\n\t}\n")
	b.WriteString("\tif null {\n\t\treturn nil\n\t}\n")
	b.WriteString("\tfor {\n")
	b.WriteString("\t\tmore, err := r.More()\n")
	b.WriteString("\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n")
	b.WriteString("\t\tif !more {\n\t\t\tbreak\n\t\t}\n")
	b.WriteString("\t\tkey, err := r.Key()\n")
	b.WriteString("\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n")
	b.WriteString("\t\tswitch string(key) {\n")
	for _, f := range fields {
		fmt.Fprintf(b, "\t\tcase %q:\n", f.jsonName)
		emitDecodeCase(b, "\t\t\t", f)
	}
	emitDecodeDefault(b, fields)
	b.WriteString("\t\t}\n")
	b.WriteString("\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n")
	b.WriteString("\t}\n")
	b.WriteString("\treturn r.EndObject()\n}\n")
}

// emitDecodeDefault renders the decoder switch's default arm: encoding/json v1's
// case-insensitive object-key fallback. It folds the incoming key with
// json.FoldKey and dispatches on the folded name; the first declared field whose
// folded name equals the folded key wins, mirroring encoding/json's
// byFoldedName. Every exact name is handled by the enclosing switch, so a folded
// match is reached only when the key is not byte-equal to any field name.
func emitDecodeDefault(b *bytes.Buffer, fields []field) {
	folded := foldedFields(fields)
	if len(folded) == 0 {
		b.WriteString("\t\tdefault:\n\t\t\terr = r.Skip()\n")
		return
	}
	b.WriteString("\t\tdefault:\n")
	b.WriteString("\t\t\tswitch string(json.FoldKey(key)) {\n")
	for _, ff := range folded {
		fmt.Fprintf(b, "\t\t\tcase %q:\n", ff.foldedName)
		emitDecodeCase(b, "\t\t\t\t", ff.field)
	}
	b.WriteString("\t\t\tdefault:\n\t\t\t\terr = r.Skip()\n")
	b.WriteString("\t\t\t}\n")
}

// foldedField is a field paired with the folded form of its JSON name.
type foldedField struct {
	foldedName string
	field      field
}

// foldedFields returns the fields in declaration order keyed by folded JSON
// name, keeping only the first field for a folded name that collides. The order —
// and so the precedence — matches encoding/json, which also lets the first folded
// match win.
func foldedFields(fields []field) []foldedField {
	var out []foldedField
	seen := make(map[string]bool, len(fields))
	for _, f := range fields {
		name := string(bind.FoldKey([]byte(f.jsonName)))
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, foldedField{foldedName: name, field: f})
	}
	return out
}

// emitDecodeCase renders one switch case: a scalar through json.IfNotNull, a
// scalar slice through its helper, or a nested struct slice through
// json.ReadStructSlice.
func emitDecodeCase(b *bytes.Buffer, indent string, f field) {
	switch f.kind {
	case kindStringSlice:
		fmt.Fprintf(b, "%sx.%s, err = json.ReadStringSlice(r)\n", indent, f.name)
	case kindBoolSlice:
		fmt.Fprintf(b, "%sx.%s, err = json.ReadBoolSlice(r)\n", indent, f.name)
	case kindInt64Slice:
		fmt.Fprintf(b, "%sx.%s, err = json.ReadInt64Slice(r)\n", indent, f.name)
	case kindUint64Slice:
		fmt.Fprintf(b, "%sx.%s, err = json.ReadUint64Slice(r)\n", indent, f.name)
	case kindFloat64Slice:
		fmt.Fprintf(b, "%sx.%s, err = json.ReadFloat64Slice(r)\n", indent, f.name)
	case kindStructSlice:
		fmt.Fprintf(b, "%serr = json.ReadStructSlice(r,\n", indent)
		fmt.Fprintf(b, "%s\tfunc(null bool) {\n", indent)
		fmt.Fprintf(b, "%s\t\tif null {\n", indent)
		fmt.Fprintf(b, "%s\t\t\tx.%s = nil\n", indent, f.name)
		fmt.Fprintf(b, "%s\t\t} else {\n", indent)
		fmt.Fprintf(b, "%s\t\t\tx.%s = make([]%s, 0, %d)\n", indent, f.name, f.goType, sliceInitCap)
		fmt.Fprintf(b, "%s\t\t}\n", indent)
		fmt.Fprintf(b, "%s\t},\n", indent)
		fmt.Fprintf(b, "%s\tfunc() json.Unmarshaler {\n", indent)
		fmt.Fprintf(b, "%s\t\tx.%s = append(x.%s, %s{})\n", indent, f.name, f.name, f.goType)
		fmt.Fprintf(b, "%s\t\treturn &x.%s[len(x.%s)-1]\n", indent, f.name, f.name)
		fmt.Fprintf(b, "%s\t},\n", indent)
		fmt.Fprintf(b, "%s)\n", indent)
	default:
		fmt.Fprintf(b, "%serr = json.IfNotNull(r, func(r *json.Reader) error {\n", indent)
		fmt.Fprintf(b, "%s\tvar readErr error\n", indent)
		emitScalarRead(b, indent+"\t", f)
		fmt.Fprintf(b, "%s\treturn readErr\n", indent)
		fmt.Fprintf(b, "%s})\n", indent)
	}
}

// emitScalarRead renders the body of a scalar read closure.
func emitScalarRead(b *bytes.Buffer, indent string, f field) {
	switch f.kind {
	case kindString:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadString()\n", indent, f.name)
	case kindBool:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadBool()\n", indent, f.name)
	case kindInt:
		fmt.Fprintf(b, "%svar n int64\n", indent)
		fmt.Fprintf(b, "%sn, readErr = r.ReadInt()\n", indent)
		fmt.Fprintf(b, "%sx.%s = %s(n)\n", indent, f.name, f.goType)
	case kindInt64:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadInt()\n", indent, f.name)
	case kindUint:
		fmt.Fprintf(b, "%svar n uint64\n", indent)
		fmt.Fprintf(b, "%sn, readErr = r.ReadUint()\n", indent)
		fmt.Fprintf(b, "%sx.%s = %s(n)\n", indent, f.name, f.goType)
	case kindUint64:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadUint()\n", indent, f.name)
	case kindFloat32:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadFloat32()\n", indent, f.name)
	case kindFloat64:
		fmt.Fprintf(b, "%sx.%s, readErr = r.ReadFloat64()\n", indent, f.name)
	}
}
