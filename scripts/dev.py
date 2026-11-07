#!/usr/bin/env python3
"""Linux/WSL development supervisor; no third-party Python dependencies."""
from contextlib import contextmanager
import fcntl
import http.client
import importlib.util
import json
import math
import os
from pathlib import Path
import re
import signal
import socket
import subprocess
import sys
import threading
import time

ROOT = Path(__file__).resolve().parents[1]
STATE = ROOT / '.dev'
COMPOSE = ['docker', 'compose', '--project-directory', str(ROOT), '-f', str(ROOT / 'compose.dev.yaml')]
PORTS = {'backend': 18082, 'frontend': 3000, 'admin': 3001}


def identity(pid):
    try:
        # Start time distinguishes a saved PID from an unrelated reused PID.
        return Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()[19]
    except (FileNotFoundError, ProcessLookupError):
        return None


def stop_child(child):
    if child is None:
        return
    try:
        os.killpg(child.pid, signal.SIGTERM)
        child.wait(timeout=12)
    except subprocess.TimeoutExpired:
        os.killpg(child.pid, signal.SIGKILL)
        child.wait()
    except ProcessLookupError:
        child.wait()


def stop(name):
    path = STATE / f'{name}.json'
    if not path.exists():
        print(f'{name}: not running')
        return
    data = json.loads(path.read_text())
    pid = data['pid']
    if identity(pid) != data['start']:
        path.unlink(missing_ok=True)
        print(f'{name}: removed stale PID record')
        return
    os.kill(pid, signal.SIGTERM)
    for _ in range(300 if name == 'app' else 150):
        if not path.exists() or identity(pid) != data['start']:
            print(f'{name}: stopped')
            return
        time.sleep(.1)
    raise RuntimeError(f'{name}: shutdown timed out; inspect the running terminal')


def snapshot():
    return {str(p): (p.stat().st_mtime_ns, p.stat().st_size)
            for p in (ROOT / 'api').rglob('*')
            if p.is_file() and (p.suffix in ('.go', '.sql') or p.name in ('go.mod', 'go.sum'))}


def check_port(name):
    port = PORTS[name]
    with socket.socket() as probe:
        probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            probe.bind(('0.0.0.0', port))
        except OSError:
            raise RuntimeError(f'{name}: port {port} is already in use; no existing process was killed') from None


@contextmanager
def claim(name, port_check=True):
    """Only the supervisor holding this lock may create/remove its PID record."""
    STATE.mkdir(exist_ok=True)
    with (STATE / f'{name}.lock').open('a') as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            command = 'make app-kill' if name == 'app' else f'make {name} kill'
            raise RuntimeError(f'{name} is already running; use {command} first') from None
        if port_check:
            check_port(name)
        path = STATE / f'{name}.json'
        path.write_text(json.dumps({'pid': os.getpid(), 'start': identity(os.getpid())}))
        try:
            yield
        finally:
            path.unlink(missing_ok=True)


@contextmanager
def shutdown_signals():
    stopping = threading.Event()

    def shutdown(_sig, _frame):
        stopping.set()

    previous = {sig: signal.signal(sig, shutdown) for sig in (signal.SIGTERM, signal.SIGINT)}
    try:
        yield stopping
    finally:
        for sig, handler in previous.items():
            signal.signal(sig, handler)


def frontend_command(name, env):
    if name == 'admin':
        env['ADMIN_DEV'] = '1'
        env.setdefault('ADMIN_API_ORIGIN', 'http://127.0.0.1:18082')
        directory = ROOT / 'admin'
    else:
        env['BARBERS_DEV'] = '1'
        env.setdefault('NEXT_PUBLIC_PUSH_MODE', 'mock')
        directory = ROOT / 'web'
    return ['yarn', 'dev', '--hostname', '0.0.0.0', '--port', str(PORTS[name]), '--webpack'], directory


def run(name):
    with claim(name), shutdown_signals() as stopping:
        run_service(name, stopping)


