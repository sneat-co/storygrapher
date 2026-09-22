"""Small, deterministic companion to inGitDB for story-specific queries and checks."""

from __future__ import annotations

import argparse
import json
import re
import sys
from datetime import date
from pathlib import Path

import yaml

COLLECTIONS = ("entities", "chapters", "events", "relationships", "facts", "questions", "diagnostics")
REFERENCES = {
    "events": {"chapter_id": "chapters", "actor_id": "entities", "target_id": "entities"},
    "relationships": {"subject_id": "entities", "object_id": "entities", "from_event_id": "events", "until_event_id": "events"},
    "facts": {"subject_id": "entities", "from_event_id": "events", "until_event_id": "events"},
    "questions": {"related_id": "entities"},
    "diagnostics": {"entity_id": "entities", "proposed_event_id": "events", "conflicts_with_id": "events"},
}


class StoryGraph(dict):
    """Dictionary-compatible graph with schema metadata used by generic checks."""

    def __init__(self, *args, definitions=None, record_paths=None, **kwargs):
        super().__init__(*args, **kwargs)
        self.definitions = definitions or {}
        self.record_paths = record_paths or {}


def read_record(path: Path) -> dict:
    raw = path.read_text()
    if path.suffix == ".md":
        if not raw.startswith("---\n"):
            raise ValueError("Markdown record requires YAML front matter")
        _, header, body = raw.split("---", 2)
        data = yaml.safe_load(header) or {}
        data["content"] = body.strip()
    else:
        data = yaml.safe_load(raw) or {}
    if not isinstance(data, dict):
        raise ValueError("record must be a mapping")
    data["id"] = path.stem
    return data


def load(project: Path) -> dict[str, dict[str, dict]]:
    roots_path = project / ".ingitdb" / "root-collections.yaml"
    if not roots_path.exists():
        raise ValueError(f"not a StoryGrapher inGitDB project: {project}")
    roots = yaml.safe_load(roots_path.read_text()) or {}
    if not isinstance(roots, dict):
        raise ValueError(".ingitdb/root-collections.yaml must be a mapping")
    # Legacy repositories may omit one of the original roots but retain its directory.
    collections = dict(roots)
    for collection in COLLECTIONS:
        legacy = project / "data" / collection
        if collection not in collections and legacy.exists():
            collections[collection] = str(legacy.relative_to(project))
    graph = StoryGraph(definitions={}, record_paths={})
    for collection, relative in collections.items():
        base = project / str(relative)
        definition_path = base / ".collection" / "definition.yaml"
        definition = yaml.safe_load(definition_path.read_text()) or {} if definition_path.exists() else {}
        if not isinstance(definition, dict):
            raise ValueError(f"collection definition must be a mapping: {definition_path}")
        graph.definitions[collection] = definition
        record_file = definition.get("record_file") or {}
        records_dir = record_file.get("records_dir", "$records")
        directory = base if records_dir == "." else base / records_dir
        name_template = record_file.get("name", "{key}.yaml")
        pattern = name_template.replace("{key}", "*")
        key_pattern = re.compile("^" + re.escape(name_template).replace(r"\{key\}", r"(?P<key>[^/]+)") + "$")
        excluded = re.compile(record_file["exclude_regex"]) if record_file.get("exclude_regex") else None
        records = {}
        for path in sorted(directory.glob(pattern)):
            if not path.is_file() or path.suffix not in (".yaml", ".md"):
                continue
            if excluded and excluded.search(path.name):
                continue
            match = key_pattern.fullmatch(path.relative_to(directory).as_posix())
            if not match:
                continue
            key = match.group("key")
            if key in records:
                raise ValueError(f"duplicate ID: {collection}/{key}")
            record = read_record(path)
            record["id"] = key
            records[key] = record
            graph.record_paths[(collection, key)] = str(path.relative_to(project))
        graph[collection] = records
    for collection in COLLECTIONS:
        graph.setdefault(collection, {})
    return graph


def diagnostic(code: str, severity: str, entity: str, event: str, conflict: str, message: str) -> dict:
    return {"code": code, "severity": severity, "entity": entity, "proposed_event": event,
            "conflicts_with": conflict, "message": message}


def _values(value):
    if value is None or value == "":
        return []
    return value if isinstance(value, list) else [value]


