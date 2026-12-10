// Package scanner is the internal syntax engine of qi-json2: the single-pass
// Valid validator and the Tokenizer the decode layer consumes. Neither builds Go
// values, imports encoding/json, nor uses reflection, so the package is a
// dependency-free, reflection-free foundation for the compile-time-enforced
// codec.
//
// Valid reports whether a byte slice is a syntactically valid JSON text. It
// walks the input once with an index, scans strings, numbers, whitespace and
// literals in bulk, and keeps an explicit stack of open containers, so it does
// not allocate for documents that nest no deeper than nestingInline levels. It
// checks JSON syntax only: invalid UTF-8 and unpaired surrogates still count as
// valid. Nesting deeper than 10000 container levels is rejected as "exceeded max
// depth", matching encoding/json.
//
//	ok := scanner.Valid([]byte(`{"name":"qi-json2","port":8080}`))
//
// A Tokenizer turns a document into a stream of typed tokens without building
// values. It is pull-based: Peek reports the kind of the next value token
// without consuming it, and the Read*/Begin*/End* methods consume it. Whitespace,
// commas and the ':' after an object key are consumed automatically. Inside an
// object the stream is key, value, key, value, ...; inside an array it is
// value, value, ...; Peek reports KindEnd at the closing brace or bracket. At the
// top level it reports KindEnd once the single top-level value and its trailing
// whitespace are consumed.
//
// Byte slices returned by ReadString, ReadNumber and ReadRaw alias the input and
// must not be modified. Valid is safe for concurrent use; a Tokenizer carries
// state and must not be copied or used concurrently.
//
// This package is internal and not importable by external code; its surface is
// re-exported by the root json facade.
package scanner
