package storygraph

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"unicode/utf8"
)

// MarshalCompact renders v as compact JSON (no extra whitespace, matching
// Python's json.dumps(..., separators=(",", ":"))), with HTML-unsafe
// characters ('<','>','&') left unescaped like Python's ensure_ascii=False.
// It does not append a trailing newline.
func MarshalCompact(v any) ([]byte, error) {
	return json.Marshal(v, jsonv1.DefaultOptionsV1(), jsontext.EscapeForHTML(false))
}

// MarshalPretty renders v as 2-space-indented JSON, matching Python's
// json.dumps(..., indent=2, ensure_ascii=False). No trailing newline; the
// CLI layer adds one to match Python's print(). It marshals with indentation
// directly, in one fallible step.
func MarshalPretty(v any) ([]byte, error) {
	return json.Marshal(v, jsonv1.DefaultOptionsV1(), jsontext.EscapeForHTML(false), jsontext.WithIndent("  "))
}

// charLen counts Unicode code points in v's compact JSON encoding, matching
// Python's len(str) semantics (len() on a Python str counts code points, not
// UTF-8 bytes) applied to json.dumps(..., separators=(",", ":")).
func charLen(v any) (int, error) {
	b, err := MarshalCompact(v)
	if err != nil {
		return 0, err
	}
	return utf8.RuneCountInString(string(b)), nil
}
