"""Verify parity with the running production release without logging config values."""

import json
import subprocess

PROJECT = "vaghty-barbers"
# These settings deliberately differ between HTTP replicas and the legacy owner.
HTTP_SETTINGS = {
    "APP_WORKERS_ENABLED", "DB_POOL_MAX_CONNS", "GOMEMLIMIT", "GOMAXPROCS",
    "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_INSECURE",
    "OTEL_TRACES_SAMPLER_ARG", "OTEL_RESOURCE_ATTRIBUTES", "ADMIN_MONITORING_ENABLED",
}


def inspect(service):
    name = f"{PROJECT}-{service}-1"
    data = json.loads(subprocess.check_output(["docker", "inspect", name], timeout=8))[0]
    labels = data["Config"]["Labels"]
    if labels["com.docker.compose.project"] != PROJECT or labels["com.docker.compose.service"] != service:
        raise SystemExit(f"Unexpected container identity for {service}")
    return data


def environment(container):
    return dict(item.split("=", 1) for item in container["Config"]["Env"])


def admin_mount(container):
    mount, = [m for m in container["Mounts"] if m["Destination"] == "/run/vaghty-admin"]
    if mount["RW"]:
        raise SystemExit("Admin secret mount is writable")
    return mount["Source"]


def main():
    original = inspect("app")
    old = environment(original)
    revisions = set()
    images = {}
    for service, port in (("api-a", 18080), ("api-b", 18081), ("admin-a", 18180), ("admin-b", 18181)):
        container = inspect(service)
        if container["State"]["Health"]["Status"] != "healthy":
            raise SystemExit(f"Unhealthy replica: {service}")
        bindings = container["NetworkSettings"]["Ports"]["8080/tcp"]
        if bindings != [{"HostIp": "127.0.0.1", "HostPort": str(port)}]:
            raise SystemExit(f"Unexpected listener: {service}")
        family = service.split("-")[0]
        if images.setdefault(family, container["Image"]) != container["Image"]:
            raise SystemExit(f"Image mismatch: {service}")
        revisions.add(container["Config"]["Labels"]["org.opencontainers.image.revision"])
        if family == "api":
            env = environment(container)
            if env.get("APP_WORKERS_ENABLED") != "0" or admin_mount(container) != admin_mount(original):
                raise SystemExit(f"Unexpected worker or secret mount: {service}")
            for key in old.keys() - HTTP_SETTINGS:
                if old[key] != env.get(key):
                    raise SystemExit(f"Configuration differs: {service} {key}")
    if len(revisions) != 1:
        raise SystemExit("API and admin release revisions differ")
    print("Four healthy loopback replicas with matching revision", revisions.pop())
    print("Verified worker isolation, original environment values and restricted admin mounts")
    for family, digest in images.items():
        print(f"{family} {digest}")


if __name__ == "__main__":
    main()
