package scanner

// token_test.go tests the slice-backed Tokenizer: classification, the typed reads,
// container begin/end, Skip, ReadRaw and the position/error contract.

import (
	"strconv"
	"strings"
	"testing"
)

// drive consumes a whole document with the tokenizer, exercising Skip and Peek.
// It returns the first error, or nil once the top-level value and the trailing
// whitespace are consumed.
func drive(t *Tokenizer) error {
	if err := t.Skip(); err != nil {
		return err
	}
	_, err := t.Peek()
	return err
}

func TestTokenizerPeekKindPerValue(t *testing.T) {
	tests := []struct {
		in   string
		want Kind
	}{
		{`null`, KindNull},
		{`true`, KindBool},
		{`false`, KindBool},
		{`"x"`, KindString},
		{`0`, KindNumber},
		{`-1.5e3`, KindNumber},
		{`{}`, KindObject},
		{`{"a":1}`, KindObject},
		{`[]`, KindArray},
		{`[1,2]`, KindArray},
		{" \t\n 42 ", KindNumber},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.in), func(t *testing.T) {
			tok := NewTokenizer([]byte(tt.in))
			got, err := tok.Peek()
			if err != nil {
				t.Fatalf("Peek() error = %v, want nil", err)
			}
			if got != tt.want {
				t.Fatalf("Peek() = %v, want %v", got, tt.want)
			}
			// Peek does not consume: a second Peek reports the same kind.
			if again, err := tok.Peek(); err != nil || again != tt.want {
				t.Fatalf("second Peek() = %v, %v, want %v, nil", again, err, tt.want)
			}
		})
	}
}

func TestTokenizerReadStringKeepsEscapes(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`""`, ``},
		{`"abc"`, `abc`},
		{`"a\"b"`, `a\"b`},
		{`"\n\t"`, `\n\t`},
		{`"\u00e9"`, `\u00e9`},
		{`"héllo"`, `héllo`},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.in), func(t *testing.T) {
			tok := NewTokenizer([]byte(tt.in))
			got, err := tok.ReadString()
			if err != nil {
				t.Fatalf("ReadString() error = %v, want nil", err)
			}
			if string(got) != tt.want {
				t.Fatalf("ReadString() = %q, want %q", got, tt.want)
			}
			if _, err := tok.Peek(); err != nil {
				t.Fatalf("Peek() after ReadString() error = %v, want KindEnd", err)
			}
		})
	}
}

func TestTokenizerReadNumberIsRawLiteral(t *testing.T) {
	for _, in := range []string{`0`, `-0`, `1.5`, `-1.5e-3`, `1E+10`, `123.456e-789`} {
		t.Run(in, func(t *testing.T) {
			tok := NewTokenizer([]byte(in))
			got, err := tok.ReadNumber()
			if err != nil {
				t.Fatalf("ReadNumber() error = %v, want nil", err)
			}
			if string(got) != in {
				t.Fatalf("ReadNumber() = %q, want %q", got, in)
			}
		})
	}
}

func TestTokenizerReadBoolAndNull(t *testing.T) {
	tok := NewTokenizer([]byte(`true`))
	if v, err := tok.ReadBool(); err != nil || !v {
		t.Fatalf("ReadBool(true) = %v, %v, want true, nil", v, err)
	}

	tok = NewTokenizer([]byte(`false`))
	if v, err := tok.ReadBool(); err != nil || v {
		t.Fatalf("ReadBool(false) = %v, %v, want false, nil", v, err)
	}

	tok = NewTokenizer([]byte(`null`))
	if err := tok.ReadNull(); err != nil {
		t.Fatalf("ReadNull() error = %v, want nil", err)
	}
}

func TestTokenizerBeginEndObject(t *testing.T) {
	tok := NewTokenizer([]byte(`{"a":1,"b":"two"}`))

	if err := tok.BeginObject(); err != nil {
		t.Fatalf("BeginObject() error = %v", err)
	}

	wantKeys := []string{`a`, `b`}
	for _, wantKey := range wantKeys {
		k, err := tok.Peek()
		if err != nil {
			t.Fatalf("Peek() key error = %v", err)
		}
		if k != KindString {
			t.Fatalf("Peek() key = %v, want %v", k, KindString)
		}
		key, err := tok.ReadString()
		if err != nil {
			t.Fatalf("ReadString() key error = %v", err)
		}
		if string(key) != wantKey {
			t.Fatalf("key = %q, want %q", key, wantKey)
		}
		if err := tok.Skip(); err != nil {
			t.Fatalf("Skip() value error = %v", err)
		}
	}

	k, err := tok.Peek()
	if err != nil {
		t.Fatalf("Peek() end error = %v", err)
	}
	if k != KindEnd {
		t.Fatalf("Peek() at object end = %v, want %v", k, KindEnd)
	}
	if err := tok.EndObject(); err != nil {
		t.Fatalf("EndObject() error = %v", err)
	}
}

