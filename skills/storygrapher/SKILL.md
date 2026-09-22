---
name: storygrapher
description: Maintain a Git-native story graph with inGitDB during natural AI-assisted writing; query context and validate contradictions.
---

# StoryGrapher

Use when the current repository has `.ingitdb/root-collections.yaml` with `entities`, `events`, and `facts`. Treat the writer as the authority over canon. Follow the target repository's own branching instructions; a writer may explicitly authorize edits on `main`.

## Before writing

1. Read every collection path in `.ingitdb/root-collections.yaml` and its `.collection/definition.yaml`, including nested artifact categories. The starter project keeps core collections at the repository root; do not assume an older or evolved project uses the same paths.
2. Extract candidate changes from ordinary conversation. Separate explicit author decisions from questions, brainstorming, and your inferences. An inference starts `proposed`, never `canonical`.
3. Query only implicated records: `python3 -m storygrapher --project PATH context alice bob`. Use `--at-chapter CHAPTER_ID` for a reader-state question, `--budget N` for record count, or `--char-budget N` for bounded output. Use `ingitdb select --path PATH --id=entities/alice` or `ingitdb select --path PATH --from=events --where=actor_id==alice` for further detail. Search aliases and prose when a name or token may have changed.
4. Examine chapter order and world time separately. For explicit character knowledge, use `python3 -m storygrapher --project PATH knowledge CHARACTER --at-world-event EVENT_ID`; same-day or undated order remains unknown. For a proposed scene, check the participants, related objects, active relationships, applicable facts, nearby events, and unresolved questions. The chapter-limited context hides unmarked future knowledge; inspect full records deliberately when editing canon.
5. Run `python3 -m storygrapher --project PATH validate` and `ingitdb validate --path PATH`. Classify outputs as deterministic errors or warnings. Independently review motivation, implied knowledge, descriptions, and pacing as **AI-detected possible inconsistencies** or suggestions. Quote evidence and uncertainty; never call those deterministic.

## Mutating

Edit the smallest set of inGitDB records. Read each collection's definition first; optional scenes, knowledge, and plotlines may exist. Entity, chapter, and question records are Markdown with YAML front matter; event, relationship, fact, and diagnostic records are YAML in the starter template. The item directory name is the ID; use `{key}/README.md` for Markdown records and `{key}/record.yaml` for YAML records. Use a stable descriptive ID. Keep prose in Markdown body, machine-queryable data in front matter. Facts and events need `source` and `status`; events also need a boolean `physical` that describes the action, including verbs the validator has never seen. `canonical` means explicitly settled by the author; `accepted` is usable working context; `proposed` is exploratory. Record a decision through a sourced fact or event, and leave unresolved options in `questions`. Avoid duplicating the same truth across a character profile and fact record.

### Item references and supporting files

Every item folder needs a **References** section in its README. Link relevant story items by relative path to their `README.md`: a chapter should link its characters, places, artifacts, scenes, events, and plotlines; a character should link relevant chapters and relationships. Use graph fields and reverse links to derive the section, then check the links. Keep explicit references in front matter or YAML where the schema supports them; Markdown links make them browsable but do not replace queryable IDs. For a YAML record, its sibling README is the human page and `record.yaml` remains the inGitDB record. Store item-specific media and notes in that folder, with descriptive filenames and relative links from the README. Keep large or licensed media subject to the repository's own storage policy.

When changing an item ID or relationship, update incoming links and the References sections in affected folders. Run a broken-link check as well as inGitDB and StoryGrapher validation. Do not list a character or object in a chapter merely because it is globally important; list it when the chapter's planned scenes or explicit graph links support the connection.

### Artifact categories

