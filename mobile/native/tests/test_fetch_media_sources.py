import importlib.util
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
FETCHER = ROOT / "scripts" / "fetch_media_sources.py"
sys.path.insert(0, str(ROOT / "scripts"))
SPEC = importlib.util.spec_from_file_location("fetch_media_sources", FETCHER)
fetch_media_sources = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(fetch_media_sources)


class FetchMediaSourcesTests(unittest.TestCase):
    def create_repository(self, path):
        path.mkdir()
        subprocess.run(["git", "init", str(path)], check=True, capture_output=True, text=True)
        subprocess.run(["git", "-C", str(path), "config", "user.name", "Fixture"], check=True)
        subprocess.run(["git", "-C", str(path), "config", "user.email", "fixture@example.invalid"], check=True)
        (path / "source.txt").write_text("locked source\n", encoding="utf-8")
        subprocess.run(["git", "-C", str(path), "add", "source.txt"], check=True)
        subprocess.run(["git", "-C", str(path), "commit", "-m", "fixture source"], check=True, capture_output=True, text=True)
        return subprocess.check_output(["git", "-C", str(path), "rev-parse", "HEAD"], text=True).strip()

    def test_checks_out_the_locked_commit_without_changing_the_requested_ref(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            source = root / "source"
            commit = self.create_repository(source)
            destination = root / "checkout"
            component = {"name": "fixture", "url": str(source), "ref": "movable-test-branch", "commit": commit, "submodules": "none"}

            fetch_media_sources.checkout_source(component, destination)

            actual = subprocess.check_output(["git", "-C", str(destination), "rev-parse", "HEAD"], text=True).strip()
            self.assertEqual(actual, commit)

    def test_preserves_an_existing_checkout_on_lock_mismatch(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            source = root / "source"
            commit = self.create_repository(source)
            destination = root / "checkout"
            fetch_media_sources.checkout_source(
                {"name": "fixture", "url": str(source), "ref": "test", "commit": commit, "submodules": "none"},
                destination,
            )
            component = {"name": "fixture", "url": str(source), "ref": "test", "commit": "0" * 40, "submodules": "none"}

            with self.assertRaisesRegex(RuntimeError, "does not match lock"):
                fetch_media_sources.checkout_source(component, destination)

            actual = subprocess.check_output(["git", "-C", str(destination), "rev-parse", "HEAD"], text=True).strip()
            self.assertEqual(actual, commit)
            self.assertNotEqual(commit, component["commit"])


if __name__ == "__main__":
    unittest.main()