def run_service(name, stopping):
    child = None
    env = os.environ.copy()

    def launch(command, cwd):
        nonlocal child
        child = subprocess.Popen(command, cwd=cwd, env=env, start_new_session=True)

    def wait():
        while child.poll() is None and not stopping.is_set():
            stopping.wait(.1)
        if stopping.is_set():
            stop_child(child)
        return child.wait()

    try:
        if name in ('frontend', 'admin'):
            command, directory = frontend_command(name, env)
            launch(command, directory)
            code = wait()
            if code and not stopping.is_set():
                raise RuntimeError(f'{name} exited with status {code}')
            return
        print('Starting isolated development services.', flush=True)
        compose = COMPOSE if not env.get('FINANCE_PROFILE') else ['docker','compose','-f',str(ROOT / 'compose.finance.yaml')]
        launch(compose + ['up', '-d', '--wait'], ROOT)
        if wait() != 0:
            if stopping.is_set():
                return
            raise RuntimeError('Docker dev infrastructure failed to start')
        if not env.get('FINANCE_PROFILE'):
            env.update({
            'DATABASE_URL': 'postgres://barbers_dev:local-dev-only@127.0.0.1:25432/barbers_test?sslmode=disable',
            'REDIS_URL': 'redis://127.0.0.1:26379/0',
            'ADDR': '0.0.0.0:18082', 'APP_ENV': 'test',
            'DEV_ALLOW_NETWORK': '1',
            'APP_ORIGIN': os.environ.get('DEV_ORIGIN', 'http://localhost:3000'), 'SMS_PROVIDER': 'test',
            'AUTH_KEY_B64': 'YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=',
            'TRUSTED_PROXY_CIDR': '', 'STATIC_DIR': str(ROOT / 'web/out'),
        })
        spec = importlib.util.spec_from_file_location('admin_environment', ROOT / 'admin/scripts/environment.py')
        admin_environment = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(admin_environment)
        admin_development = admin_environment.load_development(env)
        binary = str(STATE / 'backend')
        previous = None
        while not stopping.is_set():
            current = snapshot()
            if current != previous:
                previous = current
                stop_child(child)
                print('Building backend...', flush=True)
                launch(['go', 'build', '-o', binary, '.'], ROOT / 'api')
                if wait() == 0 and not stopping.is_set():
                    launch([binary, 'migrate'], ROOT / 'api')
                    if wait() == 0 and not stopping.is_set():
                        if admin_development:
                            admin_environment.grant_development_database(compose, env)
                        launch([binary], ROOT / 'api')
                if child.poll() is not None and not stopping.is_set():
                    print('Build/migration failed; waiting for a source change.', flush=True)
            elif child.poll() is not None and child.args == [binary]:
                raise RuntimeError('Backend exited; inspect its error above and restart')
            stopping.wait(.5)
    finally:
        stop_child(child)


class Console:
    """One atomic, timestamped line per source; ANSI only on a capable terminal."""
    COLORS = {'app': '35', 'backend': '36', 'frontend': '32', 'admin': '33'}
    ANSI = re.compile(r'\x1b\[[0-?]*[ -/]*[@-~]')

    def __init__(self, stream=None):
        self.stream = stream if stream is not None else sys.stdout
        self.color = 'NO_COLOR' not in os.environ and os.environ.get('TERM') != 'dumb' and (
            self.stream.isatty() or os.environ.get('FORCE_COLOR', '0') != '0')
        self.lock = threading.Lock()

    def write(self, source, message):
        stamp = time.strftime('%H:%M:%S')
        label = f'{source:8}'
        if self.color:
            prefix = f'\033[2m{stamp}\033[0m \033[1;{self.COLORS[source]}m{label}\033[0m \033[2m│\033[0m '
        else:
            prefix = f'{stamp} {label} | '
        with self.lock:
            for line in message.splitlines() or ['']:
                self.stream.write(prefix + self.ANSI.sub('', line) + '\n')
            self.stream.flush()


def preflight():
    """Check every app before starting any; never adopt or terminate existing apps."""
    STATE.mkdir(exist_ok=True)
    for name in PORTS:
        with (STATE / f'{name}.lock').open('a') as lock:
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                raise RuntimeError(f'{name} is already running; stop it before make app') from None
            check_port(name)