def validate_schema(graph: dict) -> list[dict]:
    """Validate declared collection constraints without story-domain assumptions."""
    issues = []
    definitions = getattr(graph, "definitions", {})
    paths = getattr(graph, "record_paths", {})
    if definitions:
        reference_sets = {}
        for collection in graph:
            declared = {
                field: column.get("foreign_key")
                for field, column in (definitions.get(collection, {}).get("columns") or {}).items()
                if isinstance(column, dict) and column.get("foreign_key")
            }
            if declared or definitions.get(collection):
                reference_sets[collection] = declared
            elif collection in REFERENCES:
                reference_sets[collection] = REFERENCES[collection]
    else:
        reference_sets = REFERENCES
    for collection, fields in reference_sets.items():
        for record in graph.get(collection, {}).values():
            for field, target in fields.items():
                for value in _values(record.get(field)):
                    if str(value) not in graph.get(target, {}):
                        issue = diagnostic(
                            "unknown_reference", "error", record["id"], record["id"], "",
                            f"{collection}/{record['id']}.{field} refers to missing {target}/{value}",
                        )
                        issue.update(collection=collection, record_id=record["id"], field=field,
                                     value=value, target_collection=target,
                                     path=paths.get((collection, record["id"]), f"{collection}/{record['id']}"))
                        issues.append(issue)
            columns = (definitions.get(collection, {}).get("columns") or {})
            for field, column in columns.items():
                if isinstance(column, dict) and column.get("required") and record.get(field) in (None, "", []):
                    issue = diagnostic("missing_required_field", "error", record["id"], record["id"], "",
                                       f"{collection}/{record['id']}.{field} is required")
                    issue.update(collection=collection, record_id=record["id"], field=field,
                                 path=paths.get((collection, record["id"]), f"{collection}/{record['id']}"))
                    issues.append(issue)
    return issues


