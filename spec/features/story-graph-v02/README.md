---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: Story graph format v0.2

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-v02?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-v02?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-v02?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/storygrapher/spec/features/story-graph-v02?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

Separate world events from ordered beats, give facts in-world truth and holder stances, use one authorial status vocabulary, strip generated References on load, nest typed records inside entity folders, and make `storygrapher validate` the single verdict with unambiguous references. Partial and relative world time and lifespans are included because the beat time model depends on them. v0.1-only fields are errors, and `storygrapher migrate` converts a v0.1 story in one run.

This spec turns M1–M5, S-1 and S-2 of the [2026-09-23 design review](../../../docs/reviews/design-review-2026-09-23.md) into a format specification, tracked in [sneat-co/storygrapher#8](https://github.com/sneat-co/storygrapher/issues/8). It also specifies nested entity folders, which replace per-category collections.

The founder decided twenty-one format questions on 2026-09-23. They are listed in the [Decision register](#decision-register) and quoted where they apply, each marked **Decided (founder, 2026-09-23, decision N)**. A Decided block holds only the founder's chosen option. The implementation language, Go, is a separate founder instruction, quoted verbatim in [Behavior](#behavior). Every other rule, default and example in this spec is the spec author's proposal, based on the review. Each proposal is listed under [Open Questions](#open-questions), so that it can be reviewed.

## Problem

The v0.1 format was stress-tested against Famine's Castle (`trakhimenok/famines-castle@cbff934`, measured in the review). The format is weakest exactly where fiction differs from a generic knowledge graph. Each point below cites real records.

- **An event is forced to be a presentation slot.** `events.chapter_id` and `events.order` are required. `events/director-records-first-refusal` says so itself: "This event happens after the refusal; its chapter placement is a proposed reveal point." Chapter 1's four events carry `order` 1–4 (`director-interview`, `arrival`, `older-boy-passes-sugar-cube`, `cheesecake-ticket-refused`), which is the beat order, not world order. `frame` is defined on both events and scenes; the only event that carries one is `past-food-vomiting`.
- **The presentation layer fell out of structure.** The story deleted its `scenes` collection in `cbff934` ("Keep scene plans inside chapters"). Beat POV, location, frame and the depicted event now live in prose lines such as "Proposed order: 2 · Presentation: flashback · [Point of view] · [Event]" in `chapters/01-arrival`. Both beats of `chapters/03-first-meals` say "Proposed order: 1", and the chapter leaves the director beat's placement open. A stored number cannot say "placement undecided".
- **Information asymmetry, the core of the story, is unstructured.** There are 0 `knowledge` records. `questions/director-button-knowledge` ends with "Preserve this blind spot unless the author explicitly changes it." The school's claim is smuggled into a predicate: `facts/no-force-claim` has `predicate: claim`. Whether "no physical forcing" is *true* cannot be recorded. The sister's enrolment, hidden from Cian until Chapter 22, exists only as prose: in `entities/sister`, `events/sister-reveal` and `chapters/22-sister-reveal`, in the source bible (`sources/story-repository-spec.md`), and in `characters/protagonist.md` and `characters/plans/protagonist.md`.
- **Three status vocabularies, plus a local redefinition.** Events and facts use `proposed/accepted/canonical/disputed/deprecated`; `entities/sister` is `planned` and `entities/girls-school` is `candidate`; questions use `status: open`. The story README redefines `accepted` as "established working context in the supplied bible, not author-confirmed final canon". The string "Candidate progression, not settled canon." appears in 38 files (19 event records and their READMEs). v0.1 `validate` refuses `rejected` on events and facts (`cli.py:184,222`) while `context --at-chapter` filters it out (`cli.py:288`) and the `statuses-and-diagnostics` criterion requires a rejected alternative.
- **Generated content lives inside authored records.** The References blocks written into item READMEs are 31,234 of the 67,214 content characters StoryGrapher loads (46%) and about 35% of the `content` returned by `context protagonist`. `chapters/01-arrival/README.md` carries one. Links exist in three forms plus a hard-coded `EDITORIAL_REFS` table in `scripts/sync-item-references.py`.
- **No single trustworthy integrity verdict.** The installed inGitDB reported "All 0 records are valid" and exited 0. Adding `no-such-event` to plotline `event_ids` on a copy made `storygrapher validate` return `[]` with exit 0, because the story's definitions dropped the profile's foreign keys. Seven IDs collide across collections: `concession`, `directors-child`, `girls-school`, `hold-the-line-button`, `period`, `protagonist`, `sugar-cube`. `context Cian nonexistent-id` returns 0 records with exit 0.
- **All chronology rules are dormant.** There are 0 `world_at` values because only full ISO dates are accepted, while the story has firm relative order (the sugar cube is handed over before the interview; the harder ticket comes the next day).
- **The real hard constraints are existence windows.** "No button ritual before `button-ritual-created`" is restated in about 12 prose locations. v0.1's only story rules are English verbs (`dies`, `destroyed`, `uses`, `takes`, `restored`, `replaced`) plus a `physical` boolean on every event.

## Behavior

**Implementation target. Founder instruction (verbatim), 2026-09-23,** given in the founder's own message rather than as one of the numbered multiple-choice decisions: "Yes, I want it to be Go, make it go. Maybe use CodeGrpaher as a base?" (sic). Validators for everything below therefore live in the `storygrapher` binary, written in Go. How the binary loads inGitDB records and whether CodeGrapher is a base (the review's M6 and E5) are recorded in the decision record of [PR #10](https://github.com/sneat-co/storygrapher/pull/10), the Go port. This spec does not decide them and does not depend on them. Every rule and acceptance criterion below is stated as observable behaviour of the `storygrapher` CLI: its commands, findings and exit codes.

### Decision register

The founder chose each option below from a multiple-choice question on 2026-09-23. Every label and description is quoted verbatim from the founder's selections. Decision 2's preview, which the founder saw and selected, contained the heading `### The crossing {#crossing-memory}`. A consequence the founder was not asked about: GitHub renders `{#id}` literally in a heading.

| # | Question | Chosen option | Option text | Source |
| --- | --- | --- | --- | --- |
| 1 | Where beats live | "In the chapter file (Recommended)" | "Each chapter's planning file lists its beats; a beat's position in the list is its order. What Famine's Castle already does by hand. No extra files, no order numbers to collide. Two agents editing one chapter's plan can conflict." | Verbatim |
| 2 | Beat syntax | "List in front matter (Recommended)" | "Structured beat list at the top of the file (as in the previous preview); the prose below keeps one heading per beat, matched by ID, and the validator checks they match 1:1. Easiest to parse and query; the top block can get long for big chapters." | Verbatim |
| 3 | Truth values | "Two values (Recommended)" | "truth: true \| false \| undecided \| ambiguous. 'undecided' is a to-do for you and shows up in lists of open decisions; 'ambiguous' is a design choice agents must protect and never resolve." | Verbatim |
| 4 | Stances | "7 stances, explicit unaware (Recommended)" | "knows, believes, suspects, claims, denies, disbelieves, unaware. 'unaware' is an explicit rule the validator enforces (Kelleher can't act on the button's meaning); no entry just means 'not recorded yet'. Each stance can start/end at an event." | Verbatim |
| 5 | ID clashes | "Type the clashing ones (Recommended)" | "IDs stay unique per collection as today. A bare [[id]] must be unique across the story; for the 7 clashing IDs you write the collection too, e.g. [[questions/protagonist]]. The validator lists clashes. No renames forced." | Verbatim |
| 6 | Kinds | "Nested folders" | "entities/&lt;id&gt;/ holds README, attached files, and declared sub-collections (documents/, places/, …). artifacts/food and artifacts/pupil-files move into their owners; one-parent rule; IDs unique story-wide." The founder's own words before choosing: "Can it be nested dirs/folders entity + artefacts? So a folder can contain other folders and some artefacts" | Verbatim |
| 7 | Status vocabulary (M3) | "One ladder + question state (Recommended)" | "status: idea → proposed → accepted → canonical, plus rejected and superseded (with superseded_by), each defined in one sentence. Questions add a separate state: open \| resolved \| dropped. 'disputed' moves to truth (ambiguous/undecided). planned/candidate → proposed." | Verbatim |
| 8 | Generated References (M4) | "Keep in README, tools ignore it" | "Leave the generated block in each README; StoryGrapher strips it when loading (already being built). Browsing unchanged, agent cost fixed, but the 36-file rewrites and merge conflicts stay." | Verbatim |
| 9 | Event placement (M1) | "Events world-only" | "An event says what happened, who, where and when in the story world. Which chapter shows it comes from the beats that depict it (a derived 'first shown in'). chapter_id/order become optional now and are removed after migration; the validator warns when an event is depicted by no beat." | Verbatim |
| 10 | ID scope in the entity tree | "Yes: unique across the tree" | "No two things anywhere under entities/ (at any depth) share a folder name, so [[kelleher-office]] always finds one place even after moving folders. Clashes with other collections stay allowed and use typed links. No renames needed today." | Verbatim |
| 11 | v0.1 fields | "Break now" | "v0.2 rejects old fields immediately; ships together with a one-shot migration of Famine's Castle. Cleanest code, but any other story repo breaks on upgrade." | Verbatim |
| 12 | Missing `truth` | "Error; migration lists them" | "A fact without truth is an error. The migration does not guess: it lists every such fact for you to classify (true, false, undecided, ambiguous, or 'this is a claim by someone'). Nothing false slips in by default." | Verbatim |
| 13 | Enforcing `unaware` | "Flag true clashes only" | "Error when time windows overlap for: unaware vs any other stance; knows/believes vs disbelieves; claims vs denies. Allowed: believing one thing privately while claiming another publicly — that's how a lie is written. So Kelleher's 'unaware' must end before he 'suspects'." | Verbatim |
| 14 | Lifespan rule | "Actors, presence, objects" | "Check participants who act, who are present, and objects that are used or taken. Exempt only non-factual beats from a fixed list: dream, imagined, hypothetical. Flashbacks are checked like any other beat (their depicted time must be inside the lifespan)." | Verbatim |
| 15 | `knows` against `truth` | "Error false/ambiguous, warn undecided" | "'knows' on a false or deliberately ambiguous statement is an error — use 'believes' instead. On an undecided one it's a warning (you may later decide it's true). Keeps 'knows' meaning real knowledge." | Verbatim |
| 16 | v0.1 `deprecated` | "Replaced → superseded, else ask" | "If the record points to its replacement, it becomes superseded (with superseded_by). Otherwise the migration lists it for you to choose rejected or superseded. No guessing." | Verbatim |
| 17 | `world_at` | "Rename to when" | "world_at becomes an error; the migration rewrites any value to `when`. Consistent with 'break now'; nothing to rewrite in Famine's Castle today." | Verbatim |
| 18 | Decisions 9 and 11 together | "Break now wins" | "In v0.2, an event's chapter_id/order are errors straight away; the migration removes them in the same release (Famine's Castle is migrated together). One rule, no in-between state." | Verbatim |
| 19 | Reader stance bounds | "Reader bounds are beats" | "Characters' stances start/end at world events; the reader's start/end at beats (where the reader is told or misled). Matches how reveals actually work. E.g. reader believes Finn betrayed Cian from beat informant-shock until beat leak-resolved." | Verbatim |
| 20 | Per-stance status and source | "Optional status + source" | "Each held_by entry may add status (default: the fact's status) and source. Agents' guesses stay 'proposed' until you accept them, as with every other record." | Verbatim |
| 21 | Home of the food items | "Under the food economy" | "entities/food-economy/foods/cheesecake etc. The ticket system owns the dishes it rations. The sugar cube stays a separate question (J3: is it the same thing as the cube Cian receives?)." | Verbatim |

### Findings and exit codes

Spec author's proposal: unless stated otherwise, a validator finding is reported by `storygrapher validate` with a stable `code`, a `severity` (`error`, `warning`, `info`), the typed record reference (`collection/id`) and field, evidence references and, where applicable, `candidates`. `validate` exits 0 with no errors, 1 with at least one error, and 2 on usage or load failure.

### M1. Events are world occurrences; beats are ordered presentation

**Events.** An event is a world occurrence. It has participants (`actor_id`, `target_id` and `participant_ids`, or the S-3 `participants` shape, read as roles; see [S-2](#s-2-lifespans-replace-verb-rules-and-physical)), a world `location`, world time ([S-1](#s-1-partial-and-relative-world-time)), `status`, `source` and optional `content`. `frame` is removed from events.

**Decided (founder, 2026-09-23, decision 9),** "Events world-only": "An event says what happened, who, where and when in the story world. Which chapter shows it comes from the beats that depict it (a derived 'first shown in'). chapter_id/order become optional now and are removed after migration; the validator warns when an event is depicted by no beat."

**Decided (founder, 2026-09-23, decision 18),** "Break now wins": "In v0.2, an event's chapter_id/order are errors straight away; the migration removes them in the same release (Famine's Castle is migrated together). One rule, no in-between state."

Spec author's detail:

- **First shown in** is derived: it is the chapter of the earliest placed beat, in narrative order, whose `depicts` lists the event. It is never stored. An event depicted only by unplaced beats has no "first shown in".
- A stored `chapter_id` or `order` on an event is `legacy_field` (error), per decision 18. The migration removes both in the same release.
- An event that no beat depicts is `event_not_depicted` (warning). Off-page backstory (for example the source bible's "the director's child underwent an early version of the program") is a legitimate undepicted event, so this is a warning, not an error.

**Beats.** **Decided (founder, 2026-09-23, decision 1),** "In the chapter file (Recommended)": "Each chapter's planning file lists its beats; a beat's position in the list is its order. What Famine's Castle already does by hand. No extra files, no order numbers to collide. Two agents editing one chapter's plan can conflict."

A consequence the spec author draws from it: there is no `scenes` collection.

**Decided (founder, 2026-09-23, decision 2),** "List in front matter (Recommended)": "Structured beat list at the top of the file (as in the previous preview); the prose below keeps one heading per beat, matched by ID, and the validator checks they match 1:1. Easiest to parse and query; the top block can get long for big chapters."

The option's preview, which the founder saw and selected, contained `### The crossing {#crossing-memory}`. The spec author's detail: the beat list is the front-matter key `beats:`, and a beat heading ends with `{#id}`. GitHub renders `{#id}` literally in the heading, a consequence the founder was not asked about.

Spec author's detail. Beat fields (types and targets are in the [v0.2 profile](#the-v02-profile)):

| Field | Meaning |
| --- | --- |
| `id` | Required. Unique among all beats in the story. |
| `depicts` | List of events the beat shows. The beat's **depicted time** is the world time of these events: the span from the earliest to the latest of them. A beat with no `depicts` has no depicted time, and every comparison with it is `unknown`. |
| `frame` | `ordinary` (default), `flashback`, `dream`, `imagined` or `hypothetical`. Beats are the only owner of `frame`. |
| `pov` | The point-of-view entity. |
| `location` | The setting of the beat on the page. |
| `narrated_during` | An event that anchors the **narrating time**, when the telling happens in the world. It defaults to the depicted time; for a flashback it is the anchor moment. |
| `reveals` | Records whose information the reader receives in this beat. |
| `uses` | Records the beat relies on. They are reference-checked, and entities among them are lifespan-checked ([S-2](#s-2-lifespans-replace-verb-rules-and-physical)). The POV and reader leak checks built on them are review E3 and out of scope. |
| `placement` | `undecided` marks a beat that has no narrative position yet. |

Rules:

- **Time comparisons between beats.** Beat A is provably before beat B when every event A depicts is provably before every event B depicts (S-1). Otherwise the comparison is `unknown`, unless the reverse holds.
- **Narrating time** is defined for stance queries: a remembering character knows what they know *at narrating time*. No v0.2 validator evaluates a POV holder's stances; the checks that will (review E3, and the S-6 `knows` command) are out of scope. Lifespan checks use depicted time.
- **Narrative order** is the chapter order from the outline, then the beat's position in its chapter's list. A beat with `placement: undecided` has no position: every narrative comparison involving it is `unknown`, and its `reveals` do not count for a reader cut-off.
- **Heading match.** A Markdown heading in the chapter body that ends with `{#id}` is a beat heading. Headings inside fenced code blocks are not. Every declared beat has exactly one beat heading, and every beat heading names a declared beat. Otherwise the result is `beat_heading_mismatch` (error).
- **Chapter order** comes from one outline file, `outline.yaml` at the story root, `chapters: [...]`. Every chapter appears exactly once, and every listed ID is a chapter. Otherwise the result is `outline_mismatch` (error). A story with at least one chapter and no `outline.yaml` gets one `outline_mismatch` naming the missing file. A chapter `number` is `legacy_field` (error), and number-prefixed IDs carry no order.
- A `flashback` beat without `narrated_during` gets `flashback_without_anchor` (warning). A `flashback` with an event in `depicts` that is provably after its `narrated_during` event gets `flashback_depicts_later_event` (error).
- **`world_time_reversal` (warning).** Take the placed `ordinary` beats that have a depicted time, in narrative order across the whole story, including across chapter boundaries. Beats that are unplaced, have another frame, or have no `depicts` are skipped. When a beat is provably before the beat that precedes it in this sequence, the later beat gets `world_time_reversal`. Narrative order never breaks a world-time tie.

The before/after for Chapter 1 below shows the syntax on real data.

### M2. One assertion primitive with in-world truth and holder stances

A fact states a proposition once, and perspectives attach to it. `knowledge` merges into it.

**`truth`.** **Decided (founder, 2026-09-23, decision 3),** "Two values (Recommended)": "truth: true | false | undecided | ambiguous. 'undecided' is a to-do for you and shows up in lists of open decisions; 'ambiguous' is a design choice agents must protect and never resolve."

Spec author's detail:

- `undecided` is an author to-do. `storygrapher validate` reports every fact with `truth: undecided` as `undecided_truth` (info), so the open-decision list exists before any query command ships. A combined list with open questions is a query command (review S-6) and out of scope.
- `ambiguous` is deliberate. Agents must protect it and never resolve it. The skill states this rule. The validator refuses a `knows` stance on an `ambiguous` fact (`knows_unsettled_fact`, error), because knowing would settle what the story leaves open.
- A `truth` value outside the four is `invalid_truth` (error).

**Missing `truth`. Decided (founder, 2026-09-23, decision 12),** "Error; migration lists them": "A fact without truth is an error. The migration does not guess: it lists every such fact for you to classify (true, false, undecided, ambiguous, or 'this is a claim by someone'). Nothing false slips in by default."

A fact without `truth` is `missing_truth` (error). No loader or migration step assigns a default.

**`held_by`.** **Decided (founder, 2026-09-23, decision 4),** "7 stances, explicit unaware (Recommended)": "knows, believes, suspects, claims, denies, disbelieves, unaware. 'unaware' is an explicit rule the validator enforces (Kelleher can't act on the button's meaning); no entry just means 'not recorded yet'. Each stance can start/end at an event."

**Decided (founder, 2026-09-23, decision 20),** "Optional status + source": "Each held_by entry may add status (default: the fact's status) and source. Agents' guesses stay 'proposed' until you accept them, as with every other record."

**Decided (founder, 2026-09-23, decision 19),** "Reader bounds are beats": "Characters' stances start/end at world events; the reader's start/end at beats (where the reader is told or misled). Matches how reveals actually work. E.g. reader believes Finn betrayed Cian from beat informant-shock until beat leak-resolved."

Spec author's detail:

- The entry shape is `{who, stance, from?, until?, status?, source?}`. The review's M2 shape was `{who, stance, from?, until?}`; `status` and `source` come from decision 20.
- An entry's effective status is its own `status`, or the fact's `status` when it has none. It uses the M3 vocabulary. An entry whose effective status is `rejected` or `superseded` is ignored by every rule below.
- A stance outside the seven is `invalid_stance` (error).

Proposed stance meanings (spec author):

| Stance | The holder … |
| --- | --- |
| `knows` | holds the proposition, and it is true |
| `believes` | holds it as true, possibly mistakenly |
| `suspects` | considers it possible without holding it |
| `claims` | asserts it to others, whatever they privately hold |
| `denies` | asserts to others that it is not so |
| `disbelieves` | holds it as false |
| `unaware` | has no notion of it (an author constraint) |

Rules:

- `who` resolves to a record anywhere in the entity tree, or to the reserved holder `reader` (see [References in the entity tree](#references-in-the-entity-tree)). A `who` that resolves to neither is `unknown_reference` (error).
- For a character holder, `from`/`until` resolve to events. For `reader`, they resolve to beats (decision 19). A bound of the wrong kind does not resolve and is `unknown_reference`. Character windows use S-1's three-valued world-time comparison; reader windows use narrative order. Both use the fact-window convention: from inclusive, until exclusive. A provably inverted window is `invalid_temporal_range` (error); an unknown order is not an error.

**Enforcing `unaware`. Decided (founder, 2026-09-23, decision 13),** "Flag true clashes only": "Error when time windows overlap for: unaware vs any other stance; knows/believes vs disbelieves; claims vs denies. Allowed: believing one thing privately while claiming another publicly — that's how a lie is written. So Kelleher's 'unaware' must end before he 'suspects'."

Spec author's detail: the rule applies to one holder's stances on one fact. A clash is reported as `conflicting_stances` (error) when the windows provably overlap; an `unknown` overlap is not an error. With from-inclusive, until-exclusive windows, `unaware` until E and `suspects` from E do not overlap.

**`knows` against `truth`. Decided (founder, 2026-09-23, decision 15),** "Error false/ambiguous, warn undecided": "'knows' on a false or deliberately ambiguous statement is an error — use 'believes' instead. On an undecided one it's a warning (you may later decide it's true). Keeps 'knows' meaning real knowledge."

Spec author's detail: a hand-written `knows` on a `truth: false` fact is `knows_false_fact` (error). On an `ambiguous` fact it is `knows_unsettled_fact` (error). On an `undecided` fact it is `knows_unsettled_fact` (warning).

**The reader** (spec author's detail):

- The reader is a derived holder. Default-deny reader visibility is preserved: nothing is visible to a reader cut-off unless a placed beat at or before the cut-off reveals it. `revealed_in_chapter_id` and `revealed_in_scene_id` are replaced by beat `reveals` and are `legacy_field` (error).
- A hand-written reader stance exists for deliberate misdirection, for example `{who: reader, stance: believes, from: informant-shock, until: leak-resolved}` in decision 19's words. Its bounds are beats.
- **Derived reader stance.** The first placed beat, in narrative order, whose `reveals` lists a fact gives the reader a derived stance on it from that beat on, with no end: `knows` when the fact's `truth` is `true`, and `believes` when it is `false`, `undecided` or `ambiguous`. A revealed record that is not a fact (an event, an entity) becomes visible to the reader but carries no stance.
- Derived stances are never stored, and no rule reports them: `knows_false_fact`, `knows_unsettled_fact` and `conflicting_stances` apply only to hand-written entries.
- A hand-written reader stance wins over the derived one inside its own window. Outside it, the derived stance applies. Two hand-written reader stances on one fact are checked against each other under decision 13, with windows compared in narrative order.

**Other rules** (spec author's detail):

- **Derived, never stored:** a mistaken belief is `believes` on a `truth: false` fact or `disbelieves` on a `truth: true` fact. A rumour is a `believes` or `claims` stance by a holder of kind `group` on an `undecided` or `ambiguous` fact.
- A fact's `from_event_id`/`until_event_id` remain its validity window, with the v0.1 convention (from inclusive, until exclusive). A missing bound keeps its v0.1 meaning: the window is open on that side, and `context` treats the fact as active there. `knows_before_fact` (next rule) needs a recorded `from_event_id` and never fires without one.
- **Stances and the validity window.** A character's `knows` window that provably starts before the fact's `from_event_id` is `knows_before_fact` (error): nobody can know a state of affairs before it holds. Every other stance may start earlier (a character can believe, suspect, claim, deny or disbelieve something before it is true, or be unaware of it), and every stance may continue after the fact's `until_event_id` (knowing that something was so). Reader stances are not compared with world time.
- A declared `knowledge` collection is `legacy_collection` (error). The migration maps each knowledge record to one `held_by` entry.

### M3. One authorial status vocabulary; question `state`

**Decided (founder, 2026-09-23, decision 7),** "One ladder + question state (Recommended)": "status: idea → proposed → accepted → canonical, plus rejected and superseded (with superseded_by), each defined in one sentence. Questions add a separate state: open | resolved | dropped. 'disputed' moves to truth (ambiguous/undecided). planned/candidate → proposed."

Spec author's detail (the one-sentence definitions below are the spec author's wording):

- Every record that carries `status` uses this one vocabulary. A collection's definition decides whether `status` is required. The v0.2 profile requires it on entities, events, facts, relationships, questions and plotlines.

  | Status | Definition |
  | --- | --- |
  | `idea` | A possibility kept so it is not lost; not yet put forward for the story. |
  | `proposed` | A candidate the author has not accepted. AI inference always starts here. |
  | `accepted` | Working context the author has accepted; it can still change. |
  | `canonical` | Confirmed by the author as final for the story. |
  | `rejected` | Considered and turned down; kept so it is not proposed again. |
  | `superseded` | Replaced by the record named in `superseded_by`. |

- `superseded` requires `superseded_by`, which resolves to a record in the same collection. `superseded` without `superseded_by`, or `superseded_by` on a record whose status is not `superseded`, is `invalid_superseded_by` (error).
- Questions carry a separate lifecycle field, `state: open | resolved | dropped` (required). It records whether the decision is still pending. Saved diagnostics use the same `state` field (see the [profile](#the-v02-profile)). A `state` outside the three values, or a missing `state` where it is required, is `invalid_question_state` (error).
- In-world epistemics move to `truth` and `held_by` (M2). `disputed` is no longer a status.
- Per-field provisionality: `provisional: [name, …]` lists fields whose values are still proposed while the record's `status` is higher. It replaces `name_status: proposed`, which is `legacy_field` (error). A listed field that the record does not have gets `unknown_provisional_field` (warning).
- The validator accepts exactly this vocabulary on every collection. Any other value is `invalid_status` (error). The v0.1 values `planned`, `candidate`, `disputed`, `deprecated`, the Ashes sample's entity states `alive`, `dead` and `intact`, a question's `status: open` and a saved diagnostic's `status: open` or `resolved` are reported as `legacy_status`, with the migration hint from [Migration](#migration).

**Where `deprecated` goes. Decided (founder, 2026-09-23, decision 16),** "Replaced → superseded, else ask": "If the record points to its replacement, it becomes superseded (with superseded_by). Otherwise the migration lists it for you to choose rejected or superseded. No guessing."

Spec author's detail: a record "points to its replacement" when it already carries a `superseded_by` value, because v0.1 defines no replacement field.

### M4. Generated References are a tolerated region; one link representation

**Decided (founder, 2026-09-23, decision 8),** "Keep in README, tools ignore it": "Leave the generated block in each README; StoryGrapher strips it when loading (already being built). Browsing unchanged, agent cost fixed, but the 36-file rewrites and merge conflicts stay."

This is a divergence from the review's M4 ("Never write generated content into authored records"); see [Divergences from the review](#divergences-from-the-review).

Spec author's detail:

- The `<!-- storygrapher:references:start -->` … `<!-- storygrapher:references:end -->` block is a tolerated generated region inside a record's `README.md`. The loader strips it before storing the record's content. The stripped text is excluded from record content, from `context` and every other command output, from character and record budgets, and from any content hash. Inline links inside it are not parsed. A well-formed block produces no finding.
- A start marker with no end marker makes the region run to the end of the file, and is reported as `unterminated_generated_block` (warning), so a lost marker cannot silently hide authored text.
- The skill's References requirement stays. Writing the block remains the job of the story's generator (in Famine's Castle, `scripts/sync-item-references.py`). StoryGrapher never writes into a record file from a read or validate command.
- The rest of the review's M4 still applies. Links that matter are front-matter references. Prose uses one inline syntax: `[[id]]`, or `[[collection/id]]` when the ID clashes (M5). The indexer reads inline links in record Markdown bodies and in `content` fields, and turns each one into a typed `mentions` edge from the containing record. Text inside code spans and fenced code blocks is not parsed.
- Inline links follow the M5 resolution rules: an unknown ID is `unknown_reference` and an ambiguous bare ID is `ambiguous_reference`, both errors.
- Links that exist only outside the records, such as Famine's Castle's hard-coded `EDITORIAL_REFS` table, move into front-matter references or `[[id]]` prose mentions, so that the generator and StoryGrapher read the same single representation.

### M5. One authoritative validator; unambiguous IDs; loud failures

Spec author's detail, except where a decision is quoted:

- `storygrapher validate` is the single integrity verdict. It checks types, required fields, foreign keys and story rules against the story's collection definitions and the [v0.2 profile](#the-v02-profile). It does not rely on a separate `ingitdb validate` for any of these. Where the two disagree (for example on a `foreign_key: entities` that matches a nested record), `storygrapher validate` is the verdict.
- It reports the number of records loaded per collection. A collection whose directory holds item folders but loads zero records is `empty_collection` (error).
- Whenever `storygrapher` invokes an external `ingitdb` binary, it first checks the binary's version against a declared minimum and fails with `ingitdb_version_too_old`. `storygrapher version` reports the inGitDB version it reads records with, however that version is supplied.
- It compares the story's collection definitions with the profile. A profile foreign key or column that has been removed or weakened is `profile_weakened` (warning). A story can opt out per field in `storygrapher.yaml` at the story root, as `profile_opt_outs: [{collection, field, reason}]`; `reason` is required. An opted-out field is not reported.
- **ID scope. Decided (founder, 2026-09-23, decision 5),** "Type the clashing ones (Recommended)": "IDs stay unique per collection as today. A bare [[id]] must be unique across the story; for the 7 clashing IDs you write the collection too, e.g. [[questions/protagonist]]. The validator lists clashes. No renames forced."

  **Decided (founder, 2026-09-23, decision 10),** "Yes: unique across the tree": "No two things anywhere under entities/ (at any depth) share a folder name, so [[kelleher-office]] always finds one place even after moving folders. Clashes with other collections stay allowed and use typed links. No renames needed today."

  Spec author's detail: each clash is listed as `id_collision` (info) with every collection that holds the ID. Decision 6 also says "IDs unique story-wide"; decision 10 settles how the two fit together. "No renames needed today" holds for the clashes that exist today. It stays true after the entity-folder migration unless the author answers J3 with "distinct": then one of the two sugar-cube records must be renamed before the food record can join the entity tree; see [Entity folders](#entity-folders-nested-sub-collections-replace-category-collections). How references resolve inside the entity tree, and field-typed references, are specified in [References in the entity tree](#references-in-the-entity-tree).
- Every command that takes an ID answers `not_found` or `ambiguous` for an ID it cannot resolve to exactly one record. The answer includes `candidates` (records whose ID, name or alias matches the input, case-insensitively, in whole or by word), and the command exits non-zero with a documented code. This follows CodeGrapher's `node` contract. No command silently drops an unknown ID.

### Entity folders: nested sub-collections replace category collections

**Decided (founder, 2026-09-23, decision 6),** "Nested folders": "entities/&lt;id&gt;/ holds README, attached files, and declared sub-collections (documents/, places/, …). artifacts/food and artifacts/pupil-files move into their owners; one-parent rule; IDs unique story-wide." In the founder's words before choosing: "Can it be nested dirs/folders entity + artefacts? So a folder can contain other folders and some artefacts".

**Decided (founder, 2026-09-23, decision 21),** "Under the food economy": "entities/food-economy/foods/cheesecake etc. The ticket system owns the dishes it rations. The sugar cube stays a separate question (J3: is it the same thing as the cube Cian receives?)."

Spec author's detail:

A thing's folder, `entities/<id>/`, holds three kinds of content:

1. **Its record**, `README.md` with front matter, as today.
2. **Attached files**: images, audio, notes and other untyped files. They are not records, and the validator does not schema-check them.
3. **Typed child records** in declared inGitDB sub-collections. A sub-collection is declared at `entities/.collection/subcollections/<sub>/definition.yaml`, using the [inGitDB subcollection format](https://github.com/ingitdb/ingitdb-specs/blob/main/docs/schema/subcollection.md), and its records live at `entities/<id>/<sub>/<child-id>/README.md`. Nesting depth is declared per level: a sub-collection's own `subcollections/` directory declares the next level down.

Rules:

- **Links by ID, never by path.** A reference names the child's ID, or its typed form, and never its folder path. Moving an item to another parent changes no reference.
- **One parent per item.** Every item has exactly one folder. A thing with several owners picks one home, and the others link to it by ID.
- **The folder parent is the owner, and nothing more.** A child's owner is derived from its parent folder and is never stored. A field that says something else about the child keeps its meaning. For example, the pupil file's `pupil_id` names whose file it is, and it stays a field: moving the file to another owner's folder does not change whose file it is.
- **IDs unique across the tree (decision 10).** Two items anywhere under `entities/` with the same ID is `duplicate_id` (error), whatever their depth. An ID in the entity tree may still clash with an ID in another top-level collection; that clash follows decision 5 and uses typed links.
- A sub-directory of an item folder that contains item folders with `README.md` front matter, but that matches no declared sub-collection at that level, is `undeclared_subcollection` (warning). This keeps a misspelt `document/` from silently passing as attached files. `empty_collection` also applies to a declared sub-collection directory that holds item folders but loads zero records.
- Schema-driven extension is preserved. A story may still declare other top-level collections. The profile and the skill steer categories into sub-collections.

#### References in the entity tree

- The **entity tree** is every record under `entities/`: the top-level entity records and the records of every declared sub-collection, at any depth.
- A column declared with `foreign_key: entities`, in any collection, matches any record in the entity tree. A sub-collection is not a foreign-key target of its own; a column that should point at a pupil file declares `foreign_key: entities`. A definition whose `foreign_key` names a collection that does not exist, including a sub-collection name such as `documents`, is reported as `unknown_reference` on the definition file and column.
- A record in the entity tree is addressed by its bare ID or by `entities/<id>`, never by its folder path or its sub-collection. `[[entities/cian-byrne]]` is valid. `[[documents/cian-byrne]]` and `[[entities/protagonist/documents/cian-byrne]]` are `unknown_reference`, with candidate `entities/cian-byrne`.
- **Field-typed references.** A reference field whose definition or profile entry names exactly one target (for example `subject_id` → the entity tree, `depicts` → events) is typed by that declaration. Its bare value is never ambiguous, even when the ID clashes with another collection. The bare-uniqueness rule of decision 5 applies to inline links, to polymorphic fields (`reveals`, `uses`) and to IDs given on the command line.
- Outside the entity tree, the typed form is `<collection ID>/<id>`, using the collection ID from `.ingitdb/root-collections.yaml` (for example `questions/protagonist` or `artifacts.food/sugar-cube`), never a folder path.
- Beats take part in resolution as the virtual collection `beats`. Beat IDs are unique among beats, and the typed form is `beats/<id>` (`[[beats/crossing-memory]]`).
- **Reserved IDs.** `reader` is the reserved holder in `held_by`. A record with the ID `reader` in any collection, or a beat with that ID, is `reserved_id` (error). A story collection named `beats` is also `reserved_id`.

#### Famine's Castle, proposed migration

```text
entities/
  .collection/subcollections/
    documents/definition.yaml       # from artifacts/pupil-files/.collection/definition.yaml, unchanged
    foods/definition.yaml           # from artifacts/food/.collection/definition.yaml, minus revealed_in_chapter_id
  protagonist/
    README.md
    documents/
      cian-byrne/README.md          # was artifacts/pupil-files/cian-byrne; keeps pupil_id: protagonist
  food-economy/
    README.md
    foods/
      cheesecake/README.md          # was artifacts/food/cheesecake (decision 21)
      fish-pie/README.md            # was artifacts/food/fish-pie
      mashed-potato/README.md       # was artifacts/food/mashed-potato
  sugar-cube/
    README.md                       # unchanged; artifacts/food/sugar-cube waits for J3
```

- `cian-byrne` keeps its ID, which clashes with nothing. `events/director-records-first-refusal` keeps `pupil_file_id: cian-byrne`; only the column's `foreign_key` changes, from `artifacts.pupilfiles` to `entities`. `pupil_id: protagonist` stays a field.
- Placing the pupil file under `protagonist` is the spec author's proposal: the pupil is the natural owner. Decision 6 says only that the pupil files "move into their owners".
- The food items move under `food-economy`, per decision 21. Their `revealed_in_chapter_id` values become an author item: which beat reveals each one (see [Migration](#migration)).
- **The sugar cube (J3) is an author item.** Decision 21 keeps it "a separate question". The migration moves nothing for it and lists it. If the author answers "the same thing", the two records merge into `entities/sugar-cube`. If the answer is "distinct", one of the two records must be renamed before `artifacts/food/sugar-cube` can move under `food-economy/foods/`, because both IDs would sit in the entity tree (`duplicate_id`). Until then, `artifacts/food` stays a story-declared collection holding one record.
- `alumni-gallery` stays a top-level entity. Where it belongs, if anywhere, is an author item: its record does not say who owns it.

### S-1. Partial and relative world time

Spec author's detail of the review's S-1, except where decision 17 is quoted:

- `when:` accepts `YYYY`, `YYYY-MM` or `YYYY-MM-DD`. Each is an interval covering that year, month or day. A leading `~` (`~1983-08`) marks the date as approximate. An approximate date never makes a comparison definite on its own. Any other value is `invalid_world_time` (error).
- `after:` and `before:` list events, either bare or as `{event, gap}` with an ISO-8601 duration (`{event: first-supper-refusal, gap: P1D}`). `after` means strictly later. A `gap` is an exact offset at the duration's precision: `P1D` means the next calendar day. `same_day_as:` lists events on the same calendar day, with order within the day unknown.
- `world_at`: **Decided (founder, 2026-09-23, decision 17),** "Rename to when": "world_at becomes an error; the migration rewrites any value to `when`. Consistent with 'break now'; nothing to rewrite in Famine's Castle today." `world_at` is therefore `legacy_field` (error), and the migration rewrites its value to a full-precision `when`.
- The validator builds a partial order from these constraints plus the date intervals. A cycle is `chronology_cycle` (error). A relation that contradicts dates is `chronology_conflict` (error). Every comparison answers `before`, `after` or `unknown`. Events with no time information are `unknown` against every other event. Narrative order never breaks a world-time tie.
- Every temporal bound in the format uses this comparison: fact windows, character stance windows and lifespans. Reader stance windows use narrative order (decision 19).

### S-2. Lifespans replace verb rules and `physical`

**Decided (founder, 2026-09-23, decision 14),** "Actors, presence, objects": "Check participants who act, who are present, and objects that are used or taken. Exempt only non-factual beats from a fixed list: dream, imagined, hypothetical. Flashbacks are checked like any other beat (their depicted time must be inside the lifespan)."

Spec author's detail:

- **Lifespans.** `exists: {from: event, until: event}` on an entity declares its lifespan. Both bounds are optional. A list of windows expresses restoration (`exists: [{from: a, until: b}, {from: c}]`). A lifespan window includes both bound events: an entity takes part in its own creating and ending events. Death is `until: <death event>`, destruction is the same for an object, and restoration opens a new window. A provably inverted or overlapping window is `invalid_temporal_range` (error). A stateful fact's lifespan is its validity window (M2); no second field is added.
- **Event rule.** For each event participant in a checked role, the event's world time is compared with the participant's lifespan. The checked roles are `agent`, `present` and `object`, from decision 14. `patient`, `mentioned` and any extension role are not checked.
- **Beat rule** (the review's "or a beat whose depicted time falls outside the entity's lifespan"). For each beat, the beat's `pov` and every entity in its `uses` are compared with the lifespan at each event the beat depicts. A beat with no `depicts` is not checked.
- **Result.** When the compared time is provably outside every window of the lifespan, the result is `outside_lifespan`, with the severity below. An `unknown` comparison is never reported.
- **Status of the bound events.** A lifespan bound is *firm* when its event's status is `accepted` or `canonical`, and *tentative* when it is `idea` or `proposed`. A bound whose event is `rejected` or `superseded` is ignored. `outside_lifespan` is an **error** when the time is provably outside the lifespan built from firm bounds only. It is a **warning** when it is not provably outside that lifespan but is provably outside the lifespan built from firm and tentative bounds. Leaving a bound out means the following. Without its `until`, a window stays open to the future. Without its `from`, the first window stays open to the past. A later window whose `from` is left out does not exist, because an unaccepted restoration does not restore.
- **Frames.** The frame list is fixed (decision 14); a story cannot add frames. A beat whose `frame` is `dream`, `imagined` or `hypothetical` is not checked by the beat rule. The event rule is suppressed only when at least one beat depicts the event and every beat that depicts it has one of those frames. Flashbacks are checked like any other beat.
- Events with status `rejected` or `superseded` are ignored as checked events.
- **Roles.** The rule reads `participants: [{who, role}]` (the review's S-3 shape: `agent`, `patient`, `object`, `present`, `mentioned`, with free extension; unknown roles are not checked). For an event without `participants`, the legacy fields map as follows: `actor_id` → `agent`, `participant_ids` → `present`, and `target_id` → `object` when the target's `kind` is `object`, otherwise `patient`. Replacing `actor_id`/`target_id` outright is review S-3 and out of scope.
- `physical` is `legacy_field` (error); the migration removes it. The verbs `dies`, `destroyed`, `uses`, `takes`, `restored` and `replaced` carry no rule semantics. `action` stays free text.

### The v0.2 profile

The profile is the set of collection definitions that StoryGrapher ships in `templates/story/` and checks every story against (M5). The tables below are the spec author's proposal. They list every column of the v0.2 profile, including the v0.1 columns that stay.

Notation:

- **Type** is the inGitDB column type written in `definition.yaml` (`string`, `int`, `bool`, `date`, `any`). For an `any` column, the **Shape** column says what `storygrapher validate` checks itself. A value of the wrong type or shape is `type_mismatch` (error).
- **One code per problem.** When a more specific code covers a missing or invalid value, only that code is reported: `missing_truth` and `invalid_truth` for `truth`, `invalid_question_state` for `state`, `invalid_status` or `legacy_status` for `status`, `invalid_stance` for a stance. `missing_required_field` and `type_mismatch` are not reported in addition.
- **Target** is the collection a reference must resolve to. "Entity tree" means any record under `entities/` at any depth (see [References in the entity tree](#references-in-the-entity-tree)). "Any" means a polymorphic reference: a bare ID unique across the story, or a typed `collection/id`, `entities/id` or `beats/id`.
- `status` in every table uses the M3 vocabulary. `superseded_by` resolves to a record in the same collection. `provisional` is a list of field names in the same record.
- A **World time** value is a `when` string ([S-1](#s-1-partial-and-relative-world-time)). An **Event bound** is an event ID. A **Relative time** list holds event IDs or `{event, gap}` objects.

**entities** (every record in the entity tree; a sub-collection definition may add columns and may make `kind` and `name` optional)

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `kind` | string | yes | | |
| `name` | string | yes | | |
| `status` | string | yes | M3 status | |
| `aliases` | any | no | list of strings | |
| `born` | date | no | full ISO date, as in v0.1; not read by any rule | |
| `exists` | any | no | a window `{from?, until?}` or a list of windows | `from`, `until`: events |
| `superseded_by` | string | no | | entity tree |
| `provisional` | any | no | list of field names | |
| `content` | string | no | Markdown body | |

**chapters**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `title` | string | yes | | |
| `status` | string | no | M3 status | |
| `beats` | any | no | list of beat objects (below) | |
| `content` | string | no | Markdown body | |

A beat object has these keys. `id` is required and every other key is optional:

| Key | Shape | Target |
| --- | --- | --- |
| `id` | string, unique among beats, not `reader` | |
| `depicts` | list of IDs | events |
| `frame` | `ordinary` \| `flashback` \| `dream` \| `imagined` \| `hypothetical`; default `ordinary` | |
| `pov` | ID | entity tree |
| `location` | ID | entity tree |
| `narrated_during` | ID | events |
| `reveals` | list of references | any |
| `uses` | list of references | any |
| `placement` | `undecided` | |

An unknown key in a beat object is `type_mismatch`.

**events**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `title` | string | yes | | |
| `status` | string | yes | M3 status | |
| `source` | string | yes | | |
| `action` | string | no | free text | |
| `actor_id` | string | no | | entity tree |
| `target_id` | string | no | | entity tree |
| `participant_ids` | any | no | list of IDs | entity tree |
| `participants` | any | no | list of `{who, role}`; `role` is a string | `who`: entity tree |
| `location` | string | no | | entity tree |
| `when` | string | no | world time | |
| `after`, `before` | any | no | relative-time list | events |
| `same_day_as` | any | no | list of IDs | events |
| `plotline_ids` | any | no | list of IDs | plotlines |
| `source_kind`, `source_ref` | string | no | | |
| `derived_from` | any | no | as v0.1 | |
| `superseded_by` | string | no | | events |
| `provisional` | any | no | list of field names | |
| `content` | string | no | | |

Stories add their own columns, such as Famine's Castle's `pupil_file_id` (`foreign_key: entities` in v0.2) and `featured_object_id`.

**facts**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `subject_id` | string | yes | | entity tree |
| `predicate` | string | yes | | |
| `value` | string | yes | a YAML string; `false`, `11` and dates are quoted | |
| `truth` | any | yes | `true` \| `false` \| `undecided` \| `ambiguous`; `true` and `false` may be YAML booleans or strings | |
| `held_by` | any | no | list of `{who, stance, from?, until?, status?, source?}` | `who`: entity tree or `reader`; `from`, `until`: events, or beats for `reader` |
| `status` | string | yes | M3 status | |
| `source` | string | yes | | |
| `from_event_id`, `until_event_id` | string | no | | events |
| `source_kind`, `source_ref` | string | no | | |
| `derived_from` | any | no | as v0.1 | |
| `superseded_by` | string | no | | facts |
| `provisional` | any | no | list of field names | |
| `content` | string | no | | |

**relationships**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `subject_id` | string | yes | | entity tree |
| `predicate` | string | yes | | |
| `object_id` | string | yes | | entity tree |
| `from_event_id`, `until_event_id` | string | no | | events |
| `status` | string | yes | M3 status | |
| `source` | string | no | | |
| `superseded_by` | string | no | | relationships |
| `provisional` | any | no | list of field names | |

**questions**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `title` | string | yes | | |
| `status` | string | yes | M3 status | |
| `state` | string | yes | `open` \| `resolved` \| `dropped` | |
| `related_id` | string | no | | entity tree |
| `superseded_by` | string | no | | questions |
| `provisional` | any | no | list of field names | |
| `content` | string | no | | |

**plotlines**

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `title` | string | yes | | |
| `status` | string | yes | M3 status | |
| `entity_ids` | any | no | list of IDs | entity tree |
| `chapter_ids` | any | no | list of IDs | chapters |
| `event_ids` | any | no | list of IDs | events |
| `superseded_by` | string | no | | plotlines |
| `provisional` | any | no | list of field names | |
| `content` | string | no | | |

**diagnostics** (saved diagnostics: evidence and author resolutions)

| Column | Type | Required | Shape | Target |
| --- | --- | --- | --- | --- |
| `code` | string | yes | a v0.2 code | |
| `severity` | string | yes | `error` \| `warning` \| `info` | |
| `state` | string | yes | `open` \| `resolved` \| `dropped` | |
| `status` | string | no | M3 status | |
| `entity_id` | string | no | | entity tree |
| `proposed_event_id`, `conflicts_with_id` | string | no | | events |
| `beat_id`, `conflicts_with_beat_id` | string | no | | beats |
| `rationale`, `resolution`, `content`, `category`, `rule_id`, `confidence`, `source_location` | string | no | as v0.1 | |
| `evidence_ids` | any | no | list of references | any |

A saved diagnostic with `state: resolved` and a `rationale` suppresses a matching `world_time_reversal`, as in v0.1. In v0.2 that finding is about two beats, so it matches on `beat_id` and `conflicts_with_beat_id`. No other code can be suppressed.

**Files outside the collections.** `outline.yaml` at the story root holds `chapters: [chapter IDs]` (M1). `storygrapher.yaml` at the story root holds `profile_opt_outs` (M5). `storygrapher.yaml` is optional. `outline.yaml` is required once the story has a chapter (M1).

### v0.1 fields: break now, with a one-shot migration

**Decided (founder, 2026-09-23, decision 11),** "Break now": "v0.2 rejects old fields immediately; ships together with a one-shot migration of Famine's Castle. Cleanest code, but any other story repo breaks on upgrade."

Spec author's detail: v0.2 has no compatibility window. A v0.1-only field, collection or value is a validation error:

| v0.1 construct | Diagnostic | Migration |
| --- | --- | --- |
| Event `chapter_id`, `order` (decision 18) | `legacy_field` | Removed. "First shown in" is derived from beats. |
| Event `frame` | `legacy_field` | Moved to the depicting beat. |
| Event `physical` | `legacy_field` | Removed. Verb-rule events become lifespans (S-2). |
| Event `world_at` (decision 17) | `legacy_field` | Rewritten to a full-precision `when`. |
| Event `scene_id` | `legacy_field` | Removed; the beat made from that scene depicts the event. |
| Chapter `number` | `legacy_field` | Rewritten into `outline.yaml`. |
| `revealed_in_chapter_id`, `revealed_in_scene_id` on any record | `legacy_field` | Beat `reveals` (author item, except where a scene names the beat). |
| `name_status` | `legacy_field` | `provisional: [name]`. |
| `knowledge` collection | `legacy_collection` | One `held_by` entry per record. |
| `scenes` collection | `legacy_collection` | One beat per scene, in the scene's chapter. |
| Status `planned`, `candidate`, `disputed`, `deprecated`; question `status: open` | `legacy_status` | M3 migration. |
| Entity status `alive`, `dead`, `intact` (the Ashes sample's in-world states) | `legacy_status` | Lifespans plus an authorial status (S-2 and [Migration](#migration)). |
| Diagnostic `status: open`, `status: resolved` | `legacy_status` | `state: open`, `state: resolved`. |

**Reserved names.** The field names in this table are reserved in their collections, and `revealed_in_chapter_id` and `revealed_in_scene_id` in every collection. A story definition that declares one of them does not make it legitimate: the value is still `legacy_field`, and the definition's column is reported as `legacy_field` on the definition file. Any other story-declared column is a legitimate extension, as before.

Each finding names the record, the field and the migration step.

**No v0.1 loader in `validate`.** `storygrapher validate` and every read command load only the v0.2 item-folder layout. The v0.1 loaders (`data/`, the `$records` default and the hard-coded `REFERENCES` table) are removed from them. A story in the v0.1 `data/$records` layout does not load, and the failure names `storygrapher migrate`. `storygrapher migrate` contains the only v0.1 reader. It is read-only: it reads the v0.1 layout and writes the v0.2 layout, and it is never used by `validate`.

**Participant fields.** Spec author's reading, not a founder decision: `actor_id`, `target_id` and `participant_ids` are not legacy. They stay valid v0.2 fields, read through the S-2 role mapping, because replacing them is review S-3. It is listed under [Open Questions](#open-questions).

**Migration command.** Decision 11 names "a one-shot migration of Famine's Castle". Making that migration a general `storygrapher migrate` command, usable on any v0.1 story, is the spec author's proposal. It follows the coordinator's brief and is listed under [Open Questions](#open-questions). The command converts a v0.1 story to v0.2 in one run:

- It applies every mechanical step in [Migration](#migration) to the working tree, so the result is reviewed as an ordinary Git diff. It never commits.
- It lists every author-judgement item it cannot decide (record, field and question), and never guesses one. Examples: a fact with no `truth` (to classify as `true`, `false`, `undecided`, `ambiguous`, or a claim by someone, per decision 12), a `disputed` status, a flashback with no `narrated_during`.
- It rewrites each profile collection's `.collection/definition.yaml` to the [v0.2 profile](#the-v02-profile). Legacy columns are removed, v0.2 columns are added with the profile's type, required flag and target, and columns the story added are kept unchanged. The reserved legacy columns are removed from every other definition too, including story-declared collections such as `artifacts/food`. A profile foreign key that the story had removed or weakened is not restored: that choice is an author item (restore it or opt out).
- An author item leaves its v0.1 value in place. `storygrapher validate` and a second `migrate` run keep reporting it until the author answers it.
- `--dry-run` reports the same changes and items and writes nothing. A second run on migrated output changes nothing.
- It exits non-zero while author-judgement items remain. After the author resolves them, `storygrapher validate` reports no `legacy_*` finding.

The Famine's Castle migration (a change in `trakhimenok/famines-castle` produced by this step, plus the author's answers) ships in the same release as v0.2. The Ashes sample is migrated in this repository in the same release.

### Diagnostics introduced or changed by v0.2

Codes, severities and the changes they belong to are the spec author's proposal, except where a decision sets the severity (decisions 9, 12, 13, 15).

| Code | Severity | Change |
| --- | --- | --- |
| `beat_heading_mismatch`, `outline_mismatch`, `flashback_depicts_later_event` | error | M1 |
| `flashback_without_anchor`, `event_not_depicted` | warning | M1 |
| `world_time_reversal` | warning | M1: redefined between consecutive placed ordinary beats (v0.1: between one actor's events in chapter order) |
| `conflicting_stances`, `knows_false_fact`, `knows_before_fact` | error | M2 |
| `knows_unsettled_fact` | error on `ambiguous`, warning on `undecided` | M2 |
| `missing_truth`, `invalid_truth`, `invalid_stance` | error | M2 |
| `undecided_truth` | info | M2 |
| `invalid_status`, `legacy_status`, `invalid_question_state`, `invalid_superseded_by` | error | M3, v0.1 fields |
| `unknown_provisional_field` | warning | M3 |
| `unterminated_generated_block` | warning | M4 |
| `unknown_reference`, `ambiguous_reference`, `empty_collection`, `type_mismatch`, `missing_required_field`, `ingitdb_version_too_old` | error | M5 |
| `profile_weakened` | warning | M5 |
| `id_collision` | info | M5 |
| `duplicate_id`, `reserved_id` | error | Entity folders |
| `undeclared_subcollection` | warning | Entity folders |
| `invalid_world_time`, `chronology_cycle`, `chronology_conflict`, `invalid_temporal_range` | error | S-1 |
| `outside_lifespan` | error on firm bounds, warning on tentative bounds | S-2 |
| `legacy_field`, `legacy_collection` | error | v0.1 fields (decision 11) |

Retired v0.1 codes, and what replaces each:

| v0.1 code | v0.2 |
| --- | --- |
| `character_action_after_death`, `object_used_after_destruction` | `outside_lifespan` |
| `invalid_event_status`, `invalid_fact_status` | `invalid_status` |
| `invalid_world_date` | `invalid_world_time` |
| `duplicate_chapter_number`, `invalid_chapter_number` | `outline_mismatch`; a chapter `number` is `legacy_field` |
| `missing_physical_flag` | none; `physical` is `legacy_field` |
| `unknown_fact_value` | none. Its `knows` case moves to `held_by`. Its `livesAt` case is lost: a fact's `value` is a string and is not reference-checked. |

### Existing commands in v0.2

Spec author's detail. The S-6 query commands are out of scope, but the two v0.1 read commands keep working on v0.2 data:

- `storygrapher context IDS --at-chapter C` shows a record to the reader cut-off at chapter C when a placed beat in C or an earlier chapter reveals it (M2), and the record's status is not `rejected` or `superseded`. `revealed_in_*` is no longer read.
- `storygrapher knowledge CHARACTER --at-world-event E` reads the character's `held_by` entries instead of `knowledge` records, one result per entry, with the fact ID, the stance, the effective status and `source`. Its `state` keeps the v0.1 values: `known` when E is provably inside the entry's window, `not_yet_known` when E is provably before it, the new value `ended` when E is provably at or after its `until`, and `unknown` otherwise. `known` means the stance is held at E; the stance says whether it is knowledge or belief. Same-day and undated order stay `unknown`. Entries and facts with status `rejected` or `superseded` are skipped, as `rejected` and `deprecated` are today.

## Before and after: six Famine's Castle records

The records are transcribed from `trakhimenok/famines-castle@870776b`. Since the reviewed revision `cbff934`, the only change among them is one extra plotline link in `chapters/01-arrival`'s generated References block. Each after-form is what `storygrapher migrate` writes, plus the author's answers to the items it lists. Every line that is an answer is marked *author judgement*, and quotes the record text that suggests it. These answers are examples of what the author might choose, not story facts this spec adds.

### 1. Chapter 1 beats (`chapters/01-arrival`)

Before (front matter and the first two beat headings; the generated References block is omitted here and in the after-form, where it stays unchanged under decision 8):

```markdown
---
number: 1
title: Mr Kelleher's Office
end_hook: Cian offers ticket 2 for cheesecake at the dining-room door; the attendant says they start with #1, and the sugar cube breaks in his fist.
---
…
## Planned beats

### Private welcome in the director's office

Proposed order: 1 · Presentation: ordinary · [Point of view](../../entities/protagonist/README.md) · [Location](../../entities/castle/README.md) · [Event](../../events/director-interview/README.md).
…
### The crossing

Proposed order: 2 · Presentation: flashback · [Point of view](../../entities/protagonist/README.md) · [Event](../../events/arrival/README.md).

In fragments during the office conversation, Cian remembers his parents and the boat crossing. …
```

The other two beats follow the same pattern: "The departing boy's sugar cube" (order 3, flashback, event `older-boy-passes-sugar-cube`) and "The wrong first ticket" (order 4, ordinary, event `cheesecake-ticket-refused`). The four events carry `chapter_id: 01-arrival`, `order` 1–4 and `physical`.

After (`migrate` output; the author-judgement lines are answers to listed items):

```markdown
---
title: Mr Kelleher's Office
end_hook: Cian offers ticket 2 for cheesecake at the dining-room door; the attendant says they start with #1, and the sugar cube breaks in his fist.
beats:
  - id: private-welcome-in-the-directors-office
    pov: protagonist
    location: castle
    depicts: [director-interview]
    reveals: [mashed-potato, cheesecake, artifacts.food/sugar-cube]
      # author judgement, from three revealed_in_chapter_id: 01-arrival values: "He gives Cian two numbered
      # tickets for his first supper: 1 - mashed potato, 2 - cheesecake"; "makes Cian aware of the hidden sugar cube"
  - id: the-crossing
    frame: flashback
    pov: protagonist
    narrated_during: director-interview   # author judgement: "In fragments during the office conversation"
    depicts: [arrival]
  - id: the-departing-boys-sugar-cube
    frame: flashback
    pov: protagonist
    narrated_during: director-interview   # author judgement: "The sugar-cube handoff follows as a separate memory beat"
    depicts: [older-boy-passes-sugar-cube]
  - id: the-wrong-first-ticket
    pov: protagonist
    depicts: [cheesecake-ticket-refused]
---
…
## Planned beats

### Private welcome in the director's office {#private-welcome-in-the-directors-office}

The chapter opens with Mr Kelleher welcoming Cian … (prose unchanged)

### The crossing {#the-crossing}

In fragments during the office conversation, Cian remembers his parents and the boat crossing. …
```

```yaml
# outline.yaml: the only place chapter order is stored
chapters: [01-arrival, 02-first-ticket, 03-first-meals, 04-trolley-line, …]
```

`migrate` takes each beat ID from its heading (lower case, apostrophes dropped, other runs of non-alphanumeric characters turned into `-`). It moves the "Proposed order · Presentation · Point of view · Location · Event" line into the beat entry and removes it from the prose. The author may shorten the IDs, for example to the `crossing-memory` that decision 2's option preview showed. Before migration nothing refers to a beat, so a rename touches only the chapter file.

`sugar-cube` is typed as `artifacts.food/sugar-cube` (the collection ID from `.ingitdb/root-collections.yaml`) because `reveals` is polymorphic and the ID clashes with `entities/sugar-cube` until J3 is answered. `cheesecake` and `mashed-potato` are unique, so they stay bare.

Event changes:

| Event | Removed (mechanical) | Added (*author judgement*) |
| --- | --- | --- |
| `director-interview` | `chapter_id`, `order: 1`, `physical: false` | `after: [arrival]`, from the chapter's "The earlier arrival and sugar-cube handoff appear as flashbacks" |
| `arrival` | `chapter_id`, `order: 2`, `physical: true`, the boilerplate `content` (M3) | — |
| `older-boy-passes-sugar-cube` | see record 2 | see record 2 |
| `cheesecake-ticket-refused` | `chapter_id`, `order: 4`, `physical: true` | `after: [director-interview]`: the tickets are handed over in the interview ("He gives Cian two numbered tickets for his first supper") |

Result: the world order is `older-boy-passes-sugar-cube` < `arrival` < `director-interview` < `cheesecake-ticket-refused`. Beats 2 and 3 show their events in reverse world order, which the review names as a test case. Both are flashbacks, so no `world_time_reversal` is reported, and neither flashback depicts an event after its anchor. The chapter keeps the ID `01-arrival`. Dropping the number prefix is an optional rename (*author judgement*): the review's example ID `arrival` would clash with `events/arrival`, so it would need typed references. The review's example also had `reveals: [lisa-gift-claim]` and `sets_up: [ticket-condition]`. Both are left out: no such fact exists in the story, and setups (S-9) are out of scope. The review's example also gave the chapter a status; v0.1 chapters have none, and `migrate` adds none.

### 2. `events/older-boy-passes-sugar-cube`

Before (`record.yaml`):

```yaml
title: Departing boy passes a sugar cube
chapter_id: 01-arrival
order: 3
actor_id: departing-boy
action: passes-on
target_id: sugar-cube
status: proposed
source: author correction 2026-09-22
physical: true
content: An older pupil silently gives Cian a sugar cube at the mainland pier. Its actual world time precedes the director interview, though the chapter presents it as a flashback. The later button ritual does not exist yet.
```

After:

```yaml
title: Departing boy passes a sugar cube
actor_id: departing-boy                  # S-2 reads it as role agent
action: passes-on
target_id: sugar-cube                    # entities/sugar-cube (field-typed); kind object, so S-2 reads it as role object
before: [director-interview, arrival]    # author judgement: "precedes the director interview"; arrival from "at the mainland pier"
status: proposed
source: author correction 2026-09-22
content: An older pupil silently gives Cian a sugar cube at the mainland pier. Its actual world time precedes the director interview, though the chapter presents it as a flashback. The later button ritual does not exist yet.
```

`chapter_id`, `order` and `physical` are removed mechanically. `actor_id` and `target_id` stay, because replacing them with `participants` is review S-3 (see [Open Questions](#open-questions)). Cian is not recorded as present: adding a participant is an S-3 change. The `content` is unchanged. Its second sentence is now also expressed as structure: "precedes the director interview" by `before:`, and "presents it as a flashback" by beat `the-departing-boys-sugar-cube`. Removing that sentence is *author judgement*. "The later button ritual does not exist yet" is now the lifespan on `hold-the-line-button` (record 3). If anyone adds the button to this event (for example in `participant_ids`), `outside_lifespan` reports it: as a warning while `button-ritual-created` is `proposed`, and as an error once it is `accepted`.

### 3. The button-meaning blind spot

Before: prose only. `questions/director-button-knowledge`:

```markdown
---
title: When does Mr Kelleher learn about the button tradition?
status: open
related_id: director
---
Working direction: there is no button tradition when Cian arrives. Cian and his friends create it later; Mr Kelleher does not know its meaning at first. He may eventually notice a missing button without understanding the inscription or the network it represents. Preserve this blind spot unless the author explicitly changes it.
```

`entities/hold-the-line-button` (`status: candidate`) says "Cian and his friends may make an ordinary uniform button into a new token of solidarity during collective resistance … No button ritual exists at Cian's arrival". The plotline adds "Keep the director's actual knowledge distinct from his assumptions."

After (every line is *author judgement* except the status change, because v0.1 has nothing for `migrate` to convert):

```yaml
# facts/button-meaning/record.yaml (new)
subject_id: hold-the-line-button
predicate: signifies
value: a new token of solidarity
truth: true
status: proposed
source: questions/director-button-knowledge
held_by:
  - {who: protagonist, stance: knows, from: button-ritual-created}
  - {who: director, stance: unaware}     # "Preserve this blind spot"; no until
```

```yaml
# entities/hold-the-line-button front matter (changed fields)
status: proposed                          # was candidate (M3, mechanical)
exists: {from: button-ritual-created}     # "No button ritual exists at Cian's arrival"
```

```yaml
# events/button-ritual-created (added field)
after: [arrival]                          # "the ritual does not exist when Cian arrives"
```

The question stays as a guardrail; `migrate` rewrites its `status: open` to `state: open` and `status: accepted`. Its body can link `[[button-meaning]]`. Any other stance by `director` on `button-meaning`, in any window, now gives `conflicting_stances` (decision 13). The fact has no `from_event_id`, so `knows_before_fact` does not apply. The review's example also gave `close-friend` a `knows` stance. It is left out because the records say "Cian and his friends" without naming Finn.

### 4. The sister's enrolment

Before: prose only. `entities/sister` (`status: planned`): "A possible ending reveals her enrolment in a girls-only counterpart." `events/sister-reveal`: `actor_id: protagonist`, `action: learns-about`, `target_id: girls-school`, `physical: false`, `content: Candidate progression, not settled canon.` The `chapters/22-sister-reveal` beat: "After leaving, the protagonist may learn that his parents have enrolled his sister in a girls-only counterpart." `characters/plans/protagonist.md`: "He protects his sister Niamh by reassuring himself that a boys-only school cannot take her."

After (the new fact, its stances and the beat's `reveals` are *author judgement*):

```yaml
# facts/sister-enrolled/record.yaml (new)
subject_id: sister
predicate: enrolledAt
value: girls-school
truth: true
status: proposed                          # "may learn": the whole reveal is still a proposal
source: sources/story-repository-spec.md#sister--sequel-hook
# no from_event_id: the bible says "Near the ending, after he leaves, he learns his parents ... have enrolled
# his sister", and no event records the enrolment itself. When it holds from is an author item.
held_by:
  - {who: parents, stance: knows}         # author judgement: no from, for the same reason
  - {who: protagonist, stance: unaware, until: sister-reveal}
  - {who: protagonist, stance: knows, from: sister-reveal}
```

```yaml
# chapters/22-sister-reveal front matter (beats)
beats:
  - id: departure-and-sister-reveal       # migrate: slug of the existing heading
    pov: protagonist
    location: island
    depicts: [sister-reveal]
    reveals: [sister-enrolled]
```

The reader now receives `sister-enrolled` at this beat and at no earlier one, with a derived `knows` stance because its `truth` is `true`. Without a `from_event_id` the window is open, as in v0.1, so `knows_before_fact` cannot fire until the author adds an enrolment event. When the enrolment starts to hold stays an author item (see the comment above). The "earlier hints" stay unrecorded until the author decides them (story report J4). The two protagonist stances do not conflict: `unaware` ends where `knows` starts, at `sister-reveal`.

### 5. The age fact (`facts/protagonist-age`)

Before:

```yaml
subject_id: protagonist
predicate: ageAtStart
value: '11'
status: canonical
source: author decision 2026-09-22
```

After:

```yaml
subject_id: protagonist
predicate: ageAtStart
value: '11'
truth: true                                # author judgement: migrate lists the fact (decision 12)
status: canonical
source: author decision 2026-09-22
```

The M4 step is in the prose. Three records restate the age: `entities/protagonist` ("eleven at the start by author decision"), `events/director-interview` ("briefly confirms that he is eleven", in `content` and its README copy) and `chapters/01-arrival` ("A brief age check establishes that he is eleven"). Each can link `[[protagonist-age]]` instead of restating it (*author judgement*: the wording is the author's). The manuscript's "You're eleven, Cian?" is story prose and stays. `storygrapher validate` then resolves each `[[protagonist-age]]` link as a `mentions` edge. A future age change edits one record, and the S-6 `refs` command (out of scope) can list every linking record to review.

### 6. `facts/no-force-claim`

Before:

```yaml
subject_id: boys-school
predicate: claim
value: no physical forcing of eating
status: accepted
source: sources/story-repository-spec.md
```

After:

```yaml
# facts/no-physical-forcing/record.yaml (replaces facts/no-force-claim; the whole rewrite is author judgement,
# the 'claim by someone' answer of decision 12)
subject_id: boys-school
predicate: forcesEating
value: 'false'                            # a string, as the facts profile requires
truth: undecided                          # story report J1: true, false, or deliberately ambiguous?
status: accepted
source: sources/story-repository-spec.md#food-rewards-and-trade   # "The school claims not to physically force eating."
held_by:
  - {who: boys-school, stance: claims}
```

The claim is a stance, and the in-world truth is a separate, recordable field. Because `truth` is `undecided`, `storygrapher validate` reports it as `undecided_truth` until the author answers J1. If the author wants the story never to settle it, the value becomes `ambiguous`, and agents must then protect it.

## Migration

Existing facts get **no default `truth`**. Mechanical steps are deterministic rewrites performed by `storygrapher migrate` ([v0.1 fields](#v01-fields-break-now-with-a-one-shot-migration)). Author-judgement steps are the items it lists; each one leaves its v0.1 value in place until it is answered. The split below is the spec author's proposal, except where a decision is cited.

| Change | Mechanical | Author judgement |
| --- | --- | --- |
| Layout | A story in the `data/$records` layout is moved to the item-folder layout before any other step. | — |
| Definitions | Each profile collection's `.collection/definition.yaml` is rewritten to the [v0.2 profile](#the-v02-profile): legacy columns removed, v0.2 columns added, story-added columns kept. Reserved legacy columns are also removed from every story-declared definition, such as `artifacts/food`'s `revealed_in_chapter_id`. | Each profile foreign key or column the story removed or weakened: restore it, or opt out in `storygrapher.yaml` with a reason (M5). |
| M1: chapters | Chapter `number` values become `outline.yaml`, in number order. Each "Proposed order · Presentation · Point of view · Location · Event" line becomes a beat entry, ordered by its number, and is removed from the prose. The beat ID is the heading's slug, and the heading gains `{#id}`. | Beats whose proposed numbers tie (both beats of `03-first-meals` say "Proposed order: 1", story report J9): a position or `placement: undecided`. Until answered, they keep heading order. `narrated_during` anchors for flashbacks. Shorter beat IDs and chapter ID renames. |
| M1: events | Event `chapter_id`, `order` and `scene_id` are removed (decision 18). Before that, an event whose `chapter_id` chapter has no beat depicting it gets a new beat there, so the placement is kept: the beat ID is the event ID, the heading is the event's `title`, and the beat is placed after the chapter's existing beats, by `order`. An event `frame` moves to the beat in its `chapter_id` chapter that depicts it. | An event `frame` when several beats in that chapter depict the event. An event that is itself a presentation: `past-food-vomiting` (`action: remembers`, `frame: flashback`) is depicted by a flashback beat in `02-first-ticket`, so the event can become the earlier vomiting itself (its time is "undecided" in the record), with `narrated_during` on the beat. Relative time for events that only had a presentation position (`director-records-first-refusal`). |
| M1: scenes | Each scene becomes a beat in its `chapter_id`'s chapter, with the scene ID as beat ID, placed by the scene's `order`. `event_id` becomes `depicts`, `pov_id` becomes `pov`, `location_id` becomes `location`, `frame` stays and `entity_ids` becomes `uses`. The scene `title` becomes the beat heading and its `content` the prose under it. The scene's `status` is dropped: beats have none. | A scene with no `chapter_id`, or with status `rejected` or `deprecated`: convert it or delete it. |
| M2: knowledge | Each `knowledge` record becomes one `held_by` entry on its `fact_id`: `who` from `knower_id`, `stance: knows`, `from` from `acquired_in_event_id`, and its `status` and `source` (decision 20). A `revealed_in_scene_id` adds the fact to the `reveals` of the beat made from that scene. | A knowledge record with non-empty `content`, which `held_by` has no place for. |
| M2: reveals | `revealed_in_scene_id` on any record, as above. | Each `revealed_in_chapter_id`: which beat in that chapter reveals the record. `migrate` never assigns one itself, and a beat with `placement: undecided` cannot be the answer, because its `reveals` never count. Famine's Castle: `cheesecake`, `mashed-potato` and `sugar-cube` in `01-arrival` (record 1), and `fish-pie` in `03-first-meals`, whose beats are still unplaced. |
| M2: facts | — | Every fact is classified (decision 12): an in-world proposition (set `truth`); a claim by someone in the world, which becomes a stance on a separate proposition (`no-force-claim`, `public-purpose`, `director-claimed-distinction`); or story metadata that is not an in-world proposition (`working-title`, `period`), which moves to a story-level record (story report J6). A v0.1 fact with `predicate: knows` (the Ashes sample's `alice-knows-secret`) becomes a stance on the proposition it names. Stances for the prose asymmetries. |
| M3 | `planned` and `candidate` become `proposed` (decision 7). Question `status: open` becomes `state: open` plus `status: accepted`. Diagnostic `status: open`/`resolved` becomes `state`. `name_status: proposed` becomes `provisional: [name]`. `deprecated` with a `superseded_by` value becomes `superseded` (decision 16). The boilerplate "Candidate progression, not settled canon." strings are removed. | `disputed` becomes `truth: ambiguous` or `truth: undecided`; decision 7 moves it to truth, and the value is the author's choice per fact. `deprecated` without `superseded_by`: `rejected` or `superseded` (decision 16). A record with no `status` in a collection where v0.2 requires it (for example the Ashes entities `london`, `paris`, `secret42` and `resistance`). The in-world states `alive`, `dead` and `intact`: the lifespan comes from the S-2 step, and the authorial status is the author's (for the Ashes sample, `canonical`, like its events). The story README's redefinition of `accepted`, removed once the author agrees with the M3 definition. |
| M4 | Generated blocks stay (decision 8). "Linked …: `x`" lines become `[[x]]` (typed when `x` clashes). | `EDITORIAL_REFS` entries become front-matter references or prose mentions, and the generator reads those instead of its table. Prose restatements of structured facts are replaced by links (record 5). |
| M5 | Bare references to clashing IDs in inline links and polymorphic fields become typed. Famine's Castle has 7 clashes today. | Whether to rename any clashing ID. |
| Entity folders | — | Which story collections are categories, and each record's owner. For Famine's Castle: the foods go under `food-economy` (decision 21), the pupil file under `protagonist` (spec author's proposal), `sugar-cube` waits for J3, and `alumni-gallery` stays top-level unless the author picks an owner. The move itself, the sub-collection definition and the rewrite of `foreign_key` values to `entities` are part of the Famine's Castle migration change: `migrate` cannot know which collections are categories. |
| S-1 | `world_at` becomes a full-precision `when` (decision 17). | `after`/`before`/`same_day_as` for the real relative order (Chapters 1–3 first). No date is invented. |
| S-2 | `physical` is removed. Canonical `dies` events become `exists.until` on the actor, canonical `destroyed` events become `exists.until` on the target, and accepted or canonical `restored`/`replaced` events open a new window. This is exactly the set of events v0.1's rules read. | `dies`, `destroyed`, `restored` and `replaced` events with any other status except `rejected` and `deprecated`: make each one a lifespan bound or not. As a bound it keeps its status, so a `proposed` death gives warnings, not errors (S-2). Lifespans for the prose existence constraints (the button ritual, "Cian has never touched a computer before the Lisa"). |
| Saved diagnostics | Codes with a successor are renamed (see [Diagnostics](#diagnostics-introduced-or-changed-by-v02)): `character_action_after_death` and `object_used_after_destruction` to `outside_lifespan`, `invalid_event_status` and `invalid_fact_status` to `invalid_status`, `invalid_world_date` to `invalid_world_time`. | A saved diagnostic whose code has no successor (`missing_physical_flag`, `duplicate_chapter_number`, `invalid_chapter_number`, `unknown_fact_value`): delete it or set `state: dropped`. A saved `world_time_reversal` resolution, which v0.1 keyed on events: its `beat_id` and `conflicts_with_beat_id`, because one event pair can map to several beats. |

**The Ashes sample**, migrated in this repository in the same release:

- The five chapters get `outline.yaml` and lose `number`. The scene `secret-revelation` becomes beat `secret-revelation` in `chapter-12`, depicting `secret-revealed` with `pov: alice`. Every other event gets a beat in its chapter, and `ledger-hidden`'s beat in `chapter-07` gets `frame: flashback`.
- `secret-revealed` loses `chapter_id`, `order`, `physical` and `scene_id`, and keeps `plotline_ids: [hidden-truth]`. Every event's `world_at` becomes `when`.
- `bob-death` (canonical `dies`) becomes `exists: {until: bob-death}` on `bob`. As the answers for this sample: the statuses `alive`, `dead` and `intact` are replaced by `canonical`, and `london`, `paris`, `secret42` and `resistance`, which have no status, get `status: canonical`.
- The facts `alice-london` and `alice-paris` get `truth: true`, as the answer for this sample.
- `alice-learns-secret` becomes `{who: alice, stance: knows, from: secret-revealed, status: canonical, source: chapter-12}`, and beat `secret-revelation` reveals the fact. The fact `alice-knows-secret` itself is rewritten, as the answer for this sample, to state the secret: it keeps its ID, gets `subject_id: secret42` and `truth: true`, and its predicate and value are chosen when the sample is migrated.
- `plotlines/hidden-truth`'s `revealed_in_chapter_id: chapter-12` becomes `reveals` on beat `secret-revelation`, as the answer for this sample.

## Dependencies

- story-graph-mvp
- temporal-graph-context

### Criteria of the dependencies that v0.2 supersedes

v0.2 breaks some acceptance criteria of the two specs it builds on. They are listed here; the two specs are not edited by this change (`temporal-graph-context` is owned by [PR #10](https://github.com/sneat-co/storygrapher/pull/10)).

| Spec and criterion | Superseded part | Replaced by |
| --- | --- | --- |
| temporal-graph-context: `schema-driven-integrity` | "a custom scene collection", and "Existing MVP projects still load" | `no-scenes-collection`, `v01-layout-rejected`, `one-shot-migration` |
| temporal-graph-context: `time-and-knowledge` | "a later scene of revelation, and a knowledge record", and "rejects an ordinary post-death physical action" | `derived-reader-and-beliefs`, `stance-vocabulary-and-holders`, `lifespans`, `death-and-destruction-parity` |
| temporal-graph-context: `participants-and-plotlines` | "existing projects without plotlines still load", for projects in the v0.1 layout | `v01-layout-rejected` |
| story-graph-mvp: `schema-and-references` | "when both validators run", and StoryGrapher's foreign-key check "until inGitDB enforces `foreign_key`" | `single-verdict-and-record-counts` |
| story-graph-mvp: `deterministic-diagnostics` | "duplicate chapter numbers, invalid dates, action after canonical death, and use after canonical destruction" | `outline-is-chapter-order`, `partial-and-relative-time`, `lifespans`, `death-and-destruction-parity` |

The rest of those criteria stay in force: the file-and-field precision, duplicate IDs, inverted and unknown temporal bounds, flashbacks being allowed, reader knowledge after its presentation point, no fabricated dates, bounded context, rejected alternatives, saved diagnostics, participant context, the example story and the dogfood session.

## Non-goals

From review §10 "Defer":

- Embeddings or vector retrieval. Exact graph and alias lookup come first.
- A full event-sourced world-state engine, and a generic rule DSL.
- Multi-story and universe scoping, and book-level outlines. Keeping order in `outline.yaml` leaves this possible.
- A visual graph, a timeline UI or a manuscript editor.
- Automatic identity merge.
- Custom calendars and eras.

From review §13 "Avoid":

- Numeric confidence on author canon, psychology scores and a thematic logic.
- Verb ontologies such as `physical`.
- More per-kind collections.
- Stored derived lists in authored records, and generated text inside authored files. Exception: the generated References block, which the founder decided to keep (decision 8, see [M4](#m4-generated-references-are-a-tolerated-region-one-link-representation)).
- A shared "universal graph" library with CodeGrapher.

Also out of scope for this spec:

- The rest of review S-3 (replacing `actor_id`/`target_id`), and S-4 to S-9. The S-6 query commands (`show`, `refs`, `knows`, `timeline`) consume this format but are specified separately.
- The review's experiments E1–E7. This includes the POV and reader leak checks through `uses` (E3).
- The M6 substrate ADR.

## Acceptance Criteria

Each criterion is stated as observable behaviour of the `storygrapher` CLI (its commands, findings and exit codes), so that the binary's tests can check it with fixtures built from the Famine's Castle and Ashes records quoted in this spec. Unless a criterion names another command, "when validation runs" means `storygrapher validate`.

### AC: events-are-world-only

Given an event with no `chapter_id` and no `order`, when `storygrapher validate` runs, then no finding is reported for their absence. Given an event that has `chapter_id`, `order`, `frame`, `physical` or `world_at`, then `legacy_field` (error) is reported for each, naming the field and its migration step, and no rule reads the value.

### AC: first-shown-in-and-undepicted-events

Given the after-form of Chapter 1, when events are loaded, then "first shown in" for `older-boy-passes-sugar-cube` is `01-arrival`, derived from beat `the-departing-boys-sugar-cube`, and it is not read from any stored field. Given an event with `chapter_id: 03-first-meals` depicted only by a beat in `01-arrival`, then "first shown in" is `01-arrival`. Given an event that no beat depicts, then `event_not_depicted` (warning) is reported and no error is reported for it. Given an event depicted only by a `placement: undecided` beat, then it has no "first shown in" and `event_not_depicted` is not reported.

### AC: beats-ordered-by-position

Given the after-form of `chapters/01-arrival`, when the beats are loaded, then their narrative order is `private-welcome-in-the-directors-office`, `the-crossing`, `the-departing-boys-sugar-cube`, `the-wrong-first-ticket`, and no `order` field exists on any beat or event. Swapping two list entries (and their headings) changes the order with no other edit.

### AC: beat-heading-match

Given a chapter whose `beats:` list declares a beat with no `{#id}` heading, or a `{#id}` heading with no declared beat, or two headings for one beat, when validation runs, then `beat_heading_mismatch` is reported with the chapter and beat ID. A `{#id}` heading inside a fenced code block is not a beat heading.

### AC: undecided-placement

Given `chapters/03-first-meals` with the director beat marked `placement: undecided`, when validation runs, then no ordering error is reported, every narrative comparison with that beat is `unknown`, and a fact revealed only by that beat is hidden from every reader cut-off.

### AC: outline-is-chapter-order

Given `outline.yaml` and a chapter that is missing from it, listed twice, or listed but not present, when validation runs, then `outline_mismatch` is reported. Given chapters and no `outline.yaml`, then one `outline_mismatch` names the missing file. Given a chapter with `number`, then `legacy_field` is reported, and the value does not affect narrative order.

### AC: narrating-and-depicted-time

Given the after-form of Chapter 1, when validation runs, then no `flashback_depicts_later_event` and no `world_time_reversal` are reported, although beats 2 and 3 depict events in reverse world order. Given a flashback whose depicted event is provably after its `narrated_during` event, then `flashback_depicts_later_event` is reported. Given a flashback with no `narrated_during`, then `flashback_without_anchor` is reported.

### AC: no-scenes-collection

Given the v0.2 profile definitions, then they declare no `scenes` collection. Given a story that declares one, or a `knowledge` collection, when validation runs, then `legacy_collection` (error) is reported.

### AC: truth-values

Given a fact with no `truth`, when validation runs, then `missing_truth` (error) is reported. Given a fact whose `truth` is outside `true | false | undecided | ambiguous`, then `invalid_truth` (error) is reported; `truth: true` and `truth: 'true'` are both accepted. Given `facts/no-physical-forcing` with `truth: undecided`, then `undecided_truth` (info) is reported for it. No loader assigns a default `truth`.

### AC: stance-vocabulary-and-holders

Given a `held_by` entry whose stance is outside the seven stances, then `invalid_stance` is reported. Given a `who` that resolves to neither a record in the entity tree nor `reader`, or a character bound that is not an event, or a reader bound that is not a beat, then `unknown_reference` is reported. Given an entry with `status: proposed` and a `source` on a `canonical` fact, then no finding is reported, and its effective status is `proposed`; with no `status`, its effective status is the fact's. An entry with effective status `rejected` takes part in no rule. A provably inverted stance window is `invalid_temporal_range`; an unknown order is not an error.

### AC: missing-stance-is-not-recorded

Given `facts/button-meaning` with no entry for `close-friend`, and an event in which `close-friend` acts on the button's meaning, when validation runs, then no finding is reported for `close-friend`, and `storygrapher knowledge close-friend --at-world-event E` returns no entry for `button-meaning`: a missing stance is "not recorded", not `unaware`.

### AC: unaware-is-enforced

Given `facts/button-meaning` with `director: unaware`, when an entry `{who: director, stance: knows}` is added, then `conflicting_stances` is reported. Given the sister's `protagonist` entries (`unaware` until `sister-reveal`, `knows` from `sister-reveal`), then no conflict is reported. Given `director: unaware` until event E and `director: suspects` from E, then no conflict is reported; given `unaware` with no `until` and `suspects` from E, then `conflicting_stances` is reported. Given `believes` and `claims` of the opposite by one holder in the same window, then no conflict is reported.

### AC: knowing-requires-settled-truth

Given a `knows` stance on a `truth: false` fact, then `knows_false_fact` (error) is reported. On a `truth: ambiguous` fact, `knows_unsettled_fact` (error) is reported. On a `truth: undecided` fact, `knows_unsettled_fact` (warning) is reported. Given a fact with `from_event_id: F` and a character's `knows` from an event provably before F, then `knows_before_fact` (error) is reported; the same window with `believes`, or a `knows` window that runs past the fact's `until_event_id`, is not reported.

### AC: derived-reader-and-beliefs

Given the Chapter 22 beat revealing `sister-enrolled`, when `storygrapher context sister --at-chapter C` runs for any chapter C before `22-sister-reveal`, then the fact is not in the output, and for `22-sister-reveal` and later it is. Given a beat that reveals a `truth: false` fact, then the reader's derived stance is `believes` and no `knows_false_fact` is reported. Given a hand-written `{who: reader, stance: disbelieves, from: B1, until: B2}` on a `truth: true` fact revealed at B1, then no `conflicting_stances` is reported with the derived `knows`, and the hand-written stance applies from B1 until B2. Two overlapping hand-written reader stances `believes` and `disbelieves` give `conflicting_stances`. Given a `believes` stance on a `truth: false` fact, then `storygrapher knowledge` reports it with stance `believes`, and no stored field marks it as mistaken.

### AC: one-status-vocabulary

Given a record in any collection with `status` of `idea`, `proposed`, `accepted`, `canonical`, `rejected` or `superseded` (with `superseded_by`), when validation runs, then no status finding is reported; in particular `rejected` is accepted on events and facts. Given `planned`, `candidate`, `disputed`, `deprecated` or a question's `status: open`, then `legacy_status` is reported with its migration hint. Given `superseded` without `superseded_by`, or `superseded_by` on a record that is not `superseded`, then `invalid_superseded_by` is reported. Given `status: alive` on an entity, then `legacy_status` is reported; given `status: happy`, then `invalid_status`.

### AC: question-state-and-provisional

Given a question with no `state`, or a `state` outside `open | resolved | dropped`, then `invalid_question_state` is reported. Given `provisional: [name]` on `entities/protagonist`, then no finding is reported. Given `provisional: [nickname]` on a record with no `nickname` field, then `unknown_provisional_field` is reported.

### AC: generated-blocks-ignored

Given `chapters/01-arrival/README.md` with its References block, when it is loaded, then no text between the markers appears in the record's content, in any command output or in any budget count, no inline link inside it is indexed, and no finding is reported for it. Given a start marker with no end marker, then `unterminated_generated_block` is reported. No StoryGrapher read or validate command modifies any file in the story tree.

### AC: inline-links

Given prose containing `[[protagonist-age]]`, `[[protagonist]]`, `[[questions/protagonist]]` and `[[no-such-record]]`, when validation runs, then the first and third resolve to `mentions` edges, `[[protagonist]]` is `ambiguous_reference` with the candidates `entities/protagonist` and `questions/protagonist`, and `[[no-such-record]]` is `unknown_reference`. Links inside code spans and fenced code blocks are ignored.

### AC: id-clashes-typed

Given the Famine's Castle IDs that clash across top-level collections (seven before migration), when validation runs, then each is listed once as `id_collision` with its collections, and no clash between top-level collections is an error by itself. A bare reference to a clashing ID in an inline link or a polymorphic field is `ambiguous_reference`. A value in a field declared with a single target collection, such as `subject_id: protagonist`, resolves without ambiguity. Under decision 10, a clash between the entity tree and another collection behaves the same way, and `duplicate_id` applies only within the entity tree.

### AC: single-verdict-and-record-counts

Given a story, when `storygrapher validate` runs, then it reports per-collection record counts and checks types, required fields and foreign keys itself. Given a collection directory with item folders that loads zero records, then `empty_collection` (error) is reported and the exit code is 1. Given a column value of the wrong declared type (for example a non-integer `int`), then `type_mismatch` is reported.

### AC: profile-drift

Given Famine's Castle's plotline definition at `870776b`, which drops the profile foreign keys on `entity_ids`, `chapter_ids` and `event_ids`, when validation runs, then `profile_weakened` is reported for each such field. With an entry for that field in `storygrapher.yaml`'s `profile_opt_outs`, with a reason, that field is not reported; an entry without a reason is `type_mismatch`. The dangling `no-such-event` case no longer yields a silent `[]`.

### AC: not-found-and-ambiguous

Given `context Cian nonexistent-id`, when it runs, then it exits non-zero, reports `nonexistent-id` as `not_found`, and reports `Cian` as `not_found` with candidate `entities/protagonist` (name "Cian Byrne"). Given `protagonist` as a command-line ID, then the command reports `ambiguous` with the candidates `entities/protagonist` and `questions/protagonist` and exits non-zero.

### AC: ingitdb-version-guard

Given an external `ingitdb` binary older than the declared minimum, when `storygrapher` would invoke it, then it fails with `ingitdb_version_too_old` before reading any result.

### AC: nested-entity-folders

Given `entities/protagonist/documents/cian-byrne/README.md` with `pupil_id: protagonist` and a declared `documents` sub-collection, when the story loads, then `cian-byrne` is a record in the entity tree whose owner is `entities/protagonist`. `events/director-records-first-refusal` with `pupil_file_id: cian-byrne` and `foreign_key: entities` resolves. `[[cian-byrne]]` and `[[entities/cian-byrne]]` resolve; `[[documents/cian-byrne]]` is `unknown_reference` with candidate `entities/cian-byrne`. Moving the folder to `entities/director/documents/cian-byrne` changes the derived owner, leaves `pupil_id: protagonist` unchanged, and requires no edit to any reference.

### AC: attached-files-are-not-records

Given an image and a `notes.md` directly inside `entities/castle/`, when validation runs, then neither is loaded as a record and neither produces a finding.

### AC: one-parent-and-story-wide-ids

Given two items with the same ID anywhere in the `entities` tree (for example `entities/castle/places/x` and `entities/island/places/x`, or a top-level entity and a nested one), when validation runs, then `duplicate_id` (error) is reported with both locations. Given a record or beat with the ID `reader`, or a story collection named `beats`, then `reserved_id` (error) is reported.

### AC: undeclared-subcollection

Given `entities/protagonist/document/cian-byrne/README.md` with no `document` sub-collection declared at that level, when validation runs, then `undeclared_subcollection` (warning) is reported. Given a declared sub-collection directory whose item folders load zero records, then `empty_collection` is reported.

### AC: partial-and-relative-time

Given `when` values `1983`, `1983-08` and `~1983-08`, then they are accepted, and `1983-13` is `invalid_world_time`. `1983-07` is `before` `1983-08-15`, `1983-08` against `1983-08-15` is `unknown`, and a comparison that depends on `~1983-08` alone is `unknown`. Given `harder-next-day-ticket` with `after: [{event: first-supper-refusal, gap: P1D}]`, then it compares `after` `first-supper-refusal`. Two events with no time information compare `unknown`.

### AC: chronology-cycle-and-conflict

Given A `after` B and B `after` A, then `chronology_cycle` is reported. Given A `after` B while A's `when` interval ends before B's begins, then `chronology_conflict` is reported. Chapter or beat order never turns an `unknown` comparison into `before` or `after`.

### AC: lifespans

Given `hold-the-line-button` with `exists: {from: button-ritual-created}` and `button-ritual-created` `after: [arrival]`, when the button is added as an `object` participant of `older-boy-passes-sugar-cube` (`before: [arrival]`), then `outside_lifespan` is reported as a warning while `button-ritual-created` is `proposed`, and as an error when it is `accepted` or `canonical`. When `button-ritual-created` is `rejected`, it is not reported. As a participant of `button-ritual-created` itself, it is not reported. Where the comparison is `unknown`, it is not reported. As a `patient` or `mentioned` participant, it is not reported.

### AC: beat-lifespans

Given a beat with `uses: [entities/hold-the-line-button]` (typed, because `uses` is polymorphic and the ID clashes with `plotlines/hold-the-line-button`) and `depicts: [older-boy-passes-sugar-cube]`, with `button-ritual-created` accepted, then `outside_lifespan` (error) is reported on the beat. Given a beat whose `pov` has `exists: {until: D}` with D canonical, and that depicts an event provably after D, then it is reported, including when the beat is a `flashback`. Given the same beat with `frame: dream`, then it is not reported. A beat with no `depicts` is not checked.

### AC: frames-and-lifespans

Given an event outside a participant's lifespan that is depicted only by a `dream` beat, then no `outside_lifespan` is reported. Given the same event depicted by a `flashback` beat, or by one `dream` beat and one `ordinary` beat, then it is reported.

### AC: death-and-destruction-parity

Given the Ashes sample migrated by the mechanical S-2 step, when validation runs, then every case the v0.1 tests cover for `character_action_after_death` and `object_used_after_destruction` yields `outside_lifespan` (error) or no finding exactly as before. This includes a flashback after death (reported), a proposed death (not converted by `migrate`, so not reported) and a proposed restoration that does not repair a destroyed object (reported). Every post-death event in those tests is `physical: true`. v0.2 deliberately also reports a non-physical act by a dead `agent`; a reference to a dead character uses the role `mentioned`. If the author later makes the proposed death a lifespan bound, the post-death event is reported as a warning.

### AC: physical-retired

Given events with and without `physical`, when validation runs, then an absent `physical` is never reported, a present one is `legacy_field` (error), and the verbs `dies`, `destroyed`, `uses`, `takes`, `restored` and `replaced` change no finding.

### AC: v02-profile

Given a story whose collection definitions are the v0.2 profile, when a record has a value of the wrong type or shape for a column in the [profile tables](#the-v02-profile), then `type_mismatch` (error) is reported with the record and field. Examples: `value: false` unquoted on a fact, `held_by` as a map instead of a list, a `held_by` entry without `stance`, a beat object with an unknown key or without `id`, and `exists` with a key other than `from` and `until`. Given a required profile column that is missing, then `missing_required_field` is reported. Given every after-form in [Before and after](#before-and-after-six-famines-castle-records), then none of them has a type or shape finding.

### AC: reserved-legacy-names

Given a story whose events definition declares `order` and `chapter_id` as ordinary columns, when an event stores them, then `legacy_field` is still reported for each value and for each column on the definition file. Given a story column that is not in the legacy table (for example `pupil_file_id`), then it is a legitimate extension and produces no finding.

### AC: one-shot-migration

Given a copy of Famine's Castle at `870776b`, when `storygrapher migrate --dry-run` runs, then nothing is written, and it reports the mechanical changes and the author-judgement items. When `storygrapher migrate` runs, then every mechanical step is applied, including the rewrite of each profile collection's `.collection/definition.yaml` to the v0.2 profile, and every remaining item is listed with its record, field and question. The items include each fact without `truth`, each `revealed_in_chapter_id` (never assigned to a beat by `migrate`), each profile foreign key the story weakened, the J3 sugar-cube identity, and `past-food-vomiting`. `migrate` exits non-zero. Each item's v0.1 value is still in place, so `storygrapher validate` still reports it. A `deprecated` record with a `superseded_by` value becomes `superseded`; one without it is listed for the author to choose `rejected` or `superseded`. A second run changes no file. After the listed items are answered, `storygrapher validate` reports no `legacy_field`, `legacy_collection`, `legacy_status`, `missing_truth`, `invalid_question_state` or `missing_required_field` finding. A fact that is still missing `truth` is reported once, as `missing_truth`.

### AC: v01-layout-rejected

Given the Ashes sample in its v0.1 `data/$records` layout, when `storygrapher validate` or any read command runs, then it fails, exits 2 and names `storygrapher migrate`. When `storygrapher migrate` runs on the same tree, then it reads the v0.1 layout and writes the item-folder layout, and the result loads in `storygrapher validate` once the Ashes items listed in [Migration](#migration) are answered.

### AC: existing-commands

Given the migrated Ashes sample, when `storygrapher context secret42 --at-chapter chapter-09` runs, then `alice-knows-secret` is not in the output, and with `--at-chapter chapter-12` it is, through beat `secret-revelation`. When `storygrapher knowledge alice --at-world-event ledger-found` runs, then the `held_by` entry from `secret-revealed` has state `not_yet_known`, and at `alliance-renewed` it has state `known`.

### AC: famines-castle-after-forms

Given a fixture made of the six after-forms in [Before and after](#before-and-after-six-famines-castle-records), together with the records they reference in v0.2 form, the v0.2 profile definitions, the `artifacts.food` definition as `migrate` rewrites it (without `revealed_in_chapter_id`), an `outline.yaml`, and a `{#id}` heading for each declared beat, when validation runs, then there are no errors. The only findings are `undecided_truth` for `no-physical-forcing`, `id_collision` entries, and `event_not_depicted` for referenced events whose depicting chapters are not in the fixture (such as `button-ritual-created`).

## Open Questions

The founder decided twenty-one questions on 2026-09-23; they are listed in the [Decision register](#decision-register). No question put to the founder is still waiting for an answer. What remains open is every proposal the spec author made. They are listed below, ordered by what they block, so that each one can be accepted or changed.

### Spec-author proposals awaiting review

None of these is a founder decision. Each can be accepted, changed or replaced. The Go implementation target is not listed: it is a founder instruction.

**Blocks the loader and the schema checks of `storygrapher validate`:**

1. **`actor_id`, `target_id` and `participant_ids` stay valid** ([v0.1 fields](#v01-fields-break-now-with-a-one-shot-migration)). They are v0.1 fields, but replacing them with `participants` is review S-3, which is out of scope. The alternative is to bring S-3 into v0.2 so that `migrate` rewrites them.
2. **The [v0.2 profile](#the-v02-profile) tables**: every column, type, required flag, shape and target, including `truth` as type `any`, `born` unchanged, the beat object's keys, and `beat_id`/`conflicts_with_beat_id` on saved diagnostics.
3. **[References in the entity tree](#references-in-the-entity-tree)**: `foreign_key: entities` matches the whole tree; sub-collections are not foreign-key targets; `entities/<id>` is the only typed form inside the tree; field-typed references; `beats` as a virtual collection; `reader` and `beats` as reserved names.
4. **Reserved legacy names and the reader boundary**: legacy names stay errors even when a story declares them; only `migrate` reads the v0.1 layout.
5. **Diagnostic codes and severities** not set by a decision ([Diagnostics](#diagnostics-introduced-or-changed-by-v02)): `invalid_truth`, `invalid_stance`, `invalid_superseded_by`, `reserved_id`, `knows_before_fact`, `outline_mismatch`, `beat_heading_mismatch`, `flashback_without_anchor`, `flashback_depicts_later_event`, `undeclared_subcollection`, `unterminated_generated_block`, `undecided_truth`, `legacy_status` hints, and the redefined `world_time_reversal`.
6. **Two story-root files**: `outline.yaml` for chapter order and `storygrapher.yaml` for profile opt-outs.
7. **The finding shape and exit codes** ([Findings and exit codes](#findings-and-exit-codes)): `code`, `severity`, typed record reference, field, evidence and `candidates`; exit 0, 1 and 2; and one code per problem.
8. **Candidate matching** for `not_found` and `ambiguous`: ID, name or alias, case-insensitive, in whole or by word.
9. **`id_collision` as `info`**, so a clash between collections is listed but never fails validation by itself.

**Blocks `storygrapher migrate`:**

10. **A general `migrate` command.** Decision 11 names "a one-shot migration of Famine's Castle"; a command usable on any v0.1 story is the spec author's proposal, following the coordinator's brief.
11. **The mechanical and author-judgement split** in [Migration](#migration): beat IDs from heading slugs, a beat created for each event whose chapter has none, scenes to beats, knowledge to `held_by`, canonical-only conversion of verb events, and every item listed for the author.
12. **Category moves are part of the Famine's Castle change, not `migrate`**, with the pupil file under `protagonist` and `alumni-gallery` left top-level.

**Blocks the story rules:**

13. **Lifespan bound status** ([S-2](#s-2-lifespans-replace-verb-rules-and-physical)): firm bounds (`accepted`, `canonical`) give errors and tentative bounds (`idea`, `proposed`) give warnings. v0.1 read only canonical deaths and destructions.
14. **The beat rule checks `pov` and `uses`.** The review's "a beat whose depicted time falls outside the entity's lifespan" names no entity.
15. **The derived reader stance** ([M2](#m2-one-assertion-primitive-with-in-world-truth-and-holder-stances)): `knows` on true facts, `believes` otherwise; hand-written reader stances win inside their window; derived stances are never reported.
16. **`knows_before_fact`**, which fires only when the fact records a `from_event_id`; a missing bound keeps v0.1's open-window meaning.
17. **A `held_by` entry's effective status** is its own or the fact's (decision 20), and entries that are `rejected` or `superseded` are ignored.
18. **The stance meanings table**, and deriving mistaken beliefs and rumours instead of storing them.
19. **Time details**: `~` never makes a comparison definite; `gap` is exact at its precision; lifespan windows include both bounds while fact and stance windows exclude `until`; a beat's depicted time is the span of its events; beats compare only when every event does; the `world_time_reversal` sequence skips unplaced and non-ordinary beats and crosses chapters.
20. **Frames**: the event rule is suppressed only when every depicting beat is non-factual; rejected and superseded events are ignored.
21. **Unplaced beats**: an event depicted only by unplaced beats has no "first shown in" and no `event_not_depicted` warning.
22. **`location` on both layers**: the event's world location and the beat's setting on the page.

**Blocks nothing; wording and defaults:**

23. **The one-sentence status definitions**, and reading "points to its replacement" (decision 16) as "carries `superseded_by`".
24. **The two v0.1 read commands on v0.2 data** ([Existing commands](#existing-commands-in-v02)), including the new `ended` state of `knowledge`.
25. **`unknown_fact_value` is retired without a successor**, so an entity named in a fact's `value` is no longer checked. The alternative is an optional `object_id` column on facts.

### Divergences from the review

The spec was checked against the review's final (round-2) text of M1–M5, S-1 and S-2. Differences from the review, and the reasons for each:

1. **Beat syntax is no longer gated by E6.** The review made E6 test the syntax first; the founder chose the front-matter list on 2026-09-23.
2. **`location` on both layers.** The review gives events a `location` and also calls the beat "the only owner of … `location`". This spec keeps both, with distinct meanings: the world location of an occurrence, and the setting of the beat on the page. "Only owner" is kept for `frame`, `pov`, `depicts`, `reveals` and `uses`.
3. **Examples keep `subject_id` and string `source`.** The review's examples use `subject` and `{ref: …}`. Neither rename is part of M1–M5. The structured `source` is a §11 simplification.
4. **Example content trimmed to the records and to `migrate` output.** Chapter 1 keeps its ID `01-arrival`, because the review's `arrival` would clash with `events/arrival`. Its beats carry the heading-slug IDs that `migrate` writes, not the review's `office-welcome` and `crossing-memory`. Record 2 keeps `actor_id`/`target_id` instead of the review's `participants`, because S-3 is out of scope. The review's chapter `status` is left out. The review's `reveals: [lisa-gift-claim]` (no such fact exists) and `sets_up` (S-9) are left out, and so is `close-friend`'s stance on `button-meaning` (the records do not name Finn). `sister-enrolled` gains a `source` pointing at the bible section.
5. **S-2 checked roles add `object` (founder decision 14).** The review's rule names only `agent` and `present`. The founder chose "Actors, presence, objects", which keeps v0.1's destruction check that the review's wording would have dropped.
6. **S-2 details the review leaves unstated.** Lifespan windows include both bound events, so that "Death is `until: <death event>`" does not flag the death event itself. Fact validity windows keep the v0.1 until-exclusive convention. A stateful fact uses its existing validity window instead of a new `exists` field. The frame exemption applies only when every depicting beat is non-factual. Rejected and superseded events are ignored.
7. **S-3 is pulled in partially.** S-2's rule needs roles, so this spec reads S-3's `participants` shape and maps the legacy fields. It does not replace them.
8. **Field-typed references (M5).** A field declared with one target collection is treated as typed, so the bare-uniqueness rule applies to inline links, polymorphic fields and command-line IDs. Beats resolve as the virtual collection `beats` (`[[beats/<id>]]`), not the `beat:` prefix used in review S-6.
9. **Reader stance bounds are beats (founder decision 19).** The review's misdirection example writes `until: …` without saying what it names. Decision 4 says each stance may have from/until events; decision 19 then made the reader's bounds beats and kept events for characters.
10. **Rules this spec adds** (spec author proposals, not in the review): `flashback_depicts_later_event` and `flashback_without_anchor`, `outline_mismatch`, the meaning of `~` and of `gap`, `reader` as a reserved holder and `reserved_id`, `undecided_truth` as the surface of the decided "open-decision list", `legacy_status` hints, `undeclared_subcollection`, `unknown_provisional_field`, `knows_before_fact`, `invalid_truth`, `invalid_stance` and `invalid_superseded_by`. `world_time_reversal` keeps its v0.1 name but is redefined: v0.1 compared one actor's events in chapter order; v0.2 compares consecutive placed ordinary beats. The rule that `knows` requires settled truth started here and was then decided by the founder (decision 15).
11. **Diagnostics shape.** Only the fields the ACs need are specified. The review's §11 diagnostics simplification (`evidence` + `rule` + `resolution` records) is not adopted here.
12. **Entity folders replace both of the review's options.** Review §11 offered either a `kinds.yaml` registry over one entity namespace or keeping category collections with typed references. The founder chose nested folders (decision 6), which is neither. Inside the entity tree, this changes M5's "IDs are unique within a collection, as today" into story-wide uniqueness. Decision 10 resolved the tension with decision 5: IDs are unique across the entity tree, and clashes with other collections stay typed.
13. **The sugar-cube identity stays open (decision 21).** The review treats `sugar-cube` as an identity question for the author (J3). Decision 21 keeps it "a separate question". The migration therefore merges nothing. It lists J3 as an author item, and if the answer is "distinct", one of the two records must be renamed, because both move into the entity tree.
14. **Generated References stay in records (founder decision 8).** The review's M4 says to never write generated content into authored records and to compute References on demand. The founder chose "Keep in README, tools ignore it". The block is a tolerated region, stripped on load and excluded from content, output, budgets and hashes, and the skill's References requirement stays. The accepted cost, in the chosen option's own words: "the 36-file rewrites and merge conflicts stay". Adding one link still rewrites every linked README, and two branches that each add a link to a hub such as `protagonist` still conflict. The agent-cost half of M4 (46% of loaded content, about 35% of `context protagonist`) is fixed. The `[[id]]` syntax and the one-representation-per-link rule still apply. `EDITORIAL_REFS` moves into the records rather than being retired with the generator. `unterminated_generated_block` is a spec-author addition.
15. **Undepicted events warn, and stored placement is an error at once (founder decisions 9 and 18).** The review's M1 makes `chapter_id` a derived "first depicted in" value until removal. Decision 9 matches that and adds a warning for any event no beat depicts. Decision 18 removes the "optional now" period: a stored `chapter_id` or `order` is an error in v0.2. Off-page backstory, which the review's S2 cites as an event with no chapter, therefore produces a warning by design. It never produces an error. The rule that an event depicted only by unplaced beats gets no warning is the spec author's.
16. **No compatibility window (founder decision 11).** The review migrates gradually: event `chapter_id`/`order` "become optional and deprecated" (M1), "`world_at` remains as an alias of `when`" (S-1), and "`physical` is ignored, then removed" (S-2). The founder chose "Break now": v0.2 "rejects old fields immediately; ships together with a one-shot migration of Famine's Castle". Decision 18 applies the same rule to event `chapter_id`/`order`, and decision 17 to `world_at`. The accepted cost, in the chosen option's own words: "any other story repo breaks on upgrade". Offering the migration as a general `storygrapher migrate` command for any v0.1 story is the spec author's proposal, not part of decision 11.
17. **Lifespan bounds are gated by their events' status.** The review's S-2 says only that a lifespan violation "is an error". v0.1 enforced only canonical deaths and destructions (`test_proposed_death_is_not_canon`) and accepted or canonical restorations. This spec makes accepted bounds errors too, and proposed bounds warnings, so that an AI-proposed death is visible without blocking. `migrate` converts only the events v0.1 read, so the Ashes results do not change.
18. **`held_by` entries carry `status` and `source` (founder decision 20).** The review's M2 shape is `{who, stance, from?, until?}`.
19. **The beat rule names its entities.** The review's S-2 checks "a beat whose depicted time falls outside the entity's lifespan" without saying which entity. This spec checks the beat's `pov` and the entities in its `uses`.

---
*This document follows the https://specscore.org/feature-specification*
