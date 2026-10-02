#!/usr/bin/env python3
"""Linux/WSL development supervisor; no third-party Python dependencies."""
import fcntl
import json
import os
from pathlib import Path
import signal
import socket
import subprocess
import sys
import time

ROOT = Path(__file__).resolve().parents[1]
STATE = ROOT / '.dev'
COMPOSE = ['docker', 'compose', '--project-directory', str(ROOT), '-f', str(ROOT / 'compose.dev.yaml')]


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
    for _ in range(150):
        if not path.exists() or identity(pid) != data['start']:
            print(f'{name}: stopped')
            return
        time.sleep(.1)
    raise RuntimeError(f'{name}: shutdown timed out; inspect the running terminal')


def snapshot():
    return {str(p): (p.stat().st_mtime_ns, p.stat().st_size)
            for p in (ROOT / 'api').rglob('*')
            if p.is_file() and (p.suffix in ('.go', '.sql') or p.name in ('go.mod', 'go.sum'))}


def run(name):
    STATE.mkdir(exist_ok=True)
    lock = (STATE / f'{name}.lock').open('w')
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        raise RuntimeError(f'{name} is already running; use make {name} kill first')
    port = 18082 if name == 'backend' else 3000
    with socket.socket() as probe:
        probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            probe.bind(('0.0.0.0', port))
        except OSError:
            raise RuntimeError(f'Port {port} is already in use; no existing process was killed')
    path = STATE / f'{name}.json'
    path.write_text(json.dumps({'pid': os.getpid(), 'start': identity(os.getpid())}))
    stopping = False
    child = None

    def shutdown(_sig, _frame):
        nonlocal stopping
        stopping = True

    signal.signal(signal.SIGTERM, shutdown)
    signal.signal(signal.SIGINT, shutdown)
    env = os.environ.copy()

    def launch(command, cwd):
        nonlocal child
        child = subprocess.Popen(command, cwd=cwd, env=env, start_new_session=True)

    def wait():
        while child.poll() is None and not stopping:
            time.sleep(.1)
        if stopping:
            stop_child(child)
        return child.wait()

    try:
        if name == 'frontend':
            env['BARBERS_DEV'] = '1'
            env.setdefault('NEXT_PUBLIC_PUSH_MODE', 'mock')
            launch(['yarn', 'dev', '--hostname', '0.0.0.0', '--port', '3000', '--webpack'], ROOT / 'web')
            code = wait()
            if code and not stopping:
                raise RuntimeError(f'Frontend exited with status {code}')
            return
        print('Starting isolated Docker dev services. SMS is simulated: code 123456.', flush=True)
        launch(COMPOSE + ['up', '-d', '--wait'], ROOT)
        if wait() != 0:
            if stopping:
                return
            raise RuntimeError('Docker dev infrastructure failed to start')
        env.update({
            'DATABASE_URL': 'postgres://barbers_dev:local-dev-only@127.0.0.1:25432/barbers_test?sslmode=disable',
            'REDIS_URL': 'redis://127.0.0.1:26379/0',
            'ADDR': '0.0.0.0:18082', 'APP_ENV': 'test',
            'DEV_ALLOW_NETWORK': '1',
            'APP_ORIGIN': os.environ.get('DEV_ORIGIN', 'http://localhost:3000'), 'SMS_PROVIDER': 'test',
            'AUTH_KEY_B64': 'YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=',
            'TRUSTED_PROXY_CIDR': '', 'STATIC_DIR': str(ROOT / 'web/out'),
        })
        binary = str(STATE / 'backend')
        previous = None
        while not stopping:
            current = snapshot()
            if current != previous:
                previous = current
                stop_child(child)
                print('Building backend...', flush=True)
                launch(['go', 'build', '-o', binary, '.'], ROOT / 'api')
                if wait() == 0 and not stopping:
                    launch([binary, 'migrate'], ROOT / 'api')
                    if wait() == 0 and not stopping:
                        launch([binary], ROOT / 'api')
                if child.poll() is not None and not stopping:
                    print('Build/migration failed; waiting for a source change.', flush=True)
            elif child.poll() is not None and child.args == [binary]:
                raise RuntimeError('Backend exited; inspect its error above and restart')
            time.sleep(.5)
    finally:
        stop_child(child)
        path.unlink(missing_ok=True)
        lock.close()


if __name__ == '__main__':
    try:
        name, action = sys.argv[1:]
        if name not in ('backend', 'frontend') or action not in ('dev', 'kill'):
            raise ValueError('Usage: dev.py backend|frontend dev|kill')
        run(name) if action == 'dev' else stop(name)
    except (RuntimeError, ValueError, OSError) as error:
        print(f'Error: {error}', file=sys.stderr)
        sys.exit(1)
