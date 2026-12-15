"""Read-only, no-secret host facts for the operator. Never bootstraps a runner."""
import json
import os
from pathlib import Path
import platform
import shutil
import stat
import subprocess
import urllib.error
import urllib.request


PATHS = ("/", "/var/lib/docker", "/home/navid/projects/barbers", "/home/navid/projects/tattoo")
ENDPOINTS = ("https://github.com/", "https://ghcr.io/v2/",
             "https://api.github.com/", "https://actions.githubusercontent.com/")


def filesystem(path):
    try:
        x = os.statvfs(path)
        return {"available_bytes": x.f_bavail * x.f_frsize,
                "available_inodes": x.f_favail,
                "capacity_bytes": x.f_blocks * x.f_frsize}
    except OSError:
        return None


def resource():
    values = {}
    try:
        for line in Path("/proc/meminfo").read_text().splitlines():
            key, _, parts = line.partition(":")
            if key in {"MemTotal", "MemAvailable", "SwapTotal"}:
                values[key] = int(parts.split()[0]) * 1024
    except (OSError, ValueError, IndexError):
        pass
    return values


def kvm():
    try:
        return {"character_device": stat.S_ISCHR(os.stat("/dev/kvm").st_mode),
                "read_write_as_current_user": os.access("/dev/kvm", os.R_OK | os.W_OK)}
    except OSError:
        return {"character_device": False, "read_write_as_current_user": False}


def docker_facts():
    binary = shutil.which("docker")
    if not binary:
        return {"available": False}
    # Allowlist fields deliberately: never dump inspect JSON or Compose env.
    # This contacts only the local Docker daemon, not a configured remote context.
    command = [binary, "--host", "unix:///var/run/docker.sock", "ps",
               "--format", "{{.Names}}|{{.Image}}|{{.Status}}|{{.Label \"com.docker.compose.project\"}}"]
    env = {"PATH": os.defpath, "HOME": os.environ.get("HOME", "/")}
    try:
        p = subprocess.run(command, env=env, capture_output=True, text=True, timeout=8, check=True)
    except (OSError, subprocess.SubprocessError):
        return {"available": True, "local_inventory_readable": False}
    rows = []
    for line in p.stdout.splitlines():
        bits = line.split("|")
        if len(bits) == 4:
            rows.append(dict(zip(("container", "image_ref", "status", "compose_project"), bits)))
    return {"available": True, "local_inventory_readable": True, "containers": rows}


def probe(endpoint):
    # Fixed, anonymous targets; disable proxy environment credential forwarding
    # and report status only, never headers, URLs after redirect, or bodies.
    session = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    try:
        with session.open(urllib.request.Request(endpoint, method="HEAD"), timeout=5) as response:
            return response.status
    except urllib.error.HTTPError as error:
        return error.code
    except (OSError, ValueError):
        return None


def inventory():
    return {
        "machine": platform.machine(), "logical_cpu": os.cpu_count(),
        "memory_bytes": resource(), "kvm": kvm(),
        "paths": {path: filesystem(path) for path in PATHS},
        "docker": docker_facts(),
        "public_https_reachability": {target: probe(target) for target in ENDPOINTS},
        "limitations": ["SSH inbound, authenticated GHCR pull and actual runner registration not tested",
                        "Host headroom is a point sample, not VM or blue-green capacity proof"],
    }


if __name__ == "__main__":
    print(json.dumps(inventory(), indent=2, sort_keys=True))
