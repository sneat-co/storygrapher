# Ashes at the Harbor: agent trial

The sample contains Alice, Bob, Mara, two places, an organization, an object, a secret, five chapters, five events, three relationships, three sourced facts, and an unresolved question. Bob dies in chapter 7; Alice learns the secret in chapter 12. The chapter 7 ledger hiding is a flashback (`world_at` precedes Bob's death) while chapter order stays separate.

The trial used `python3 -m storygrapher --project examples/ashes context alice bob`, `python3 -m storygrapher --project examples/ashes validate`, and `ingitdb validate --path examples/ashes`. The base story passed both validators. Focused context included Alice, Bob, their sibling edge, associated facts and events, and the open question without returning unrelated entity profiles.

| Change discussed with agent | Expected handling | Actual exercise |
| --- | --- | --- |
| Add character Nia | New Markdown entity with stable ID; validate | `ingitdb insert --into=entities --key=nia` with full Markdown front matter, then both validators, passed in a temporary copy |
| Establish Nia as Alice's mentor | New relationship with endpoint checks | Inserted `nia-mentor` into a temporary copy; inGitDB returned the edge and both validators passed |
| Change when Alice left Paris | Update the event-bound fact and its provenance | Changed `alice-paris.until_event_id` to `ledger-hidden` with an author-correction source in the temporary copy; both validators passed |
| Refer to unknown person | Deterministic error | `unknown_reference` test passes; inGitDB alone currently misses this |
| Put an ordinary Alice scene in chapter 15 but earlier world time | Deterministic warning, ask if flashback | `world_time_reversal` test passes |
| Bob enters in chapter 15 after dying | Deterministic error with evidence | `character_action_after_death` names `bob-death` |
| Alice tells Mara the secret in chapter 9 | AI-detected possible inconsistency | I queried Alice's context and found `alice-knows-secret.from_event_id: secret-revealed`; that event belongs to chapter 12. I would ask whether chapter 9 is a flash-forward, Alice learned it earlier, or the proposed dialogue should change. I did not canonize it. |
| Bob appears in a chapter 15 flashback | Mark event `frame: flashback`, preserve old `world_at` | Flashback test passes without after-death error |
| Use the ledger after destroying it | Deterministic error until restoration | Destruction/restoration test passes |

For the writer-style prompt “Bob cooks supper in chapter 15,” I added a **proposed** event in a temporary copy. Validation returned `character_action_after_death`, citing `bob-death`. Changing only its world date to before Bob's death removed that error but produced `world_time_reversal`; marking the scene as a flashback is the plausible story repair. That test left the published sample unchanged.

This is a CLI and agent-procedure trial using a simulated writer prompt, not a cross-session ChatGPT or Claude acceptance run. The author decides whether a semantic concern changes canon. The review also exercised proposed death, an unfamiliar physical verb (`cooks`), world time after death despite earlier chapter placement, and a persisted resolved diagnostic with its evidence retained.
