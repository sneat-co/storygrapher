---
name: storygrapher
description: Maintain a Git-native story graph with inGitDB during natural AI-assisted writing; query context and validate contradictions.
---

# StoryGrapher

Use when the current repository has `.ingitdb/root-collections.yaml` with `entities`, `events`, and `facts`. Treat the writer as the authority over canon. Work in a Git branch or existing agent-owned worktree so every graph change can be reviewed.

## Before writing

1. Read the repository's collection definitions under `data/*/.collection/definition.yaml`. Do not assume the sample schema matches an evolved project.
2. Extract candidate changes from ordinary conversation. Separate explicit author decisions from questions, brainstorming, and your inferences. An inference starts `proposed`, never `canonical`.
3. Query only implicated records: `python3 -m storygrapher --project PATH context alice bob`. Use `ingitdb select --path PATH --id=entities/alice` or `ingitdb select --path PATH --from=events --where=actor_id==alice` for further detail.
4. Examine chapter order and world time separately. For a proposed scene, check the participants, related objects, active relationships, applicable facts, nearby events, and unresolved questions.
5. Run `python3 -m storygrapher --project PATH validate` and `ingitdb validate --path PATH`. Classify outputs as deterministic errors or warnings. Independently review motivation, implied knowledge, descriptions, and pacing as **AI-detected possible inconsistencies** or suggestions. Quote evidence and uncertainty; never call those deterministic.

## Mutating

Edit the smallest set of inGitDB records. Entity, chapter, and question records are Markdown with YAML front matter; event, relationship, fact, and diagnostic records are YAML. The filename stem is the ID. Use a stable descriptive ID. Keep prose in Markdown body, machine-queryable data in front matter. Facts and events need `source` and `status`; events also need a boolean `physical` that describes the action, including verbs the validator has never seen. `canonical` means explicitly settled by the author; `accepted` is usable working context; `proposed` is exploratory. Record a decision through a sourced fact or event, and leave unresolved options in `questions`. Avoid duplicating the same truth across a character profile and fact record.

For CLI insertion, the installed inGitDB command is `ingitdb insert --path PATH --into=entities --key=nia --data=$'---\nkind: character\nname: Nia\n---\nProfile text'`. Markdown `--data` must include front matter; passing only a YAML mapping becomes prose content. YAML collections take a YAML mapping in `--data`. Direct Git edits are also supported.

For chronology, `world_at` is actual event date and chapter `number` is reveal order. A flashback or dream uses event `frame`; do not change the world date merely to silence a diagnostic. Relationships may use `from_event_id` and `until_event_id`. Facts may likewise use event bounds. To override a warning intentionally, preserve its evidence in `diagnostics` with `status: resolved` and `rationale`, or encode the narrative frame/restoration that explains it.

Validate both tools again. If a candidate change causes an unresolved deterministic error, do not silently canonize it. Present the conflicting records and a concrete repair choice to the writer. A semantic concern can be recorded as a question; do not force the author's creative choice. Report only meaningful changes and issues, with paths/IDs so the writer can review the diff.

## Limits

The MVP deterministic checker does not infer all knowledge, exclusivity, resurrection, or alternative timeline rules. Apply semantic review for those and state uncertainty. Do not load the entire repository into the model context when a focused query suffices.
