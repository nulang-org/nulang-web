"""Real compiler portability qualification. Fails on non-portable Core lockfiles."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]

class Lockfiles(unittest.TestCase):
    def build(self, root):
        for folder in ("packages", "examples"):
            shutil.copytree(ROOT / folder, root / folder)
        app = root / "examples/minimal"
        binary = Path(os.environ["NULANG_BIN"]).resolve(strict=True)
        result = subprocess.run([str(binary), "nula", "build", "--web"], cwd=app,
                                capture_output=True, text=True, timeout=60)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        return app

    def test_html_is_reproducible_after_relocation(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            first, second = (self.build(root / name) for name in ("a", "b"))
            self.assertEqual((first / "dist/index.html").read_bytes(),
                             (second / "dist/index.html").read_bytes())

    def test_lockfile_is_portable_after_relocation(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            first, second = (self.build(root / name) for name in ("a", "b"))
            self.assertEqual((first / "Nulang.lock").read_bytes(),
                             (second / "Nulang.lock").read_bytes(),
                             "Core lockfile must not encode host-specific paths")

if __name__ == "__main__":
    unittest.main()
