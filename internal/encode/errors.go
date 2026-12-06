package encode

// errors.go defines the exported error types of the encoder core. It lives here,
// rather than in the facade, so Marshal can wrap a Marshaler's own error without
// the core importing the facade (which would be an import cycle).

// MarshalerError represents an error from calling a Marshaler's EncodeJSON
// method.
//
// Type is the Go type name of the value whose method failed, held as a string so
// the exported surface never forces reflection into the runtime (constitution
// VI). The reflection-free API leaves it empty, and the message then omits the
// "for type" clause. sourceFunc records which method was called ("EncodeJSON").
type MarshalerError struct {
	Type string
	Err  error

	sourceFunc string
}

// Error implements the error interface.
func (e *MarshalerError) Error() string {
	srcFunc := e.sourceFunc
	if srcFunc == "" {
		srcFunc = "EncodeJSON"
	}
	if e.Type == "" {
		return "json: error calling " + srcFunc + ": " + e.Err.Error()
	}
	return "json: error calling " + srcFunc +
		" for type " + e.Type +
		": " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *MarshalerError) Unwrap() error {
	return e.Err
}
