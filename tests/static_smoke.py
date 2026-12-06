"""Exercise the real compiler with an external local framework package."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]

class StaticSmoke(unittest.TestCase):
    def test_external_package_renders_escaped_document(self):
        compiler = Path(os.environ["NULANG_BIN"]).resolve(strict=True)
        stdlib = Path(os.environ["NULANG_STDLIB"]).resolve(strict=True)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            shutil.copytree(ROOT / "packages", root / "packages")
            shutil.copytree(ROOT / "examples", root / "examples")
            app = root / "examples/minimal"
            result = subprocess.run(
                [str(compiler), "nula", "build", "--web"], cwd=app,
                env={**os.environ, "NULANG_STDLIB": str(stdlib)},
                capture_output=True, text=True, timeout=60,
            )
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            output = (app / "dist/index.html").read_text()
            self.assertIn("<title>Nulang &lt;Web&gt;</title>", output)
            self.assertIn("<main>", output)
            self.assertIn("Hello &lt;world&gt; &amp; friends", output)
            self.assertNotIn("Hello <world>", output)
            self.assertNotIn("<script", output.lower())

if __name__ == "__main__":
    unittest.main()
