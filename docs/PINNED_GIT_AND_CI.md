# Subsequent qualification

The released v0.1.2 CLI fails a cold full-commit Git dependency pin after the upstream default branch moves; depth-one clone omits the historical object. tests/pinned_git.py reproduces this with a disposable local file:// repository and two clean consumers. A direct Git control verifies fetching the exact SHA and checking it out; this is not compiler GREEN. The Core repair is independently staged after #2935. Do not weaken the static or portability assertions.

Woodpecker repository activation succeeded. Separate the ordinary policy test pipeline from the deliberately blocked manual release-readiness pipeline so a policy check does not masquerade as release qualification. A trusted compiler and standard library, real exact-head hosted receipts and independent approval remain required. No registry install, production HTTP or authentication qualification is claimed.
