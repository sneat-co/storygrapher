---
format: https://specscore.org/features-index-specification
---

# Features

Feature specifications for this project.

## Index

| Feature | Status | Description |
|---------|--------|-------------|
| [Story graph MVP](story-graph-mvp/README.md) | Draft | Persist story context in inGitDB and validate it during AI-assisted writing. The author is the authority over canon; agents record provenance and keep tentative ideas separate. |
| [Temporal story graph and bounded context](temporal-graph-context/README.md) | Draft | Extend the Git-native graph with structured provenance, temporal knowledge, first-class scenes, and bounded context while preserving agent authority over canon. |
| [Story graph format v0.2](story-graph-v02/README.md) | Draft | Separate world events from ordered beats, give facts in-world truth and holder stances, use one authorial status vocabulary, strip generated References on load, nest typed records inside entity folders, and make `storygrapher validate` the single verdict with unambiguous references. Partial and relative world time and lifespans are included because the beat time model depends on them. v0.1-only fields are errors, and `storygrapher migrate` converts a v0.1 story in one run. |

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/features-index-specification*
