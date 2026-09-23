package storygraph

import (
	"encoding/json"
	"fmt"
	"time"
)

// flexTime wraps a value decoded from a YAML timestamp scalar (gopkg.in/
// yaml.v3 resolves an ISO-ish date or datetime literal to time.Time, the same
// way PyYAML's safe_load resolves it to a date or datetime object). It
// marshals to JSON the way Python's json.dumps(..., default=str) would stringify
// that object: "2006-01-02" for a bare date, "2006-01-02 15:04:05" for a
// datetime with a time-of-day component (Python's str(datetime) uses a space,
// not "T").
type flexTime struct{ t time.Time }

func (f flexTime) String() string {
	if f.t.Hour() == 0 && f.t.Minute() == 0 && f.t.Second() == 0 && f.t.Nanosecond() == 0 {
		return f.t.Format("2006-01-02")
	}
	return f.t.Format("2006-01-02 15:04:05")
}

func (f flexTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.String())
}

// convertTimes walks a value decoded by yaml.v3 (maps, slices, scalars) and
// replaces every time.Time with a flexTime so it marshals to JSON the way
// Python's str(date)/str(datetime) would, instead of encoding/json's default
// RFC3339 form.
func convertTimes(v any) any {
	switch val := v.(type) {
	case time.Time:
		return flexTime{val}
	case map[string]any:
		for k, sub := range val {
			val[k] = convertTimes(sub)
		}
		return val
	case []any:
		for i, sub := range val {
			val[i] = convertTimes(sub)
		}
		return val
	default:
		return v
	}
}

// asString renders a decoded YAML value the way Python's str() would for the
// values StoryGrapher actually compares as strings (dates, IDs). It is not a
// general Python str() port.
func asString(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case fmt.Stringer:
		return val.String()
	case bool:
		if val {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(val)
	}
}
