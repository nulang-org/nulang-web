# Qualification continuation

Predecessor Web PR #1: 804518cb6672a9d7d04fc1eb11ae5dd3107f0751 (tree 80bae99bf35637b7f416fa7ba47778667bd5e274). Its three original test receipts passed their supplied SHA-256 manifest. Main and Core sources were not mutated.

## Released compiler and distribution

The published Core v0.1.2 Linux x86_64 archive SHA-256 is 547ac68fb035d6ae1cbad05451e92cf697bbfba6aa739a5ef654d8cc2347a588; tag commit 6163f1d12e35179e2f2740087683a3f8cda129d5. The release artifact contains only a binary; its CLI identifies itself as 0.1.0. The archive checksum matched. It could not start on the original hosts without libpython3.12.so.1.0. A cached Python 3.12 Bookworm image supplied the library but could not execute the binary inside the container (GLIBC_2.39 required). Using the matching isolated Python shared library on Fedora allowed execution without global installation. This is a diagnostic workaround, not a supported release environment.

The real static smoke test builds and resolves the external package, and its escaping assertions pass, but the no-script assertion fails because the released compiler injects app.client.js. Two independent builds emit identical HTML but distinct lockfiles with absolute host paths. The lockfile regression is deliberately failing on this release. No framework-local rewrite of Core lockfile semantics is introduced. Git/registry installation has not been qualified; do not claim it.

## Security and component admission

An isolated, network-disabled container with a synthetic unauthenticated app returned HTTP 200 for normal GET and a cross-origin POST reached the handler. This demonstrates absence of a blanket origin rejection in that fixture, not a proof of authenticated CSRF exploitability. The release source has a placeholder CSRF middleware; development auth uses process-local, predictable session tokens and does not verify identity. Keep production HTTP, auth, session and CSRF flags false; no public-facing server or production mutation was performed.

The fixture under tests/fixtures/http-boundary is a diagnostic with an expected-failing production assertion on the tested release. Run only in a network-isolated disposable environment with a trusted compiler and matching stdlib; never publish or expose the development listener. Full framing, resource bounds, authentication and session acceptance suites remain pending.

Core #2899 (6782dca5840278e480982bdde0f6843aab0f44d2), stacked on #2898 (cf0a95bcd854fefd9576aed768b9ac175736b110), is draft and has a failed Format/Clippy/Audit check and required review. Its presentation-only helpers are the intended extraction candidate, not qualified for migration. Preserve those exact histories and defer copying or deleting them. Core #2911 remains independent.

## Gates and independent review

Use scripts/qualification.sh policy for pure policy tests, smoke for actual compiler tests, and release for readiness plus the same compiler tests. Readiness declarations are necessary, not attestations or authorization to publish; verify exact-head external receipts and approvals independently. The current declarations all fail closed. The Woodpecker configuration passes strict lint and deliberately does not publish anything. It needs a registered runner, trusted compiler/stdlib injection and authoritative status enforcement before release; do not treat a linted pipeline as hosted CI. The Dagger policy entry point runs the same pure tests in a digest-pinned container. No release-capable container is claimed.

The independent Codex review attempt on PR #1 was interrupted because its configured provider credential was unavailable. It did not return a review or approval. Existing branch protections remain in force.
