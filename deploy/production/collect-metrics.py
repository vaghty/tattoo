"""Publish allowlisted aggregate metrics for the private node-exporter textfile collector."""
import json
import os
import re
import subprocess
import tempfile
import time
from pathlib import Path

OUT = Path(__file__).resolve().parents[2] / ".release/backup-metrics"
PROJECTS = {
    "vaghty-barbers": ("app", "admin", "api-a", "api-b", "admin-a", "admin-b", "postgres", "redis", "finance-maintenance"),
    "vaghty-owners": ("worker", "finance-maintenance"),
    "vaghty-observe": ("prometheus", "alloy", "grafana", "loki", "tempo", "node-exporter"),
}
SQL = """
BEGIN READ ONLY;
SET LOCAL statement_timeout = '2s';
SELECT count(*), count(*) FILTER (WHERE wait_event_type='Lock'),
       pg_database_size(current_database()),current_setting('max_connections') FROM pg_stat_activity;
SELECT count(*) FILTER (WHERE state='queued'), count(*) FILTER (WHERE state='running'),
       count(*) FILTER (WHERE state='dead'),
       COALESCE(EXTRACT(epoch FROM now()-min(available_at) FILTER (WHERE state='queued' AND available_at<=now()))::bigint,0)
FROM jobs WHERE state IN ('queued','running','dead');
ROLLBACK;
"""


def docker(*args, stdin=None):
    return subprocess.run(["docker", *args], input=stdin, text=True, check=True,
                          stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, timeout=12).stdout


def byte_size(value):
    match = re.fullmatch(r"(\d+(?:\.\d+)?)([kKMGT]?i?B)", value.strip())
    if not match:
        raise ValueError("Invalid Docker size")
    number, unit = match.groups()
    power = "BKMGT".index(unit[0].upper())
    return int(float(number) * (1024 if "i" in unit else 1000) ** power)


def containers():
    allowed = {f"{project}-{s}-1": (project, s) for project, services in PROJECTS.items() for s in services}
    names = sorted(set(docker("ps", "--format", "{{.Names}}").splitlines()) & allowed.keys())
    if not names:
        raise ValueError("No named services")
    lines = []
    for row in docker("stats", "--no-stream", "--format", "{{json .}}", *names).splitlines():
        stats = json.loads(row)
        project, service = allowed[stats["Name"]]
        labels = f'{{project="{project}",service="{service}"}}'
        values = {"cpu_percent": float(stats["CPUPerc"].rstrip("%"))}
        for field, keys in (("MemUsage", ("memory_bytes", "memory_limit_bytes")),
                            ("NetIO", ("network_receive_bytes", "network_transmit_bytes")),
                            ("BlockIO", ("block_read_bytes", "block_write_bytes"))):
            values.update(zip(keys, map(byte_size, stats[field].split("/")), strict=True))
        lines += [f"vaghty_container_{key}{labels} {value}" for key, value in values.items()]
    return lines


def postgres():
    rows = docker("exec", "-i", "vaghty-barbers-postgres-1", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1",
                  "-U", "vaghty", "-d", "vaghty", stdin=SQL).splitlines()
    keys = ("postgres_sessions", "postgres_lock_waiters", "postgres_database_bytes", "postgres_max_connections",
            "jobs_queued", "jobs_running", "jobs_dead", "jobs_oldest_ready_seconds")
    return [f"vaghty_{k} {int(v)}" for k, v in zip(keys, "|".join(rows).split("|"), strict=True)]


def redis():
    info = docker("exec", "vaghty-barbers-redis-1", "redis-cli", "--raw", "INFO", "memory", "stats")
    values = dict(line.split(":", 1) for line in info.splitlines() if ":" in line)
    return [f"vaghty_redis_{key} {int(values[key])}" for key in ("used_memory", "evicted_keys")]


if __name__ == "__main__":
    lines = []
    for collect in (containers, postgres, redis):
        try:
            lines.extend(collect())
            up = 1
        except (OSError, KeyError, ValueError, subprocess.SubprocessError):
            up = 0
        lines.append(f'vaghty_collection_up{{source="{collect.__name__}"}} {up}')
    lines.append(f"vaghty_collection_timestamp_seconds {int(time.time())}")
    with tempfile.NamedTemporaryFile(mode="w", dir=OUT, delete=False) as output:
        output.write("\n".join(lines) + "\n")
        os.fchmod(output.fileno(), 0o644)
    os.replace(output.name, OUT / "services.prom")
