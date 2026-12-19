---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: Temporal story graph and bounded context

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/temporal-graph-context?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/temporal-graph-context?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/temporal-graph-context?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/temporal-graph-context?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

Extend the Git-native graph with structured provenance, temporal knowledge, first-class scenes, and bounded context while preserving agent authority over canon.

## Problem

The MVP hard-codes seven collections, so a story repository can add scenes with declared foreign keys and still pass StoryGrapher validation with dangling references. It conflates presentation order with world order when dates are absent, offers no chapter-scoped knowledge query or bounded context output, and carries most provenance as an unstructured string. A fresh agent cannot reliably answer who knew what, which scene revealed it, or why a fact is believed without reading too much of the repository. Research in `docs/research/story-systems-2026-09-22.md` compares existing open-source approaches and records the tradeoffs.

## Behavior

A writer tells the story naturally. The skill identifies implicated stable IDs and tentative versus explicit decisions, asks the CLI for a bounded neighborhood, proposes minimal record deltas, runs deterministic validation, performs a separately labeled semantic review, and commits only accepted changes. A later agent can repeat that process from repository state alone.

The generic layer reads `.ingitdb/root-collections.yaml` and each collection definition to discover records and scalar/list foreign-key declarations. It validates IDs, references, fields marked `required` by each collection schema, and temporal bounds. Existing MVP records are not retroactively required to gain source/status; the storytelling profile requires those fields only on new fact/event/knowledge types whose schemas declare them. Core `entities`, `relationships`, `facts`, `events`, `questions`, and `diagnostics` remain domain-neutral. The storytelling profile adds `chapters`, `scenes`, `knowledge`, and `plotlines`. Existing seven-collection repositories stay valid; optional new collections are loaded only when declared. Story-specific death, destruction, chapter-order and knowledge rules run after generic checks.

An entity ID is stable when a person's name changes; `name` is display text and `aliases` are optional search terms. Relations and facts are single sourced records with `from_event_id` inclusive and `until_event_id` exclusive bounds in world chronology, avoiding duplicated truth in profiles. A provable inversion is an error only when both events have comparable `world_at` dates; same-day events remain unordered unless an explicit world-time sequence field or edge exists; the current narrative `order` never breaks a world-time tie. Undated or incomparable bounds yield unknown temporal validity, not an invented error or active state. A narrative chapter cut-off does not activate a world-time fact solely because its source event appears earlier in chapter order. Events retain world date, narrative chapter/order and optional scene; `participant_ids` adds entity endpoints beyond actor/target, and `plotline_ids` links to optional plotline records. A plotline is a named Markdown record with `title`, `status`, and optional `entity_ids`; it is a grouping/query surface, not a second copy of events. Scenes have their own chapter/order and POV. `knowledge` records connect a knower to a fact and an acquisition event in world chronology; separate `revealed_in_chapter_id` or scene records describe when the reader is told. A reader may be an explicit entity, but reader revelation is never inferred from a character learning something. An as-of chapter query answers what has been presented by that chapter; a character-as-of-world query requires an event/date and remains unknown when world order is unknown. Missing world dates stay unknown. A flashback marks presentation frame while `world_at` remains the actual world date. A narrative as-of query uses chapter/scene presentation order and revelation fields; it does not pretend to prove world chronology or a character’s private knowledge from chapter order.

Facts and events retain legacy `source` while allowing structured `source_kind`, `source_ref`, and `derived_from` references. `storygrapher explain facts/ID` returns this evidence without inventing an explanation. Diagnostics can carry category, rule ID, confidence for AI-origin findings, evidence record IDs, source locations and resolution. Deterministic integrity errors cannot be dismissed by a semantic exception.

