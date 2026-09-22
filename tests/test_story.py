import unittest
from pathlib import Path

from storygrapher.cli import context, load, validate


SAMPLE = Path(__file__).resolve().parents[1] / "examples" / "ashes"


class StoryGraphTests(unittest.TestCase):
    def setUp(self):
        self.graph = load(SAMPLE)

    def add_event(self, event_id, **fields):
        self.graph["events"][event_id] = {"id": event_id, "status": "canonical", "source": "author trial",
                                           "physical": False, **fields}

    def test_sample_is_valid_and_context_is_focused(self):
        self.assertEqual(validate(self.graph), [])
        neighborhood = context(self.graph, ["alice", "bob"])
        self.assertTrue({"alice", "bob", "mara"}.issubset({e["id"] for e in neighborhood["entities"]}))
        self.assertIn("siblings", {r["id"] for r in neighborhood["relationships"]})
        self.assertIn("secret-revealed", {e["id"] for e in neighborhood["events"]})
        self.assertIn("chapter-12", {c["id"] for c in neighborhood["chapters"]})

    def test_unknown_reference(self):
        self.graph["events"]["ledger-found"]["actor_id"] = "nobody"
        self.assertIn("unknown_reference", {i["code"] for i in validate(self.graph)})

    def test_action_after_death_and_flashback(self):
        self.add_event("bob-returns", title="Bob enters", chapter_id="chapter-15", order=1,
                       world_at="2018-04-09", actor_id="bob", action="enters", physical=True)
        issues = validate(self.graph)
        self.assertEqual([i["conflicts_with"] for i in issues if i["code"] == "character_action_after_death"], ["bob-death"])
        self.graph["events"]["bob-returns"]["frame"] = "flashback"
        self.assertFalse(any(i["code"] == "character_action_after_death" for i in validate(self.graph)))

    def test_world_chronology_allows_revealed_flashback(self):
        self.add_event("bob-memory", chapter_id="chapter-15", order=1, world_at="2018-03-29",
                       actor_id="bob", action="walks", frame="flashback", physical=True)
        self.assertFalse(any(i["code"] == "character_action_after_death" for i in validate(self.graph)))

    def test_world_time_reversal_is_warning(self):
        self.add_event("alice-earlier", chapter_id="chapter-15", order=1, world_at="2018-03-01",
                       actor_id="alice", action="walks", physical=True)
        issues = validate(self.graph)
        self.assertTrue(any(i["code"] == "world_time_reversal" and i["severity"] == "warning" for i in issues))

    def test_destroyed_object_requires_restoration(self):
        self.add_event("burned", chapter_id="chapter-09", order=2, action="destroyed", target_id="ledger")
        self.add_event("used", chapter_id="chapter-12", order=2, actor_id="alice", action="uses", target_id="ledger", physical=True)
        self.assertIn("object_used_after_destruction", {i["code"] for i in validate(self.graph)})
        self.add_event("restored", chapter_id="chapter-12", order=1, action="restored", target_id="ledger")
        self.assertNotIn("object_used_after_destruction", {i["code"] for i in validate(self.graph)})

    def test_proposed_restoration_does_not_repair_destroyed_object(self):
        self.add_event("burned", chapter_id="chapter-09", order=2, world_at="2018-04-10",
                       action="destroyed", target_id="ledger")
        self.add_event("restored", chapter_id="chapter-12", order=1, world_at="2018-04-05",
                       action="restored", target_id="ledger", status="proposed")
        self.add_event("used", chapter_id="chapter-15", order=1, world_at="2018-04-11",
                       actor_id="alice", action="uses", target_id="ledger", physical=True)
        self.assertIn("object_used_after_destruction", {i["code"] for i in validate(self.graph)})

    def test_chapter_and_fact_status(self):
        self.graph["chapters"]["chapter-15"]["number"] = 14
        self.graph["facts"]["alice-london"]["status"] = "guessed"
        codes = {i["code"] for i in validate(self.graph)}
        self.assertIn("duplicate_chapter_number", codes)
        self.assertIn("invalid_fact_status", codes)

    def test_proposed_death_is_not_canon(self):
        self.graph["events"]["bob-death"]["status"] = "proposed"
        self.add_event("bob-cooks", chapter_id="chapter-15", order=1, world_at="2018-04-09",
                       actor_id="bob", action="cooks", physical=True)
        self.assertNotIn("character_action_after_death", {i["code"] for i in validate(self.graph)})

    def test_proposed_action_is_checked_against_canon(self):
        self.add_event("bob-cooks", chapter_id="chapter-15", order=1, world_at="2018-04-09",
                       actor_id="bob", action="cooks", physical=True, status="proposed")
        self.assertIn("character_action_after_death", {i["code"] for i in validate(self.graph)})

    def test_later_world_time_trumps_earlier_chapter(self):
        self.add_event("bob-cooks", chapter_id="chapter-07", order=0, world_at="2018-04-09",
                       actor_id="bob", action="cooks", physical=True)
        self.assertIn("character_action_after_death", {i["code"] for i in validate(self.graph)})

    def test_persisted_resolution_preserves_evidence(self):
        self.add_event("bob-cooks", chapter_id="chapter-15", order=1, world_at="2018-04-09",
                       actor_id="bob", action="cooks", physical=True)
        self.graph["diagnostics"]["intentional"] = {"id": "intentional", "code": "character_action_after_death",
            "proposed_event_id": "bob-cooks", "conflicts_with_id": "bob-death", "status": "resolved",
            "rationale": "The author confirmed a resurrection scene outside this excerpt."}
        issue = next(i for i in validate(self.graph) if i["code"] == "character_action_after_death")
        self.assertTrue(issue["suppressed"])
        self.assertEqual(issue["diagnostic_id"], "intentional")

    def test_resolution_cannot_suppress_integrity_error(self):
        self.graph["events"]["ledger-found"]["actor_id"] = "nobody"
        self.graph["diagnostics"]["ignore"] = {"id": "ignore", "code": "unknown_reference",
            "proposed_event_id": "ledger-found", "status": "resolved", "rationale": "ignore"}
        issue = next(i for i in validate(self.graph) if i["code"] == "unknown_reference")
        self.assertNotIn("suppressed", issue)


if __name__ == "__main__":
    unittest.main()
