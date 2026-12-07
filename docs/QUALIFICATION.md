# Bootstrap qualification

The external local package was tested on an isolated Gertrude workspace with the existing candidate compiler identified in compatibility.toml. The stdlib tree was verified against the candidate GitHub commit and extracted from its identical parent tree. No compiler rebuild was performed. This is a real compiler smoke test, not qualification against a released Core version.

RED: missing package source caused compiler import failure. GREEN: compiler resolved the external package, built the static route and rendered escaped title and body text with no script element. Test executes the real compiler in a disposable directory. No production service was started.

Run `python3 tests/static_smoke.py` with NULANG_BIN and NULANG_STDLIB pointing to a trusted matching pair. The candidate digest is a record of the tested binary, not a download URL or recommendation to run unreviewed artifacts.

Pending: release-compatible toolchain and lockfile/registry reproducibility; registered Woodpecker runner with trusted compiler provenance and required status; independent review; security and dynamic runtime qualification. Do not tag or merge until applicable gates are met.
