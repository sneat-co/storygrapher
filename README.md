# StoryGrapher

StoryGrapher gives AI a durable, structured understanding of an evolving story.

The story lives in a writer-owned Git repository. [inGitDB](https://ingitdb.com) makes entities, events, facts, relationships, and questions queryable and validates their schemas. A small StoryGrapher command checks references and story-specific contradictions. An installable [AI skill](skills/storygrapher/SKILL.md) tells an agent how to update the graph during ordinary conversation and how to separate author decisions from brainstorming or AI inference.

StoryGrapher is a codename and an MVP. The reusable primitives could eventually describe projects or histories; this repository deliberately tests them on fiction.

## Try the sample

```sh
python3 -m pip install -r requirements.txt
ingitdb validate --path examples/ashes
python3 -m storygrapher --project examples/ashes context alice bob
python3 -m storygrapher --project examples/ashes context alice --at-chapter chapter-12 --budget 8 --char-budget 5000
python3 -m storygrapher --project examples/ashes explain events/ledger-found
python3 -m storygrapher --project examples/ashes knowledge alice --at-world-event secret-revealed
python3 -m storygrapher --project examples/ashes validate
python3 -m unittest discover -s tests -v
```

Copy `templates/story/` into a new Git repository to start a story. Install `skills/storygrapher/SKILL.md` in an agent's skill directory, or point the agent at it. The sample is in `examples/ashes/`. Run the commands from this repository root, or install this package into the agent environment.

The schema is under each root collection's `.collection/definition.yaml`, for example `templates/story/chapters/.collection/definition.yaml`. The template reserves `data/` for auxiliary material such as CSV files. It uses `record_file.records_dir: '.'` and item directories: `plotlines/hold-the-line-button/README.md` is a queryable record and can sit beside illustrations or notes. YAML items use `<id>/record.yaml` with a sibling README for browsing. Use inGitDB CLI v0.67.0 or newer for this layout. StoryGrapher also reads older `$records` layouts when `records_dir` is omitted. Markdown records keep profiles pleasant to read; YAML records keep edges and chronology concise. IDs come from item directory names. World time (`world_at`) and narrative order (chapter `number`) are distinct. The template includes optional scenes, knowledge, and plotlines. Facts carry a source and acceptance status; events can link participants and plotlines. A knowledge record separates a character learning a fact from the chapter where the reader learns it. An intentional flashback can be marked with `frame: flashback` while retaining its actual world date. Projects can add artifact categories as dotted inGitDB collections, such as `artifacts.food: artifacts/food` in `.ingitdb/root-collections.yaml`; each category has its own definition and item folders with README pages. The [skill](skills/storygrapher/SKILL.md) describes category creation and correction propagation.

`context` accepts entity IDs or aliases, an optional chapter cutoff, record count budget, per-record content limit, and total character budget. It returns stable one-hop context with truncation metadata. A chapter cutoff includes only explicitly revealed facts, relationships, knowledge, questions and plotlines; entity profiles are reduced to identity fields to avoid future-story leakage. `knowledge CHARACTER --at-world-event EVENT` compares explicit acquisition and query dates, reporting `unknown` for undated or same-day order. `explain` returns recorded provenance for a fact or event; it does not infer evidence. When a writer revises an idea, the [skill](skills/storygrapher/SKILL.md) searches incoming graph links and human documents such as profiles, plans and drafts, then updates every affected projection and checks for stale text.

`storygrapher validate` performs reference and story rules and emits JSON. Exit 1 means deterministic errors; exit 2 means invalid input. `ingitdb validate` handles collection schemas and record constraints. The installed inGitDB CLI accepts a dangling foreign key despite the schema declaration, so the StoryGrapher checker currently enforces those references. The agent performs semantic analysis separately and labels it as uncertain. The author decides canon.

The [MVP contract](spec/features/story-graph-mvp/README.md), [temporal graph extension](spec/features/temporal-graph-context/README.md), and [research comparison](docs/research/story-systems-2026-09-22.md) record the product decisions. No hosted database, editor, or vector index is required.
