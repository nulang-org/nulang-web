# Repository boundary (proposed, experimental)

| Owner | Authority |
| --- | --- |
| Nulang Core | Grammar, app/signal semantics, type/effect/placement checking, canonical Web Contract IR and its validation, host ABI, VM invocation, HTML safety primitives, renderer-neutral UI protocol, conformance |
| Nulang Web | Portable application packages, application conventions, templates, static content extensions, browser adapters, application integration tests and documentation |
| Nulang Cloud | Deployment admission, tenant authority, host enforcement, infrastructure, durability operations, metering and billing |

Dependency direction: application -> Web packages -> public compiler/runtime contracts. Core must not depend on Web packages to implement language semantics. Cloud consumes compiler-produced metadata, never reparses source to infer authority. Mobile and Desktop share the canonical UI protocol rather than introducing a Web-only replacement.

## Concurrent work and migration

Initial inspected Core main: 2f72f2c31e823a6785bb52fceeadfd6ff43e2cc3.

- Core PR #2898: native resource console example; #2899: resource UI helpers. Retain their ancestry and avoid competing helpers; evaluate extraction only after exact-head qualification and review.
- Core PR #2911: formatting at the Cloud dependency pin. Do not rebase or alter it.
- Core issues #2178 (auth/CSRF), #2522 (typed handler ABI), #2411 (middleware), #2171 (starter portability), #146 (universal UI) and #2752 (SSG scaling) remain upstream authorities.
- Cloud issue #1411 governs hosting readiness.

No move/delete of Core files in this bootstrap. Extract only portable, reviewed packages with provenance and compatibility shims. Do not export the development-only auth package as a production security feature.

## Release gates

Before a tagged alpha: qualify released or exact reviewed Core revision, matching stdlib, locked clean dependency resolution, real static build, negative escaping controls, supported dynamic deployment separately, independent review and registered CI. Production use additionally requires upstream HTTP, session, CSRF, request isolation and resource-bound hardening. No hosted or production promotion is implied.