func TestTokenizerBeginEndArray(t *testing.T) {
	tok := NewTokenizer([]byte(`[1,true,"x",null,[]]`))

	if err := tok.BeginArray(); err != nil {
		t.Fatalf("BeginArray() error = %v", err)
	}

	wantKinds := []Kind{KindNumber, KindBool, KindString, KindNull, KindArray}
	for i, want := range wantKinds {
		k, err := tok.Peek()
		if err != nil {
			t.Fatalf("element %d: Peek() error = %v", i, err)
		}
		if k != want {
			t.Fatalf("element %d: Peek() = %v, want %v", i, k, want)
		}
		if err := tok.Skip(); err != nil {
			t.Fatalf("element %d: Skip() error = %v", i, err)
		}
	}

	k, err := tok.Peek()
	if err != nil {
		t.Fatalf("Peek() end error = %v", err)
	}
	if k != KindEnd {
		t.Fatalf("Peek() at array end = %v, want %v", k, KindEnd)
	}
	if err := tok.EndArray(); err != nil {
		t.Fatalf("EndArray() error = %v", err)
	}
}

func TestTokenizerSkipNested(t *testing.T) {
	const in = `{"a":[1,{"b":[true,null,"x"]}],"c":{}}`

	tok := NewTokenizer([]byte(in))
	if err := tok.Skip(); err != nil {
		t.Fatalf("Skip() error = %v", err)
	}

	k, err := tok.Peek()
	if err != nil {
		t.Fatalf("Peek() after Skip() error = %v", err)
	}
	if k != KindEnd {
		t.Fatalf("Peek() after Skip() = %v, want %v", k, KindEnd)
	}
	if got := tok.Offset(); got != int64(len(in)) {
		t.Fatalf("Offset() after Skip() = %d, want %d", got, len(in))
	}
}

