#!/usr/bin/env python3
"""Integration: build and run two Git worktrees in separate development containers."""
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import time
import urllib.request
import shutil

ROOT = Path(__file__).resolve().parents[1]


def free_port():
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        return sock.getsockname()[1]


def request(port, body=None):
    data = None if body is None else json.dumps({'body': body}).encode()
    req = urllib.request.Request('http://127.0.0.1:' + str(port) + '/api/notes', data=data,
                                 headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req, timeout=5) as response:
        return json.load(response)


def compose(path, *args, **kwargs):
    env = dict(os.environ)
    if os.environ.get('GOPROXY'):
        env['GOPROXY'] = os.environ['GOPROXY']
    return subprocess.run(['sh', 'scripts/container.sh', *args], cwd=path,
                          env=env, check=True, **kwargs)


def main():
    with tempfile.TemporaryDirectory(prefix='pi-loop-container-test-') as temp:
        root = Path(temp)
        source = root / 'project'
        subprocess.run(['python3', str(ROOT / 'scripts/templates.py'), 'create', 'gin', str(source)], check=True)
        tasks = []
        processes = []
        try:
            ports = set()
            for name in ['task-a', 'task-b']:
                worktree = root / name
                subprocess.run(['git', '-C', str(source), 'worktree', 'add', '-b', name, str(worktree)], check=True)
                api, web = free_port(), free_port()
                while api in ports or web in ports or api == web:
                    api, web = free_port(), free_port()
                ports.update([api, web])
                project = 'pi-loop-test-' + str(os.getpid()) + '-' + name
                (worktree / '.env').write_text('COMPOSE_PROJECT_NAME=' + project + chr(10) +
                    'API_PORT=' + str(api) + chr(10) + 'WEB_PORT=' + str(web) + chr(10) +
                    'LOCAL_UID=' + str(os.getuid()) + chr(10) + 'LOCAL_GID=' + str(os.getgid()) + chr(10))
                tasks.append((worktree, api))
                compose(worktree, 'up', '-d')
                # Verify the linked worktree is usable by Git inside the container.
                compose(worktree, 'exec', '-T', 'dev', 'git', 'status', '--porcelain')
                log = (root / (name + '.log')).open('w+')
                process = subprocess.Popen(['sh', 'scripts/container.sh', 'exec', '-T', 'dev',
                    'sh', '-c', 'make install check test build && touch bin/build-ready && exec ./bin/app'],
                    cwd=worktree, env=os.environ, stdout=log, stderr=subprocess.STDOUT)
                processes.append((process, log))
            deadline = time.monotonic() + int(os.environ.get('CONTAINER_BUILD_TIMEOUT', '1200'))
            while time.monotonic() < deadline:
                for process, log in processes:
                    if process.poll() is not None:
                        log.seek(0)
                        raise RuntimeError(log.read())
                if all((path / 'bin/build-ready').exists() for path, _ in tasks):
                    break
                time.sleep(1)
            else:
                for _, log in processes:
                    log.seek(0)
                    print(log.read())
                raise TimeoutError('container builds timed out')
            for _ in range(100):
                try:
                    for _, port in tasks:
                        request(port)
                    break
                except OSError:
                    time.sleep(0.1)
            first = request(tasks[0][1], 'first task')
            assert request(tasks[1][1])['notes'] == []
            second = request(tasks[1][1], 'second task')
            assert request(tasks[0][1])['notes'] == [first]
            compose(tasks[0][0], 'stop')
            assert request(tasks[1][1])['notes'] == [second]
            compose(tasks[0][0], 'start')
            compose(tasks[0][0], 'exec', '-d', 'dev', './bin/app')
            for _ in range(100):
                try:
                    assert request(tasks[0][1])['notes'] == [first]
                    break
                except OSError:
                    time.sleep(0.1)
            else:
                raise TimeoutError('restarted container application did not become ready')
            print('PASS: two worktrees, Git metadata, isolated caches/data/ports, checks/builds, restart persistence')
        finally:
            for worktree, _ in tasks:
                try:
                    compose(worktree, 'down', '--timeout', '5')
                except subprocess.CalledProcessError:
                    pass
                shutil.rmtree(Path(str(worktree) + '.cache'), ignore_errors=True)
            for process, log in processes:
                try:
                    process.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    process.terminate()
                    process.wait(timeout=10)
                log.close()


if __name__ == '__main__':
    main()