When a writer introduces a recurring class of objects, such as food, create a separate inGitDB collection for that class. Use a dotted collection ID such as `artifacts.food` in `.ingitdb/root-collections.yaml`, mapped to a root folder such as `artifacts/food`. Keep `data/` available for auxiliary material such as CSV files. Add `.collection/definition.yaml` with `record_file.records_dir: '.'` and `record_file.name: '{key}/README.md'` for Markdown items. Each `<stable-id>/` folder can contain extra text, illustrations, photographs, audio, or video. YAML collections use `record_file.name: '{key}/record.yaml'` plus a human `README.md` in each item folder. This layout requires inGitDB CLI v0.67.0 or newer. The collection definition should declare the record format and typed fields; at minimum, give each record a name and status. Add optional foreign keys to existing collections for queryable links. Keep sensory and narrative notes in the Markdown body, with clear source or provisional wording for invented details. A food record can trace its changing meaning across chapters without duplicating scene prose. Check both `ingitdb validate --path PATH` record counts and `ingitdb select --path PATH --from=artifacts.food` so an accidentally skipped collection does not pass unnoticed.

Create a new category only when several artifacts share a useful schema. Before adding one, search existing categories for a suitable home. Keep category IDs stable; moving records between categories changes their full IDs. After creating or changing a category, validate it with `ingitdb validate --path PATH` and `python3 -m storygrapher --project PATH validate`. Search affected records and human documents when the writer changes an artifact's role or identity.

## Writer corrections and impact propagation

Treat an ordinary writer message such as “the boy gives sugar, not a button” as an update request. First state the precise changed claim and its authority. Then find its graph neighborhood: the implicated entities, artifacts, events, facts, relationships, scenes, plotlines, chapter records, questions, and any reverse references. Search human documents too, including profiles, character plans, chapter drafts, and outlines. For example, run `rg -n --fixed-strings 'button' entities events plotlines characters chapters manuscript` and search the old event ID and any aliases. Do not rely only on the first matching record or the CLI's selected context.

Change every affected projection in one reviewable edit. Preserve the writer's settled chronology and distinguish world order from chapter reveal order. Remove or replace stale links, update scene and chapter summaries, and adjust prose where it still asserts the superseded idea. If an old claim remains useful as an explicitly rejected alternative, label it as such rather than leaving it ambiguous. Keep verbatim source documents intact unless the writer asks to edit them. Do not invent extra story decisions to fill gaps: record unresolved details as questions or proposals.

After editing, run both validators, inspect the diff, and search again for the superseded text and identifiers. Explain any surviving matches. A validator passing is insufficient evidence that prose and character documents agree. In the response, identify the changed story direction and the principal linked files. If the writer requests delivery, commit and push according to repository instructions and verify the remote head.

For CLI insertion, the installed inGitDB command is `ingitdb insert --path PATH --into=entities --key=nia --data=$'---\nkind: character\nname: Nia\n---\nProfile text'`. Markdown `--data` must include front matter; passing only a YAML mapping becomes prose content. YAML collections take a YAML mapping in `--data`. Direct Git edits are also supported.

For chronology, `world_at` is actual event date and chapter `number` is reveal order. A flashback or dream uses event `frame`; do not change the world date merely to silence a diagnostic. Relationships may use `from_event_id` and `until_event_id`. Facts may likewise use event bounds. To document an intentional chronology warning, preserve its evidence in `diagnostics` with `status: resolved` and `rationale`, or encode the narrative frame that explains it. A flashback does not excuse a physical action dated after a canonical death or use of a destroyed object. Saved rationale never suppresses deterministic integrity errors; encode a real restoration or revise the dated event instead.

Validate both tools again. If a candidate change causes an unresolved deterministic error, do not silently canonize it. Present the conflicting records and a concrete repair choice to the writer. A semantic concern can be recorded as a question; do not force the author's creative choice. Report only meaningful changes and issues, with paths/IDs so the writer can review the diff.

## Limits

The MVP deterministic checker does not infer all knowledge, exclusivity, resurrection, or alternative timeline rules. Apply semantic review for those and state uncertainty. Do not load the entire repository into the model context when a focused query suffices.
