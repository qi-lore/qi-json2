package decode

// errors.go defines the error type the decode core reports when a JSON value
// does not fit the Go value a caller asked for.

// TypeError reports that a JSON value cannot be decoded into the Go value a
// caller asked for: a string where a number was expected, a number outside the
// target's range, and so on. It is the decode core's counterpart to
// encoding/json's UnmarshalTypeError; the facade maps it to that type and fills
// in the Go type.
type TypeError struct {
	// Value names the offending JSON value: "null", "bool", "string", "object",
	// "array", or "number <literal>" when a number is out of range, matching
	// encoding/json's UnmarshalTypeError.Value.
	Value string

	// Target names the Go type the caller asked for, for example "int64".
	Target string

	// Offset is the byte offset at which the offending value starts, as the
	// scanner reports it: 0 is the first byte of the input.
	Offset int64
}

// Error implements the error interface.
func (e *TypeError) Error() string {
	return "json: cannot unmarshal " + e.Value + " into Go value of type " + e.Target
}