def ready(name):
    # Use a direct loopback connection, independent of HTTP_PROXY settings.
    connection = http.client.HTTPConnection('127.0.0.1', PORTS[name], timeout=1)
    try:
        path = '/v1/ready' if name == 'backend' else '/'
        host = '127.0.0.1' if name == 'backend' else 'localhost'
        connection.request('GET', path, headers={'Host': f'{host}:{PORTS[name]}'})
        response = connection.getresponse()
        if response.status != 200:
            return False
        if name == 'backend':
            body = json.loads(response.read(4096))
            return isinstance(body, dict) and body.get('status') == 'ready'
        return True
    except (OSError, http.client.HTTPException, ValueError):
        return False
    finally:
        connection.close()


def check_children(children):
    for name, child, _reader in children:
        code = child.poll()
        if code is not None:
            raise RuntimeError(f'{name} exited with status {code}; see its logs above')


def wait_ready(name, children, stopping, timeout):
    deadline = time.monotonic() + timeout
    while not stopping.is_set():
        check_children(children)
        if ready(name):
            return True
        if time.monotonic() >= deadline:
            raise RuntimeError(f'{name} was not ready after {timeout:g}s; see its logs above. '
                               'Fix the error or increase DEV_START_TIMEOUT (seconds)')
        stopping.wait(.25)
    return False


def stream_logs(source, child, console):
    try:
        for line in child.stdout:
            console.write(source, line.rstrip('\r\n'))
    finally:
        child.stdout.close()


def stop_owned(children, console):
    # Tell all supervisors first so their process groups shut down concurrently.
    # The supervisors own the Yarn/Next/Go groups; signalling only their parent
    # group would leave those separate sessions alive.
    for name, child, _reader in reversed(children):
        if child.poll() is None:
            console.write('app', f'Stopping {name}…')
            try:
                child.terminate()
            except ProcessLookupError:
                pass
    failures = []
    for name, child, reader in reversed(children):
        try:
            child.wait(timeout=20)
        except subprocess.TimeoutExpired:
            failures.append(name)
        reader.join(timeout=.5)
    if failures:
        raise RuntimeError('Shutdown timed out for ' + ', '.join(failures) + '; inspect their logs and use make <app> kill')


def run_all():
    timeout = float(os.environ.get('DEV_START_TIMEOUT', '240'))
    if not math.isfinite(timeout) or not 1 <= timeout <= 1800:
        raise ValueError('DEV_START_TIMEOUT must be 1–1800 seconds')
    console = Console()
    children = []
    with claim('app', port_check=False), shutdown_signals() as stopping:
        preflight()
        console.write('app', 'VAGHTY  ·  LOCAL DEVELOPMENT')
        console.write('app', 'Backend → Frontend → Admin  |  Ctrl+C stops all apps; Docker services remain available')
        env = os.environ.copy()
        # Color the source labels once; child escape sequences/progress redraws
        # otherwise make interleaved output difficult to read.
        env.pop('FORCE_COLOR', None)
        env['NO_COLOR'] = '1'
        try:
            for name in PORTS:
                if stopping.is_set():
                    return
                console.write('app', f'Starting {name}; waiting for HTTP readiness on port {PORTS[name]}…')
                child = subprocess.Popen(
                    [sys.executable, '-u', str(Path(__file__).resolve()), name, 'dev'],
                    cwd=ROOT, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                    text=True, errors='replace', bufsize=1, start_new_session=True)
                reader = threading.Thread(target=stream_logs, args=(name, child, console), daemon=True)
                children.append((name, child, reader))
                reader.start()
                if not wait_ready(name, children, stopping, timeout):
                    return
                console.write('app', f'{name} ready  →  http://localhost:{PORTS[name]}')
            console.write('app', 'All apps ready. Streaming backend, frontend and admin logs below.')
            while not stopping.wait(.25):
                check_children(children)
        finally:
            stop_owned(children, console)
            console.write('app', 'Apps stopped. Docker data and services are preserved.')


if __name__ == '__main__':
    try:
        name, action = sys.argv[1:]
        if name not in (*PORTS, 'app') or action not in ('dev', 'kill'):
            raise ValueError('Usage: dev.py backend|frontend|admin|app dev|kill')
        if action == 'kill':
            stop(name)
        elif name == 'app':
            run_all()
        else:
            run(name)
    except (RuntimeError, ValueError, OSError) as error:
        print(f'Error: {error}', file=sys.stderr)
        sys.exit(1)
