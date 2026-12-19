---
format: https://specscore.org/plan-specification
status: Draft
---

# Plan: Story graph MVP implementation

**Status:** Draft
**Source Feature:** story-graph-mvp
**Date:** 2026-09-22
**Owner:** alex
**Supersedes:** —

## Summary

Deliver the smallest usable AI writing loop: inGitDB files, focused retrieval, deterministic diagnostics, an agent skill, and a realistic sample. Validate the contracts with both installed CLIs and a trial following the skill.

## Approach

First establish the schema and sample, then implement the validator and retrieval command, then use the skill to mutate a temporary story copy and inspect failures. Semantic interpretation stays in the agent procedure; hosted UI and generic graph rules are deferred.

## Tasks

### Task 1: Define Git artifacts and inGitDB schema

**Verifies:** story-graph-mvp#ac:schema-and-references
**Status:** complete

Create the seven collections, human-readable profiles, sample story, and inspect the installed inGitDB behavior. Record its current foreign-key validation gap.

### Task 2: Build focused retrieval and deterministic checks

**Verifies:** story-graph-mvp#ac:focused-context, story-graph-mvp#ac:deterministic-diagnostics, story-graph-mvp#ac:intentional-exceptions
**Status:** complete

Implement neighborhood context and structured diagnostics. Test proposed versus canonical events, death, chronology, object restoration, references, and intentional resolution.

### Task 3: Teach and trial the agent workflow

**Verifies:** story-graph-mvp#ac:agent-authority, story-graph-mvp#ac:sample-story
**Status:** complete

Install the skill in the repository, follow it during a realistic sample mutation, and record both deterministic and semantic findings. Evidence: `examples/ashes/DOGFOOD.md`; the trial added Nia and a mentor edge in a temporary copy, updated a sourced fact, caught Bob's proposed post-death action, and flagged Alice's premature knowledge as a semantic concern.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
