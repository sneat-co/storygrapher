# Existing story systems: patterns for StoryGrapher

Research checked 2026-09-22 against project-authored GitHub documentation. This is architectural comparison, not an endorsement or a claim that another project's code is suitable for reuse. StoryGrapher's [SpecScore change](../../spec/features/temporal-graph-context/README.md) records the decisions.

| System | Problem and stored state | Retrieval and continuity | Adopt / differ |
| --- | --- | --- | --- |
| [Story Skills](https://github.com/danjdewhurst/story-skills) | Markdown/YAML story bible, character and world files, scene/chapter state, timeline, promises and questions. Stable file IDs separate from prose. | CLI validates references, deaths vs chapter cast, promise/payoff order and stale knowledge/object state. Skills bring relevant files into the writing workflow; `story knowledge ... --at` scopes knowledge by chapter. Deterministic checks do not judge motivation. | Adopt file-addressed diagnostics, chapter-scoped knowledge and explicit setup/payoff links. Keep inGitDB queryable records as the center rather than making parallel Markdown copies authoritative. |
| [Novel Studio AI](https://github.com/YfengJ/novel-studio-ai) | Local SQLite bibles, character states, graph triples with validity windows, event timeline, summaries and memory chunks. | Builds a bounded Context Pack from accepted summaries, active state, graph facts and retrieved chunks; drafts do not update canon until chapter acceptance. Uses both hard checks and model review. | Adopt acceptance gating and previewable bounded context. Preserve plain Git/inGitDB authority; do not require SQLite or embeddings for basic correctness. |
| [Storyhold](https://github.com/cspiritsong/Storyhold) | Chat-local entities, mergeable duplicate identities, superseded assertions, relationship history, state cards, open arcs and perspective-specific knowledge. | Scoped deterministic retrieval with optional semantic search; chat-tree ownership guards alternate branches; model checks remain probabilistic. | Adopt careful identity merging, provenance and explicit supersession as design direction. Do not copy AGPL implementation or bind graph identity to a chat branch. |
| [NarrativeNode](https://github.com/Carasibana/NarrativeNode) | Scene/entity graph with stable identity, scene-local name changes and state changes. | Computes state at scene time, separate from presentation order; downstream changes produce warnings. | Adopt separate world and narrative coordinates and as-of queries. Keep manual graph entry optional and support ordinary conversation. |
| [SillyTavern World Info](https://github.com/SillyTavern/SillyTavern-Docs/blob/main/Usage/worldinfo.md) | Lore entries with keywords, regex, insertion positions and scope. | Activates relevant entries under token-budget and priority controls. Prompt injection of lore does not guarantee compliance or validate canon. | Adopt an explicit context budget and explain why each record was selected. Use graph edges and aliases before lexical triggers; do not equate retrieval with continuity proof. |

## Cross-system comparison

- **Characters and relationships:** Story Skills uses character files plus links; Storyhold supports merging duplicate identities and NarrativeNode records name changes at scenes; Novel Studio uses character state and temporal triples. StoryGrapher already has entity IDs and first-class relationship records, but no alias-aware lookup or as-of relation filter.
- **Events, timelines and story state:** Story Skills separates scenes and continuity state; NarrativeNode replays scene changes; Novel Studio uses event and triple validity windows. StoryGrapher has `world_at` and chapter order, but a `frame: flashback` should never replace the actual world date. Scenes need their own collection, and event participants need more than one actor/target.
- **Ideas and accepted facts:** Novel Studio gates canon on accepted chapters; Storyhold marks supersession and provenance. StoryGrapher's `proposed`/`accepted`/`canonical` states are useful, but ambiguous brainstorming must remain proposed and rejected ideas should remain reviewable rather than silently disappearing.
- **Context and long stories:** Keyword lorebooks avoid a full prompt but miss unlisted aliases. Context Packs bound output but rely on a separate store. StoryGrapher should traverse exact graph links, filter by narrative/world time when requested, cap results, report omissions, and optionally widen. Reading repository files in a process is acceptable; sending the entire repository to an LLM is not.
- **Continuity:** References, duplicate ordering, post-death physical actions, temporal range inversions and known-before-learned errors can be deterministic when the input is structured. Personality, motivation, ambiguous language and suspicious descriptions need an AI pass with confidence and evidence, never a deterministic label.
- **Agent updates:** An agent should identify changed entities from conversation, query their neighborhood, write only durable deltas, validate, then offer the diff. It should not regenerate character prose or convert every “maybe” into canon. New independent sessions should use repository state and the skill, not chat history.

## Decisions for this iteration

1. Extend the existing Git-native inGitDB graph; no database or vector index dependency.
2. Add optional storytelling collections for scenes, knowledge and plotlines, plus event participant and plotline links while preserving generic entities, relationships, facts and events as reusable primitives.
3. Derive reference checks from inGitDB collection definitions so a new collection cannot silently bypass integrity checks while installed inGitDB lacks foreign-key enforcement.
4. Add bounded context and `as-of` filters for narrative knowledge and relationship validity. Keep unknown world dates unknown; do not infer exact chronology from chapter order.
5. Use structured source fields and typed diagnostics as additions to legacy `source` strings. Existing records remain readable.
6. Leave generative drafting, semantic evaluation and author intent interpretation to the skill. The CLI reports deterministic evidence and offers a structured place for AI concerns.

## Deferred approaches

- Embedding/vector retrieval: exact graph traversal and alias matching first; test retrieval failure before adding another index.
- Automatic person merge: similar names are candidates, not proof of identity.
- Full event-sourced state engine and generic rule DSL: worthwhile only after as-of queries and continuity tests expose a concrete need.
- Hosted editor, visual graph and manuscript UI: outside this iteration.
