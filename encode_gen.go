// encode_gen.go declares the representative struct type specialized by the
// build-time code generator and the registry the generated code populates.
// The generated specialization lives in encode_generated.go; the generator is
// internal/codegen.
package json

import "reflect"

// codegenTarget is the representative struct type used to exercise the build-time
// generator. It is unexported and exists only to host a generated encoder
// specialization, which typeEncoder selects ahead of the reflection fallback.
type codegenTarget struct {
	Name   string   `json:"name"`
	Count  int      `json:"count"`
	Active bool     `json:"active"`
	Score  float64  `json:"score"`
	Tags   []string `json:"tags"`
}

// generatedEncoders holds build-time-generated encoder specializations keyed by
// type. It is populated by the generated file's package initializer, which runs
// before any Marshal call, and is read-only thereafter.
var generatedEncoders = map[reflect.Type]encoderFunc{}

// registerGeneratedEncoder records a generated encoder for t. It returns the
// empty struct so the generated file can invoke it from a package-level variable
// initializer.
func registerGeneratedEncoder(t reflect.Type, f encoderFunc) struct{} {
	generatedEncoders[t] = f
	return struct{}{}
}
