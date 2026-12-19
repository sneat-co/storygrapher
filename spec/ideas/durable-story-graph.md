---
format: https://specscore.org/idea-specification
status: Draft
---

# Idea: Durable story graph

**Status:** Draft
**Date:** 2026-09-22
**Owner:** alex
**Promotes To:** —
**Supersedes:** —
**Related Ideas:** —

## Problem Statement

How might an AI agent preserve an evolving story as inspectable structured context and catch contradictions across sessions?

## Context

AI writing partners forget earlier constraints. The first proving ground is a story where Bob dies in chapter 7, Alice learns the cause in chapter 12, and a proposed chapter 15 scene must not casually make Bob act again.

## Recommended Direction

Use a writer-owned Git repository and inGitDB collections. Keep character prose readable in Markdown, important relationships and events queryable, and facts linked to their source and acceptance state. Give an agent a compact skill and CLI for neighborhood retrieval and deterministic checks.

Use semantic AI review for motives, implied knowledge, and subtle description conflicts, while clearly labeling its uncertain findings. The author can resolve an apparent contradiction through a flashback, dream, restoration, or explicit decision.

## Alternatives Considered

A hosted graph database would make local review and independent Git tools harder. A single long Markdown canon file is readable but forces the model to reload too much context. Neither is needed for the first experiment.

## MVP Scope

Git-native inGitDB collections, a context query, deterministic diagnostics, and an agent skill exercised on a sample story.

## Not Doing (and Why)

- Hosted editor — first prove the agent and Git workflow

## Key Assumptions to Validate

| Tier | Assumption | How to validate |
|------|------------|-----------------|
| Must-be-true | inGitDB can validate the chosen files | Run `ingitdb validate` on the example. |
| Should-be-true | Agent retrieval can stay narrow | Query Alice and Bob in the sample and inspect returned records. |
| Might-be-true | Semantic review catches subtle knowledge errors | Try a scene where Alice knows the secret before chapter 12. |


## SpecScore Integration

- **New Features this would create:** `story-graph-mvp`
- **Existing Features affected:** none
- **Dependencies:** none

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/idea-specification*
