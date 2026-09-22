import unittest
import io
import json
import shutil
import tempfile
from contextlib import redirect_stdout
from pathlib import Path

from storygrapher.cli import bounded_context, context, explain, load, main, validate, world_knowledge


SAMPLE = Path(__file__).resolve().parents[1] / "examples" / "ashes"


class StoryGraphTests(unittest.TestCase):
    def setUp(self):
        self.graph = load(SAMPLE)

    def add_event(self, event_id, **fields):
        self.graph["events"][event_id] = {"id": event_id, "title": event_id, "status": "canonical", "source": "author trial",
                                           "physical": False, **fields}

    def test_sample_is_valid_and_context_is_focused(self):
        self.assertEqual(validate(self.graph), [])
        neighborhood = context(self.graph, ["alice", "bob"])
        self.assertTrue({"alice", "bob", "mara"}.issubset({e["id"] for e in neighborhood["entities"]}))
        self.assertIn("siblings", {r["id"] for r in neighborhood["relationships"]})
        self.assertIn("secret-revealed", {e["id"] for e in neighborhood["events"]})
        self.assertIn("chapter-12", {c["id"] for c in neighborhood["chapters"]})

    def test_flat_records_dir_loads_records_and_skips_readme(self):
        with tempfile.TemporaryDirectory() as root:
            project = Path(root) / "story"
            shutil.copytree(SAMPLE, project)
            base = project / "data" / "plotlines"
            definition = base / ".collection" / "definition.yaml"
            definition.write_text(definition.read_text().replace(
                "record_file:\n", "record_file:\n  records_dir: '.'\n  exclude_regex: '^README\\.md$'\n"
            ))
            for path in (base / "$records").iterdir():
                path.rename(base / path.name)
            (base / "$records").rmdir()
            (base / "README.md").write_text("# Browse plotlines\n")
            graph = load(project)
            self.assertIn("hidden-truth", graph["plotlines"])
            self.assertNotIn("README", graph["plotlines"])
            self.assertEqual(graph.record_paths[("plotlines", "hidden-truth")], "data/plotlines/hidden-truth.md")
            self.assertEqual(validate(graph), [])

    def test_starter_template_uses_root_level_collections(self):
        template = SAMPLE.parents[1] / "templates" / "story"
        with tempfile.TemporaryDirectory() as root:
            project = Path(root) / "story"
            shutil.copytree(template, project)
            (project / "entities" / "test-boy").mkdir()
            (project / "entities" / "test-boy" / "README.md").write_text(
                "---\nkind: character\nname: Test boy\n---\nA test character.\n"
            )
            (project / "entities" / "test-boy" / "portrait.png").write_bytes(b"image")
            (project / "chapters" / "opening").mkdir()
            (project / "chapters" / "opening" / "README.md").write_text(
                "---\nnumber: 1\ntitle: Opening\n---\nFirst chapter.\n"
            )
            (project / "events" / "arrival").mkdir()
            (project / "events" / "arrival" / "record.yaml").write_text(
                "title: Arrival\nchapter_id: opening\norder: 1\nstatus: proposed\nsource: test\nphysical: false\n"
            )
            graph = load(project)
            self.assertIn("test-boy", graph["entities"])
            self.assertIn("arrival", graph["events"])
            self.assertEqual(graph.record_paths[("entities", "test-boy")], "entities/test-boy/README.md")
            self.assertEqual(graph.record_paths[("events", "arrival")], "events/arrival/record.yaml")
            self.assertEqual(validate(graph), [])

    def test_unknown_reference(self):
        self.graph["events"]["ledger-found"]["actor_id"] = "nobody"
        self.assertIn("unknown_reference", {i["code"] for i in validate(self.graph)})

    def test_action_after_death_and_flashback(self):
        self.add_event("bob-returns", title="Bob enters", chapter_id="chapter-15", order=1,
                       world_at="2018-04-09", actor_id="bob", action="enters", physical=True)
        issues = validate(self.graph)
        self.assertEqual([i["conflicts_with"] for i in issues if i["code"] == "character_action_after_death"], ["bob-death"])
        self.graph["events"]["bob-returns"]["frame"] = "flashback"
        self.assertTrue(any(i["code"] == "character_action_after_death" for i in validate(self.graph)))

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
        self.add_event("burned", chapter_id="chapter-09", order=2, world_at="2018-04-03", action="destroyed", target_id="ledger")
        self.add_event("used", chapter_id="chapter-12", order=2, world_at="2018-04-06", actor_id="alice", action="uses", target_id="ledger", physical=True)
        self.assertIn("object_used_after_destruction", {i["code"] for i in validate(self.graph)})
        self.add_event("restored", chapter_id="chapter-12", order=1, world_at="2018-04-05", action="restored", target_id="ledger")
        self.assertNotIn("object_used_after_destruction", {i["code"] for i in validate(self.graph)})

    def test_undated_and_same_day_bounds_do_not_infer_world_order(self):
        self.add_event("start", chapter_id="chapter-15", order=2, action="changes")
        self.add_event("end", chapter_id="chapter-07", order=1, action="changes")
        self.graph["facts"]["range"] = {"id": "range", "subject_id": "alice", "predicate": "state",
            "value": "ready", "status": "canonical", "source": "author", "from_event_id": "start", "until_event_id": "end"}
        self.assertNotIn("invalid_temporal_range", {i["code"] for i in validate(self.graph)})
        self.graph["events"]["start"]["world_at"] = "2018-04-01"
        self.graph["events"]["end"]["world_at"] = "2018-04-01"
        self.assertNotIn("invalid_temporal_range", {i["code"] for i in validate(self.graph)})
        self.graph["events"]["start"]["world_at"] = "2018-04-02"
        self.assertIn("invalid_temporal_range", {i["code"] for i in validate(self.graph)})

    def test_alias_cutoff_participants_plotlines_knowledge_and_content_cap(self):
        self.graph["entities"]["alice"]["aliases"] = ["Al"]
        self.graph["entities"]["alice"]["content"] = "x" * 40
        self.graph["events"]["alliance-renewed"]["participant_ids"] = ["alice"]
        self.graph["events"]["alliance-renewed"]["plotline_ids"] = ["trust"]
        self.graph["plotlines"] = {"trust": {"id": "trust", "title": "Trust", "entity_ids": ["alice"],
                                              "revealed_in_chapter_id": "chapter-12"}}
        self.graph["knowledge"] = {
            "early": {"id": "early", "knower_id": "alice", "fact_id": "alice-knows-secret",
                      "acquired_in_event_id": "secret-revealed", "revealed_in_chapter_id": "chapter-12"},
            "late": {"id": "late", "knower_id": "alice", "fact_id": "alice-knows-secret",
                     "acquired_in_event_id": "secret-revealed", "revealed_in_chapter_id": "chapter-15"},
        }
        result = bounded_context(self.graph, ["al"], "chapter-12", content_limit=10)
        self.assertEqual(result["query"]["resolved_ids"], ["alice"])
        self.assertEqual({x["id"] for x in result["records"]["knowledge"]}, {"early"})
        self.assertEqual(result["records"]["facts"], [])
        self.assertEqual({x["id"] for x in result["records"]["plotlines"]}, {"trust"})
        alice = next(x for x in result["records"]["entities"] if x["id"] == "alice")
        self.assertNotIn("content", alice)
        self.assertEqual(self.graph["entities"]["alice"]["content"], "x" * 40)
        limited = bounded_context(self.graph, ["Al"], budget=1)
        self.assertEqual(limited["metadata"]["returned_records"], 1)
        self.assertGreater(limited["metadata"]["truncated_count"], 0)
        self.graph["knowledge"]["private"] = {"id": "private", "knower_id": "alice",
            "fact_id": "alice-knows-secret", "acquired_in_event_id": "secret-revealed"}
        cutoff = bounded_context(self.graph, ["alice"], "chapter-15")
        self.assertNotIn("private", {x["id"] for x in cutoff["records"]["knowledge"]})
        char_limited = bounded_context(self.graph, ["alice"], char_budget=700)
        serialized = json.dumps(char_limited, default=str, ensure_ascii=False, separators=(",", ":"))
        self.assertLessEqual(len(serialized), 700)
        self.assertGreater(char_limited["metadata"]["character_budget_omitted_records"], 0)

    def test_alias_collision_only_rejects_the_ambiguous_query(self):
        self.graph["entities"]["alice"]["aliases"] = ["Al"]
        self.graph["entities"]["bob"]["aliases"] = ["Al"]
        self.assertEqual(bounded_context(self.graph, ["alice"])["query"]["resolved_ids"], ["alice"])
        with self.assertRaisesRegex(ValueError, "ambiguous entity alias"):
            bounded_context(self.graph, ["Al"])

    def test_explain_and_cli_context_flags(self):
        self.graph["facts"]["alice-london"].update(source_kind="author", source_ref="decision-2",
                                                     derived_from=["events/bob-death"])
        result = explain(self.graph, "facts/alice-london")
        self.assertEqual(result["source"]["source_kind"], "author")
        self.assertEqual(result["derived_from"], ["events/bob-death"])
        output = io.StringIO()
        with redirect_stdout(output):
            code = main(["--project", str(SAMPLE), "context", "alice", "--at-chapter", "chapter-12", "--budget", "2"])
        self.assertEqual(code, 0)
        self.assertEqual(json.loads(output.getvalue())["metadata"]["returned_records"], 2)

    def test_declared_optional_collection_and_list_foreign_key(self):
        with tempfile.TemporaryDirectory() as temporary:
            project = Path(temporary) / "story"
            shutil.copytree(SAMPLE, project)
            definition = project / "data" / "scenes" / ".collection" / "definition.yaml"
            definition.parent.mkdir(parents=True, exist_ok=True)
            definition.write_text("""columns:
  title:
    type: string
    required: true
  participant_ids:
    type: list[string]
    foreign_key: entities
""")
            records = project / "data" / "scenes" / "$records"
            records.mkdir(exist_ok=True)
            (records / "arrival.yaml").write_text("participant_ids: [alice, missing-person]\n")
            graph = load(project)
            issue_by_code = {issue["code"]: issue for issue in validate(graph)
                             if issue.get("collection") == "scenes"}
            self.assertEqual(issue_by_code["unknown_reference"]["field"], "participant_ids")
            self.assertEqual(issue_by_code["unknown_reference"]["path"], "data/scenes/$records/arrival.yaml")
            self.assertEqual(issue_by_code["missing_required_field"]["field"], "title")

    def test_legacy_repository_without_definitions_keeps_core_fk_checks(self):
        with tempfile.TemporaryDirectory() as temporary:
            project = Path(temporary) / "story"
            shutil.copytree(SAMPLE, project)
            for definition in project.glob("data/*/.collection/definition.yaml"):
                definition.unlink()
            graph = load(project)
            graph["events"]["ledger-found"]["actor_id"] = "nobody"
            self.assertIn("unknown_reference", {issue["code"] for issue in validate(graph)})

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
        self.assertNotIn("suppressed", issue)
        self.assertEqual(issue["diagnostic_id"], "intentional")

    def test_world_knowledge_and_reader_cutoff(self):
        self.graph["knowledge"]["secret"] = {"id": "secret", "knower_id": "alice",
            "fact_id": "alice-knows-secret", "acquired_in_event_id": "ledger-found",
            "revealed_in_chapter_id": "chapter-12", "chapter_id": "chapter-07"}
        states = {item["knowledge_id"]: item["state"] for item in world_knowledge(self.graph, "alice", "secret-revealed")["knowledge"]}
        self.assertEqual(states["secret"], "known")
        early = bounded_context(self.graph, ["alice"], "chapter-07")["records"]
        self.assertEqual(early["knowledge"], [])
        self.assertEqual(early["relationships"], [])
        self.assertEqual(early["facts"], [])
        self.assertNotIn("content", next(e for e in early["entities"] if e["id"] == "alice"))

    def test_null_order_is_machine_readable_error(self):
        self.graph["events"]["ledger-found"]["order"] = None
        self.assertIn("missing_required_field", {i["code"] for i in validate(self.graph)})

    def test_rejected_knowledge_is_not_reported_as_known(self):
        self.graph["knowledge"]["rejected"] = {"id": "rejected", "knower_id": "alice",
            "fact_id": "alice-knows-secret", "acquired_in_event_id": "ledger-found",
            "revealed_in_chapter_id": "chapter-12", "status": "rejected", "source": "discarded draft"}
        self.assertNotIn("rejected", {item["knowledge_id"] for item in
            world_knowledge(self.graph, "alice", "secret-revealed")["knowledge"]})
        self.assertNotIn("rejected", {item["id"] for item in
            bounded_context(self.graph, ["alice"], "chapter-12")["records"]["knowledge"]})
        self.graph["knowledge"]["rejected"]["status"] = "proposed"
        candidate = next(item for item in world_knowledge(self.graph, "alice", "secret-revealed")["knowledge"]
                         if item["knowledge_id"] == "rejected")
        self.assertEqual(candidate["status"], "proposed")

    def test_resolution_cannot_suppress_integrity_error(self):
        self.graph["events"]["ledger-found"]["actor_id"] = "nobody"
        self.graph["diagnostics"]["ignore"] = {"id": "ignore", "code": "unknown_reference",
            "proposed_event_id": "ledger-found", "status": "resolved", "rationale": "ignore"}
        issue = next(i for i in validate(self.graph) if i["code"] == "unknown_reference")
        self.assertNotIn("suppressed", issue)


if __name__ == "__main__":
    unittest.main()
