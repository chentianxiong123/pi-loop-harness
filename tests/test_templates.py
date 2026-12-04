import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('templates', Path(__file__).resolve().parents[1] / 'scripts/templates.py')
templates = importlib.util.module_from_spec(spec)
spec.loader.exec_module(templates)


class TemplateCreationTest(unittest.TestCase):
    def test_pinned_revision_and_existing_destination(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            source = root / 'source'
            source.mkdir()
            def git(*args):
                return subprocess.check_output(['git', '-C', str(source), *args], text=True).strip()
            git('init', '-b', 'main')
            git('config', 'user.name', 'Template Test')
            git('config', 'user.email', 'test@example.invalid')
            (source / 'example.txt').write_text('pinned version')
            git('add', 'example.txt')
            git('commit', '-m', 'initial template')
            revision = git('rev-parse', 'HEAD')
            (source / 'example.txt').write_text('newer version')
            git('commit', '-am', 'advance template')
            (source / '.env').write_text('untracked local settings')
            catalog = root / 'catalog.json'
            catalog.write_text(json.dumps({'gin': {'source': str(source), 'revision': revision}}))
            destination = templates.create_project('gin', root / 'project', catalog)
            self.assertEqual((destination / 'example.txt').read_text(), 'pinned version')
            self.assertFalse((destination / '.env').exists())
            self.assertEqual(subprocess.check_output(['git', '-C', str(destination), 'remote'], text=True), '')
            branch = subprocess.check_output(['git', '-C', str(destination), 'branch', '-vv'], text=True)
            self.assertNotIn('[origin/main]', branch)
            with self.assertRaisesRegex(ValueError, 'already exists'):
                templates.create_project('gin', destination, catalog)
            self.assertEqual((destination / 'example.txt').read_text(), 'pinned version')

    def test_project_command_exit_status(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            (root / 'project.json').write_text(json.dumps({'commands': {'check': ['python3', '-c', 'raise SystemExit(7)']}}))
            self.assertEqual(templates.run_command(root, 'check'), 7)
            with self.assertRaisesRegex(ValueError, 'invalid project command'):
                templates.run_command(root, 'build')


if __name__ == '__main__':
    unittest.main()
