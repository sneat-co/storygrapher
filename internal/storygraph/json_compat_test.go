package storygraph

import (
	"bytes"
	jsonv1 "encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
	"unicode/utf8"
)

type pointerJSON struct{ Visible string }

func (*pointerJSON) MarshalJSON() ([]byte, error) { return []byte(`{"custom":"<>&\u2028"}`), nil }

func legacyJSON(v any, pretty bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := jsonv1.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if pretty {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func TestJSONHelpersLegacyCompatibility(t *testing.T) {
	var nilCustom *pointerJSON
	for name, value := range map[string]any{
		"nil slice": []string(nil), "nil map": map[string]any(nil), "nil custom": nilCustom,
		"omitted zero": struct {
			Bool   bool     `json:"bool,omitempty"`
			Number int      `json:"number,omitempty"`
			Slice  []string `json:"slice"`
		}{},
		"special text": "<>&\u2028\u2029雪\xff\n", "bytes": []byte{0, 255},
		"numbers":        []any{jsonv1.Number("9007199254740993"), time.Duration(math.MaxInt64), 0.125, math.Copysign(0, -1)},
		"nested and raw": map[string]any{"z": []any{[]string(nil), map[string]any(nil)}, "a": jsonv1.RawMessage(`{"z":"<>&\u2028","a":null}`)},
		"custom pointer": &pointerJSON{}, "unaddressable custom value": map[string]any{"value": pointerJSON{Visible: "legacy field"}},
		"NaN error": math.NaN(), "unsupported error": func() {}, "invalid raw error": jsonv1.RawMessage(`{`),
	} {
		t.Run(name, func(t *testing.T) {
			for _, pretty := range []bool{false, true} {
				want, wantErr := legacyJSON(value, pretty)
				var got []byte
				var err error
				if pretty {
					got, err = MarshalPretty(value)
				} else {
					got, err = MarshalCompact(value)
				}
				if !bytes.Equal(got, want) || (err == nil) != (wantErr == nil) {
					t.Fatalf("JSON changed: got %q/%v, want %q/%v", got, err, want, wantErr)
				}
				if err != nil && (reflect.TypeOf(err) != reflect.TypeOf(wantErr) || err.Error() != wantErr.Error()) {
					t.Fatalf("error changed: got %T %v, want %T %v", err, err, wantErr, wantErr)
				}
			}
			want, err := legacyJSON(value, false)
			n, gotErr := charLen(value)
			if err == nil && (gotErr != nil || n != utf8.RuneCount(want)) {
				t.Fatalf("character length changed: got %d/%v, want %d", n, gotErr, utf8.RuneCount(want))
			}
			if err != nil && (gotErr == nil || n != 0) {
				t.Fatalf("character length failure changed: %d/%v", n, gotErr)
			}
		})
	}
}

func TestCharacterBudgetLegacyBoundary(t *testing.T) {
	g := buildEvictionFixture(t)
	for _, r := range g.Collections["entities"] {
		r["nil_values"] = []any(nil)
		r["special"] = "<>&\u2028\u2029雪"
	}
	large := 1000000
	full, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 1000, &large)
	if err != nil {
		t.Fatal(err)
	}
	boundary := 0
	full.Query.CharBudget = &boundary
	for i := 0; i < 10; i++ {
		b, err := legacyJSON(full, false)
		if err != nil {
			t.Fatal(err)
		}
		n := utf8.RuneCount(b)
		if n == boundary {
			break
		}
		boundary = n
	}
	got, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 1000, &boundary)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := legacyJSON(full, false)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := MarshalCompact(got)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCount(wantBytes) != boundary || !bytes.Equal(gotBytes, wantBytes) {
		t.Fatalf("exact character boundary changed: got %s, want %s", gotBytes, wantBytes)
	}
	below := boundary - 1
	limited, err := BoundedContext(g, []string{"a", "b", "c", "d"}, nil, nil, 1000, &below)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(limited.Records, full.Records) {
		t.Fatal("one character below the legacy boundary must evict content or a record")
	}
	encoded, err := legacyJSON(limited, false)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCount(encoded) > below {
		t.Fatal("limited response exceeds the legacy character budget")
	}
}

func TestDateJSONLegacyCompatibility(t *testing.T) {
	for _, tt := range []struct {
		input time.Time
		want  string
	}{
		{time.Time{}, "0001-01-01"},
		{time.Date(2018, 4, 1, 0, 0, 0, 0, time.UTC), "2018-04-01"},
		{time.Date(2018, 4, 1, 15, 4, 5, 123, time.FixedZone("local", 5400)), "2018-04-01 15:04:05"},
	} {
		value := flexTime{tt.input}
		want, err := jsonv1.Marshal(tt.want)
		if err != nil {
			t.Fatal(err)
		}
		got, err := value.MarshalJSON()
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("date representation changed: got %s/%v, want %s", got, err, want)
		}
		converted := convertTimes(map[string]any{"date": tt.input, "list": []any{tt.input}})
		wantNested, err := legacyJSON(map[string]any{"date": tt.want, "list": []any{tt.want}}, false)
		if err != nil {
			t.Fatal(err)
		}
		gotNested, err := MarshalCompact(converted)
		if err != nil || !bytes.Equal(gotNested, wantNested) {
			t.Fatalf("nested date representation changed: got %s/%v, want %s", gotNested, err, wantNested)
		}
	}
}
