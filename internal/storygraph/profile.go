package storygraph

import (
	"io/fs"
	"path"
	"sort"

	"github.com/sneat-co/storygrapher"
	"gopkg.in/yaml.v3"
)

// templateDefinitions loads every embedded templates/story/<collection>/
// .collection/definition.yaml (design review S11 / Part 2 issue 5: warn when
// a story's own collection definitions weaken the starter template's
// declared foreign keys).
func templateDefinitions() (map[string]Definition, error) {
	return templateDefinitionsFS(storygrapher.TemplateFS)
}

// templateDefinitionsFunc is templateDefinitions, indirected through a
// package variable. Against the real, compiled-in templates/story embed.FS,
// templateDefinitions can never actually return an error (the tree is fixed
// at build time and checked into the repo as valid YAML), which would leave
// profileDriftDiagnostics' error-propagation branch untestable dead code.
// Swapping this var in a test exercises that branch without pretending the
// real embed could ever misbehave.
var templateDefinitionsFunc = templateDefinitions

// templateDefinitionsFS is templateDefinitions' pure core, taking fsys as a
// parameter instead of reading the package-level embed.FS directly, so its
// error branches (a missing templates/story directory, a non-schema entry,
// an unparseable definition.yaml) are exercised in tests against a small
// synthetic fs.FS instead of being structurally unreachable dead code
// against the real, compiled-in, always-valid embed.
func templateDefinitionsFS(fsys fs.FS) (map[string]Definition, error) {
	out := map[string]Definition{}
	entries, err := fs.ReadDir(fsys, "templates/story")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		defPath := path.Join("templates/story", name, ".collection", "definition.yaml")
		raw, err := fs.ReadFile(fsys, defPath)
		if err != nil {
			continue // this template collection has no schema (e.g. none currently, but be tolerant)
		}
		var def Definition
		if err := yaml.Unmarshal(raw, &def); err != nil {
			return nil, err
		}
		out[name] = def
	}
	return out, nil
}

// profileDriftDiagnostics compares each of the project's collections against
// the embedded template collection of the same name and reports where the
// story's own definition dropped a declared column entirely
// (profile_column_removed), or kept the column but weakened or dropped its
// declared foreign_key (profile_column_weakened). All are warnings: they
// never change validate's exit code.
//
// A fully-removed column (profile_column_removed) never also gets a
// profile_column_weakened for the same field: losing the whole column
// already implies losing whatever foreign_key it carried, so reporting both
// would just be the same drift twice under two codes (review finding minor
// #4's profile-drift noise). profile_column_weakened is reserved for the
// narrower case — the column is still declared, but its foreign_key is not
// what the template declares.
func profileDriftDiagnostics(g *Graph) ([]*Diagnostic, error) {
	templates, err := templateDefinitionsFunc()
	if err != nil {
		return nil, err
	}
	var issues []*Diagnostic
	collections := sortedKeys(g.Definitions)
	for _, collection := range collections {
		// Round-2 review finding #5: a collection with no definition.yaml
		// at all (g.Definitions[collection] is the zero Definition, empty
		// Columns) never "removed" any template column — it simply has no
		// custom definition to compare, the same legacy/no-definition case
		// Part 2 issue 8 already exempts from FK/required-field checking
		// elsewhere. Without this guard every template column false-
		// positived as profile_column_removed for such a collection.
		if !g.HasDefinition[collection] {
			continue
		}
		template, ok := templates[collection]
		if !ok {
			continue
		}
		storyColumns := g.Definitions[collection].Columns
		columnNames := sortedKeys(template.Columns)
		for _, field := range columnNames {
			templateColumn := template.Columns[field]
			storyColumn, present := storyColumns[field]
			switch {
			case !present:
				issues = append(issues, profileWarning("profile_column_removed", collection, field,
					collection+"."+field+" is declared in the starter template but missing from this story's definition"))
			case templateColumn.ForeignKey != "" && storyColumn.ForeignKey != templateColumn.ForeignKey:
				issues = append(issues, profileWarning("profile_column_weakened", collection, field,
					collection+"."+field+" is still declared but dropped the template's foreign_key: "+templateColumn.ForeignKey))
			}
		}
	}
	return issues, nil
}

func profileWarning(code, collection, field, message string) *Diagnostic {
	d := newDiagnostic(code, "warning", "", "", "", message)
	d.set("collection", collection)
	d.set("field", field)
	return d
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
