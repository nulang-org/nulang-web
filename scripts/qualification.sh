#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
python3 -m unittest discover -s tests -p 'test_*.py'
case "${1:-}" in
  policy) ;;
  smoke) python3 tests/static_smoke.py; python3 tests/portable_lockfiles.py; python3 tests/pinned_git.py ;;
  release)
    python3 scripts/release_gate.py
    python3 tests/static_smoke.py
    python3 tests/portable_lockfiles.py; python3 tests/pinned_git.py
    ;;
  *) echo "usage: $0 policy|smoke|release" >&2; exit 2 ;;
esac
