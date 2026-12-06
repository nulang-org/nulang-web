# Nulang Web

Experimental compiler-first, server-first application framework for [Nulang](https://github.com/nulang-org/nulang).

This repository owns portable application conventions, reusable packages, templates and integrations. Nulang Core owns language semantics, type/effect checking, Web Contract IR, runtime dispatch, safety primitives and the shared UI protocol. Nulang Cloud owns managed execution. No compiler fork, independent parser or second authorization authority is introduced here.

## Status

Bootstrap only. The first package provides a typed, escaped static HTML page helper and a real external-package reference application. There is no production-ready dynamic HTTP server, authentication, session, CSRF, or SaaS starter claim. Do not expose the development host to untrusted traffic. See [ownership](docs/OWNERSHIP.md), [compatibility](compatibility.toml), and [qualification](docs/QUALIFICATION.md).

## Try the reference application

Use a compatible Nulang binary and its matching standard library. From this repository:

```sh
export NULANG_BIN=/absolute/path/to/nulang
export NULANG_STDLIB=/absolute/path/to/matching/src/stdlib
python3 tests/static_smoke.py
cd examples/minimal
"$NULANG_BIN" nula build --web
```

The generated site is in `dist/`. Package resolution uses a relative local dependency; published registry installation is not yet qualified.

## License

Apache-2.0, consistent with Nulang Core.

## Release policy

See [continuation evidence](docs/CONTINUATION.md). Run `scripts/qualification.sh policy` for readiness-policy tests; `scripts/qualification.sh smoke` requires the actual compiler and matching stdlib. `scripts/qualification.sh release` fails closed until all qualification prerequisites are declared and compiler checks pass. Independent evidence, review and trusted CI are still mandatory.
