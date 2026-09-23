package storygraph

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Record is a loaded story item: front-matter/YAML fields plus "id" and,
// for markdown records, "content". Keys are intentionally unordered (a Go
// map) — see internal/storygraph/README note in load.go on JSON key order.
type Record map[string]any

// generatedBlockPattern matches a `storygrapher:references` generated block,
// including a leading and trailing run of blank lines, so removing it never
// leaves a double blank line behind. Part 2 issue 1 (design review M4): these
// blocks must never survive into loaded content.
var generatedBlockPattern = regexp.MustCompile(`(?s)\n*<!-- storygrapher:references:start -->.*?<!-- storygrapher:references:end -->\n*`)

// stripGeneratedBlocks removes every storygrapher:references generated block
// from markdown content. It reports whether anything was removed so callers
// can surface that in diagnostics if ever needed.
func stripGeneratedBlocks(content string) (string, bool) {
	if !strings.Contains(content, "<!-- storygrapher:references:start -->") {
		return content, false
	}
	stripped := generatedBlockPattern.ReplaceAllString(content, "\n\n")
	return strings.TrimSpace(stripped), true
}

// readRecord parses one record file (YAML or Markdown-with-front-matter),
// porting storygrapher/cli.py's read_record. The id is intentionally left
// for the caller (load() derives it from the filename via the collection's
// name template, not from the file's own stem). path is fs.FS-relative.
func readRecord(fsys fs.FS, path string) (Record, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	text := string(raw)
	var data map[string]any
	if strings.HasSuffix(path, ".md") {
		if !strings.HasPrefix(text, "---\n") {
			return nil, fmt.Errorf("%s: markdown record requires YAML front matter", path)
		}
		parts := strings.SplitN(text, "---", 3)
		if len(parts) < 3 {
			return nil, fmt.Errorf("%s: markdown record requires YAML front matter", path)
		}
		header, body := parts[1], parts[2]
		if err := yaml.Unmarshal([]byte(header), &data); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if data == nil {
			data = map[string]any{}
		}
		content, _ := stripGeneratedBlocks(strings.TrimSpace(body))
		data["content"] = content
	} else {
		if err := yaml.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if data == nil {
			data = map[string]any{}
		}
	}
	converted := convertTimes(map[string]any(data)).(map[string]any)
	return Record(converted), nil
}
