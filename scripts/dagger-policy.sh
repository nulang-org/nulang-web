#!/bin/sh
# Run the same pure readiness policy in an immutable container; no secrets.
set -eu
cd "$(dirname "$0")/.."
exec dagger -M -c 'container | from docker.io/library/python@sha256:1475c4f5b6bcb7d35e57661d6f5d7429ec4041275633c15f2b49350ac898276d | with-mounted-directory /src $(host | directory .) | with-workdir /src | with-exec scripts/qualification.sh policy | stdout'
