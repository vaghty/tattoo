#!/usr/bin/env python3
"""Dependency and evidence checks for docs/mobile/state.json. No tooling or network."""
import hashlib
import json
import re
import sys
from pathlib import Path

STATES = {"planned", "ready", "in_progress", "review", "changes_requested", "blocked", "accepted", "superseded"}
GATES = {"passed", "failed", "blocked", "not_run"}
HEX = re.compile(r"[a-f0-9]{40}\Z")

def required_scenarios(text):
    found = set(re.findall(r"\bT\d{2}\b", text))
    for first, last in re.findall(r"\bT(\d{2})\s*[-–—]\s*T(\d{2})\b", text):
        start, end = int(first), int(last)
        if start > end:
            raise ValueError(f"reversed test range T{first}–T{last}")
        found.update(f"T{i:02}" for i in range(start, end + 1))
    return found

def validate(ledger, plan_bytes):
    issues = []
    def check(predicate, message):
        if not predicate:
            issues.append(message)

    check(ledger.get("schema_version") == 1, "unsupported ledger schema")
    check(hashlib.sha256(plan_bytes).hexdigest() == ledger["plan"]["sha256"], "plan hash does not match ledger")
    lines = plan_bytes.decode("utf-8").splitlines()
    check(len(lines) == ledger["plan"]["lines"], "plan line count mismatch")
    rows = ledger["tasks"]
    scenarios = ledger["scenarios"]
    check(set(scenarios) == {f"T{i:02}" for i in range(1, 31)}, "missing or extra acceptance scenarios")
    check(set(ledger["release_gates"]) == {f"G{i}" for i in range(7)}, "missing or extra release gates")
    expected = {}
    in_section = False
    for raw in lines:
        if raw.startswith("## 17."):
            in_section = True
        if raw.startswith("## 18."):
            break
        match = re.fullmatch(r"\|\s*([A-Z]\d\d)\s*\|\s*([A-Z]+)\s*\|\s*([^|]+)\|\s*(.*?)\s*\|", raw)
        if in_section and match:
            name, owner, deps, acceptance = match.groups()
            expected[name] = (owner, [] if deps.strip() == "—" else deps.strip().split(","), acceptance)
    check(set(expected) == set(rows), "ledger omitted or invented plan tasks")
    held = set()
    for name, row in rows.items():
        state = row["status"]
        deps = row["depends_on"]
        original = (row["owner_agent"], deps, row["acceptance_spec_verbatim"])
        check(name == row["id"], f"{name}: mismatching task ID")
        check(state in STATES, f"{name}: invalid status")
        check(expected.get(name) == original, f"{name}: role, dependencies, or acceptance differs from plan")
        check(len(set(deps)) == len(deps) and name not in deps and set(deps) <= set(rows), f"{name}: invalid dependencies")
        check(bool(row["reviewer_roles"]) and row["owner_agent"] not in row["reviewer_roles"], f"{name}: missing independent reviewer role")
        required = required_scenarios(row["acceptance_spec_verbatim"])
        check(set(row["required_tests"]) == required and required <= set(scenarios), f"{name}: required scenarios disagree with plan")
        if state in {"ready", "accepted"} or (state in {"in_progress", "review"} and deps):
            check(all(rows.get(d, {}).get("status") == "accepted" for d in deps), f"{name}: accepted prerequisites missing")
        if state == "accepted":
            check(all(HEX.fullmatch(row.get(k, "")) for k in ("head_sha", "integrated_sha")), f"{name}: unpinned evidence")
            check(bool(row["evidence"]) and not row["unverified"] and not row["blocked_by"], f"{name}: incomplete evidence or unresolved blocker")
            authors = set(row.get("authors", []))
            approvals = set(row.get("approved_by", []))
            check(bool(authors) and bool(approvals) and not authors & approvals, f"{name}: absent or self approval")
            check(bool(row["tests"]) and all(t.get("exit_code") == 0 and t.get("failed") == 0 and t.get("skipped") == 0 and t.get("artifact") and t.get("command") for t in row["tests"]), f"{name}: no passing required evidence")
            check(all(scenarios[t].get("status") == "passed" for t in required), f"{name}: required scenarios have not passed")
        if state == "blocked":
            check(bool(row["blocked_by"]), f"{name}: missing blocker/unblock action")
        if state in {"in_progress", "review"}:
            for path in row["exclusive_paths_assigned"]:
                normalized = path.rstrip("/")
                check(not any(normalized == old or normalized.startswith(old + "/") or old.startswith(normalized + "/") for old in held), f"{name}: overlapping exclusive path {path}")
                held.add(normalized)

    done = set()
    layers = []
    pending = set(rows)
    while pending:
        layer = sorted(k for k in pending if set(rows[k]["depends_on"]) <= done)
        if not layer:
            issues.append("dependency cycle or unresolved dependency")
            break
        layers.append(layer)
        done.update(layer)
        pending.difference_update(layer)
    check(layers == ledger.get("dependency_layers"), "stored topological layers are stale")
    for gate, row in ledger["release_gates"].items():
        check(row["status"] in GATES, f"{gate}: invalid gate status")
        if row["status"] == "passed":
            check(bool(row.get("evidence")) and bool(row.get("approved_by")), f"{gate}: missing verification or approval")
    if ledger["release_gates"]["G0"]["status"] == "passed":
        check(all(rows[f"A{i:02}"]["status"] == "accepted" for i in range(1, 6)), "G0: A01–A05 are not all accepted")
    return issues

if __name__ == "__main__":
    root = Path(__file__).resolve().parent
    issues = validate(json.loads((root / "state.json").read_text()), (root / "VAGHTY_ANDROID_AGENT_IMPLEMENTATION_PLAN.md").read_bytes())
    for issue in issues:
        print(issue, file=sys.stderr)
    if not issues:
        print("Android ledger verified against the pinned plan")
    raise SystemExit(bool(issues))
