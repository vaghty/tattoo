"""Exercise the proposed Nginx configuration with disposable loopback upstreams."""

import json
import re
import socket
import subprocess
import argparse
import statistics
from concurrent.futures import ThreadPoolExecutor
import fcntl
import tempfile
import threading
import time
from contextlib import ExitStack
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


ROOT = Path(__file__).resolve().parent


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


def verify(work, stack, candidates=False, failure_drill=False, tenants=False):
    requests = []
    upgrades = {}
    fixture_request_id = "req_" + "a" * 32

    class Upstream(BaseHTTPRequestHandler):
        def handle_request(self):
            path = self.path.split("?", 1)[0]
            requests.append((self.server.role, self.command, path, self.headers["X-Forwarded-For"], self.headers["Host"]))
            upgrades[path] = (self.headers.get("Upgrade"), self.headers.get("Connection"))
            status = 200
            if path in ("/v1/fixture-write", "/v1/payments/return"):
                status = 503
            if path == "/v1/fixture-failover" and sum(row[2] == path for row in requests) == 1:
                status = 503
            self.send_response(status)
            self.send_header("X-Request-ID", fixture_request_id if path == "/v1/ready" else "invalid-fixture-id")
            self.end_headers()

        do_GET = do_POST = handle_request

        def log_message(self, *_args):
            pass

    port_map = {}
    for port in (() if candidates else (18080, 18081, 18180, 18181)):
        server = ThreadingHTTPServer(("127.0.0.1", 0), Upstream)
        server.role = "api" if port < 18180 else "admin"
        port_map[port] = server.server_port
        threading.Thread(target=server.serve_forever, daemon=True).start()
        stack.callback(server.server_close)
        stack.callback(server.shutdown)

    upstream_text = (ROOT / "render-upstreams.sh").read_text().split("<<'NGINX'\n", 1)[1]
    upstream_text = upstream_text.rsplit("\nNGINX", 1)[0]
    for old_port, new_port in port_map.items():
        upstream_text = upstream_text.replace(f"127.0.0.1:{old_port}", f"127.0.0.1:{new_port}")
    (work / "upstreams.inc").write_text(upstream_text)

    cert, key = work / "fixture.crt", work / "fixture.key"
    subprocess.run([
        "openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
        "-subj", "/CN=vaghty.com", "-addext",
        "subjectAltName=DNS:vaghty.com,DNS:api.vaghty.com,DNS:admin.vaghty.com,DNS:www.vaghty.com,DNS:*.vaghty.com",
        "-out", str(cert), "-keyout", str(key),
    ], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=10)
    https_port, http_port = free_port(), free_port()
    while http_port == https_port:
        http_port = free_port()
    sources = ("proxy.inc", "tls.inc", "public-api.inc", "site.conf")
    for source in (*sources, "tenant-site.conf") if tenants else sources:
        body = (ROOT / source).read_text().replace("/etc/nginx/vaghty-production/", f"{work}/")
        body = body.replace("/var/log/nginx/", f"{work}/")
        body = re.sub(r"listen \[::\]:[^;]+;", "", body)
        body = body.replace("listen 443 ssl;", f"listen 127.0.0.1:{https_port} ssl;")
        body = body.replace("listen 80;", f"listen 127.0.0.1:{http_port};")
        body = body.replace("/etc/letsencrypt/live/vaghty.com/fullchain.pem", str(cert))
        body = body.replace("/etc/letsencrypt/live/vaghty.com/privkey.pem", str(key))
        (work / source).write_text(body)
    if tenants:
        with (work / "site.conf").open("a") as out:
            out.write(f"\ninclude {work}/tenant-site.conf;\n")
    main = work / "nginx.conf"
    main.write_text(
        f"pid {work}/nginx.pid; error_log {work}/error.log;\n"
        f"events {{ worker_connections 128; }}\n"
        f"http {{ access_log off; client_body_temp_path {work}/client_body; "
        f"proxy_temp_path {work}/proxy; fastcgi_temp_path {work}/fastcgi; "
        f"uwsgi_temp_path {work}/uwsgi; scgi_temp_path {work}/scgi; "
        f"include {work}/site.conf; }}\n"
    )
    nginx = ["nginx", "-p", str(work), "-c", str(main)]
    subprocess.run([*nginx, "-t"], check=True, timeout=10)
    process = subprocess.Popen([*nginx, "-g", "daemon off;"])

    def stop_nginx():
        process.terminate()
        process.wait(timeout=5)

    stack.callback(stop_nginx)

    def status(host, path, method="GET", upgrade=False):
        upgrade_headers = ["-H", "Connection: Upgrade", "-H", "Upgrade: websocket"] if upgrade else []
        result = subprocess.run([
            "curl", "--noproxy", "*", "--silent", "--show-error", "--max-time", "5",
            "--cacert", str(cert), "--resolve", f"{host}:{https_port}:127.0.0.1",
            "-H", "X-Forwarded-For: 203.0.113.1", *upgrade_headers, "-X", method, "-o", "/dev/null",
            "-w", "%{http_code}", f"https://{host}:{https_port}{path}",
        ], check=True, capture_output=True, text=True, timeout=6)
        return int(result.stdout)

    deadline = time.monotonic() + 5
    while True:
        try:
            assert status("vaghty.com", "/v1/ready") == 200
            break
        except subprocess.CalledProcessError:
            if time.monotonic() >= deadline or process.poll() is not None:
                raise
            time.sleep(0.05)

    assert status("vaghty.com", "/v1/admin/me") == 404
    assert status("api.vaghty.com", "/v1/admin") == 404
    assert status("admin.vaghty.com", "/v1/ready") == 404
    assert status("admin.vaghty.com", "/") == 200
    if candidates:
        assert status("www.vaghty.com", "/") == 308
        assert status("admin.vaghty.com", "/v1/admin/monitoring/overview") in (401, 403)
        def read(index):
            start = time.monotonic()
            target = ("admin.vaghty.com", "/") if index % 2 else ("vaghty.com", "/v1/ready")
            assert status(*target) == 200
            return 1000 * (time.monotonic() - start)
        start = time.monotonic()
        with ThreadPoolExecutor(max_workers=4) as pool:
            durations = list(pool.map(read, range(40)))
        elapsed = time.monotonic() - start
        quantiles = statistics.quantiles(durations, n=100, method="inclusive")
        upstreams = {json.loads(line)["upstream"] for line in (work / "vaghty-access.log").read_text().splitlines()}
        assert all(f"127.0.0.1:{port}" in upstreams for port in (18080, 18081, 18180, 18181))
        print(f"PASS four live upstreams, TLS/SNI, origin isolation, admin auth; 40 GETs, concurrency 4, {40/elapsed:.1f} RPS, p95 {quantiles[94]:.1f} ms, p99 {quantiles[98]:.1f} ms, 0 errors")
        if failure_drill:
            legacy = Path("/etc/nginx/sites-available/vaghty")
            assert Path("/etc/nginx/sites-enabled/vaghty").resolve() == legacy
            assert "proxy_pass http://127.0.0.1:8080;" in legacy.read_text()
            lock = stack.enter_context((ROOT.parents[2] / ".release/deploy.lock").open("r+"))
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            for service, host, path in (("api-a", "vaghty.com", "/v1/ready"), ("admin-a", "admin.vaghty.com", "/")):
                name = f"vaghty-barbers-{service}-1"
                metadata = subprocess.check_output(["docker", "inspect", "--format",
                    '{{index .Config.Labels "com.docker.compose.project"}} {{index .Config.Labels "com.docker.compose.service"}} {{.State.Health.Status}} {{.Id}}', name], text=True).split()
                assert metadata[:3] == ["vaghty-barbers", service, "healthy"]
                container = metadata[3]
                try:
                    subprocess.run(["docker", "stop", "-t", "40", container], check=True, timeout=55, stdout=subprocess.DEVNULL)
                    for _ in range(6):
                        assert status(host, path) == 200
                finally:
                    subprocess.run(["docker", "start", container], check=True, timeout=30, stdout=subprocess.DEVNULL)
                deadline = time.monotonic() + 60
                while subprocess.check_output(["docker", "inspect", "--format", "{{.State.Health.Status}}", container], text=True).strip() != "healthy":
                    if time.monotonic() >= deadline:
                        raise RuntimeError(f"{service} failed to recover")
                    time.sleep(1)
                print(f"PASS {service} stopped, six TLS reads served by peer, replica healthy after restart", flush=True)
        return
    assert requests[-1][0] == "admin"
    assert status("admin.vaghty.com", "/v1/admin/me", "POST") == 200
    assert requests[-1][:3] == ("api", "POST", "/v1/admin/me")
    assert status("www.vaghty.com", "/") == 308
    for path, method in (("/v1/fixture-write", "POST"), ("/v1/payments/return", "GET")):
        assert status("api.vaghty.com", path + "?token=fixture-private", method) == 503
        assert [row[1] for row in requests if row[2] == path] == [method]
    assert status("vaghty.com", "/v1/fixture-failover") == 200
    assert sum(row[2] == "/v1/fixture-failover" for row in requests) == 2
    if tenants:
        host = "fixture-barber.vaghty.com"
        assert status(host, "/") == 200 and requests[-1][4] == host
        before = len(requests)
        for path in ("/v1/provider/workspace", "/v1/admin/me", "/v1/payments/return", "/v1/integrations/sms/status"):
            assert status(host, path) == 404
        assert len(requests) == before
        assert status(host, "/v1/fixture-write", "POST") == 503
        assert sum(row[1] == "POST" and row[2] == "/v1/fixture-write" and row[4] == host for row in requests) == 1
        assert status("www.vaghty.com", "/") == 308
        assert status("admin.vaghty.com", "/") == 200 and requests[-1][0] == "admin"
    assert all(row[3] == "127.0.0.1" for row in requests)
    for realm in ("customer", "provider"):
        stream = f"/v1/{realm}/notifications/stream"
        assert status("vaghty.com", stream, upgrade=True) == 200
        assert upgrades[stream] == ("websocket", "upgrade")
        assert status("vaghty.com", stream) == 200
        assert upgrades[stream] == (None, None)
    assert status("vaghty.com", "/v1/provider/profile", upgrade=True) == 200
    assert upgrades["/v1/provider/profile"] == (None, None)
    log_text = (work / "vaghty-access.log").read_text()
    assert all(value not in log_text for value in ("fixture-private", "203.0.113.1", "invalid-fixture-id"))
    entries = [json.loads(line) for line in log_text.splitlines()]
    assert any(row["route"] == "payment_return" for row in entries)
    assert any(row["api_request_id"] == fixture_request_id for row in entries)
    if tenants:
        assert any(row["host"] == "tenant" for row in entries)
        assert "fixture-barber.vaghty.com" not in log_text
        print("PASS wildcard tenant TLS, exact host precedence, restricted paths, private logs and write no-retry")
    print("PASS TLS/SNI, route isolation, write and callback no-retry, read failover, WebSocket forwarding, access log privacy")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--candidates", action="store_true")
    parser.add_argument("--failure-drill", action="store_true")
    parser.add_argument("--tenants", action="store_true", help="Include opt-in wildcard with disposable upstreams.")
    args = parser.parse_args()
    if args.tenants and (args.candidates or args.failure_drill):
        parser.error("--tenants tests only disposable upstreams")
    with tempfile.TemporaryDirectory(prefix="vaghty-nginx-") as directory, ExitStack() as stack:
        verify(Path(directory), stack, args.candidates or args.failure_drill, args.failure_drill, args.tenants)
