---
format: https://specscore.org/decision-specification
status: In Review
---
# Decision: Go port keeps its own loader instead of github.com/ingitdb/ingitdb-go

**Status:** In Review
**Date:** 2026-09-23
**Owner:** ai
**Tags:** go-port, loader
**Source Idea:** —
**Supersedes:** —
**Superseded By:** —

## Context

The Go port of `storygrapher/cli.py` needed a loader for inGitDB-shaped
story projects (a `.ingitdb/root-collections.yaml` naming each collection's
directory, `.collection/definition.yaml` schemas, and `{key}`-templated
record files). `github.com/ingitdb/ingitdb-go` already exists and reads the
same on-disk convention, so reusing it instead of porting Python's loader
was evaluated.

An earlier version of this port's `graph.go` doc comment claimed
`ingitdb-go` (as of the v0.7.0 module cached at the time) had no primitive
matching "walk root-collections.yaml, apply a collection's name template,
return maps of records" — the round-1 PR #10 review (not
docs/reviews/design-review-2026-09-23.md, a separate, earlier Python-era
design document that does not discuss ingitdb-go's Go API at all —
round-2 review finding #7 caught the misattribution) established that
claim was factually wrong: `ingitdb-go` v0.7.0 does expose
`validator.ReadDefinition`, `materializer.NewFileRecordsReader().ReadRecords()`,
and record-content parsing down to the field level in
`ingitdb/parse.go:79`'s `ParseRecordContentForCollection` (verified
directly against the `ingitdb/v0.7.0` git tag, since the cached Go module
proxy copy's package layout does not match the tagged source tree) — a
pairing that could plausibly have been assembled into most of what this
loader does.

## Decision

Keep the Go port's own loader (`internal/storygraph.Load`/`loadFS` in
graph.go, record.go), ported directly from `storygrapher/cli.py`'s `load()`,
rather than depending on `github.com/ingitdb/ingitdb-go`.

## Rationale

The real reason to not reuse `ingitdb-go` is narrower and more concrete than
the original (incorrect) "no matching primitive" claim: `ingitdb-go`'s own
markdown record parser (`ingitdb/parse.go`) drops any front-matter key that
is not declared in the collection's `columns:` schema. Real story data in
the wild carries undeclared fields — for example `trakhimenok/famines-castle`
entities carry an undeclared `aliases` field used by name/alias resolution
(`context`, `knowledge`, `refs` candidate ranking) — and `ingitdb-go` reading
that same file would silently discard `aliases` before storygrapher ever
saw it. A loader storygrapher depends on for its own schema-agnostic,
"read whatever front matter is there" behaviour cannot itself be schema-
lossy.

Additionally, storygrapher's own record model is intentionally more
permissive than a single strict schema: it needs every declared front-matter
key verbatim, in Python-dict-insertion order for diagnostics, without
`ingitdb-go`'s validation/materialization layers imposing their own
opinions about what a "valid" record contains at load time (storygrapher's
own `validate()` command is where schema opinions belong — surfaced as
diagnostics the caller can see and reason about, not files silently
mangled on the way in).

## Declined Alternatives

### Wrap ingitdb-go's validator.ReadDefinition + materializer.FileRecordsReader

Would have removed ~90 lines of hand-ported glob/regex matching in exchange
for a dependency whose markdown parser drops undeclared front-matter keys —
a correctness regression for real story projects, not just a style
preference. Declined until `ingitdb-go` either preserves undeclared keys or
exposes a "raw front matter" mode.

## Consequences at Decision Time

- storygrapher's loader stays a self-contained, dependency-light Go port
  (`gopkg.in/yaml.v3` only) instead of taking on `ingitdb-go`'s dalgo storage
  abstraction and validation/materialization layers.
- storygrapher does not automatically pick up `ingitdb-go` improvements
  (new record_file features, bug fixes) and must implement or explicitly
  reject each inGitDB feature it does not support itself (see the
  Testability section below and review finding SERIOUS #8's format/
  content_field/namespace-import checks in `checkSupportedRecordFile` and
  `loadFS`).
- Revisit this decision if `ingitdb-go` starts preserving undeclared
  front-matter keys (or exposes an opt-out of schema-driven dropping) — at
  that point the maintenance-cost argument for wrapping it instead of
  porting would apply cleanly.

## Testability