def validate(graph: dict) -> list[dict]:
    issues = validate_schema(graph)
    definitions = getattr(graph, "definitions", {})
    def required(collection: str, field: str) -> bool:
        if not definitions:
            return True
        column = (definitions.get(collection, {}).get("columns") or {}).get(field, {})
        return isinstance(column, dict) and column.get("required") is True
    chapters = graph["chapters"]
    numbers = {}
    for ch in chapters.values():
        n = ch.get("number")
        if not isinstance(n, int) or n < 1:
            issues.append(diagnostic("invalid_chapter_number", "error", ch["id"], "", "", "Chapter number must be positive"))
        elif n in numbers:
            issues.append(diagnostic("duplicate_chapter_number", "error", ch["id"], "", numbers[n], f"Chapter number {n} is duplicated"))
        else:
            numbers[n] = ch["id"]
    events = graph["events"]
    def rank(event: dict) -> tuple:
        ch = chapters.get(event.get("chapter_id"), {})
        number, order = ch.get("number"), event.get("order")
        return (number if isinstance(number, int) else -1, order if isinstance(order, int) else -1)
    def after(event: dict, earlier: dict) -> bool:
        if event.get("world_at") and earlier.get("world_at"):
            return str(event["world_at"]) > str(earlier["world_at"])
        return False
    deaths = {}
    destructions = {}
    for event in events.values():
        action = event.get("action")
        if required("events", "status") and event.get("status") not in {"proposed", "accepted", "canonical", "disputed", "deprecated"}:
            issues.append(diagnostic("invalid_event_status", "error", "", event["id"], "", "Event status is required"))
        if required("events", "physical") and not isinstance(event.get("physical"), bool):
            issues.append(diagnostic("missing_physical_flag", "error", "", event["id"], "", "Event physical flag must be boolean"))
        if action == "dies" and event.get("actor_id") and event.get("status") == "canonical":
            deaths.setdefault(event["actor_id"], []).append(event)
        if action == "destroyed" and event.get("target_id") and event.get("status") == "canonical":
            destructions.setdefault(event["target_id"], []).append(event)
        world_at = event.get("world_at")
        if world_at:
            try:
                date.fromisoformat(str(world_at))
            except ValueError:
                issues.append(diagnostic("invalid_world_date", "error", "", event["id"], "", f"Invalid world date: {world_at}"))
    for actor in graph["entities"]:
        sequence = sorted((e for e in events.values() if e.get("actor_id") == actor and e.get("world_at")), key=rank)
        for earlier, later in zip(sequence, sequence[1:]):
            if later.get("frame", "ordinary") == "ordinary" and str(later["world_at"]) < str(earlier["world_at"]):
                issues.append(diagnostic("world_time_reversal", "warning", actor, later["id"], earlier["id"],
                                         "Narrative order moves backward in world time; mark a flashback if intentional"))
    for event in events.values():
        actor = event.get("actor_id")
        frame = event.get("frame", "ordinary")
        if actor in deaths and event.get("physical") is True and event.get("status") in {"proposed", "accepted", "canonical"}:
            for death in deaths[actor]:
                if after(event, death):
                    issues.append(diagnostic("character_action_after_death", "error", actor, event["id"], death["id"],
                                             f"{actor} performs a physical action after canonical death"))
        target = event.get("target_id")
        if target in destructions and event.get("action") in {"uses", "takes"} and event.get("status") in {"proposed", "accepted", "canonical"}:
            for destroyed in destructions[target]:
                restored = any(e.get("target_id") == target and e.get("action") in {"restored", "replaced"}
                               and e.get("status") in {"accepted", "canonical"} and after(e, destroyed) and after(event, e)
                               for e in events.values())
                if after(event, destroyed) and not restored:
                    issues.append(diagnostic("object_used_after_destruction", "error", target, event["id"], destroyed["id"],
                                             f"{target} is used after destruction without restoration"))
    for fact in graph["facts"].values():
        if required("facts", "status") and fact.get("status") not in {"proposed", "accepted", "canonical", "disputed", "deprecated"}:
            issues.append(diagnostic("invalid_fact_status", "error", fact.get("subject_id", ""), "", "", f"Invalid status on fact {fact['id']}"))
        if fact.get("predicate") in {"knows", "livesAt"} and fact.get("status") == "canonical" and fact.get("value") not in graph["entities"]:
            issues.append(diagnostic("unknown_fact_value", "error", fact.get("subject_id", ""), "", "", f"Fact {fact['id']} value must name an entity"))
        start = events.get(fact.get("from_event_id"))
        end = events.get(fact.get("until_event_id"))
        if start and end and start.get("world_at") and end.get("world_at") and after(start, end):
            issues.append(diagnostic("invalid_temporal_range", "error", fact.get("subject_id", ""),
                                     start["id"], end["id"], f"Fact {fact['id']} starts after it ends"))
    for relationship in graph["relationships"].values():
        start = events.get(relationship.get("from_event_id"))
        end = events.get(relationship.get("until_event_id"))
        if start and end and start.get("world_at") and end.get("world_at") and after(start, end):
            issues.append(diagnostic("invalid_temporal_range", "error", relationship.get("subject_id", ""),
                                     start["id"], end["id"], f"Relationship {relationship['id']} starts after it ends"))
    suppressible = {"world_time_reversal"}
    for issue in issues:
        for saved in graph["diagnostics"].values():
            if (saved.get("code") == issue["code"] and saved.get("proposed_event_id") == issue["proposed_event"]
                    and saved.get("conflicts_with_id", "") == issue["conflicts_with"] and saved.get("status") == "resolved"
                    and saved.get("rationale")):
                issue["resolution"] = saved["rationale"]
                issue["diagnostic_id"] = saved["id"]
                if issue["code"] in suppressible:
                    issue["suppressed"] = True
    return sorted(issues, key=lambda i: (i["code"], i["proposed_event"], i["entity"]))


def _chapter_number(graph: dict, chapter_id: str | None) -> int:
    chapter = graph.get("chapters", {}).get(chapter_id, {})
    number = chapter.get("number")
    return number if isinstance(number, int) else -1


def _at_or_before(graph: dict, record: dict, chapter_id: str | None) -> bool:
    if not chapter_id:
        return True
    record_chapter = record.get("revealed_in_chapter_id") or record.get("chapter_id")
    if not record_chapter and record.get("revealed_in_scene_id"):
        record_chapter = graph.get("scenes", {}).get(record["revealed_in_scene_id"], {}).get("chapter_id")
    return bool(record_chapter) and _chapter_number(graph, record_chapter) <= _chapter_number(graph, chapter_id)


