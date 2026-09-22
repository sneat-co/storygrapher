# StoryGrapher

StoryGrapher gives AI a durable, structured understanding of an evolving story.

The story lives in a writer-owned Git repository. [inGitDB](https://ingitdb.com) makes entities, events, facts, relationships, and questions queryable and validates their schemas. A small StoryGrapher command checks references and story-specific contradictions. An installable [AI skill](skills/storygrapher/SKILL.md) tells an agent how to update the graph during ordinary conversation and how to separate author decisions from brainstorming or AI inference.

StoryGrapher is a codename and an MVP. The reusable primitives could eventually describe projects or histories; this repository deliberately tests them on fiction.

## Try the sample

```sh
python3 -m pip install -r requirements.txt
ingitdb validate --path examples/ashes
python3 -m storygrapher --project examples/ashes context alice bob
python3 -m storygrapher --project examples/ashes validate
python3 -m unittest discover -s tests -v
```

Copy `templates/story/` into a new Git repository to start a story. Install `skills/storygrapher/SKILL.md` in an agent's skill directory, or point the agent at it. The sample is in `examples/ashes/`. Run the commands from this repository root, or install this package into the agent environment.

The schema is under `templates/story/data/*/.collection/definition.yaml`. Markdown records keep profiles pleasant to read; YAML records keep edges and chronology concise. IDs come from filenames. World time (`world_at`) and narrative order (chapter `number`) are distinct. Facts carry a source and acceptance status. Diagnostics are structured, and an intentional flashback can be marked with `frame: flashback`.

`storygrapher validate` performs reference and story rules and emits JSON. Exit 1 means deterministic errors; exit 2 means invalid input. `ingitdb validate` handles collection schemas and record constraints. The installed inGitDB CLI accepts a dangling foreign key despite the schema declaration, so the StoryGrapher checker currently enforces those references. The agent performs semantic analysis separately and labels it as uncertain. The author decides canon.

The product contract and open questions live in [SpecScore](spec/features/story-graph-mvp/README.md). No hosted database, editor, or vector index is required.