**Pure core, thin shell (`internal/storygraph`).** The loader is a pure
core with exactly one filesystem entry point: `Load(project string)` calls
`os.DirFS(project)` once and hands the resulting `fs.FS` to `loadFS`, which
— like every other read in this package (`record.go`'s `readRecord`,
`graph.go`'s `globRecords`) — touches only `fs.FS` (`fs.ReadFile`/
`fs.ReadDir`) and the `path` package (never `path/filepath`, which is
OS-separator-aware and would misbehave against a non-OS `fs.FS`). This
means the loader's parsing/matching/error-reporting logic is exercised
directly against an in-memory `fstest.MapFS` in tests
(`internal/storygraph/loader_test.go`), with no real files on disk, while
production passes a real directory via `os.DirFS` unchanged. `validate()`'s
empty_collection diagnostic, which needs to look at a collection's records
directory again after `Load` has already run, reuses the same `fs.FS` via
`Graph.FS` rather than reopening the project from a path. The same
embedded-filesystem split applies to the starter-template comparison in
`profile.go`: `templateDefinitions()` is a one-line wrapper around a pure
`templateDefinitionsFS(fsys fs.FS)` core, tested against a synthetic
`fstest.MapFS` instead of the real, always-valid, compiled-in
`storygrapher.TemplateFS` embed. `validate`/`context`/`explain`/
`knowledge`/`refs`/`stats` are themselves pure functions from a loaded
`*Graph` (plus options) to result values or a typed error — no `os.*`,
`time.Now`, or package-level mutable state anywhere in the core.

**The CLI is a function (`internal/cli`).** `Execute(args []string, stdout,
stderr io.Writer) int` builds a fresh cobra command tree per call (no
package-level cobra state leaking between tests) and maps every error to
the same exit-code table `storygrapher/cli.py`'s `main()` used. Following
the founder-named reference implementation
(`/home/ai/projects/specscore/specscore-cli`) rather than inventing a
second scheme, `cmd/storygrapher/main.go` is the one-line
`func main() { run(os.Args, cli.Run, cli.Fatal) }`, with `run` itself
tested in `cmd/storygrapher/main_test.go` — there is no untested-by-design
"main shim" exception. `cli.Run(args []string) error` strips `argv[0]` and
delegates to `Execute`; `cli.Fatal(err error)` maps a typed exit code to
`os.Exit` through a package-var indirection (`osExit`) so tests can swap it
out instead of ending the test process.

**No unreachable branches: errors as values, or injected as values.**
Every `if err != nil` in this codebase is either (a) reachable through a
real input the tests construct (a temp project with a malformed
`definition.yaml`, an unknown ID, a writer that always fails), or (b) was
found to be structurally unreachable against any real invocation and then
either designed out entirely (`explain.go`'s dead
`if derived == nil` check removed once `stringValues` was shown to always
return a non-nil slice; `jsonutil.go`'s `MarshalPretty` rewritten to encode
directly instead of re-parsing its own already-valid output) or kept as a
real defensive check and exercised via dependency injection instead of
being left untested: `diagnostics.go`'s `marshalKeyCompact` discards an
encode error a Go string can never trigger; `profile.go`'s
`templateDefinitionsFunc` and `internal/cli/root.go`'s
`marshalPretty`/`marshalCompact`/`validateGraph` package vars let a test
force the one error path a real embed/real loaded `*Graph` can never
produce; `graph.go`'s duplicate-ID guard (unreachable via any well-behaved
`fs.FS`, since a fixed record-file name template makes filename→key
extraction injective) is tested against a deliberately misbehaving
`fs.FS` wrapper instead of being removed, since it is cheap, real, and
worth keeping.

**The 100% coverage gate.** `scripts/coverage-gate.sh` (copied from
specscore-cli, the founder-named reference for a Go CLI held to this bar)
runs `go test ./... -count=1 -coverprofile=... -covermode=atomic` over the
whole module and fails unless `go tool cover -func`'s total is 100.0%. It
is the single source of truth for both CI (`.github/workflows/ci.yml`'s
`coverage-gate` job, alongside the existing strongo/cicd reusable workflow)
and the local pre-push hook (`.githooks/pre-push`, enabled via
`git config core.hooksPath .githooks`).

## Observed Consequences

None observed yet.

## Affected Features

- spec/features/temporal-graph-context (the Go port's context/validate/refs
  command surface)

---
*This document follows the https://specscore.org/decision-specification*