def bounded_context(graph: dict, ids: list[str], chapter_id: str | None = None,
                    budget: int | None = None, content_limit: int = 2000,
                    char_budget: int | None = None) -> dict:
    """Return an alias-aware, stable one-hop neighborhood and truncation metadata."""
    aliases = {}
    for entity in graph["entities"].values():
        for term in [entity["id"], entity.get("name"), *_values(entity.get("aliases"))]:
            if term:
                key = str(term).casefold()
                aliases.setdefault(key, set()).add(entity["id"])
    selected = set()
    for value in ids:
        if value in graph["entities"]:
            selected.add(value)
            continue
        matches = aliases.get(str(value).casefold(), set())
        if len(matches) > 1:
            raise ValueError(f"ambiguous entity alias: {value}")
        selected.add(next(iter(matches), value))
    if chapter_id and chapter_id not in graph["chapters"]:
        raise ValueError(f"chapter not found: {chapter_id}")
    result = {name: [] for name in ("entities", "chapters", "relationships", "facts", "events", "scenes", "knowledge", "plotlines", "questions")}
    def reader_visible(record: dict) -> bool:
        return not chapter_id or (record.get("status") not in {"rejected", "deprecated"}
                                  and bool(record.get("revealed_in_chapter_id") or record.get("revealed_in_scene_id"))
                                  and _at_or_before(graph, record, chapter_id))
    result["relationships"] = [x for x in graph["relationships"].values()
                               if (x.get("subject_id") in selected or x.get("object_id") in selected)
                               and reader_visible(x)]
    result["events"] = [x for x in graph["events"].values()
                        if (x.get("actor_id") in selected or x.get("target_id") in selected
                            or bool(selected.intersection(_values(x.get("participant_ids")))))
                        and _at_or_before(graph, x, chapter_id)]
    visible_events = {x["id"] for x in result["events"]}
    result["facts"] = [x for x in graph["facts"].values()
                       if (x.get("subject_id") in selected or x.get("value") in selected)
                       and reader_visible(x)]
    result["questions"] = [x for x in graph["questions"].values()
                           if x.get("related_id") in selected and x.get("status") not in {"resolved", "rejected"}
                           and reader_visible(x)]
    adjacent = selected | {x.get("subject_id") for x in result["relationships"]} | {x.get("object_id") for x in result["relationships"]}
    result["entities"] = [x for x in graph["entities"].values() if x["id"] in adjacent]
    chapter_ids = {x.get("chapter_id") for x in result["events"]}
    result["scenes"] = [x for x in graph.get("scenes", {}).values()
                        if _at_or_before(graph, x, chapter_id)
                        and (x.get("chapter_id") in chapter_ids or x.get("pov_id") in selected
                             or bool(selected.intersection(_values(x.get("entity_ids")))))]
    chapter_ids |= {x.get("chapter_id") for x in result["scenes"]}
    fact_ids = {x["id"] for x in result["facts"]}
    result["knowledge"] = [x for x in graph.get("knowledge", {}).values()
                           if reader_visible(x)
                           and (not chapter_id or graph.get("facts", {}).get(x.get("fact_id"), {}).get("status") not in {"rejected", "deprecated"})
                           and (x.get("knower_id") in selected or x.get("fact_id") in fact_ids)]
    plotline_ids = {plotline_id for event in result["events"] for plotline_id in _values(event.get("plotline_ids"))}
    result["plotlines"] = [x for x in graph.get("plotlines", {}).values()
                           if (x["id"] in plotline_ids or bool(selected.intersection(_values(x.get("entity_ids")))))
                           and reader_visible(x)]
    result["chapters"] = [x for x in graph["chapters"].values() if x["id"] in chapter_ids]
    # Context is a projection; clipping it must never mutate the loaded graph.
    for collection in result:
        result[collection] = [dict(record) for record in result[collection]]
    if chapter_id:
        result["entities"] = [{key: record[key] for key in ("id", "kind", "name", "aliases") if key in record}
                              for record in result["entities"]]
    for records in result.values():
        records.sort(key=lambda record: record["id"])
    ordered = [(collection, record) for collection in result for record in result[collection]]
    total = len(ordered)
    if budget is not None:
        if budget < 0:
            raise ValueError("budget must be non-negative")
        allowed = {(collection, record["id"]) for collection, record in ordered[:budget]}
        for collection in result:
            result[collection] = [record for record in result[collection]
                                  if (collection, record["id"]) in allowed]
    truncated_chars = 0
    if content_limit < 0:
        raise ValueError("content limit must be non-negative")
    for records in result.values():
        for record in records:
            content = record.get("content")
            if isinstance(content, str) and len(content) > content_limit:
                truncated_chars += len(content) - content_limit
                record["content"] = content[:content_limit]
                record["content_truncated_chars"] = len(content) - content_limit
    char_omitted = 0
    def response() -> dict:
        returned = sum(len(records) for records in result.values())
        return {"query": {"ids": ids, "resolved_ids": sorted(selected), "at_chapter": chapter_id,
                           "budget": budget, "content_limit": content_limit, "char_budget": char_budget}, "records": result,
                "metadata": {"total_records": total, "returned_records": returned,
                             "truncated_count": total - returned,
                             "character_budget_omitted_records": char_omitted,
                             "truncated_char_count": truncated_chars}}
    if char_budget is not None:
        if char_budget < 0:
            raise ValueError("character budget must be non-negative")
        while len(json.dumps(response(), default=str, ensure_ascii=False, separators=(",", ":"))) > char_budget:
            collection = next((name for name in reversed(result) if result[name]), None)
            if collection is None:
                minimum = len(json.dumps(response(), default=str, ensure_ascii=False, separators=(",", ":")))
                raise ValueError(f"character budget too small; minimum is {minimum}")
            result[collection].pop()
            char_omitted += 1
    return response()


