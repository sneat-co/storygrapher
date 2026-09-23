# StoryGrapher design review: concept, format, CLI

**Date:** 2026-09-23 · **Reviewed revision:** `sneat-co/storygrapher@e0a57dc` (v0.1.0) · **Stress test:** `trakhimenok/famines-castle@cbff934` · **Reference project:** `code-grapher/codegrapher@0d0f0d0` (tag v0.13.2; the binary installed on the VM is v0.11.1)

**Companion report:** [Famine's Castle through StoryGrapher](https://github.com/trakhimenok/famines-castle/blob/main/analysis/storygrapher-review.md). It covers the story's data, content, and model findings.

This is a critical design review, not an implementation plan. Nothing in StoryGrapher or Famine's Castle was changed to produce it. Every quantitative claim below was measured on the revisions named above; the commands are listed in [Appendix A](#appendix-a-measurements-and-how-to-reproduce). An independent adversarial review (round 1) checked the draft against all three repositories. Its corrections are incorporated, and the declined points are listed in [Appendix B](#appendix-b-review-round-1-disposition).

## Contents

1. [Mental model: what StoryGrapher is](#1-mental-model-what-storygrapher-is)
2. [The core concept](#2-the-core-concept)
3. [Format and information model](#3-format-and-information-model)
4. [Famine's Castle as a stress test](#4-famines-castle-as-a-stress-test)
5. [The CLI](#5-the-cli)
6. [Deterministic logic versus AI](#6-deterministic-logic-versus-ai)
7. [Scale](#7-scale)
8. [Assumptions, classified](#8-assumptions-classified)
9. [What StoryGrapher Gets Right](#what-storygrapher-gets-right)
10. [Proposed improvements](#10-proposed-improvements)
11. [Simplification](#11-simplification)
12. [StoryGrapher ↔ CodeGrapher](#storygrapher--codegrapher)
13. [Final assessment](#13-final-assessment)
- [Appendix A: measurements and how to reproduce](#appendix-a-measurements-and-how-to-reproduce)
- [Appendix B: review disposition](#appendix-b-review-disposition)

---

## 1. Mental model: what StoryGrapher is

StoryGrapher is three things layered on a writer-owned Git repository:

1. **A record convention on inGitDB.** It defines core collections (`entities`, `events`, `relationships`, `facts`, `questions`, `diagnostics`), a storytelling profile (`chapters`, `scenes`, `knowledge`, `plotlines`), and per-story extension collections such as `artifacts.food`. Each item is a folder. A Markdown record is `<id>/README.md` with YAML front matter. A YAML record is `<id>/record.yaml` with a sibling human `README.md`. IDs are folder names. Foreign keys are declared in `.collection/definition.yaml`.
2. **A read/validate CLI**, `storygrapher/cli.py` (456 lines of Python). It has four commands:
   - `validate`: schema-declared foreign keys and required fields, then story rules for chapter numbers, event status, the `physical` flag, death, destruction/restoration, world-time reversal, and temporal ranges.
   - `context`: an alias-aware one-hop neighbourhood with record, per-record and character budgets and an optional reader cut-off.
   - `knowledge`: a character's knowledge compared against one world event.
   - `explain`: returns a fact's or event's source fields.

   Writes are delegated to `ingitdb insert` or plain file edits.
3. **An agent procedure**, `skills/storygrapher/SKILL.md`. The author is the authority over canon. AI inference starts as `proposed`. The agent queries narrowly, validates deterministically, labels semantic review as uncertain, and propagates every writer correction through all affected records and prose.

The design intent, in `spec/ideas/durable-story-graph.md` and the two feature specs, is to let an agent keep an evolving story consistent across sessions. The agent should load only the relevant slice of the repository, and "is this contradictory?" should be decided deterministically wherever possible.

The real story shows how the system is used in practice:

- Famine's Castle has 22 chapter records, 1 drafted chapter plus a fragment, and 30 events, all `proposed`.
- It has 33 entities, 13 facts, 11 relationships, 19 questions, 1 plotline and 5 artifacts in 2 custom categories.
- It has **0 knowledge records, 0 diagnostics and 0 `world_at` values**.
- About 8k words of planning text sit in Markdown documents outside the graph: character profiles, plans, analysis and style notes. There are also the 3.5k-word source bible and 1.7k words of chapter drafts.

**How much evidence this is.** The whole Famine's Castle repository was written in about three hours: 30 commits between 2026-09-22 22:07 and 2026-09-23 00:54. Findings about *usage* ("agents did X", "a practice held") come from one short, agent-heavy session. They are strong signals, not established patterns. Findings about *what the format can express* do not depend on how long it has been used.

## 2. The core concept

**The concept is sound.** A version-controlled, author-owned, queryable model of a story is useful, and it gets more useful as agents take over more of the bookkeeping. It is the right shape for three things:

- **Keeping decisions from evaporating between sessions.** Questions, sourced facts and statuses make "what has the author decided?" answerable without replaying a chat.
- **Cheap, narrow retrieval.** An agent asking about the director and the sugar cube should not need the whole repository.
- **Deterministic hygiene.** Referential integrity, chronology consistency and "who could know this yet" checks are mechanical once the input is structured.

**Boundary.** StoryGrapher should model what an agent must *check* or *navigate*. Other material should stay prose:

- **Structure:** identity and aliases, existence windows, participation, chronology relations, presentation order, POV, what is revealed where, who knows or believes what, open questions and decisions, and setup/payoff.
- **Prose:** voice, psychology, motivations as narrative, thematic meaning, style, research and editorial analysis. Famine's Castle already separates these well (`characters/`, `craft/`, `analysis/`).

**Is it too generic or too specific?** It is both, in the wrong places:

- **Too generic where the story needs precision.** `facts` are free-form subject/predicate/value strings. Predicates such as `claim`, `representation` and `proposedSelfJustification` have degraded into tags. Nothing can reason over them.
- **Too specific where it should be generic.** The only story rules are hard-coded to English verbs: `action == "dies"`, `"destroyed"`, `"uses"`/`"takes"`, and `"restored"`/`"replaced"` (`cli.py:188,190,213,215`). They also depend on a `physical` boolean that every event must carry.
- **Least developed where fiction differs most from a generic knowledge graph.** That means presentation versus world, knowledge and belief, reveals, and setups. The generic layer (schema-driven foreign keys, the diagnostics shape) received most of the effort.

**Does it support evolving, incomplete stories?** Partly, and this is its best property:

- Statuses, `questions`, role IDs with provisional names, and "unknown instead of invented" chronology all serve an in-progress story.
- **Alternatives, discarded ideas and competing options have no home.** Famine's Castle carries them as prose inside question bodies ("Working direction: …"), with no link from the question to the records that implement each option.

**Does it distinguish canon, plans, interpretations, hypotheses and discarded ideas?** Only on the authorial axis, and not cleanly:

- A single `status` ladder mixes three things. The first is authorial maturity (`proposed`, `accepted`, `canonical`). The second is in-world epistemics (`disputed`; the source bible separately defines `rumor`, an in-world claim that may be false, and `disputed`, deliberately conflicting accounts). The third is lifecycle (`deprecated`).
- Entities use a different vocabulary (`planned`, `candidate`), and so do questions (`open`).
- The story's README had to redefine `accepted` ("established working context in the supplied bible, not author-confirmed final canon").
- In-world claims and beliefs cannot be distinguished from story truth at all (see §4, S1).

**The concept problem that grows with scale** is duplication between graph and prose. The format has no way for prose to *refer to* a structured claim, so every structured fact is restated in several prose documents. The skill's correction procedure compensates by hand with `rg`, a search pass and a re-edit. That works for 30 events. It will not work for 3,000.

## 3. Format and information model

### 3.1 Concept-by-concept

| Concept | Current representation | Verdict |
| --- | --- | --- |
| Characters, places, groups, objects | `entities` with free `kind` and a Markdown profile | **Good primitive.** One namespace for anything a story can point at. The `kind` registry is missing. |
| Character attributes | Profile prose, or a `facts` triple | **OK.** Needs field-level provisional marking (`name_status: proposed` is already an ad-hoc version). |
| Relationships | One `relationships` record per predicate, with optional `from_event_id`/`until_event_id` | **Too static.** Change over time needs several unlinked records. No symmetry or inverse. |
| Relationship change | Not modelled beyond bounds | **Missing.** The source bible explicitly wanted `changes: [{event, state}]`. |
| Events | World date, required `chapter_id` + `order`, `actor`/`action`/`target`, `participant_ids`, `frame`, `physical` | **Conflates world occurrence with presentation.** See §4, S2. |
| Scenes | Optional collection with chapter, order, POV, location, frame and event | **Right concept, wrong weight.** The real story dropped it (see S3). |
| Chapters | `number` + title + prose | **OK, but `number` plus number-prefixed IDs duplicates order.** |
| Chronology | `world_at` (strict ISO date only) + chapter `number` + event `order` | **Too weak.** No partial dates, no relative order. Every event in the real story is undated. |
| Story time vs narrative order | `world_at` versus chapter number | **Right idea.** The implementation is ambiguous: `frame` is defined on *both* events and scenes, and event `order` is a presentation coordinate (S2). |
| Facts | subject/predicate/value + status + source + validity bounds | **Good core.** Needs a predicate registry and a holder/stance/truth split (S1). |
| Claims, secrets, beliefs, mistaken beliefs | Not representable | **Biggest gap.** This is the core of Famine's Castle. |
| Character knowledge | `knowledge` = knower + fact + acquisition event + reveal | **Too heavy and positive-only.** 0 records in the real story. |
| Reader knowledge | `revealed_in_chapter_id` or `revealed_in_scene_id` on each record | **Right default-deny safety, wrong placement.** Reveals belong on beats and should be derived. |
| Uncertainty / confidence | Status only. `confidence` exists only on diagnostics | **Correct restraint.** Numeric confidence on canon would be false precision. |
| Provenance | `source` string + optional `source_kind`/`source_ref`/`derived_from` | **Good intent.** Four fields where one structured field would do, and no content hash for staleness. |
| Motivations, goals, conflicts | Prose | **Correct. Keep them prose.** |
| Causality | Not modelled | **Missing, but cheap.** A typed `because` edge between events with its own status. |
| Themes, motifs | Entities of `kind: theme` | **Fine as entities.** What is missing is *occurrences with meaning* (S7). |
| Setup / payoff | `end_hook` on chapters, per story | **Missing as a general concept.** It is cheap to check deterministically. |
| Character / story arcs | Prose + plotline grouping | **Keep prose.** Plotline membership should be derived (S8). The temporal spec already says a plotline is "not a second copy of events", but the template gives it `event_ids` and `chapter_ids`. |
| POV | Scene `pov_id` (unused in the real story) | **Needed on beats.** It enables deterministic POV-knowledge leak checks. |
| Alternatives / variants | Git branches only | **Gap.** Question options and alternative outlines are the lightweight answer. |

### 3.2 Cross-cutting evaluation

- **Naming.** Field names are consistent (`*_id`, `*_ids`). Predicate strings are free camelCase and unregistered, so `livesAt` and `lives_at` would silently be two predicates. Collection names are plural nouns, which is fine.
- **IDs and references.**
  - Folder name = ID is simple and good, but IDs are unique only per collection. `entities/sugar-cube` and `artifacts.food/sugar-cube` coexist, bridged by `related_entity_id`.
  - `questions.related_id` is a single-valued foreign key to `entities` only. 6 of the 16 editorial question links in the story point at *chapters*, which it cannot express. The story's `scripts/sync-item-references.py` ignores the declaration and guesses the target collection by ID match.
  - Seven IDs collide across collections in Famine's Castle: `concession`, `directors-child`, `girls-school`, `hold-the-line-button` (entity and plotline), `period`, `protagonist` (entity and question) and `sugar-cube`.
  - Chapter IDs embed order (`01-arrival`), so reordering chapters makes IDs lie.
  - There is no rename tool, although an ID appears in folder names, foreign-key fields, prose backticks and generated links.
- **Extensibility.** A strong point, with one hole:
  - Repo-local columns (`end_hook`, `pupil_file_id`, `featured_object_id`) and categories (`artifacts.food`) work without touching StoryGrapher. Schema-declared foreign keys are checked automatically.
  - The same freedom lets a story *weaken* the profile unnoticed (S11). Famine's Castle's definitions dropped the foreign keys on the plotline lists and several template columns, and nothing reports the divergence.
- **Discoverability.** Folder-per-item with READMEs is browsable on GitHub. The price is that YAML records duplicate their `content` into the sibling README.
- **Readability in Git and diff quality.** Record files are small and diff well. Generated `References` blocks written *inside* authored README files undo this:
  - They are 31,234 of the 67,214 content characters StoryGrapher loads (46%).
  - Any graph edit rewrites neighbouring READMEs.
  - StoryGrapher's own skill *requires* a References section in every item README (`SKILL.md`, "Item references and supporting files"). The generator and its marker are story-local.
- **Merge conflicts.** One record per file is conflict-friendly. The weak points are hub lists and generated blocks:
  - Hub lists: plotline `entity_ids`, `chapter_ids` and `event_ids`, and chapter "Planned beats".
  - Generated blocks: two branches that each add a link to `protagonist` both rewrite `entities/protagonist/README.md`.
- **Validation and referential integrity.** StoryGrapher checks declared foreign keys and required fields, and inGitDB checks types and foreign keys. The two tools duplicate foreign-key logic. In the reviewed environment an outdated inGitDB checked nothing, and nothing detected that (see §4, S9).
- **Schema evolution.** At v0.1.0 the loader already carries three compatibility paths: the legacy `data/` directories, the `$records` default and the hard-coded `REFERENCES` table (`cli.py:14-21,56-61,71`). Layouts changed three times in two days of StoryGrapher history (`data/$records` → root → item folders). This is the cheapest moment to drop compatibility and freeze a layout.
- **AI-agent compatibility.** The skill is thoughtful. The CLI is read-only, JSON-only and silent on unknown IDs (§5). Agents therefore fall back to `rg` and whole-file reads, which is the behaviour StoryGrapher exists to avoid.
- **Querying.** There is one traversal: a one-hop neighbourhood from entity IDs. There are no reverse references for non-entity records, no timeline, no "who knows", no impact query and no way to query hypothetical changes.
- **Derivation.** Several stored things are derivable. Some have already drifted (S3); the rest are maintained by hand (S8, §11):
  - plotline `chapter_ids` and `event_ids`;
  - event `order`;
  - scene and beat order;
  - `revealed_in_*`;
  - generated References;
  - the YAML record's README copy of `content`.

## 4. Famine's Castle as a stress test

The findings below are *model* findings exposed by the story. Findings about the story's own data (inconsistencies, gaps) are in the [companion report](https://github.com/trakhimenok/famines-castle/blob/main/analysis/storygrapher-review.md).

### S1. The story is about information asymmetry, and none of it is structured

The premise is an institution that runs on who knows what: informants, rewards for reports, "sources are rarely disclosed", and a director who "needs everyone to believe information *might* reach him". The repository contains:

- a pupil file and a Lisa-based relationship database that are explicitly *the director's beliefs*: "Treat these as Kelleher's hypotheses, which can be incomplete or wrong" (`artifacts/pupil-files/cian-byrne`);
- a sugar-cube custom Kelleher "may know" about, and a button whose meaning he does not understand ("Preserve this blind spot", `questions/director-button-knowledge`);
- a scar story that "first arrives as gossip" and that the director later *misreads* ("proof the man learned his lesson");
- a sister's enrolment hidden from the protagonist and the reader until Chapter 22;
- an alumni gallery that "celebrates successes; casualties missing";
- a school that *claims* "no physical forcing of eating" and a director who *claims* "no one gets harmed here".

The graph holds **zero `knowledge` records**. Every one of these facts lives in prose instructions to agents ("Do not put Cian's private vomiting memory in this file unless someone later learns it from him"). There are three reasons:

1. **Cost.** A single knowledge statement needs a `facts` record, a `knowledge` record and an acquisition `events` record. In this layout that is six files including READMEs.
2. **Polarity.** `knowledge` can only say "X learns true fact F at event E". It cannot say *unaware*, *suspects*, *believes something false*, *claims publicly* or *misreads*.
3. **Truth is conflated with assertion.** `facts` has no holder, so a claim can only be smuggled in as a predicate: `no-force-claim` (predicate `claim`) and `director-claimed-distinction` (predicate `proposedSelfJustification`). Whether "no physical forcing" is *true* in the story is a separate, open question that cannot be recorded.

This is the single most important finding. The proposal is in §10, M2.

### S2. An event is forced to be a presentation unit

`events` requires `chapter_id` and `order`, so every world occurrence must be placed in a chapter. The story shows this breaking:

- `director-records-first-refusal`: "This event happens after the refusal; *its chapter placement is a proposed reveal point*." The author is using `chapter_id` to mean "where the reader sees it", which destroys "when it happens".
- `past-food-vomiting` is two things in one record: an earlier incident whose timing is undecided (world) and Cian remembering it at the first supper (presentation). It carries `action: remembers`, `frame: flashback` and `physical: true`.
- The source bible's own example of the distinction is off-page backstory: "the director's child underwent an early version of the program = event; the protagonist discovers an old photograph = scene". Such an event has no chapter, but `chapter_id` is required.
- `frame` is defined on *both* events and scenes, so it is unclear which layer owns it. Famine's Castle put it on the presentation layer: before `cbff934`, `scenes/arrival-crossing` and `scenes/sugar-cube-handoff` carried `frame: flashback`. Only one event, `past-food-vomiting`, ever carried a frame, and it still does. The presentation layer is the right owner, and the schema should make it the only one.
- Event `order` is used as a presentation coordinate. Chapter 1's four events have `order` 1–4, identical to its beat order, so the event records narrative position, not world order.

### S3. Scenes were tried and rejected. Their structure went into prose

The scenes collection existed until commit `cbff934`, "Keep scene plans inside chapters". The commit gives no reason; `AGENTS.md` now says "Do not create a separate `scenes` collection". The scene bodies moved almost word for word into chapter READMEs. They had also substantially restated their events' `content` (compare the pre-deletion `scenes/director-office` with `events/director-interview`), which is a plausible cost of the two-record design. The replacement is prose convention inside chapter READMEs:

```markdown
### The departing boy's sugar cube

Proposed order: 3 · Presentation: flashback · [Point of view](../../entities/protagonist/README.md) · [Event](../../events/older-boy-passes-sugar-cube/README.md).
```

POV, location, order, frame and the depicted event are now invisible to the CLI. Two problems predate the move and were never caught:

- `03-first-meals` has two beats both at order 1. The structured scenes had the same duplicate (`scenes/director-records-first-refusal` and `scenes/harder-next-day-ticket`, both `order: 1`), and StoryGrapher has no order-uniqueness check. The chapter leaves the director beat's placement open ("If this scene appears on the page …"), so the duplicate may be deliberate. Either way, a stored order number cannot express "placement undecided".
- Event `order` has two meanings. For 17 of the 19 bible-derived events it copies the chapter number (`order: 15` in chapter 15). New events use a per-chapter index.

**Lesson.** Keep the separation the source bible insisted on, but make the presentation layer cheap enough that it stays structured. Order should come from position, not from numbers, and a beat whose placement is undecided should be able to say so.

### S4. There is real chronology, but no dates, so every chronology check is dormant

AGENTS.md says "do not invent dates to fill blanks". The era is "late summer 1983, proposed". `world_at` accepts only a full ISO date: `date.fromisoformat("1983-08")` raises, so `invalid_world_date` would fire. The story nevertheless has firm ordering:

- the sugar cube is handed over *before* the director interview;
- the report is recorded *after* the refusal;
- the harder ticket comes *the next day*;
- the vomiting happened *before arrival* (gap unknown);
- the button ritual is created *before* the departure handoff.

None of this can be expressed, so `world_time_reversal`, `invalid_temporal_range` and every death or destruction rule are inert on the real story. The Ashes sample, where everything has a date, hid this.

Chapter 1 is also a good test case for relative time. Its two flashbacks are presented in reverse world order: the crossing memory (beat 2) comes before the pier handoff (beat 3), although the handoff happens before the boat leaves.

### S5. The story's real hard constraints are existence windows, not deaths

Nobody dies in Famine's Castle. The constraint agents most need to respect is "**the button ritual does not exist before `button-ritual-created`**". It is restated in about 12 prose locations across entities, events, plotline, questions, character profiles, plans and chapters. The same pattern covers "Cian has never touched a computer before the Lisa" and "no pupil reports before staff reports". A generic *lifespan* (an entity or state exists from event A until event B) covers deaths and destructions as special cases. It also turns these 12 prose warnings into one checkable record.

### S6. Relationships change gradually, but the model only has static edges

The editorial analysis asks for "one friendship [as] the spine of Book 1 … formation, fracture and repair". The source bible modelled it as `changes: [{event: food-trade-betrayal, state: distrust}, {event: collective-hunger-strike, state: solidarity}]`. StoryGrapher offers `protagonist-friend: friendOf, proposed`, one static edge. Representing fracture and repair takes several unlinked relationship records, and the question "events affecting this relationship" has no answer. Related gaps:

- The director's *perceived* relationship map (who he thinks is friends with whom) needs the same holder mechanism as S1.
- `siblingOf` is symmetric and `parentOf` has an inverse; the format cannot declare either.

### S7. Motifs change meaning. The occurrences deserve structure, the meaning does not

"Hold the line" moves from obedience to private discipline to solidarity. The editorial review's revision experiment is literally "Track what each boy believes 'hold the line' means in each scene." The motif is an entity (`hold-the-line`, kind `theme`), but its *occurrences* cannot be listed. Structuring *which beats use it* is deterministic and cheap. The *meaning* at each occurrence should stay one line of prose, because judging whether the shift lands is interpretive. This lets an agent send an LLM a few hundred characters (six occurrences in order) instead of 22 chapters.

### S8. The same link is stored in several places, so it can drift

- Plotline `hold-the-line-button` stores `entity_ids`, `chapter_ids` and `event_ids`. The chapter list is fully derivable from the events' chapters. It is consistent today (7 chapters, 10 events), but only because it is maintained by hand.
- Events can also carry `plotline_ids`, the other direction of the same link. No event in Famine's Castle sets it, so a query from an event to its plotline misses it.
- `sync-item-references.py` adds a third representation. It mines prose for path mentions and includes a hand-written `EDITORIAL_REFS` table of 23 links that exist only in a Python dictionary in the story repository.

Stored order numbers are already inconsistent (S3). The plotline lists are a risk that has not materialised yet.

### S9. Two tools, duplicated logic, no version guard, one silent pass

The documented workflow is "run `ingitdb validate` and `storygrapher validate`". On the reviewed VM:

- `ingitdb validate --path .` reports "All 0 records are valid" for every collection and exits 0.
- `ingitdb select --from=events` returns nothing.
- StoryGrapher's own loader reads 124 records.

The installed inGitDB binary (built 2026-07-16, "version unknown") predates the `records_dir: '.'` layout, which needs v0.67.0. The round-1 reviewer built inGitDB from the local `ingitdb-cli` clone (v0.67.0 plus two commits, `a5c3002`). It loads every record and flags the same broken foreign key as StoryGrapher. **The parsers agree once the version is right.** The defects are elsewhere:

- nothing declares or checks the minimum inGitDB version;
- a zero-record pass is reported as success;
- foreign-key checking is implemented twice.

The skill already warns agents to "check record counts so an accidentally skipped collection does not pass unnoticed". That is a manual guard on a failure the tools could detect themselves. With the outdated binary, type checks (`order: int`, `world_at: date`) were not performed at all.

### S10. Duplication has a measurable cost

- **Age.** The protagonist's age appears in 9 files: the fact, the entity, the event `content` and its README copy, the chapter record, the draft and three character documents. The draft's "eleven" is legitimate prose; the other 8 are planning restatements. Commit `855eaf6` moved the age from "11–12" to 12 in 6 files without touching the structured fact (still "about 11–12"). Commit `b79863f` moved it from 12 to 11 in 8 files, including the fact.
- **Ticket mechanic.** The first-meal ticket mechanic is narrated in `food-economy`, three events, two chapter records, `questions/food-rules`, two food artifacts, the director's plan and the protagonist's plan.
- **Boilerplate.** "Candidate progression, not settled canon." is repeated in 19 event `content` fields and their READMEs (38 occurrences). The status field already says `proposed`.

### S11. A story can silently weaken its own schema

Compared with the StoryGrapher templates, Famine's Castle's collection definitions dropped:

- the `foreign_key` declarations on plotline `entity_ids`, `chapter_ids` and `event_ids` (now `type: any`);
- `participant_ids`, `plotline_ids` and `scene_id` on events;
- `aliases` on entities;
- `revealed_in_*` on facts.

On a copy of the story, adding a dangling `event_ids: no-such-event` to the plotline makes `storygrapher validate` return `[]` with exit 0. Only the story's own `validate-story.py` catches it, which is why that script exists. This also defeats the spec's acceptance criterion `participants-and-plotlines` ("Missing participant or plotline references are deterministic errors"). Schema-driven integrity is only as strong as the schema, and nothing compares a story's definitions against the profile it claims to use.

### Where the model works elegantly (preserve)

- **Role IDs with provisional names.** `protagonist` is "Cian Byrne" with `name_status: proposed`, and `director` is "Eamon Kelleher". Names changed and IDs did not. This is exactly right for fiction in development.
- **Questions as guardrails.** 19 questions with "Do not infer an answer" and "Working direction: …" are the most useful records in the repository for an agent. They stop an agent from filling gaps.
- **Schema-driven extension.** `pupil_file_id` → `artifacts.pupilfiles` and `featured_object_id` → `entities` were added by the story and checked by StoryGrapher's generic foreign-key pass without any code change. `end_hook` on chapters is a story-specific convention that fits the format. The flip side is S11.
- **World versus narrative separation as an idea.** The sugar-cube handoff is presented as a Chapter 1 flashback although it precedes the interview. The author reached for exactly the distinction StoryGrapher offers. The problem is only that it cannot yet be expressed without dates (S4).
- **Status discipline.** No bible-derived event was promoted to canon over the story's short history. The only `canonical` fact is the age, and it carries an explicit author decision.

## 5. The CLI

### 5.1 Surface and conventions

| Aspect | Current | Assessment |
| --- | --- | --- |
| Commands | `validate`, `context`, `explain`, `knowledge` | Small and coherent, but read-only. No `show`, `refs`, `timeline`, `impact` or `check` for hypothetical changes. |
| Invocation | `python3 -m storygrapher --project PATH` with `PYTHONPATH` | `pyproject.toml` defines a `storygrapher` console command, but it is not installed on the VM where the story lives. The fleet's other CLIs are single Go binaries with `install`/`upgrade`/`skills sync`. |
| Output | JSON always. Pretty-printed, or compact when `--char-budget` is set | JSON is right for automation. Agents read Markdown more cheaply (CodeGrapher defaults `node` to Markdown with a JSON metadata fence). The format switching on `--char-budget` is surprising. |
| Exit codes | `validate`: 0/1/2. Others: 0/2 | Good for `validate`. `context` exits 0 on unknown IDs (see below). |
| Errors | Message on stderr, exit 2 | `context Cian nonexistent-id` returns `total_records: 0`, exit 0. Unknown IDs pass through silently (`cli.py:283`), and "Cian" does not resolve because only the ID, the full name or explicit aliases match. |
| Diagnostics shape | `{code, severity, entity, proposed_event, conflicts_with, message}` + extras | Legacy story shape reused for generic issues: `unknown_reference` puts the record ID into `proposed_event`. |
| Writes | `ingitdb insert --data=$'---\nkind: …\n---\n…'` or hand edits | Awkward for agents. No validate-before-write, no batch or patch, no dry run. |

### 5.2 `context` on a real hub

`context protagonist` returns 41,051 bytes: 51 records, 22 of the 30 events, and 17 of 22 chapters.

- 8,929 characters were already truncated by the 2,000-character per-record cap.
- Of the 25,188 `content` characters returned, 8,731 (about 35%, or about 21% of the bytes) are generated References text, excluding the start markers. `read_record` keeps the whole body as `content` (`cli.py:40`). Events carry none, so the share is highest on entities and chapters.
- Questions: 0 returned. None of the 19 questions has `related_id: protagonist`; the three that set it all point at `director`.

With `--char-budget 8000`, the budget loop drops collections in reverse declaration order: questions, plotlines, knowledge, scenes, events, facts, relationships, chapters, entities (`cli.py:286,363`). The result keeps **5 entity profiles and 1 chapter and drops all events, facts and relationships**. The structured, checkable data goes first and prose goes last, which is the inverse of what an agent needs.

For a leaf node (`context sugar-cube`) the output is tight and useful. The one-hop design is sound for leaves and wrong for hubs.

### 5.3 Agent workflows

| Workflow | Today | Rating |
| --- | --- | --- |
| Everything known about a character | `context protagonist`: 41 KB, boilerplate-heavy, misses non-entity incoming references (pupil file, questions without `related_id`) | Awkward |
| What a character knows at a scene | `knowledge X --at-world-event E` needs knowledge records (0 exist) and world dates (0 exist). No scene-level query. | Impossible on the real story |
| All relationships of a character | Via `context`, or two `ingitdb select` queries (both directions). inGitDB currently sees 0 records. | Easy in principle, broken in practice |
| Events affecting a relationship | No link from events to relationship change | Impossible |
| Does a proposed scene contradict facts? | Write files into the repository, then validate. The only rules are death, destruction and time reversal. | Awkward and mostly impossible |
| Add facts found in prose | `ingitdb insert` with escaped front matter, or hand-written files. No source span. | Awkward |
| Update the graph after editing a chapter | No diff-aware command. The skill prescribes `rg` and manual edits. | Awkward |
| Validate references and chronology | References: yes (StoryGrapher only). Chronology: dormant without dates. | Partial |
| Unresolved or contradictory facts | Open questions via `ingitdb select`. Contradictions: no functional predicates, so none are detected. | Partial / impossible |
| Provenance of a fact | `explain facts/X` returns the source string. Entities, relationships and knowledge are rejected. | Easy but shallow |
| Events between two story-time points | No timeline command. World dates absent. | Impossible |

## 6. Deterministic logic versus AI

| Operation | Class | Notes |
| --- | --- | --- |
| Reference integrity, ID uniqueness (global), required fields, types | Deterministic validation | One command, one verdict. Fail loudly on zero-record collections. |
| World-order consistency (cycles, `before`/`after` versus dates) | Deterministic inference | Partial order plus interval dates, three-valued answers. |
| Lifespans (acts before creation, after death or destruction) | Deterministic validation | Replaces verb lists and `physical`. |
| Reader-reveal order (a beat relies on a fact before any beat reveals it) | Deterministic validation | Needs beats with `reveals`/`uses`. |
| POV knowledge leak (the POV holder's stance at the beat's world time ≠ knows) | Deterministic validation | Needs the holder model (M2). High value for this story. |
| Setup before payoff; unpaid setups at "draft complete" | Deterministic validation | Cheap once promises exist. |
| Functional-predicate contradictions (two truths for `ageAtStart`) | Deterministic validation | Needs a small predicate registry. |
| Canonical record depending on a proposed record | Deterministic warning | Status monotonicity. |
| Everything about X, who knows Y at Z, timeline between A and B, impact of changing F | Graph queries | Deterministic and budgeted. Ranked by edge type, not text similarity. |
| Plotline membership, chapter lists, reverse links | Derived | Never stored. |
| Extracting candidate facts, entities and mentions from prose | AI-assisted | Output is always `proposed`, with a source span and content hash. |
| Whether prose contradicts recorded facts | AI-assisted, deterministically scoped | The graph selects the facts about entities mentioned in the chapter. The LLM checks only those. |
| Is a reaction psychologically credible? Does a motif shift land? Is a hint subtle enough? | Inherently interpretive | Keep in the skill and label as AI judgement. |

**Where the model cuts LLM context.** "Can Kelleher refer to the button's meaning in the ch. 20 beat?" today needs the director profile, the plan, a question body and several chapters, tens of kilobytes. With holder stances (M2) and beats (M1), it is one query: `knows director --at beat:directors-smile --about button-meaning` → `unaware (author direction; until: none)`. That is a few hundred bytes, with no LLM needed. The motif occurrence list in S7 is the analogous case for interpretive work: the LLM still judges, over a much smaller input.

**Where determinism would be counterproductive:**

- scoring motivations, arcs or "credibility";
- a formal logic of themes;
- a verb ontology such as `physical`;
- a full event-sourced world state for every attribute;
- numeric confidence on author canon.

Each of these either fabricates precision or makes authoring heavier than the value it returns.

## 7. Scale

| Scale | What breaks first |
| --- | --- |
| Short story | Nothing. The overhead of folder-per-item is the main cost. |
| 100k-word novel (~80 chapters, ~300 beats, ~500 facts) | File count doubles with READMEs for YAML records. Generated References rewrite O(neighbours) files per edit and collide in merges. Hub context (protagonist) runs to hundreds of KB. The `rg`-based correction propagation becomes unreliable. |
| Trilogy | `chapter.number` as the global narrative coordinate has no book scope. Role IDs (`protagonist`, `director`) become ambiguous without cheap renames. |
| Large universe, hundreds of characters | Per-collection ID uniqueness already produces 7 cross-collection collisions in a 22-chapter outline. Short prose links and tools that guess collections (the story's sync script) break on them. The in-memory reload of every YAML file per command (fine up to ~10k records) will want an index. |
| Multiple authors or agents | Status plus branches works. Hub lists (plotline arrays, chapter beat lists) and committed generated content are the conflict hot spots. |
| Continuous AI updates | Without content-hash provenance, AI-extracted facts cannot be invalidated when their source chapter changes. |

Hard-to-reverse choices, in order of risk:

1. **Committing generated content inside authored files.** Every repository that adopts it accumulates it.
2. **Event-as-presentation (required `chapter_id`/`order`).** Every event written today encodes the conflation.
3. **The single `status` ladder.** Every record carries it, and its meaning is being redefined per repository.
4. **Per-collection ID namespaces.** Prose links and short references depend on uniqueness.
5. **The Python re-implementation of inGitDB loading.** It agrees with a current inGitDB, but two implementations of layout and foreign-key semantics must evolve in lockstep, and nothing enforces the version pairing (S9).

Performance is not a concern yet. None of these is a performance issue; all are format commitments.

## 8. Assumptions, classified

| # | Assumption | Class | Reasoning |
| --- | --- | --- | --- |
| A1 | The Git repository is the database; no hosted store | **Strong, preserve** | Author ownership, review, branching and offline use. |
| A2 | The author is the canon authority; AI output starts `proposed` | **Strong, preserve** | The central trust contract. It held over the real story's short history. |
| A3 | The CLI makes no semantic claims; AI concerns are labelled | **Strong, preserve** | Keeps deterministic output trustworthy. |
| A4 | Unknown is not false (three-valued temporal answers) | **Strong, preserve** | Prevents invented chronology. |
| A5 | IDs are stable and independent of display names | **Strong, preserve** | Proven by provisional names in the real story. |
| A6 | inGitDB is the storage and schema substrate | **Reasonable, keep flexible** | A good convention. Operationally the weakest link today (S9). StoryGrapher must own its integrity verdict. |
| A7 | One-hop neighbourhood is the context unit | **Reasonable, keep flexible** | Right for leaves, wrong for hubs. Needs typed traversal and ranking. |
| A8 | Generic primitives should serve non-fiction later | **Reasonable, keep flexible** | Fine as layering. It should not drive design now. |
| A9 | Profiles must not duplicate facts | **Reasonable, but unenforced** | Needs tooling (references in prose, impact) to hold. |
| A10 | Facts are free subject/predicate/value strings | **Questionable** | Degrades into tags. Needs an optional predicate registry. |
| A11 | One `status` ladder captures authority and truth | **Questionable** | Conflates authorial maturity, lifecycle and in-world epistemics. |
| A12 | Knowledge is a separate knower → fact → event collection | **Questionable** | Too heavy, positive-only, unused. |
| A13 | Scenes are separate optional records | **Questionable** | The right concept at the wrong weight. Dropped in practice; the reason is unrecorded. |
| A14 | Narrative order is chapter number + event order | **Questionable** | Stored numbers drift. Position should be the order. |
| A15 | World time is a full ISO date | **Likely wrong** (as the only form) | No partial dates, no relative order. The real story has none. |
| A16 | Every event belongs to a chapter | **Likely wrong** | Off-page and backstory events, reveal-point misuse (S2). |
| A17 | Story rules = English verbs + `physical` | **Likely wrong** | Replace with lifespans and participant roles. |
| A18 | Generated References may live inside the record file (the skill requires a References section) | **Likely wrong** | 46% of loaded content, diff and merge noise. |
| A19 | CRUD belongs to inGitDB; StoryGrapher only reads | **Questionable** | Agents need validated writes and hypothetical checks. |
| A20 | Categories are separate collections (`artifacts.food`) | **Questionable** | Splits identity (sugar cube). Moving category changes IDs. |

## What StoryGrapher Gets Right

These are concrete decisions worth protecting during any redesign.

1. **The repository is the database, in plain files.** It solves opaque AI memory and lost context: everything is reviewable, diffable, branchable and author-owned. *Preserve as-is.* It is also what makes the rest of this review actionable, because every finding here can be verified by reading files.

2. **Stable IDs decoupled from names.** It solves renaming during development. Famine's Castle changed names freely (`name_status: proposed`) without touching links. *Preserve as-is, and add a `rename` command so that choosing a poor ID is cheap to fix.*

3. **World time versus narrative order, with "unknown" as a real answer.** It solves the flashback, delayed-reveal and false-chronology problems. The spec's rule that chapter order never breaks a world-time tie (`temporal-graph-context`) is exactly right. *Preserve conceptually.* The representation needs partial and relative time (S-1) and must make presentation the only owner of `frame` (M1).

4. **Authority and provenance on assertions.** `status` + `source`, "an inference starts proposed", and the author decides. It solves AI drift into canon. It held over the story's short history: no bible-derived event was promoted. *Preserve conceptually; split the axes (M3).*

5. **The deterministic/semantic boundary.** The CLI makes no semantic claims, AI findings carry labels and confidence, and a saved rationale can suppress only warnings, never integrity errors (`cli.py:237`). This solves the "the tool said it's fine" failure. *Preserve as-is.* It is the best principle in the project.

6. **Schema-driven integrity.** Foreign keys come from collection definitions, not code. It solves extension without forking: `pupil_file_id` was checked the day the story added it. *Preserve conceptually.* Its value depends on the story's schema not quietly diverging from the profile (S11), and on a version-checked single verdict (S9).

7. **Bounded context with explicit truncation metadata.** An agent knows what it did not see (`truncated_count`, `content_truncated_chars`). This is the same principle CodeGrapher's bounded traversal reached independently. *Preserve.* Fix the priority order and ranking.

8. **Questions as first-class records.** They solve the problem of agents filling gaps with invention. The most-used and most-protective collection in the real story. *Preserve, then strengthen:* multi-target `about`, options, and a `resolved_by` link (§10, S-5).

9. **Default-deny reader visibility.** Under `--at-chapter`, anything not explicitly revealed is hidden and entity profiles are reduced to identity fields. It solves spoiler leakage into planning context. *Preserve the default.* Derive reveals from beats so the default is not also a burden.

10. **The correction-propagation discipline in the skill.** "State the changed claim and its authority, find the neighbourhood, update every projection, search again for the superseded text." It solves stale prose. *Preserve the workflow.* Much of its manual work should become `impact` and `refs` queries.

11. **Markdown for descriptive records.** It solves authoring comfort: profiles and chapters read naturally on GitHub. *Preserve.* Consider making every record Markdown with front matter (§11) rather than pairing YAML with README.

## 10. Proposed improvements

Every M and S recommendation below states its problem, example, change, benefits, costs and migration; Defer items are one-line notes. Examples use Famine's Castle IDs. The experiments (E1–E7) use a shorter set of fields: problem, example, what to try, what success looks like, cost and migration.

### Must address now

These are foundational. Each one encodes a mistake into every record written from now on.

#### M1. Separate world events from presentation. Beats are ordered by position

- **Problem.** `events.chapter_id` and `events.order` are required, so every world occurrence is also a presentation slot (S2). `frame` is defined on both events and scenes, so neither layer clearly owns it. The scenes collection was dropped in practice, and its structure became prose that no tool can check (S3).
- **Example.**
  - `director-records-first-refusal` uses its chapter as a "reveal point".
  - Chapter 1's event `order` values (1–4) duplicate its beat order.
  - The flashback frames of `arrival` and `older-boy-passes-sugar-cube` were structured on scenes and are now prose.
  - Chapter 3 has an undecided beat placement that can only be written as a colliding "order 1".
- **Change.**
  - An **event** is a world occurrence: participants with roles (S-3), location, world time (S-1) and status. `chapter_id` and `order` become optional and deprecated. `frame` is removed from events.
  - A **beat** is a presentation unit and the only owner of `frame`, `pov`, `location`, `depicts`, `reveals` and `uses`. Its position in its chapter's beat list *is* narrative order. `placement: undecided` marks a beat that has no position yet.
  - A beat has two times:
    - **narrating time**, when the telling happens in the world. It defaults to the depicted event's time; for a flashback it is the anchor moment. `sugar-cube-memory` is narrated during `director-interview` but depicts the pier handoff.
    - **depicted time**, the time of the events in `depicts`.

    POV-knowledge checks use narrating time, because a remembering character knows what they know *now*. Lifespan checks use depicted time.
  - Beats are declared in the **chapter planning record** (`chapters/<id>/README.md`), not in manuscript prose. The planning record's "Planned beats" headings carry the beat IDs. The validator checks that the declared beats and the headings match 1:1.
  - Chapter order comes from one outline file, not from `number` or ID prefixes.

  ```yaml
  # chapters/arrival/README.md front matter (proposed; syntax to be settled with E6)
  title: Mr Kelleher's Office
  beats:
    - id: office-welcome
      pov: protagonist
      location: castle
      depicts: [director-interview]
      reveals: [lisa-gift-claim]
    - id: crossing-memory
      frame: flashback
      narrated_during: director-interview
      depicts: [arrival]
    - id: sugar-cube-memory
      frame: flashback
      narrated_during: director-interview
      depicts: [older-boy-passes-sugar-cube]
    - id: wrong-ticket
      depicts: [cheesecake-ticket-refused]
      sets_up: [ticket-condition]
  ```

  ```yaml
  # outline.yaml (proposed): the only place chapter order is stored
  chapters: [arrival, first-ticket, first-meals, trolley-line, …]
  ```

- **Benefits.**
  - No order numbers to drift or collide, and undecided placement is expressible.
  - Reordering chapters is a one-line move. Chapter IDs stop encoding numbers.
  - Beats become queryable for POV, reveals, uses and motifs, which unlocks the checks in §6.
  - There is no second file per scene.
- **Costs.**
  - A parser for beat lists and the heading check.
  - Beat lists are per-chapter hub lists: two agents editing one chapter's plan can conflict. That is accepted, because a chapter plan is a natural unit of work. `outline.yaml` is a second, small hub (one line per chapter).
  - Nested front matter must stay readable in diffs. **E6 tests this before M1's syntax is fixed**; a per-heading metadata line is the fallback.
- **Migration.**
  - Mechanical for Famine's Castle: each "Proposed order · Presentation · POV · Location · Event" line maps to beat fields.
  - Event `chapter_id` becomes a derived "first depicted in" value until removed. Event `frame` moves to the depicting beat.
  - The Ashes sample's five chapters are rewritten.

#### M2. One assertion primitive with perspectives and in-world truth. Merge `knowledge` into it

- **Problem.** Claims, beliefs, suspicions, rumours, mistaken beliefs and ignorance cannot be represented. `knowledge` is heavy and positive-only. Truth and assertion are conflated (S1).
- **Example.** The real asymmetries in Famine's Castle:
  - Kelleher is unaware of the button's meaning (author: "Preserve this blind spot").
  - Kelleher's pupil database holds his hypotheses from staff reports.
  - The parents know about the sister's enrolment; Cian learns it, perhaps, at the sister reveal.
  - The school claims "no physical forcing", and whether that is true is open.
  - The director's child is the bible's case of "rumors, photographs and conflicting accounts".
- **Change.** A fact states a proposition once, and perspectives attach to it. In-world `truth` is separate from the authorial `status`, and it distinguishes four cases:
  - `true`, `false`;
  - `undecided`: the author has not decided yet (a planning state);
  - `ambiguous`: the story deliberately never settles it (a narrative design). The source bible asks agents to "preserve intentional ambiguity".

  ```yaml
  # facts/button-meaning/record.yaml
  subject: hold-the-line-button
  predicate: signifies
  value: solidarity among Cian's group
  truth: true
  status: proposed
  source: {ref: questions/director-button-knowledge}
  held_by:
    - {who: protagonist, stance: knows, from: button-ritual-created}
    - {who: close-friend, stance: knows, from: button-ritual-created}
    - {who: director, stance: unaware}      # author direction: preserve this blind spot
  ```

  ```yaml
  # facts/no-physical-forcing/record.yaml (replaces facts/no-force-claim)
  subject: boys-school
  predicate: forcesEating
  value: false
  truth: undecided          # author decision J1 in the Famine's Castle report
  status: accepted
  source: {ref: sources/story-repository-spec.md#food-rewards-and-trade}
  held_by:
    - {who: boys-school, stance: claims}
  ```

  ```yaml
  # facts/sister-enrolled/record.yaml
  subject: sister
  predicate: enrolledAt
  value: girls-school
  truth: true
  status: proposed
  held_by:
    - {who: parents, stance: knows}
    - {who: protagonist, stance: unaware, until: sister-reveal}
    - {who: protagonist, stance: knows, from: sister-reveal}
  ```

  - **Stances:** `knows | believes | suspects | claims | denies | disbelieves | unaware`. Each has optional `from`/`until` event bounds and nothing else.
  - A missing stance means "not recorded", not "unaware". `unaware` is an explicit author constraint that validators enforce.
  - **The reader** is a holder derived from beat `reveals`. It is written by hand only for deliberate misdirection (`{who: reader, stance: believes, until: …}`), which the trusted-betrayer arc ("apparent betrayal need not be real") may need.
  - **Mistaken belief** is derived: `believes` on a `truth: false` fact, or `disbelieves` on a `truth: true` fact.
  - **Rumour** is a `believes` or `claims` stance by a group holder on an `undecided` or `ambiguous` fact.
  - The scar story ("proof the man learned his lesson") is the director *presenting* an interpretation. Whether he also *believes* it is an author decision (J8 in the story report), so it is not modelled here.
- **Benefits.**
  - One collection instead of `facts` + `knowledge` + predicate hacks.
  - "Who knows X at beat Y", POV leaks and mistaken beliefs become deterministic queries.
  - The pupil database becomes `held_by: director` stances sourced from staff reports, which is what the story says it is.
- **Costs.**
  - Validator logic for stance windows.
  - Authoring discipline: agents must choose a stance and a truth value, and must ask the author when unsure.
- **Migration.**
  - Each `knowledge` record becomes one `held_by` entry, a mechanical change.
  - **Existing facts get no default `truth`.** Each needs a classification:
    - an in-world proposition (set `truth`);
    - a claim by someone in the world (a stance on a separate proposition, e.g. `no-force-claim`, `public-purpose`);
    - story metadata that is not an in-world proposition at all (`working-title`, `period`), which moves to a story-level record.

    The claim cases are author decisions and are listed in the story report.

#### M3. Split authorial status from in-world epistemics. Use one vocabulary across collections

- **Problem.**
  - **Three vocabularies are in use**, plus a repository-local redefinition:
    - events and facts (`proposed/accepted/canonical/disputed/deprecated`);
    - entities (`planned/candidate`);
    - questions (`open`);
    - the story README redefines `accepted`.
  - **The implementation contradicts its own spec.** The acceptance criterion `statuses-and-diagnostics` requires a "rejected alternative". `context`'s reader filter (`--at-chapter`) excludes `rejected` records (`cli.py:288,316`), but `validate` refuses `rejected` as an event or fact status (`cli.py:184,222`).
  - `disputed` is an in-world state on an authorial axis.
- **Example.** The 38 "Candidate progression, not settled canon." strings show that `status` alone did not feel trustworthy to agents. The README's "`accepted` means … not author-confirmed" shows the ladder being reinterpreted per repository.
- **Change.**
  - One authorial `status` for every record: `idea → proposed → accepted → canonical`, plus `rejected` and `superseded` (with `superseded_by`). Each value has one sentence of definition.
  - Questions keep a separate lifecycle field, `state: open | resolved | dropped`. It records whether a decision is still pending, which is a different axis from how settled the question record is.
  - In-world epistemics move to `truth` and `held_by` (M2).
  - Per-field provisionality: `provisional: [name]` generalises `name_status`.
  - Validators accept exactly this vocabulary everywhere.
- **Benefits.** "Everything still proposed" works across collections. Rejected alternatives become storable, as the spec intends. Status stops being restated in prose.
- **Costs.** Small: a vocabulary table and validator changes.
- **Migration.**
  - `planned` and `candidate` → `proposed`.
  - Question `status: open` → `state: open`, `status: accepted`.
  - `disputed` → `truth: ambiguous` or `undecided`, by author decision.
  - Remove the story README's redefinition and the boilerplate `content` strings.

#### M4. Never write generated content into authored records. Keep one representation per link

- **Problem.**
  - StoryGrapher's skill requires a References section in every item README. Famine's Castle implements it with a story-local generator that writes the section *into the record file*.
  - Those blocks are 46% of the content StoryGrapher loads and about 35% of the `content` characters returned by `context protagonist`. They rewrite neighbouring files on every edit.
  - Links exist in three forms: front-matter foreign keys, backtick prose mentions ("Linked beats: `events/…`") and generated lists, plus a hard-coded `EDITORIAL_REFS` table.
- **Example.** Adding one relationship to `protagonist` rewrites `entities/protagonist/README.md` and every linked item's README. Two branches doing this conflict.
- **Change.**
  - The loader ignores any `<!-- storygrapher:references:* -->` block immediately (a small, safe fix).
  - References are computed on demand (`storygrapher show ID`, `storygrapher refs ID`). If static browsable pages are wanted, they are generated into a separate derived directory, either git-ignored or committed as a regenerable export (CodeGrapher's `codegraph/` pattern). They are never written into a record file.
  - Links that matter are front-matter references. Prose uses one inline syntax: `[[sugar-cube]]` when the ID is unique, otherwise `[[artifacts.food/sugar-cube]]`. The indexer reads these as typed `mentions` edges.
  - Editorial links become `about:` lists on questions (S-5) or prose mentions, not a Python table.
  - The skill's "References section" rule is replaced by "run `storygrapher refs`".
- **Benefits.** Clean diffs, fewer conflicts, 35–46% less text for agents to read, and prose mentions that `impact` can query.
- **Costs.** A reference parser, a skill change, and a one-off cleanup commit per story.
- **Migration.**
  - Delete generated blocks and convert "Linked …: `x`" lines to `[[x]]`.
  - Retire `scripts/sync-item-references.py`.
  - Stories can keep a browsable export if the author wants GitHub navigation.

#### M5. StoryGrapher owns one integrity verdict. IDs resolve unambiguously. Unknown IDs are errors

- **Problem.**
  - Two tools check foreign keys, with no version guard and a silent zero-record pass (S9).
  - A story can drop foreign keys from its schema unnoticed (S11).
  - Seven IDs collide across collections, so short references are ambiguous.
  - `context` accepts unknown IDs with exit 0.
- **Example.**
  - `storygrapher validate` returns `[]` for a plotline pointing at `no-such-event`.
  - `[[protagonist]]` could mean the entity or the question.
  - `context Cian nonexistent-id` succeeds with 0 records.
- **Change.**
  - `storygrapher validate` is the single verdict: types, required fields, foreign keys and story rules, from collection definitions.
  - It prints per-collection record counts and **errors when a collection directory holds item folders but loads zero records**.
  - It checks the minimum inGitDB version whenever it shells out.
  - It **compares the story's definitions against the profile** and warns when a profile foreign key or column has been removed or weakened. A story can opt out explicitly per field.
  - **ID scope:** IDs are unique within a collection, as today. A *bare* reference must be unique across the story; a colliding ID must be typed (`questions/protagonist`). The validator lists collisions so the author can choose to rename.
  - Unknown or ambiguous IDs return `not_found` or `ambiguous` with candidates and a non-zero exit (CodeGrapher's `node` contract).
- **Benefits.** A green result means something. Weakened schemas are visible. Prose links are unambiguous without forcing seven renames.
- **Costs.** Moderate: type checks for the column types in use, the profile diff, and the collision index.
- **Migration.** No forced renames. Bare references to the 7 colliding IDs must become typed. `sugar-cube` is a separate *identity* question for the author (story report J3), not an addressing problem.

#### M6. Decide the implementation substrate before the format hardens

- **Problem.**
  - StoryGrapher is a 456-line Python module that re-implements inGitDB layout loading and foreign-key checks.
  - inGitDB, CodeGrapher, SpecScore and WB are Go binaries with shared install, upgrade and skills-sync conventions.
  - StoryGrapher is not installed on the VM where the story lives.
- **Example.** S9: the Python loader read the new layout while the installed inGitDB read nothing, and neither tool noticed the mismatch.
- **Change (decision needed).**
  - (a) Port to Go now and consume inGitDB's record loading as a library.
  - (b) Stay in Python and make `ingitdb validate --json` the single source of loaded records.

  **Recommendation: (a).** The precondition is verified: inGitDB v0.67.0 is built on importable Go modules, `github.com/ingitdb/ingitdb-go/ingitdb` v0.7.0 (with `RecordsDir`, Markdown support and a validator package) and `github.com/ingitdb/dalgo2ingitdb` v0.6.0; `main` has since moved to v0.7.3 and v0.6.1.
- **Benefits.** One implementation of layout and foreign-key semantics. The fleet install and upgrade path. The same binary on every machine. The 24 existing tests become a parity suite.
- **Costs.** One focused port, cheapest now at 456 lines. Losing Python's quick-scripting convenience for story-local checks (these can remain scripts).
- **Migration.** None for story repositories.

### Should improve soon

These are important but do not block experimentation.

#### S-1. Relative and partial world time

- **Problem.** Only full ISO dates are accepted. The real story has firm ordering and no dates, so every chronology rule is inert (S4).
- **Example.** `older-boy-passes-sugar-cube` before `director-interview`; `harder-next-day-ticket` one day after `first-supper-refusal`; the Chapter 1 flashbacks in reverse world order.
- **Change.**
  - `when:` accepts a partial ISO date (`1983`, `1983-08`, `~1983-08`).
  - `after:` and `before:` take event references with an optional ISO-8601 gap (`{event: first-supper-refusal, gap: P1D}`), plus `same_day_as`.
  - The validator builds a partial order, detects cycles and date/order conflicts, and answers every comparison as `before | after | unknown`.
- **Benefits.** Every chronology rule becomes live on a story that refuses to invent dates. `timeline` becomes possible.
- **Costs.** A small interval-plus-DAG solver, and tests for partial-date comparison.
- **Migration.** Additive. `world_at` remains as an alias of `when` with full precision.

#### S-2. Lifespans replace verb rules and `physical`

- **Problem.** Story rules are hard-coded English verbs plus a boolean on every event (A17). The story's real constraints are existence windows (S5).
- **Example.** "No button ritual before `button-ritual-created`" is restated in about 12 places, and no tool can check it.
- **Change.**
  - `exists: {from: event, until: event}` on any entity or stateful fact.
  - Rule: an event participant with role `agent` or `present`, or a beat whose depicted time falls outside the entity's lifespan, is an error unless the beat's `frame` is non-factual (dream, imagined, hypothetical). Flashbacks are checked like any other beat. Death is `until: <death event>`; destruction is the same for an object; restoration opens a new window.
- **Benefits.** One generic rule replaces three verb-specific ones and a required boolean. The button constraint becomes checkable.
- **Costs.** A lifespan evaluator on top of S-1. Rewriting the death and destruction tests in terms of lifespans.
- **Migration.** `physical` is ignored, then removed. `dies`/`destroyed`/`restored` events are converted to lifespans by a script.

#### S-3. Participant roles on events

- **Problem.** A single actor/action/target triple misfits most real events, and `participant_ids` has no roles.
- **Example.** `cheesecake-ticket-refused`: the actor is the protagonist, the action is `offers` and the target is the concept `food-economy`. The refusing attendant is not an entity. `trolley-line` has no actor.
- **Change.** `participants: [{who: attendant, role: agent}, {who: protagonist, role: patient}, {who: cheesecake, role: object}]` replaces `actor_id`, `target_id` and `participant_ids`. A small role vocabulary (`agent`, `patient`, `object`, `present`, `mentioned`) with free extension.
- **Benefits.** Lifespans (S-2) and "events involving X in role R" become precise. There is no false target.
- **Costs.** Schema and loader changes; `context` traversal updated.
- **Migration.** Mechanical: actor → agent, target → patient or object, participants → present.

#### S-4. Relationship state timelines and a predicate registry

- **Problem.** Relationships are static edges with no symmetry or inverse (S6).
- **Example.** protagonist ↔ close-friend moves from forming, to the trade, to suspected betrayal, to collective refusal; today it is one `friendOf, proposed` edge.
- **Change.**
  - A relationship is a pair plus `states: [{from: event, labels: [friendship, trust], note}]`.
  - An optional `predicates.yaml` declares `symmetric`, `inverse` and `functional`. The validator warns on unregistered predicates once a registry exists.
- **Benefits.** "Events affecting this relationship" becomes a query. Functional predicates give contradiction detection (two ages).
- **Costs.** Moderate: a state-timeline schema, registry loading, and `context` changes.
- **Migration.** Existing edges become single-state relationships. The registry is opt-in.

#### S-5. Questions with multi-target links, options and resolution

- **Problem.** `related_id` is single-valued and entity-only. Options and discarded alternatives live in prose. Nothing links a resolved question to its decision.
- **Example.** 16 of 19 questions have no link at all; 6 of their intended targets are chapters. `questions/period` holds "late 1990s → 1983" and its research as prose.
- **Change.** `about: [typed refs]`, `options: [{id, summary, records: [refs]}]`, and `resolved_by: <fact>`. Records that implement a rejected option are flagged.
- **Benefits.** Alternatives stay linked and reviewable. `context` reaches questions. `EDITORIAL_REFS` disappears.
- **Costs.** Small.
- **Migration.** `related_id` → `about: [entities/<id>]`. The story adds `about` for the 16 unlinked questions (author review).

#### S-6. CLI for agents

- **Problem.** The CLI is read-only, JSON-only and silent on unknown IDs. It has no reverse references, impact analysis, timeline or hypothetical check. Budget eviction drops structure first (§5).
- **Example.** Every workflow rated "awkward" or "impossible" in §5.3.
- **Change.** The commands below. CodeGrapher conventions are marked †.

  ```sh
  storygrapher show director                        # record + typed incoming/outgoing refs; Markdown default, --format json †
  storygrapher refs sugar-cube --prose              # reverse refs incl. [[links]] and name/alias mentions in prose
  storygrapher impact facts/protagonist-age         # records, beats, docs to review after a change †
  storygrapher impact --since HEAD~1                # the same for a git diff †(affected)
  storygrapher knows director --at beat:office-welcome [--about button-meaning]
  storygrapher who-knows sister-enrolled --at chapter:sister-reveal
  storygrapher timeline --world --involving protagonist --from arrival --to harder-next-day-ticket
  storygrapher check --overlay proposal.yaml        # validate hypothetical records without writing
  storygrapher add fact --subject protagonist --predicate ageAtStart --value 11 --status proposed --source "…"
  storygrapher apply patch.yaml --dry-run           # batch writes
  storygrapher rename older-boy-passes-sugar-cube pier-sugar-cube   # rewrites refs incl. prose links
  storygrapher context protagonist --focus knowledge,relationships --budget-tokens 3000   # structured first
  ```

  Contracts for all commands:
  - `not_found`/`ambiguous` with candidates and a non-zero exit †.
  - Truncation always reported.
  - Eviction drops prose before structure.
  - `--format md|json` everywhere †.
  - Documented exit codes.
- **Benefits.** Agent workflows move from `rg` and whole-file reads to bounded queries. §5.3 becomes testable.
- **Costs.** The largest item here. Stage it: `show`/`refs`/`impact` first, then `check`/`add`/`apply`, then the temporal queries once S-1 and M2 exist.
- **Migration.** Additive. `context` keeps its flags.

#### S-7. Content-hash provenance for AI-extracted facts

- **Problem.** AI-extracted facts cannot be invalidated when the prose they came from changes.
- **Example.** A fact extracted from `manuscript/chapters/01-arrival.md` ("A former pupil gave it to the school") would survive a rewrite that drops the donor.
- **Change.** `source: {ref: manuscript/chapters/01-arrival.md#L37, hash: <blob-sha>}`. When the span's content changes, `validate` reports `stale_source`. This is CodeGrapher's content-hash freshness applied to extraction.
- **Benefits.** Extracted facts cannot silently outlive their evidence.
- **Costs.** Span hashing, plus span relocation when lines shift (hash the text, then search nearby).
- **Migration.** Additive. Existing string sources are unaffected.

#### S-8. Derived plotlines

- **Problem.** The same membership is stored in up to three places: plotline lists, event `plotline_ids` and generated links (S8). The spec already says a plotline is not a second copy of events.
- **Example.** `hold-the-line-button` hand-maintains 7 chapters and 10 events; no event carries `plotline_ids`.
- **Change.** Events carry `plotlines: [id]`, one direction only. A beat's plotlines are derived from the events it depicts. A plotline's chapters, events and entities are computed.
- **Benefits.** One place to edit, and no drift.
- **Costs.** Small: a derivation in `show`/`refs`.
- **Migration.** A script moves plotline `event_ids` onto events and drops `chapter_ids`. `entity_ids` stays optional for entities that have no event yet.

#### S-9. Setups and payoffs

- **Problem.** Setup/payoff exists only as a per-story `end_hook` field. There is no ordering check and no list of open setups.
- **Example.** Chapter 1's `end_hook` (the refused cheesecake ticket) sets up Chapter 2's condition. The sister reveal needs "two or three quiet clues" that nothing tracks.
- **Change.** Beats carry `sets_up: [promise]` and `pays_off: [promise]`. A promise is an implicit ID or a tiny record. A payoff before its setup in narrative order is an error; open setups are listed on demand.
- **Benefits.** Deterministic checks for a craft concern that authors and agents currently track by memory.
- **Costs.** Small once beats exist (M1).
- **Migration.** Additive. `end_hook` can stay as prose.

### Worth experimenting with

The right design is not yet clear for these. Prototype before specifying.

- **E1. Motif occurrences.**
  - *Problem:* motif meaning shifts are unqueryable (S7).
  - *Example:* "hold the line" in Chapters 4, 16–18.
  - *Try:* `motifs: [{id: hold-the-line, meaning: "…"}]` on beats, on the three scenes the editorial review proposes.
  - *Success:* an agent reviews the phrase's arc from about 1 KB of context.
  - *Cost:* small. *Migration:* additive.
- **E2. Alternative outlines as files.**
  - *Problem:* variants exist only as Git branches.
  - *Example:* commit `1e78467` reordered the opening.
  - *Try:* `outlines/<name>.yaml` over the same beats, with reveal and knowledge checks per outline.
  - *Success:* comparing two openings costs less than a branch.
  - *Cost:* checks run per outline. *Migration:* additive.
- **E3. POV and reader leak checks.**
  - *Problem:* leaks are caught only by reading.
  - *Example:* the director must not "know" the button's meaning in Chapter 20.
  - *Try:* beat `uses: [fact]`, maintained by the author or proposed by AI.
  - *Success:* an acceptable false-positive rate on Chapters 1–3.
  - *Cost:* authoring burden. *Migration:* additive.
- **E4. Prose extraction loop.**
  - *Problem:* facts in drafts are not captured.
  - *Example:* the Chapter 1 draft names people with no records (story report P4).
  - *Try:* AI proposes facts, mentions and unresolved names (CodeGrapher's `UnresolvedReference` idea), all `proposed`, with S-7 provenance.
  - *Success:* precision high enough that reviewing the diff is faster than writing by hand.
  - *Cost:* LLM calls. *Migration:* none.
- **E5. A CodeGrapher scope for story repositories.**
  - *Problem:* `refs`, `impact`, search and MCP would re-implement CodeGrapher machinery.
  - *Example:* CodeGrapher already indexes SpecScore Markdown.
  - *Try:* a minimal `storygraph` scope.
  - *Success:* equal or better `refs`/`impact` quality for less code than a native implementation.
  - *Cost:* coupling to CodeGrapher's release cycle. *Migration:* none. See §12.
- **E6. All records as Markdown with front matter.**
  - *Problem:* each YAML record has a README copy, which doubles files.
  - *Example:* every event folder.
  - *Try:* Markdown-only records, including nested beat lists (M1).
  - *Success:* readable diffs for edge-heavy records.
  - *Cost:* none beyond the migration. *Migration:* a mechanical file rewrite.
- **E7. Arc checkpoints.**
  - *Problem:* arc reviews need whole profiles.
  - *Example:* Cian's want and fear in `characters/protagonist.md`.
  - *Try:* terse `{at: beat, want, belief}` checkpoints.
  - *Success:* smaller context for arc-credibility reviews.
  - *Cost:* authoring. *Migration:* additive.

### Defer

- **Embeddings or vector retrieval.** Exact graph and alias lookup first; measure misses before adding an index.
- **A full event-sourced world-state engine, and a generic rule DSL.** Lifespans, stances and partial order cover the story's real constraints.
- **Multi-story and universe scoping, book-level outlines.** Keep order in outlines (M1) so this stays possible.
- **Visual graph, timeline UI, manuscript editor.**
- **Automatic identity merge.**
- **Custom calendars and eras.** Relative order plus partial dates cover the realistic cases.
- **Numeric confidence on author canon, psychology scores, a thematic logic.** These should be avoided entirely, not merely deferred.

## 11. Simplification

| Remove, merge or derive | Replaced by | Why it is safe |
| --- | --- | --- |
| `knowledge` collection | `facts.held_by` (M2) | Same information with more expressiveness. One record instead of three. |
| `physical` flag | Lifespans and participant roles (S-2, S-3) | The only consumer is the death rule. |
| Verb-specific rules (`dies`, `destroyed`, `uses`, `takes`, `restored`, `replaced`) | One lifespan rule | Generalises deaths, destructions and non-existence. |
| Event `order`, scene `order`, chapter `number`, number-prefixed chapter IDs | Position in chapter front matter and `outline.yaml` | Position cannot drift. |
| `scenes` collection folders | Beats in chapter files (M1) | The real story already chose this. |
| `revealed_in_chapter_id` and `revealed_in_scene_id` on six collections | Beat `reveals:` | Derived reader state, stored once. |
| Plotline `chapter_ids`/`event_ids` | Derived from event `plotlines:` (S-8) | Derivable; today up to three representations are maintained by hand. |
| `source` + `source_kind` + `source_ref` + `derived_from` | One structured `source` (string or `{ref, kind, hash, derived_from}`) | One field to read, and the string form stays compatible. |
| Diagnostics columns `entity_id`, `proposed_event_id`, `conflicts_with_id` | `evidence: [refs]` + `rule` + `resolution` | A generic shape for all rules. |
| `questions.related_id` | `about: [ids]` | Multi-target, typed. |
| Per-category collections (`artifacts.food`) | Optional: one entity namespace + a `kinds.yaml` registry with per-kind columns | Removes split identities. Needs an inGitDB check for per-kind schemas; if impossible, keep collections and require typed references for colliding IDs (M5). |
| YAML record + README pair | Markdown with front matter (E6) | Halves files. Needs an experiment first. |
| Legacy loaders (`data/`, `$records`, hard-coded `REFERENCES`) | Nothing | Two repositories exist. Break compatibility now. |
| Generated References | `show`/`refs` on demand | Derived data should be computed, not stored. |

Things that should **not** be merged, although it is tempting:

- **Events and beats.** They look alike, but merging them recreates S2.
- **Relationships and facts.** Relationships need state timelines and symmetry. Facts need holders and truth. A shared validity window is fine, but not a shared record type.
- **Questions and `proposed` facts.** A question is an open decision; a proposed fact is a candidate answer. Merging them loses the "do not infer" guardrail.

## StoryGrapher ↔ CodeGrapher

### What CodeGrapher is

CodeGrapher (`code-grapher/codegrapher`, Go, ~52k lines; reviewed at tag v0.13.2) builds a **derived** graph from an objective source.

- **Extraction.** Parsers extract nodes and edges from code (tree-sitter and `go/parser`), plus `go.mod`, `package.json`, SQLite files and SpecScore Markdown artifacts.
- **Resolution.** A pass turns `UnresolvedReference` values into edges, each stamped with a `Provenance` value such as `tree-sitter`, `scip`, `heuristic` or `specscore` (manifest extractors add their own, for example `modfile` and `package.json`).
- **Storage.** Everything goes into SQLite with FTS5.
- **Freshness.** It is tracked by per-file content hash plus the Git revision. `node --source` verifies file bytes and refuses to return stale source (`status: stale`/`mismatch`).
- **Snapshots.** It exports byte-deterministic INGR snapshots into a separate `codegraph/` inGitDB directory (ADR-002).
- **Queries.** `query --brief`, `node --relations`, `callers`, `callees`, `impact`, `affected`, bounded `path` and `trace`. The last one resolves `specscore:verifies <url>#ac:…` directives in code comments to spec nodes.
- **Output and errors.** Markdown by default with a JSON metadata fence, or `--format json`. `ambiguous`/`not_found` return candidates and exit non-zero.

### The fundamental difference

Code is the **source of truth** and the graph is a **projection**. A CodeGrapher edge is either correct or a bug, and it is always regenerable. In StoryGrapher, the **graph records are themselves authored truth**, often ahead of any prose. Truth is layered (author decision, working direction, in-world truth, character belief). Chronology is dual. Absence of an answer is often deliberate. So:

- CodeGrapher can hash IDs from file, kind, name and line, and regenerate everything. StoryGrapher must not. Its IDs are authored, human-meaningful and must survive rewrites.
- CodeGrapher's freshness means "the index matches the files". StoryGrapher has **two** freshness problems:
  - derived data versus records (the same kind CodeGrapher has);
  - prose versus decisions (S10), which has no CodeGrapher analogue, because nobody writes a paragraph restating a function's signature by hand.
- CodeGrapher's uncertainty is extraction confidence (a heuristic edge). StoryGrapher's uncertainty is often *the content*: rumours, lies, open questions, alternatives.

### Answers to the seven questions

1. **What CodeGrapher has solved that StoryGrapher is reinventing:**
   - reverse references with typed relations (`node --relations`) versus the story's `sync-item-references.py`;
   - impact and affected analysis versus the skill's `rg` propagation;
   - `not_found`/`ambiguous` + candidates + non-zero exit versus StoryGrapher's silent pass-through;
   - bounded traversal with truncation reporting, which both have; CodeGrapher's is more mature (hops, nodes and edges bounded, and `truncated` stated);
   - content-hash freshness;
   - canonical target identity. CodeGrapher's `specscore-source-traceability` feature requires `feature/x`, `spec/features/x` and URL forms to converge on one node and forbids a duplicate `unresolved` node. That is the *addressing* half of StoryGrapher's problem: bare, typed and path forms of a reference must resolve to one record. It does not solve the `sugar-cube` case, where two distinct records exist and the author must decide whether they are one thing;
   - typed inline references from free text to graph nodes (`specscore:` directives) versus StoryGrapher's backtick paths and regex mining;
   - Markdown artifact extraction (`walk_specscore.go`);
   - derived snapshots kept out of source files (`codegraph/`, INGR, deterministic) versus References written into records;
   - agent output conventions (Markdown default, `--format json`, `--brief`) and fleet install and skills sync.
2. **Abstractions worth sharing, because they are domain-independent:**
   - the *query result envelope*: status, candidates, truncation and freshness;
   - *typed inline reference directives* (a text span refers to a node with a relation);
   - *content-hash provenance* for anything derived from a file;
   - *impact* as a reverse-edge traversal from a changed set.

   None of these depend on what a node means.
3. **Conventions to keep deliberately consistent:**
   - `--format md|json` and the Markdown-default-with-JSON-fence output;
   - exit codes for `not_found` and `ambiguous`;
   - canonical addressing `host/org/repo/path#anchor` (SpecScore already defines it);
   - verb names where the meaning matches (`show`/`node`, `refs`/`callers`, `impact`, `affected`);
   - the `.ingitdb` layout for *derived* snapshots;
   - fleet `install`/`upgrade`/`skills sync`.
4. **CodeGrapher ideas that do not translate to fiction:**
   - hash-based IDs (fiction needs authored, stable, meaningful IDs);
   - "regenerate from source" as the recovery model (the records are the source);
   - a single edge truth with extraction provenance as the only uncertainty (fiction needs holders, stances and author-undecided truth);
   - a file- and line-centric node model;
   - a background daemon and watcher (story edits are rare and deliberate; a fast CLI is enough);
   - BM25 and PascalCase ranking heuristics.
5. **What StoryGrapher does better, which could inform CodeGrapher:**
   - *Authority separation.* StoryGrapher distinguishes human-decided records from inferred ones and never lets inference silently count as canon. CodeGrapher follows heuristic edges exactly like parsed ones in `impact`/`path` (`query/query.go:679`: "no provenance filtering: heuristic edges are followed like any other"). It could label or filter by provenance in blast-radius output.
   - *Three-valued answers* (`unknown` rather than a guess).
   - *Persisted, reasoned exceptions* (a resolved diagnostic with rationale that cannot suppress integrity errors), a pattern CodeGrapher's reviewers or lint integration could adopt.
   - *Budgets expressed in characters with deterministic eviction.*
6. **A common lower-level abstraction.** It already exists and should be used rather than invented:
   - **inGitDB** for authored records. Its Go modules (`ingitdb-go/ingitdb`, `dalgo2ingitdb`) are importable, which is what makes M6(a) viable;
   - **INGR** for derived snapshots;
   - **SpecScore canonical references** for addressing and inline directives.

   A small shared piece may be worth extracting later: the reference-directive parser and the result envelope. CodeGrapher's spec already mentions "the shared SpecScore source-reference parser".
7. **Would a common graph library simplify the ecosystem?** **No, not now.** A shared "generic knowledge graph" layer would have to carry authored-versus-derived, holders and stances, dual time and code extraction concerns at once. It would be overly generic and slow both projects down. Share *protocols and conventions*, not a data model. Revisit only if E5 (a story scope inside CodeGrapher) shows that the indexing machinery transfers cleanly.

### Summary

| | |
| --- | --- |
| **Concepts worth sharing** | Result envelope (ok / not_found / ambiguous + candidates, truncation, freshness). Impact as reverse traversal from a change set. Content-hash provenance for derived data. Typed inline references. Canonical target identity. |
| **Implementation to potentially reuse** | inGitDB's record loader (via a Go port, M6). CodeGrapher's Markdown-artifact indexer, FTS and `node --relations` as a possible story scope (E5). The SpecScore reference parser. Fleet install, upgrade and skills-sync helpers. |
| **Conventions to align** | `--format md\|json`, Markdown-first agent output, exit codes, `show`/`refs`/`impact`/`affected` naming, derived snapshots in a separate inGitDB directory never inside source files, canonical `host/org/repo/path#anchor` addressing. |
| **StoryGrapher-specific** | Authored stable IDs. Authorial status versus in-world truth. Holders and stances. The reader as a derived holder. World versus presentation time and beats. Lifespans. Questions and options. Setups and motifs. Default-deny reveal filtering. |
| **CodeGrapher-specific** | Hash IDs and regeneration. Language extraction and resolution passes. Call-graph semantics (`path`, `stacktrace`). Coverage. Daemon and watcher freshness. FTS ranking heuristics. |
| **Cross-improvement** | CodeGrapher → StoryGrapher: envelope, candidates, `impact`/`affected`, content-hash staleness, snapshots outside source, typed directives. StoryGrapher → CodeGrapher: provenance-aware traversal (label or filter heuristic edges), three-valued answers, reasoned persisted exceptions. |

## 13. Final assessment

### Preserve

Git-as-database. Stable role IDs with provisional names. World versus narrative time with honest `unknown`. Author authority with provenance. The deterministic/semantic boundary. Schema-driven integrity. Bounded context with truncation metadata. Questions as guardrails. Default-deny reader visibility. The correction-propagation discipline.

### Change

- Events become world-only, and beats become ordered presentation inside chapters (M1).
- One assertion primitive with holders, stances and in-world truth; knowledge merged in (M2).
- One authorial status vocabulary (M3).
- No generated content in records, and one link representation (M4).
- One authoritative validator with unambiguous references, schema-drift detection and loud failures (M5).
- Settle the implementation substrate (M6).

### Explore

Motif occurrences. Alternative outlines. POV and reader leak checks via `uses`. An AI prose-extraction loop with content-hash provenance. A CodeGrapher story scope. All-Markdown records. Arc checkpoints.

### Avoid

- A generic rule DSL or full world-state engine.
- Numeric confidence on canon.
- Formalised psychology or themes.
- Verb ontologies (`physical`).
- More per-kind collections.
- Stored derived lists in authored records. A regenerable export in a separate directory, as in M4, is not an authored list.
- Generated text inside authored files.
- A shared "universal graph" library with CodeGrapher.
- Embeddings before exact lookup is measured.

### Next concrete steps

1. **Write the v0.2 format spec (SpecScore Feature) for M1–M5.** Include before/after for six real Famine's Castle records: the ch. 1 beats, `older-boy-passes-sugar-cube`, the button-meaning blind spot, the sister's enrolment, the age fact and `no-force-claim`. Settle the beat syntax with E6 first. Run an adversarial review before approval. The decision on M6 goes into the same round as an ADR.
2. **Ship cheap CLI hardening that does not depend on the redesign.**
   - Strip generated blocks on load.
   - Error on unknown or ambiguous IDs with candidates.
   - Budget eviction that keeps structure first.
   - Per-collection record counts with a zero-record error.
   - A warning when a story's definitions drop profile foreign keys (S11).
   - A `refs ID` command.

   These are small, and each is covered by a regression test built from a real Famine's Castle case.
3. **Prototype the migration on a copy of Famine's Castle.** Convert the beats, merge knowledge into `held_by` for 5 real asymmetries, add `after`/`before` for the Chapter 1–3 chronology, and remove generated blocks. Measure: file count; context bytes for the 11 workflows in §5.3; files touched when replaying the 12 → 11 age correction; validator findings on real data.
4. **Build an agent-workflow acceptance suite.** The 11 workflows in §5.3 become scenario tests with expected commands and a **maximum context-byte budget**, so improvements are measured in tokens, not asserted.
5. **Run the E5 spike, time-boxed.** Index a story repository through a minimal CodeGrapher scope and compare `refs` and `impact` quality and effort against a native implementation. Then decide what, if anything, is shared beyond conventions.

---

## Appendix A: measurements and how to reproduce

Run from `trakhimenok/famines-castle@cbff934` with `PYTHONPATH` pointing at `sneat-co/storygrapher@e0a57dc`.

| Measurement | Command | Result |
| --- | --- | --- |
| Records loaded by StoryGrapher | `python3 -c 'from storygrapher.cli import load; …'` | entities 33, chapters 22, events 30, relationships 11, facts 13, questions 19, diagnostics 0, plotlines 1, artifacts.food 4, artifacts.pupilfiles 1 |
| Records seen by inGitDB (installed binary) | `ingitdb validate --path .` | "All 0 records are valid" for every collection, exit 0 |
| StoryGrapher validation | `python3 -m storygrapher --project . validate` | `[]`, exit 0 |
| Hub context size | `… context protagonist \| wc -c` | 41,051 bytes, 51 records, 17 chapters, 8,929 chars truncated |
| Char-budget eviction | `… context protagonist --char-budget 8000` | Keeps 5 entities + 1 chapter; drops all events, facts, relationships |
| Unknown ID handling | `… context Cian nonexistent-id` | 0 records, exit 0 |
| Generated boilerplate share (loaded) | Sum of `content` after the `<!-- storygrapher:references:start -->` marker (marker excluded) ÷ total `content` | 31,234 / 67,214 characters (46%) |
| Generated boilerplate share (`context protagonist`) | The same, over returned records (start markers excluded) | 8,731 / 25,188 `content` characters (~35%) |
| Cross-collection ID collisions | Folder names present in more than one collection | 7: concession, directors-child, girls-school, hold-the-line-button, period, protagonist, sugar-cube |
| Weakened schema (S11) | Add `no-such-event` to plotline `event_ids` on a copy, run both validators | `storygrapher validate` → `[]`, exit 0; `validate-story.py` → exit 1 |
| Current inGitDB | inGitDB v0.67.0+2 (`a5c3002`) built from the local `ingitdb-cli` clone (round-1 reviewer) | Loads all records; flags the same broken foreign key as StoryGrapher |
| World dates | `grep -r world_at events` | none |
| Knowledge records | `ls knowledge` | the collection is not declared |
| Partial date support | `date.fromisoformat("1983-08")` | `ValueError` |
| Age duplication | `grep -rlEi "eleven\|ageAtStart"` | 9 files |
| Test suite | `python3 -m unittest discover -s tests` | 24 tests OK |

## Appendix B: review disposition

An independent adversarial reviewer (round 1) checked the draft against all three repositories and returned 2 blockers, 10 serious and 14 minor findings. All blocking and serious findings were fixed in this document:

- **Recommendation template.** Every M and S item now has all six fields; the E items use an experiment template.
- **Flashback frame.** The diagnosis is corrected: the frame lived on scenes (the presentation layer) and was lost when scenes moved into prose (S2, S3, M1).
- **inGitDB.** It is an outdated binary, not a parser disagreement (S9). M6's library precondition is verified.
- **New finding S11.** A story can silently weaken its own schema.
- **Question facts** are corrected (§3.2, §5.2, S-5).
- **Context boilerplate** is measured at 35%, not "most".
- **M2 examples** are rebuilt on real records; `undecided` and `ambiguous` are separated, and there is no default truth on migration.
- **ID collisions:** all 7 are listed and M5's scope is defined.
- **Invented chronology** ("years before") is removed.
- **M1 additions:** a beat time model, the hub-list trade-off, the planning-versus-manuscript distinction, and a dependency on E6.
- **M4** now names the skill as the source of the References requirement.
- **M3** cites the `rejected` contradiction in the implementation.

Minor findings were fixed as well: the CodeGrapher version, the provenance values, the scope of the canonical-identity claim, the bible status definitions, the 17-of-19 order count, the age history, the word counts, the evidence-base caveat, the `pyproject.toml` entry point, the question `state` field, and the S-8 link direction.

**Declined:** none.

**Round 2.** A second independent reviewer verified every round-1 fix against the repositories and returned 0 blockers, 0 serious and 11 minor findings (land: yes). All 11 were fixed:

- the context boilerplate share now excludes start markers (35%);
- the inGitDB module versions at v0.67.0 are v0.7.0 and v0.6.0, and the tested binary is v0.67.0+2;
- S-2's lifespan rule no longer exempts flashbacks;
- M3 names `context`'s reader filter precisely;
- the `knows` example uses the S-6 syntax;
- the §10 intro scopes the template to M and S items;
- S11 now follows S10;
- S2 no longer reads as endorsing the frame on `past-food-vomiting`;
- the chapter-draft word count is 1.7k;
- the Appendix A grep uses `-E`.

The remaining finding applied to the Famine's Castle report.
