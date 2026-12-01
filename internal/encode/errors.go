// errors.go defines the exported error types of the encoder core. It lives here,
// rather than in the facade, so Marshal can wrap a Marshaler's own error without
// the core importing the facade (which would be an import cycle).
package encode

import "fmt"

// MarshalerError represents an error from calling a Marshaler's EncodeJSON
// method.
//
// Type is the Go type of the value whose method failed, held as any so the field
// does not force reflection into the exported surface. The reflection-free API
// leaves it nil, and the message then omits the "for type" clause. sourceFunc
// records which method was called ("EncodeJSON").
type MarshalerError struct {
	Type any
	Err  error

	sourceFunc string
}

// Error implements the error interface.
func (e *MarshalerError) Error() string {
	srcFunc := e.sourceFunc
	if srcFunc == "" {
		srcFunc = "EncodeJSON"
	}
	if e.Type == nil {
		return "json: error calling " + srcFunc + ": " + e.Err.Error()
	}
	return "json: error calling " + srcFunc +
		" for type " + fmt.Sprint(e.Type) +
		": " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *MarshalerError) Unwrap() error { return e.Err }
