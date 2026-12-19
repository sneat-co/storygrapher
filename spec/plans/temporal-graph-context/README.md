---
format: https://specscore.org/plan-specification
status: Draft
---

# Plan: Temporal story graph implementation

**Status:** Draft
**Source Feature:** temporal-graph-context
**Date:** 2026-09-22
**Owner:** alex
**Supersedes:** —

## Summary

Research existing story systems, upgrade the graph/skill/CLI as one coherent change, then prove it with tests and a fresh-session story exercise. The repository remains the source of truth.

## Approach

First record the research and model decisions. Next implement schema-driven generic checks and the story profile, then bounded queries, temporal validation and structured diagnostics. Finally exercise the skill against a new agent with no conversation history, refine failures, review and land through WB. UI, embeddings and a generic rule DSL remain deferred.

## Tasks

### Task 1: Research and specify graph boundaries

**Verifies:** temporal-graph-context#ac:statuses-and-diagnostics
**Status:** complete

Compare open-source systems from primary sources, record adopt/reject decisions, define generic and storytelling profile records and provenance contracts.

### Task 2: Implement schema and deterministic graph checks

**Verifies:** temporal-graph-context#ac:schema-driven-integrity, temporal-graph-context#ac:time-and-knowledge, temporal-graph-context#ac:participants-and-plotlines
**Status:** complete

Extend template and sample collections; derive FK checks from inGitDB definitions; add temporal and story-profile rules without breaking the MVP sample.

### Task 3: Implement bounded retrieval and evidence

**Verifies:** temporal-graph-context#ac:bounded-context-and-explanation, temporal-graph-context#ac:statuses-and-diagnostics
**Status:** complete

Add alias resolution, as-of chapter filtering, budgeted context, explanation and typed diagnostic fields. Test meaningful story queries.

### Task 4: Run independent-session dogfood and refine

**Verifies:** temporal-graph-context#ac:cross-session-dogfood
**Status:** complete

Give an agent only the repository, skill and a writer prompt. Observe queries, changes and continuity findings in a temporary copy, record receipts, fix concrete failures and review. Landing and remote verification follow the completed plan.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