`context` accepts stable IDs or known aliases, an optional presentation-chapter cut-off, a record-count budget, and a character budget for serialized output. Long Markdown content is truncated at a deterministic per-record cap; the response reports omitted records and truncated fields so an agent can fetch detail deliberately. When a total character budget is set and the response still does not fit after per-record truncation, `context` evicts whole records' `content` fields (marking each `content_evicted: true`, in reverse collection order with the highest ID first within a collection — the same sequence a repeated `list.pop()` on a reversed dict would produce, not a fit-quality ranking) before dropping any whole record, and restores a still-evicted record's content afterward if dropping a later record freed enough room — the response never wastes budget headroom it could have spent on content already marked evicted. It returns the selected entities, adjacent edges, active facts, events involving the entity as actor/target/participant, linked plotlines, scenes, knowledge and unresolved questions with stable ordering and a truncation count. Agents can request another focused query when truncated. An ID that resolves to no record, or an alias/name matching more than one, is a deterministic error (not a silent empty result) carrying up to 5 ranked candidates, each rendered `id (name)` when the record has a display name or title — `context`, `explain`, `knowledge`, and `refs` all resolve IDs this way. `validate` remains machine-readable JSON, plus `stats` (a record count per declared collection) and `refs ID` (every record that references ID: a declared foreign-key field naming it, or its owning collection/ID mentioned in another record's Markdown content). Beyond the integrity errors above, `validate` also reports `empty_collection` when a collection's records directory has candidate files but loaded zero records (a loader misconfiguration, not a story error) — this is itself a blocking error (exit 1), not suppressible, like the integrity errors above, because a schema/data mismatch this direct is not safe to treat as merely advisory. Only `ambiguous_id` (an ID used in more than one collection) and `profile_column_removed`/`profile_column_weakened` (a story's own collection definition drops a foreign key or column its starter template declared) are warnings that never change the exit code. Semantic concerns stay in the skill and may be saved as explicitly AI-origin diagnostics; no LLM call is built into the CLI.

## Acceptance Criteria

### AC: schema-driven-integrity

Given a custom scene collection declared in inGitDB, when a scene references an unknown chapter/event/entity, then `storygrapher validate` reports the precise file and field. Duplicate IDs and provably inverted dated temporal bounds are deterministic errors; undated bounds report unknown ordering without false certainty. Existing MVP projects still load. `validate` also blocks (exit 1, like the integrity errors above) when a declared collection's records directory has candidate files but loaded zero records (`empty_collection`), and warns without failing when an ID is used in more than one collection (`ambiguous_id`) or when a story's own collection definition drops a foreign key or column its starter template declared (`profile_column_removed`/`profile_column_weakened`).

### AC: time-and-knowledge

Given a death, a later chapter containing an earlier-world flashback, a later scene of revelation, and a knowledge record, when queried as of a chapter, then the CLI permits the flashback, rejects an ordinary post-death physical action, and returns reader-revealed knowledge only after its presentation point. For example, if Alice learns a secret in world time before a chapter-9 event but the reader is told in a chapter-12 flashback, Alice may already know it at the chapter-9 world event while a chapter-9 reader-context query excludes it; chapter-12 reader context includes it. Unknown dates are not fabricated.

### AC: bounded-context-and-explanation

Given a larger story, when an agent asks for an entity or alias with record and character budgets, then output includes relevant one-hop records, a deterministic omitted-record count and field-truncation markers without dumping unrelated profiles. One oversized Markdown record cannot overflow the requested character budget: when truncation alone is not enough, whole records' content is evicted (`content_evicted: true`) before any whole record is dropped, and an eviction is reversed if a later drop frees enough room. `explain` identifies source and derivation of a fact/event. An unknown or ambiguous ID given to `context`, `explain`, `knowledge`, or `refs` is a deterministic error with up to 5 ranked candidate IDs, never a silent empty result.

### AC: participants-and-plotlines

Given an event with Alice in `participant_ids` but not actor/target and a linked plotline, then Alice's context includes that event and plotline. Missing participant or plotline references are deterministic errors; existing projects without plotlines still load.

### AC: statuses-and-diagnostics

Given a tentative idea, explicit author decision, rejected alternative and AI semantic concern, then records preserve their distinct states and provenance. Saved diagnostics retain evidence, confidence when AI-origin, resolution and rationale; integrity errors remain visible.

### AC: cross-session-dogfood

Given only the repository, installed skill and a new writer request in an independent agent session, then the agent retrieves focused context, makes a reviewable proposed change, catches a deliberate continuity error, and documents actual observations and limits.

## Open Questions

- Whether every world entity needs an explicit as-of state materialization; this iteration derives knowledge and selected facts without a full event-sourced replay.
- Whether embedding retrieval materially improves recall after exact graph/alias lookup; defer until measured.

---
*This document follows the https://specscore.org/feature-specification*