func TestTokenizerReadRawSpansWholeValue(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`true`, `true`},
		{`"a\"b"`, `"a\"b"`},
		{`-1.5e3`, `-1.5e3`},
		{`{}`, `{}`},
		{`[1,2]`, `[1,2]`},
		{`{"a":[1,{"b":2}],"c":null}`, `{"a":[1,{"b":2}],"c":null}`},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.in), func(t *testing.T) {
			tok := NewTokenizer([]byte(tt.in))
			got, err := tok.ReadRaw()
			if err != nil {
				t.Fatalf("ReadRaw() error = %v, want nil", err)
			}
			if string(got) != tt.want {
				t.Fatalf("ReadRaw() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTokenizerOffsetTracksBytesConsumed(t *testing.T) {
	tok := NewTokenizer([]byte(`{"a":1}`))
	if got := tok.Offset(); got != 0 {
		t.Fatalf("Offset() at start = %d, want 0", got)
	}
	if err := tok.BeginObject(); err != nil {
		t.Fatalf("BeginObject() error = %v", err)
	}
	if got := tok.Offset(); got != 1 {
		t.Fatalf("Offset() after BeginObject() = %d, want 1", got)
	}
	if _, err := tok.ReadString(); err != nil { // the key also consumes ':'
		t.Fatalf("ReadString() key error = %v", err)
	}
	if got := tok.Offset(); got != 5 {
		t.Fatalf("Offset() after key = %d, want 5", got)
	}
	if _, err := tok.ReadNumber(); err != nil {
		t.Fatalf("ReadNumber() error = %v", err)
	}
	if got := tok.Offset(); got != 6 {
		t.Fatalf("Offset() after value = %d, want 6", got)
	}
	if err := tok.EndObject(); err != nil {
		t.Fatalf("EndObject() error = %v", err)
	}
	if got := tok.Offset(); got != 7 {
		t.Fatalf("Offset() after EndObject() = %d, want 7", got)
	}
}

func TestTokenizerErrorsMatchValid(t *testing.T) {
	for _, tt := range invalidDocuments {
		t.Run(strconv.Quote(tt.in), func(t *testing.T) {
			tok := NewTokenizer([]byte(tt.in))
			err := drive(tok)
			if err == nil {
				t.Fatalf("drive(%q) = nil, want error %q at %d", tt.in, tt.msg, tt.offset)
			}

			pe, ok := err.(Error)
			if !ok {
				t.Fatalf("drive(%q) error type = %T, want Error", tt.in, err)
			}
			if pe.Offset != tt.offset {
				t.Errorf("error position = %d, want %d", pe.Offset, tt.offset)
			}
			if !strings.Contains(pe.msg, tt.msg) {
				t.Errorf("message = %q, want it to contain %q", pe.msg, tt.msg)
			}

			// The same position and message as validate reports.
			ve, failed := validate([]byte(tt.in))
			if !failed {
				t.Fatalf("validate(%q) succeeded, want failure", tt.in)
			}
			if pe.Offset != ve.Offset || pe.msg != ve.msg {
				t.Errorf("tokenizer error = %d: %q, validate = %d: %q", pe.Offset, pe.msg, ve.Offset, ve.msg)
			}
		})
	}
}

func TestTokenizerAgreesWithValid(t *testing.T) {
	for _, in := range validDocuments {
		t.Run("valid/"+strconv.Quote(in), func(t *testing.T) {
			tok := NewTokenizer([]byte(in))
			if err := drive(tok); err != nil {
				t.Fatalf("drive(%q) = %v, want nil", in, err)
			}
			if k, err := tok.Peek(); err != nil || k != KindEnd {
				t.Fatalf("Peek() at end of %q = %v, %v, want %v, nil", in, k, err, KindEnd)
			}
		})
	}
}

func TestTokenizerKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{KindNull, "null"},
		{KindBool, "boolean"},
		{KindString, "string"},
		{KindNumber, "number"},
		{KindObject, "object"},
		{KindArray, "array"},
		{KindEnd, "end of container"},
		{Kind(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestTokenizerSkipAndReadRawRejectKeyPosition(t *testing.T) {
	tok := NewTokenizer([]byte(`{"a":1}`))
	if err := tok.BeginObject(); err != nil {
		t.Fatalf("BeginObject() error = %v", err)
	}
	// Positioned at the key, not a value.
	if err := tok.Skip(); err == nil {
		t.Fatal("Skip() at key position = nil, want a misuse error")
	}

	tok = NewTokenizer([]byte(`{"a":1}`))
	if err := tok.BeginObject(); err != nil {
		t.Fatalf("BeginObject() error = %v", err)
	}
	if _, err := tok.ReadRaw(); err == nil {
		t.Fatal("ReadRaw() at key position = nil, want a misuse error")
	}
}

func TestTokenizerErrIsSticky(t *testing.T) {
	tok := NewTokenizer([]byte(`{"a":`))
	if err := drive(tok); err == nil {
		t.Fatal("drive() error = nil, want end-of-input error")
	}
	if tok.Err() == nil {
		t.Fatal("Err() = nil, want the recorded error")
	}
	// A later call must not clear the failure.
	if _, err := tok.Peek(); err == nil {
		t.Fatal("Peek() after failure = nil, want the sticky error")
	}
	if err := tok.Err(); err == nil {
		t.Fatal("second Err() = nil, want the sticky error")
	}
}

func TestTokenizerTypedReadMismatches(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		call func(*Tokenizer) error
		want string
	}{
		{"ReadNull", `1`, func(tk *Tokenizer) error { return tk.ReadNull() }, "expected null, found number"},
		{"ReadBool", `1`, func(tk *Tokenizer) error { _, err := tk.ReadBool(); return err }, "expected boolean, found number"},
		{"ReadString", `1`, func(tk *Tokenizer) error { _, err := tk.ReadString(); return err }, "expected string, found number"},
		{"ReadNumber", `"a"`, func(tk *Tokenizer) error { _, err := tk.ReadNumber(); return err }, "expected number, found string"},
		{"BeginObject", `1`, func(tk *Tokenizer) error { return tk.BeginObject() }, "expected object, found number"},
		{"BeginArray", `1`, func(tk *Tokenizer) error { return tk.BeginArray() }, "expected array, found number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call(NewTokenizer([]byte(tt.doc)))
			if err == nil {
				t.Fatalf("%s: want an error", tt.name)
			}
			if err.Error() != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, err.Error(), tt.want)
			}
		})
	}
}

func TestTokenizerPeekErrorsOnEmptyInput(t *testing.T) {
	tests := []struct {
		name string
		call func(*Tokenizer) error
	}{
		{"ReadNull", func(tk *Tokenizer) error { return tk.ReadNull() }},
		{"ReadBool", func(tk *Tokenizer) error { _, err := tk.ReadBool(); return err }},
		{"ReadString", func(tk *Tokenizer) error { _, err := tk.ReadString(); return err }},
		{"ReadNumber", func(tk *Tokenizer) error { _, err := tk.ReadNumber(); return err }},
		{"ReadRaw", func(tk *Tokenizer) error { _, err := tk.ReadRaw(); return err }},
		{"BeginObject", func(tk *Tokenizer) error { return tk.BeginObject() }},
		{"BeginArray", func(tk *Tokenizer) error { return tk.BeginArray() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(NewTokenizer(nil)); err == nil {
				t.Errorf("%s on empty input: want an error", tt.name)
			}
		})
	}
}

