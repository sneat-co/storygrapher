package storygraph

import (
	"bytes"
	"encoding/json"
	"unicode/utf8"
)

// MarshalCompact renders v as compact JSON (no extra whitespace, matching
// Python's json.dumps(..., separators=(",", ":"))), with HTML-unsafe
// characters ('<','>','&') left unescaped like Python's ensure_ascii=False.
// Unlike json.Marshal's default, it never appends a trailing newline.
func MarshalCompact(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// MarshalPretty renders v as 2-space-indented JSON, matching Python's
// json.dumps(..., indent=2, ensure_ascii=False). No trailing newline; the
// CLI layer adds one to match Python's print().
func MarshalPretty(v any) ([]byte, error) {
	compact, err := MarshalCompact(v)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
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
