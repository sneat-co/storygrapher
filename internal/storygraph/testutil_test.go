package storygraph

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// samplePath is examples/ashes relative to this package's test binary
// working directory (go test runs with cwd = package directory).
const samplePath = "../../examples/ashes"
const templatePath = "../../templates/story"

func loadSample(t *testing.T) *Graph {
	t.Helper()
	g, err := Load(samplePath)
	if err != nil {
		t.Fatalf("Load(%s): %v", samplePath, err)
	}
	return g
}

// copyDir recursively copies src into dst, like Python's shutil.copytree,
// for tests that mutate a project's files (the loader reads from disk).
func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
	if err != nil {
		t.Fatalf("copyDir(%s, %s): %v", src, dst, err)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	_, err = io.Copy(out, in)
	return err
}

// addEvent ports the Python test suite's add_event() helper: it mutates the
// in-memory graph directly (like Python's plain-dict mutation), keeping
// Graph.Order in sync so the new event participates in load-order-sensitive
// validate() rules the same way a genuinely loaded record would.
func addEvent(g *Graph, id string, fields map[string]any) {
	record := Record{
		"id": id, "title": id, "status": "canonical", "source": "author trial", "physical": false,
	}
	for k, v := range fields {
		record[k] = v
	}
	setRecord(g, "events", id, record)
}

// setRecord inserts or replaces one record in a collection, keeping
// Graph.Order in sync (append only if new).
func setRecord(g *Graph, collection, id string, record Record) {
	if g.Collections[collection] == nil {
		g.Collections[collection] = map[string]Record{}
	}
	if _, exists := g.Collections[collection][id]; !exists {
		g.Order[collection] = append(g.Order[collection], id)
	}
	record["id"] = id
	g.Collections[collection][id] = record
}

// replaceCollection replaces a whole collection's records (Python tests that
// do `self.graph["plotlines"] = {...}` wholesale), resetting Order to the
// given records' ids in sorted order for determinism.
func replaceCollection(g *Graph, collection string, records map[string]Record) {
	g.Collections[collection] = records
	ids := make([]string, 0, len(records))
	for id := range records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	g.Order[collection] = ids
}

// removeDefinitions deletes every .collection/definition.yaml under project,
// like the Python test suite's `for definition in
// project.glob("data/*/.collection/definition.yaml"): definition.unlink()`
// (generalized to any collection root, not just data/*).
func removeDefinitions(t *testing.T, project string) {
	t.Helper()
	err := filepath.Walk(project, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Base(path) == "definition.yaml" && filepath.Base(filepath.Dir(path)) == ".collection" {
			return os.Remove(path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func readDirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func moveFile(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.Rename(src, dst); err != nil {
		t.Fatal(err)
	}
}

func removeEmptyDir(t *testing.T, dir string) {
	t.Helper()
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
}

// replaceOnce replaces the first occurrence of old with new in s (like
// Python's str.replace(old, new, 1) used by the ported flat-records test).
func replaceOnce(s, old, new string) string {
	idx := indexOfStr(s, old)
	if idx < 0 {
		return s
	}
	return s[:idx] + new + s[idx+len(old):]
}

func indexOfStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func codes(issues []*Diagnostic) map[string]bool {
	out := map[string]bool{}
	for _, i := range issues {
		out[i.Code] = true
	}
	return out
}

func ids(records []Record) map[string]bool {
	out := map[string]bool{}
	for _, r := range records {
		out[recordString(r, "id")] = true
	}
	return out
}

// containsCandidateID reports whether candidates (rendered by rankCandidates
// as "id" or "id (name)" — review finding minor #6) includes id, regardless
// of whether that entry also carries a display name.
func containsCandidateID(candidates []string, id string) bool {
	for _, c := range candidates {
		if c == id || strings.HasPrefix(c, id+" (") {
			return true
		}
	}
	return false
}
