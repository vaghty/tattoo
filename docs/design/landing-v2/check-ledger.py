"""Validate the Landing V2 execution ledger without dependencies."""
import json
from pathlib import Path
import re
import sys

TASKS = {f"A{i:02}" for i in range(14)}
STATES = {"planned", "ready", "in_progress", "review", "verified", "integrated", "blocked", "failed"}
ACCEPTED = {"verified", "integrated"}
REQUIRED = {"id", "owner", "dependencies", "status", "base_sha", "allowed_paths", "acceptance", "branch", "commit", "reviewer", "test_commands", "evidence_paths", "blockers"}
ACTIVE = {"ready", "in_progress", "review"} | ACCEPTED


def check(ledger):
    tasks = ledger["tasks"]
    by_id = {task["id"]: task for task in tasks}
    if set(by_id) != TASKS or len(tasks) != len(TASKS):
        raise ValueError("A00–A13 must appear exactly once")
    if not re.fullmatch(r"[a-f0-9]{40}", ledger["base_sha"]):
        raise ValueError("invalid pinned base")
    if "A10" not in by_id["A09"]["dependencies"]:
        raise ValueError("A09 evidence must depend on actual A10 integration")
    done = set()

    def visit(task_id, visiting):
        if task_id in visiting:
            raise ValueError(f"{task_id}: cyclic dependencies")
        if task_id in done:
            return
        if task_id not in by_id:
            raise ValueError(f"unknown dependency {task_id}")
        task = by_id[task_id]
        status = task["status"]
        if not REQUIRED <= set(task) or status not in STATES:
            raise ValueError(f"{task_id}: incomplete schema or status")
        for dep in task["dependencies"]:
            visit(dep, visiting | {task_id})
            if status in ACTIVE and by_id[dep]["status"] not in ACCEPTED:
                raise ValueError(f"{task_id}: active before accepting {dep}")
        if status in ACCEPTED and (
            not re.fullmatch(r"[a-f0-9]{40}", task["commit"] or "")
            or not task["evidence_paths"]
            or not task["reviewer"]
            or task["owner"] == task["reviewer"]
        ):
            raise ValueError(f"{task_id}: acceptance needs a SHA, evidence and independent reviewer")
        if status in {"blocked", "failed"} and not task["blockers"]:
            raise ValueError(f"{task_id}: missing blocker details")
        done.add(task_id)

    for name in sorted(by_id):
        visit(name, set())
    return len(tasks), sum(len(task["dependencies"]) for task in tasks)


if __name__ == "__main__":
    path = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).with_name("task-ledger.json")
    nodes, edges = check(json.loads(path.read_text(encoding="utf-8")))
    print(f"{nodes} tasks; {edges} dependency edges; execution-gate schema valid")
