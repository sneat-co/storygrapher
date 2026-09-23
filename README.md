# StoryGrapher

StoryGrapher gives AI a durable, structured understanding of an evolving story.

The story lives in a writer-owned Git repository. [inGitDB](https://ingitdb.com) makes entities, events, facts, relationships, and questions queryable and validates their schemas. A small StoryGrapher command checks references and story-specific contradictions. An installable [AI skill](skills/storygrapher/SKILL.md) tells an agent how to update the graph during ordinary conversation and how to separate author decisions from brainstorming or AI inference.

StoryGrapher is a codename and an MVP. The reusable primitives could eventually describe projects or histories; this repository deliberately tests them on fiction.

## Install

StoryGrapher is a Go CLI. This repository is private, so `go install` needs
`GOPRIVATE` set, and `git` itself needs to authenticate to github.com over
HTTPS to fetch a private module — `GOPRIVATE` alone only tells the Go
toolchain to skip the public module proxy/checksum database for this path,
not how to authenticate. If you have the [GitHub CLI](https://cli.github.com/)
installed and are logged in, `gh auth setup-git` configures a git credential
helper from your existing `gh` login (run it once per machine); otherwise use
an SSH remote or a personal access token instead:

```sh
gh auth setup-git   # once per machine, if using gh for auth
GOPRIVATE=github.com/sneat-co go install github.com/sneat-co/storygrapher/cmd/storygrapher@latest
```

Or build from a checkout of this repository:

```sh
go build -o storygrapher ./cmd/storygrapher
```

## Try the sample

```sh
ingitdb validate --path examples/ashes
storygrapher --project examples/ashes context alice bob
storygrapher --project examples/ashes context alice --at-chapter chapter-12 --budget 8 --char-budget 5000
storygrapher --project examples/ashes explain events/ledger-found
storygrapher --project examples/ashes knowledge alice --at-world-event secret-revealed
storygrapher --project examples/ashes validate
storygrapher --project examples/ashes stats
storygrapher --project examples/ashes refs alice
storygrapher version
go test ./...
```

Copy `templates/story/` into a new Git repository to start a story. Install `skills/storygrapher/SKILL.md` in an agent's skill directory, or point the agent at it. The sample is in `examples/ashes/`. Run the commands from this repository root, or install the `storygrapher` binary anywhere on the agent's `PATH`.

## Development

This module holds itself to 100% statement coverage (`scripts/coverage-gate.sh`, the same script CI runs). Enable the local pre-push hook once per clone so a branch never reaches a pull request below the bar (gofmt, `go vet`, `go build`, `go test` + the coverage gate):

```sh
git config core.hooksPath .githooks
```

## Command reference

Every "not found" error below carries up to 5 ranked candidate IDs on stderr, each rendered `id (name)` when the record has a display name or title, or the bare `id` otherwise.

- `storygrapher --project PATH validate` — reference integrity and story rules. Exit 1 means one or more blocking (un-suppressed error-severity) diagnostics; exit 2 means invalid input (e.g. not a StoryGrapher project). Diagnostic codes include the original `unknown_reference`, `missing_required_field`, `invalid_chapter_number`, `duplicate_chapter_number`, `invalid_event_status`, `missing_physical_flag`, `invalid_world_date`, `character_action_after_death`, `object_used_after_destruction`, `invalid_fact_status`, `unknown_fact_value`, `invalid_temporal_range`, `world_time_reversal`, plus `empty_collection` (error: a collection's records directory has candidate files but loaded zero records), `ambiguous_id` (warning: an ID used in more than one collection), `profile_column_removed` and `profile_column_weakened` (warnings: a story's own collection definition dropped a whole column, or kept the column but dropped its foreign key, that the starter template declares).
- `storygrapher --project PATH context IDS... [--at-chapter ID] [--budget N] [--content-limit N] [--char-budget N]` — a stable, alias-aware one-hop neighborhood. An ID that resolves to no entity, or an alias matching more than one entity, is an error (exit 2) with up to 5 ranked candidates on stderr — `context Cian nonexistent-id` used to exit 0. When `--char-budget` is exceeded, StoryGrapher first strips `content` from records (marking `content_evicted: true`, in the same eviction order as before) before dropping any whole record.
- `storygrapher --project PATH explain COLLECTION/ID` — recorded provenance for a `facts/ID` or `events/ID` record. A missing record is an error with candidates.
- `storygrapher --project PATH knowledge CHARACTER --at-world-event EVENT` — compares explicit acquisition and query dates. CHARACTER accepts a stable ID, display name, or alias, resolved the same way `context` resolves its IDS. An unknown character or event is an error with candidates; an ambiguous alias is an error listing every match.
- `storygrapher --project PATH refs ID` — every record that references ID: a declared foreign-key field naming it, or its owning collection/ID mentioned in another record's markdown content (an inline-code `` `collection/ID` `` or a relative link to `collection/ID/`). An unknown ID is an error with candidates.
- `storygrapher --project PATH stats` — a record count per declared collection.
- `storygrapher version` — version, commit and build date (`--json` for machine-readable output).

The schema is under each root collection's `.collection/definition.yaml`, for example `templates/story/chapters/.collection/definition.yaml`. The template reserves `data/` for auxiliary material such as CSV files. It uses `record_file.records_dir: '.'` and item directories: `plotlines/hold-the-line-button/README.md` is a queryable record and can sit beside illustrations or notes. YAML items use `<id>/record.yaml` with a sibling README for browsing. Use inGitDB CLI v0.67.0 or newer for this layout. StoryGrapher also reads older `$records` layouts when `records_dir` is omitted. Markdown records keep profiles pleasant to read; YAML records keep edges and chronology concise. IDs come from item directory names. World time (`world_at`) and narrative order (chapter `number`) are distinct. The template includes optional scenes, knowledge, and plotlines. Facts carry a source and acceptance status; events can link participants and plotlines. A knowledge record separates a character learning a fact from the chapter where the reader learns it. An intentional flashback can be marked with `frame: flashback` while retaining its actual world date. Projects can add artifact categories as dotted inGitDB collections, such as `artifacts.food: artifacts/food` in `.ingitdb/root-collections.yaml`; each category has its own definition and item folders with README pages. The [skill](skills/storygrapher/SKILL.md) describes category creation and correction propagation.

`context` accepts entity IDs or aliases, an optional chapter cutoff, record count budget, per-record content limit, and total character budget. It returns stable one-hop context with truncation metadata. A chapter cutoff includes only explicitly revealed facts, relationships, knowledge, questions and plotlines; entity profiles are reduced to identity fields to avoid future-story leakage. `knowledge CHARACTER --at-world-event EVENT` compares explicit acquisition and query dates, reporting `unknown` for undated or same-day order. `explain` returns recorded provenance for a fact or event; it does not infer evidence. When a writer revises an idea, the [skill](skills/storygrapher/SKILL.md) searches incoming graph links and human documents such as profiles, plans and drafts, then updates every affected projection and checks for stale text.

`storygrapher validate` performs reference and story rules and emits JSON. Exit 1 means deterministic errors; exit 2 means invalid input. `ingitdb validate` handles collection schemas and record constraints. The installed inGitDB CLI accepts a dangling foreign key despite the schema declaration, so the StoryGrapher checker currently enforces those references. The agent performs semantic analysis separately and labels it as uncertain. The author decides canon.

The [MVP contract](spec/features/story-graph-mvp/README.md), [temporal graph extension](spec/features/temporal-graph-context/README.md), and [research comparison](docs/research/story-systems-2026-09-22.md) record the product decisions. No hosted database, editor, or vector index is required.

## YAML parsing: a known deviation from the retired Python CLI

Record and definition YAML is now parsed by Go's `gopkg.in/yaml.v3` instead of Python's PyYAML, which the retired CLI used. The two follow different YAML type-resolution rules for bare (unquoted) scalars, and the difference can change a field's decoded type, not just its formatting:

- **Booleans.** PyYAML resolves YAML 1.1's full boolean vocabulary case-insensitively: `yes`/`no`, `on`/`off`, `y`/`n`, as well as `true`/`false`. `yaml.v3` only resolves `true`/`True`/`TRUE` and `false`/`False`/`FALSE` — a field written as `physical: yes` decodes to the string `"yes"` here, not the boolean `true` it would have been under the Python CLI (this is what `missing_physical_flag` catches: `physical` must be a real boolean). Always write `true`/`false` in new or edited records.
- **Octal integers.** YAML 1.1 (PyYAML) treats a bare leading-zero integer (`010`) as octal; `yaml.v3` follows the newer Core Schema and does not — `010` decodes as the integer `10`, not octal `8`. StoryGrapher's own schemas have no octal-shaped fields, so this has not been observed to matter in practice.

Quoting a value (`physical: "yes"`) always parses as a plain string under both parsers, sidestepping this entirely. This was evaluated for the CLI's JSON output too: neither `encoding/json` (used here) nor Python's `json.dumps` escapes the Unicode line/paragraph separators U+2028/U+2029 by default, which can matter when JSON is embedded directly in a `<script>` tag in a browser — not a concern for this CLI, whose only consumer is stdout read by a shell or agent, so no extra escaping was added for it.

## Date parsing: a known deviation from the retired Python CLI

A world date (`world_at`) must be a real calendar date in strict `YYYY-MM-DD` form (`isISODate`, `internal/storygraph/validate.go`, backed by Go's `time.Parse("2006-01-02", s)`); anything else — including two forms the retired Python CLI accepted on a modern interpreter — is an `invalid_world_date` error. The Python CLI parsed dates with `date.fromisoformat(str(world_at))` (`storygrapher/cli.py`, retired; still in git history). On Python 3.11+ (`pyproject.toml` only required `>=3.10`, but most environments now run newer), `fromisoformat` was extended to accept the full ISO 8601 grammar, not just `YYYY-MM-DD` — so `world_at: 20180401` (basic format, no dashes) and `world_at: 2018-W01-1` (an ISO week date) both parsed successfully under Python, silently accepting a date shape no `.collection/definition.yaml` in this repository's templates or examples ever uses. This Go port rejects both; only the extended (`YYYY-MM-DD`) form is a valid world date here. Rewrite any such dates to `YYYY-MM-DD` (e.g. `2018-04-01`) before validating with this CLI.
