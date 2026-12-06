"""Fail-closed readiness policy, not an attestation verifier."""
from pathlib import Path
import sys
import tomllib

REQUIRED = (
    "released_core_qualified", "registry_installation_qualified",
    "portable_lockfiles_qualified", "dynamic_http_qualified",
    "auth_session_csrf_qualified", "independent_review_qualified",
    "ci_exact_head_qualified",
)

def blockers(config):
    q = config.get("qualification", {})
    if not isinstance(q, dict):
        q = {}
    return [key for key in REQUIRED if q.get(key) is not True]

def main():
    config = tomllib.loads((Path(__file__).resolve().parents[1] / "compatibility.toml").read_text())
    missing = blockers(config)
    if missing:
        print("RELEASE BLOCKED: " + ", ".join(missing), file=sys.stderr)
        return 1
    print("Readiness declarations present; independent evidence and protected PR review still required.")
    return 0

if __name__ == "__main__":
    sys.exit(main())
