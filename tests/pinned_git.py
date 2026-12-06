"""Real Core pinned-Git resolution against an isolated local Git repository."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import tomllib
import unittest

ROOT = Path(__file__).resolve().parents[1]

class PinnedGit(unittest.TestCase):
    def test_full_commit_pin_survives_remote_head_movement(self):
        compiler = Path(os.environ["NULANG_BIN"]).resolve(strict=True)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = root / "remote"
            shutil.copytree(ROOT / "packages/nulang-web", repo)
            def git(*args):
                return subprocess.check_output(["git", "-C", str(repo), *args], text=True).strip()
            git("init", "-q")
            git("config", "user.name", "fixture")
            git("config", "user.email", "fixture@example.invalid")
            git("add", ".")
            git("commit", "-qm", "original")
            pin = git("rev-parse", "HEAD")
            source = repo / "src/lib.nula"
            source.write_text(source.read_text().replace("text(message)", 'text("changed upstream")'))
            git("add", ".")
            git("commit", "-qm", "move head")
            self.assertNotEqual(git("rev-parse", "HEAD"), pin)
            locks = []
            for name in ("one", "two"):
                app = root / name
                shutil.copytree(ROOT / "examples/minimal", app)
                manifest = app / "Nulang.toml"
                manifest.write_text(manifest.read_text().replace(
                    'path = "../../packages/nulang-web"',
                    f'git = "{repo.as_uri()}", rev = "{pin}"'))
                result = subprocess.run([str(compiler), "nula", "build", "--web"],
                                        cwd=app, capture_output=True, text=True, timeout=60)
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                lock = tomllib.loads((app / "Nulang.lock").read_text())
                package = next(p for p in lock["package"] if p["name"] == "nulang-web")
                self.assertEqual(package["commit"], pin)
                self.assertIn("Hello &lt;world&gt; &amp; friends", (app / "dist/index.html").read_text())
                self.assertNotIn("changed upstream", (app / "dist/index.html").read_text())
                locks.append((app / "Nulang.lock").read_bytes())
            self.assertEqual(*locks)

if __name__ == "__main__":
    unittest.main()
