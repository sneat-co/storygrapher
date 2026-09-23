package storygraph

import (
	"bytes"
)

// Diagnostic is an ordered key/value list. validate()'s Python original
// builds each issue as a dict, then conditionally appends more keys
// (issue.update(...), then later issue["resolution"]=...,
// issue["diagnostic_id"]=..., issue["suppressed"]=True) depending on the
// diagnostic code and whether a saved resolution matched. The resulting key
// order varies by code, so — unlike every other response shape in this
// package, which uses an ordered struct — Diagnostic preserves Python's
// insertion order explicitly instead of fixing one struct layout.
type Diagnostic struct {
	pairs []diagnosticPair
	Code  string
}

type diagnosticPair struct {
	Key   string
	Value any
}

// newDiagnostic ports storygrapher/cli.py's diagnostic(): the six keys every
// issue carries, always in this order.
func newDiagnostic(code, severity, entity, event, conflict, message string) *Diagnostic {
	d := &Diagnostic{Code: code}
	d.set("code", code)
	d.set("severity", severity)
	d.set("entity", entity)
	d.set("proposed_event", event)
	d.set("conflicts_with", conflict)
	d.set("message", message)
	return d
}

func (d *Diagnostic) set(key string, value any) *Diagnostic {
	for i := range d.pairs {
		if d.pairs[i].Key == key {
			d.pairs[i].Value = value
			return d
		}
	}
	d.pairs = append(d.pairs, diagnosticPair{key, value})
	return d
}

func (d *Diagnostic) get(key string) (any, bool) {
	for _, p := range d.pairs {
		if p.Key == key {
			return p.Value, true
		}
	}
	return nil, false
}

func (d *Diagnostic) getString(key string) string {
	v, _ := d.get(key)
	return asString(v)
}

func (d *Diagnostic) has(key string) bool {
	_, ok := d.get(key)
	return ok
}

func (d *Diagnostic) severity() string { return d.getString("severity") }

func (d *Diagnostic) MarshalJSON() ([]byte, error) {
	// Review finding SERIOUS #6: json.Marshal (the package-level function)
	// always HTML-escapes '&', '<' and '>' inside strings; this package's
	// own encoding otherwise matches Python's ensure_ascii=False /
	// unescaped output everywhere else (see jsonutil.go's MarshalCompact),
	// so a diagnostic message or entity id containing "&" used to come out
	// as "&" here even though the rest of a response wouldn't. Use the
	// same SetEscapeHTML(false) encoder as MarshalCompact for both keys and
	// values.
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, p := range d.pairs {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(marshalKeyCompact(p.Key))
		buf.WriteByte(':')
		val, err := MarshalCompact(p.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(val)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// marshalKeyCompact renders a diagnostic pair's key as compact JSON. Unlike
// MarshalCompact(any), this can never fail: p.Key is always a Go string
// (every diagnosticPair is built from a string literal — see set()), and
// encoding/json can always encode a string; the failure modes that make
// MarshalCompact's error return meaningful (channels, funcs, cyclic
// references, NaN/Inf floats) do not apply to plain strings. So there is no
// error branch here worth carrying (and leaving untested).
func marshalKeyCompact(key string) []byte {
	b, _ := MarshalCompact(key)
	return b
}
