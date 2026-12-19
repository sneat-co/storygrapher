---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: Story graph MVP

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-mvp?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-mvp?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-mvp?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-mvp?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

Persist story context in inGitDB and validate it during AI-assisted writing. The author is the authority over canon; agents record provenance and keep tentative ideas separate.

## Problem

Long-running story conversations lose facts after the context window closes. An agent may then contradict character state, chronology, relationships, or knowledge. Prose files alone are hard to query narrowly, while opaque memory hides provenance and makes Git review difficult.

## Behavior

The story repository is the database. An inGitDB root maps seven collections: entities, chapters, events, relationships, facts, questions, and diagnostics. Entities, chapters, and questions use Markdown with YAML front matter. The others use YAML. A record's file basename is its ID. Type-specific behavior is carried by `kind` on an entity rather than requiring a collection for each kind.

An agent extracts candidate changes from conversation, queries only relevant entities and adjacent records, checks deterministic rules, asks the model for semantic concerns, then writes minimal files and validates again. Facts and events have a status (`proposed`, `accepted`, `canonical`, `disputed`, `deprecated`) and mandatory source. An AI inference begins as proposed. Events declare whether an action is physical. Event `world_at` and chapter `number` are separate world and narrative coordinates. `frame` can mark flashback, dream, or other non-ordinary scenes; ordinary physical actions are checked against canonical deaths. Structured diagnostics contain code, severity, entity, proposed event, conflicting event, and explanation. An intentional exception is represented by `frame` or a resolved diagnostic record with rationale, preserving evidence.

The core primitives (entities, typed edges, assertions, events, questions, and diagnostics) can later support product or personal histories. The MVP implements story-specific death and object-destruction checks. An agent performs semantic review itself and labels that output as a possible inconsistency or suggestion; the CLI makes no semantic claim.

### Artifact model and boundaries

| Concept | MVP representation | Later extension |
| --- | --- | --- |
| Story/project | Git repository and inGitDB root | Metadata record if multiple stories share a repository |
| Character, organization, place, object, concept | `entities` with `kind` and Markdown profile | Typed schemas where rules demand them |
| Relationship | Typed `relationships` edge between entities, optional event bounds | Predicate registry and exclusivity rules |
| Fact | Sourced, status-bearing assertion on an entity, optional event bounds | Formal mutually exclusive predicates |
| Event | World date, narrative chapter and order, actor/action/target, optional frame | Alternate timelines and richer participants |
| Scene, chapter | `chapters` plus ordered events; scene can begin as event grouping in prose | First-class scenes when needed |
| Timeline | Event world dates and chapter order | Calendar/era model |
| Plot line, goal, conflict, theme | Entity of corresponding `kind`, relationships and prose | Focused story profile |
| Constraint | Sourced canonical fact and deterministic rule where implemented | User-authored rule engine |
| Question, idea | `questions` record with open state; proposed facts remain tentative | Decision workflow |
| Decision | Canonical fact or event with explicit author source | Dedicated decision record if history warrants it |

The model avoids a second copy of each fact in entity prose. Prose describes tone, motivation, and background; explicit assertions that agents must check live in facts or events. File history provides change provenance; `source` identifies why a fact was accepted. Branch/merge/revert use ordinary Git. Cross-agent edits should use separate branches and be reviewed before merging. The agent can retrieve a bounded neighborhood from entity IDs, then widen to related records only as needed.

The CLI is intentionally a read/validate companion; inGitDB owns record storage and CRUD. The current inGitDB schema declares `foreign_key` columns, but its installed local validator does not enforce endpoint existence. StoryGrapher performs that check in its validator until the inGitDB implementation provides it.

No editor, hosting, publication system, social features, vector store, or generic graph platform is in scope.

## Acceptance Criteria

### AC: schema-and-references

Given the example story, when both validators run, then inGitDB accepts the collection schema and records, while StoryGrapher rejects unknown references until inGitDB enforces `foreign_key` during local validation.

### AC: focused-context

Given Alice and Bob, when an agent queries their context, then it gets adjacent relationships, endpoint profiles, facts, events, chapters, and questions without loading the whole graph.

### AC: deterministic-diagnostics

Given invalid or contradictory candidates, when StoryGrapher validates, then it reports unknown references, duplicate chapter numbers, invalid dates, action after canonical death, and use after canonical destruction with structured evidence.

### AC: intentional-exceptions

Given a flashback, restoration, or author-resolved diagnostic, when validation runs, then it preserves evidence and allows the intentional story device without hiding unrelated integrity errors.

### AC: agent-authority

Given brainstorming, an author decision, and a semantic concern, when the skill is followed, then the agent keeps proposed material separate from canon, labels uncertain AI judgment, and revalidates after mutation.

### AC: sample-story

Given the Ashes at the Harbor example, when an agent reads the graph, then it can inspect multiple people, relationships, places, chapters, world chronology, revelation, evolving alliance, and an unresolved question.

## Open Questions

- Should the first release represent character knowledge as facts or event-specific edges? MVP uses a fact with `from_event_id`; later work may add a formal knowledge validator.
- How should concurrent agents reconcile conflicting proposed facts? MVP relies on Git review and explicit author resolution.
- Should diagnostics be generated ephemerally or persisted by default? MVP emits them and permits a persisted annotated record for intentional exceptions.
- When will inGitDB's local `validate` enforce `foreign_key` existence? The current installed CLI accepts an unknown `actor_id`; StoryGrapher checks it independently for now.

---
*This document follows the https://specscore.org/feature-specification*