def context(graph: dict, ids: list[str]) -> dict:
    """Legacy context result shape."""
    records = bounded_context(graph, ids, content_limit=sys.maxsize)["records"]
    return {name: records[name] for name in ("entities", "chapters", "relationships", "facts", "events", "questions")}


def explain(graph: dict, reference: str) -> dict:
    if "/" not in reference:
        raise ValueError("record must be COLLECTION/ID")
    collection, record_id = reference.split("/", 1)
    if collection not in {"facts", "events"}:
        raise ValueError("explain supports facts/ID or events/ID")
    record = graph.get(collection, {}).get(record_id)
    if not record:
        raise ValueError(f"record not found: {reference}")
    return {"record": reference, "source": {key: record.get(key) for key in ("source", "source_kind", "source_ref") if record.get(key) is not None},
            "derived_from": _values(record.get("derived_from"))}


def world_knowledge(graph: dict, character_id: str, event_id: str) -> dict:
    """Compare explicit acquisition dates with an event; never infer same-day order."""
    if character_id not in graph["entities"]:
        raise ValueError(f"entity not found: {character_id}")
    at_event = graph["events"].get(event_id)
    if not at_event:
        raise ValueError(f"event not found: {event_id}")
    results = []
    for record in graph.get("knowledge", {}).values():
        if record.get("knower_id") != character_id or record.get("status") in {"rejected", "deprecated"}:
            continue
        acquired = graph["events"].get(record.get("acquired_in_event_id"), {})
        acquired_at, queried_at = acquired.get("world_at"), at_event.get("world_at")
        if not acquired_at or not queried_at or str(acquired_at) == str(queried_at):
            state = "unknown"
        elif str(acquired_at) < str(queried_at):
            state = "known"
        else:
            state = "not_yet_known"
        fact = graph.get("facts", {}).get(record.get("fact_id"), {})
        if fact.get("status") in {"rejected", "deprecated"}:
            continue
        results.append({"knowledge_id": record["id"], "fact_id": record.get("fact_id"),
                        "state": state, "status": record.get("status"), "source": record.get("source"),
                        "fact_status": fact.get("status"),
                        "acquired_in_event_id": record.get("acquired_in_event_id")})
    return {"character_id": character_id, "at_world_event_id": event_id,
            "knowledge": sorted(results, key=lambda item: item["knowledge_id"])}


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="storygrapher")
    parser.add_argument("--project", type=Path, default=Path.cwd())
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("validate")
    query = sub.add_parser("context")
    query.add_argument("entity_ids", nargs="+")
    query.add_argument("--at-chapter", "--as-of-chapter", dest="at_chapter")
    query.add_argument("--budget", type=int)
    query.add_argument("--content-limit", type=int, default=2000)
    query.add_argument("--char-budget", type=int)
    explanation = sub.add_parser("explain")
    explanation.add_argument("record")
    knowledge_query = sub.add_parser("knowledge")
    knowledge_query.add_argument("character_id")
    knowledge_query.add_argument("--at-world-event", required=True)
    args = parser.parse_args(argv)
    try:
        graph = load(args.project)
        if args.command == "validate":
            result = validate(graph)
        elif args.command == "context":
            result = bounded_context(graph, args.entity_ids, args.at_chapter, args.budget,
                                     args.content_limit, args.char_budget)
        elif args.command == "explain":
            result = explain(graph, args.record)
        else:
            result = world_knowledge(graph, args.character_id, args.at_world_event)
    except (OSError, ValueError, yaml.YAMLError) as exc:
        print(str(exc), file=sys.stderr)
        return 2
    if args.command == "context" and args.char_budget is not None:
        sys.stdout.write(json.dumps(result, default=str, ensure_ascii=False, separators=(",", ":")))
    else:
        print(json.dumps(result, indent=2, default=str, ensure_ascii=False))
    return 1 if args.command == "validate" and any(x["severity"] == "error" and not x.get("suppressed") for x in result) else 0
