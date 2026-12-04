#!/usr/bin/env python3
"""Create independent projects from pinned template repositories and run their commands."""
import argparse
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]
CATALOG = ROOT / 'templates/catalog.json'


def create_project(name, destination, catalog_path=CATALOG):
    catalog = json.loads(catalog_path.read_text())
    if name not in catalog:
        raise ValueError('unknown template: ' + name)
    entry = catalog[name]
    if not entry.get('revision'):
        raise ValueError('template revision has not been pinned: ' + name)
    source = Path(entry['source'])
    if not source.is_absolute():
        source = catalog_path.parent.parent / source
    source = source.resolve()
    if not (source / '.git').is_dir():
        raise ValueError('template repository is missing: ' + str(source))
    revision = subprocess.check_output(
        ['git', '-C', str(source), 'rev-parse', '--verify', entry['revision'] + '^{commit}'],
        text=True).strip()
    destination = Path(destination).resolve()
    if destination.exists():
        raise ValueError('destination already exists: ' + str(destination))
    destination.parent.mkdir(parents=True, exist_ok=True)
    destination.mkdir()
    try:
        subprocess.run(['git', 'clone', '--no-local', '--no-checkout', '--', str(source),
                        str(destination)], check=True)
        subprocess.run(['git', '-C', str(destination), 'checkout', '-B', 'main', revision],
                       check=True, stdout=subprocess.DEVNULL)
        subprocess.run(['git', '-C', str(destination), 'branch', '--unset-upstream', 'main'], check=True)
        subprocess.run(['git', '-C', str(destination), 'remote', 'remove', 'origin'], check=True)
    except Exception:
        # Only remove the directory this invocation created; existing paths are refused above.
        if destination.exists():
            shutil.rmtree(destination)
        raise
    return destination


def run_command(project, command):
    project = Path(project).resolve()
    declaration = json.loads((project / 'project.json').read_text())
    argv = declaration.get('commands', {}).get(command)
    if not isinstance(argv, list) or not argv or not all(isinstance(arg, str) for arg in argv):
        raise ValueError('missing or invalid project command: ' + command)
    return subprocess.run(argv, cwd=project).returncode


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='action', required=True)
    sub.add_parser('list')
    create = sub.add_parser('create')
    create.add_argument('template', choices=['gin', 'wails'])
    create.add_argument('destination', type=Path)
    run = sub.add_parser('run')
    run.add_argument('project', type=Path)
    run.add_argument('command', choices=['install', 'dev', 'check', 'test', 'build', 'smoke'])
    args = parser.parse_args()
    try:
        if args.action == 'list':
            for name, entry in json.loads(CATALOG.read_text()).items():
                print(name + ': ' + entry['description'] + ' @ ' + str(entry['revision'] or 'unpinned')[:12])
        elif args.action == 'create':
            project = create_project(args.template, args.destination)
            print('Created independent project: ' + str(project))
            print('Next: python3 scripts/templates.py run ' + str(project) + ' install')
        else:
            return run_command(args.project, args.command)
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        parser.exit(1, str(error) + chr(10))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
