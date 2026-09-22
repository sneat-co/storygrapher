"""Small, deterministic companion to inGitDB for story-specific queries and checks."""

from __future__ import annotations

import argparse
import json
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
    if not (project / ".ingitdb" / "root-collections.yaml").exists():
        raise ValueError(f"not a StoryGrapher inGitDB project: {project}")
    graph = {}
    for collection in COLLECTIONS:
        directory = project / "data" / collection / "$records"
        records = {}
        for path in sorted(directory.glob("*")):
            if path.suffix not in (".yaml", ".md"):
                continue
            if path.stem in records:
                raise ValueError(f"duplicate ID: {collection}/{path.stem}")
            records[path.stem] = read_record(path)
        graph[collection] = records
    return graph


def diagnostic(code: str, severity: str, entity: str, event: str, conflict: str, message: str) -> dict:
    return {"code": code, "severity": severity, "entity": entity, "proposed_event": event,
            "conflicts_with": conflict, "message": message}


def validate(graph: dict) -> list[dict]:
    issues = []
    for collection, fields in REFERENCES.items():
        for record in graph[collection].values():
            for field, target in fields.items():
                value = record.get(field)
                if value and str(value) not in graph[target]:
                    issues.append(diagnostic("unknown_reference", "error", record["id"], record["id"], "",
                                             f"{collection}/{record['id']}.{field} refers to missing {target}/{value}"))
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
        return (ch.get("number", -1), event.get("order", -1))
    def after(event: dict, earlier: dict) -> bool:
        if event.get("world_at") and earlier.get("world_at"):
            return str(event["world_at"]) > str(earlier["world_at"])
        return rank(event) > rank(earlier)
    deaths = {}
    destructions = {}
    for event in events.values():
        action = event.get("action")
        if event.get("status") not in {"proposed", "accepted", "canonical", "disputed", "deprecated"}:
            issues.append(diagnostic("invalid_event_status", "error", "", event["id"], "", "Event status is required"))
        if not isinstance(event.get("physical"), bool):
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
        if actor in deaths and event.get("physical") is True and event.get("status") in {"proposed", "accepted", "canonical"} and frame == "ordinary":
            for death in deaths[actor]:
                if after(event, death):
                    issues.append(diagnostic("character_action_after_death", "error", actor, event["id"], death["id"],
                                             f"{actor} performs a physical action after canonical death"))
        target = event.get("target_id")
        if target in destructions and event.get("action") in {"uses", "takes"} and event.get("status") in {"proposed", "accepted", "canonical"} and frame == "ordinary":
            for destroyed in destructions[target]:
                restored = any(e.get("target_id") == target and e.get("action") in {"restored", "replaced"}
                               and e.get("status") in {"accepted", "canonical"} and after(e, destroyed) and after(event, e)
                               for e in events.values())
                if after(event, destroyed) and not restored:
                    issues.append(diagnostic("object_used_after_destruction", "error", target, event["id"], destroyed["id"],
                                             f"{target} is used after destruction without restoration"))
    for fact in graph["facts"].values():
        if fact.get("status") not in {"proposed", "accepted", "canonical", "disputed", "deprecated"}:
            issues.append(diagnostic("invalid_fact_status", "error", fact.get("subject_id", ""), "", "", f"Invalid status on fact {fact['id']}"))
        if fact.get("predicate") in {"knows", "livesAt"} and fact.get("status") == "canonical" and fact.get("value") not in graph["entities"]:
            issues.append(diagnostic("unknown_fact_value", "error", fact.get("subject_id", ""), "", "", f"Fact {fact['id']} value must name an entity"))
    suppressible = {"character_action_after_death", "object_used_after_destruction", "world_time_reversal"}
    for issue in issues:
        if issue["code"] not in suppressible:
            continue
        for saved in graph["diagnostics"].values():
            if (saved.get("code") == issue["code"] and saved.get("proposed_event_id") == issue["proposed_event"]
                    and saved.get("conflicts_with_id", "") == issue["conflicts_with"] and saved.get("status") == "resolved"
                    and saved.get("rationale")):
                issue["suppressed"] = True
                issue["resolution"] = saved["rationale"]
                issue["diagnostic_id"] = saved["id"]
    return sorted(issues, key=lambda i: (i["code"], i["proposed_event"], i["entity"]))


def context(graph: dict, ids: list[str]) -> dict:
    selected = set(ids)
    result = {"entities": [], "chapters": [], "relationships": [], "facts": [], "events": [], "questions": []}
    result["relationships"] = [x for x in graph["relationships"].values() if x.get("subject_id") in selected or x.get("object_id") in selected]
    result["facts"] = [x for x in graph["facts"].values() if x.get("subject_id") in selected or x.get("value") in selected]
    result["events"] = [x for x in graph["events"].values() if x.get("actor_id") in selected or x.get("target_id") in selected]
    result["questions"] = [x for x in graph["questions"].values() if x.get("related_id") in selected]
    adjacent = selected | {x.get("subject_id") for x in result["relationships"]} | {x.get("object_id") for x in result["relationships"]}
    result["entities"] = [x for x in graph["entities"].values() if x["id"] in adjacent]
    chapter_ids = {x.get("chapter_id") for x in result["events"]}
    result["chapters"] = [x for x in graph["chapters"].values() if x["id"] in chapter_ids]
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="storygrapher")
    parser.add_argument("--project", type=Path, default=Path.cwd())
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("validate")
    query = sub.add_parser("context")
    query.add_argument("entity_ids", nargs="+")
    args = parser.parse_args(argv)
    try:
        graph = load(args.project)
        result = validate(graph) if args.command == "validate" else context(graph, args.entity_ids)
    except (OSError, ValueError, yaml.YAMLError) as exc:
        print(str(exc), file=sys.stderr)
        return 2
    print(json.dumps(result, indent=2, default=str, ensure_ascii=False))
    return 1 if args.command == "validate" and any(x["severity"] == "error" and not x.get("suppressed") for x in result) else 0
