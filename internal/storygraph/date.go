package storygraph

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
	"time"
)

// flexTime wraps a value decoded from a YAML timestamp scalar (gopkg.in/
// yaml.v3 resolves an ISO-ish date or datetime literal to time.Time). It
// marshals to JSON the way Python's json.dumps(..., default=str) would
// stringify PyYAML's decoded value: "2006-01-02" for a bare date,
// "2006-01-02 15:04:05" for a datetime with a time-of-day component
// (Python's str(datetime) uses a space, not "T").
//
// Known deviation: PyYAML's safe_load resolves a bare-date scalar
// ("2018-04-01") to a datetime.date and a datetime scalar
// ("2018-04-01 00:00:00") to a datetime.datetime, so str() renders them
// differently ("2018-04-01" vs "2018-04-01 00:00:00") even though they name
// the same instant. yaml.v3 has no equivalent split — both resolve to the
// same time.Time — so this type cannot recover which the source scalar was
// and instead infers it from whether the decoded value's time-of-day is
// exactly zero. A record whose datetime genuinely lands on exact midnight
// ("2018-04-01 00:00:00", vanishingly rare for the world_at/acquired_at
// dates this codebase actually stringifies) would render as the shorter
// date-only form here, unlike Python. No real StoryGrapher project data has
// been observed to hit this; if one does, fixing it needs the raw YAML
// scalar text (via a yaml.Node, not the already-decoded time.Time
// convertTimes walks), not a heuristic over the parsed value.
type flexTime struct{ t time.Time }

func (f flexTime) String() string {
	if f.t.Hour() == 0 && f.t.Minute() == 0 && f.t.Second() == 0 && f.t.Nanosecond() == 0 {
		return f.t.Format("2006-01-02")
	}
	return f.t.Format("2006-01-02 15:04:05")
}

func (f flexTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.String(), jsonv1.DefaultOptionsV1())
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