func TestTokenizerEndErrors(t *testing.T) {
	// No container open: misuse naming the expected end (kindNoun both kinds).
	if err := NewTokenizer([]byte(`1`)).EndObject(); err == nil {
		t.Error("EndObject with no open object: want an error")
	}
	if err := NewTokenizer([]byte(`1`)).EndArray(); err == nil {
		t.Error("EndArray with no open array: want an error")
	}

	// A frame of the other kind: end reports the mismatch (kindNoun array).
	tok := NewTokenizer([]byte(`[[`))
	if err := tok.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if err := tok.EndArray(); err == nil {
		t.Error("EndArray closing an array that is still open: want an error")
	}

	// A matching frame whose peek fails: the tokenizer is truncated.
	tok = NewTokenizer([]byte(`[`))
	if err := tok.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if err := tok.EndArray(); err == nil {
		t.Error("EndArray on a truncated array: want an error")
	}

	// A pre-existing failure short-circuits end before it peeks.
	tok = NewTokenizer([]byte(`{"a":}`))
	if err := tok.BeginObject(); err != nil {
		t.Fatalf("BeginObject: %v", err)
	}
	if _, err := tok.ReadString(); err != nil {
		t.Fatalf("ReadString(key): %v", err)
	}
	if _, err := tok.Peek(); err == nil {
		t.Fatal("Peek at '}': want an error")
	}
	if err := tok.EndObject(); err == nil {
		t.Error("EndObject after a failure: want the sticky error")
	}
}

func TestTokenizerReadRawAndSkipAtEnd(t *testing.T) {
	tok := NewTokenizer([]byte(`[]`))
	if err := tok.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if _, err := tok.ReadRaw(); err == nil {
		t.Error("ReadRaw at ']': want a misuse error")
	}

	tok = NewTokenizer([]byte(`[]`))
	if err := tok.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if err := tok.Skip(); err == nil {
		t.Error("Skip at ']': want a misuse error")
	}
}

func TestTokenizerDeepFrames(t *testing.T) {
	const depth = nestingInline + 33 // deep enough to make push grow overflow twice
	doc := strings.Repeat("[", depth) + "1" + strings.Repeat("]", depth)

	tok := NewTokenizer([]byte(doc))
	for i := 0; i < depth; i++ {
		if err := tok.BeginArray(); err != nil {
			t.Fatalf("BeginArray %d: %v", i, err)
		}
	}
	if n, err := tok.ReadNumber(); err != nil {
		t.Fatalf("ReadNumber: %v", err)
	} else if string(n) != "1" {
		t.Fatalf("ReadNumber = %q, want 1", n)
	}
	for i := 0; i < depth; i++ {
		if err := tok.EndArray(); err != nil {
			t.Fatalf("EndArray %d: %v", i, err)
		}
	}
	if k, err := tok.Peek(); err != nil || k != KindEnd {
		t.Errorf("final Peek = %v, %v, want KindEnd, nil", k, err)
	}
}

func TestTokenizerMaxNestingDepth(t *testing.T) {
	// Nesting one level past the limit reports "exceeded max depth" at the
	// 1-based position of the opening byte that exceeds the limit, for both
	// container kinds.
	tests := []struct {
		name       string
		doc        string
		wantMsg    string
		wantOffset int64
	}{
		{"arrays", nestedArrays(depthLimit + 1), "invalid character '[' exceeded max depth", depthLimit + 1},
		{"objects", nestedObjects(depthLimit + 1), "invalid character '{' exceeded max depth", int64(depthLimit*len(`{"a":`) + 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := drive(NewTokenizer([]byte(tt.doc)))
			if err == nil {
				t.Fatalf("drive(%s) = nil, want an error", tt.name)
			}
			pe, ok := err.(Error)
			if !ok {
				t.Fatalf("drive(%s) error type = %T, want Error", tt.name, err)
			}
			if pe.msg != tt.wantMsg {
				t.Errorf("message = %q, want %q", pe.msg, tt.wantMsg)
			}
			if pe.Offset != tt.wantOffset {
				t.Errorf("offset = %d, want %d", pe.Offset, tt.wantOffset)
			}
		})
	}

	// Exactly at the limit the whole document is consumed without error.
	if err := drive(NewTokenizer([]byte(nestedArrays(depthLimit)))); err != nil {
		t.Fatalf("drive(at limit) = %v, want nil", err)
	}
}
