package storygraph

// values ports storygrapher/cli.py's _values(): normalizes a possibly-scalar,
// possibly-list, possibly-nil/empty field into a list of values.
func values(v any) []any {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok && s == "" {
		return nil
	}
	if list, ok := v.([]any); ok {
		return list
	}
	return []any{v}
}

// stringValues is values() plus a string() conversion of each element, for
// the common case of ID lists.
func stringValues(v any) []string {
	raw := values(v)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, asString(item))
	}
	return out
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func stringSet(list []string) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, item := range list {
		set[item] = true
	}
	return set
}
