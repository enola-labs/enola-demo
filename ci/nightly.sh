#!/usr/bin/env bash
# Check the Shopfront system as it is on main.
#
# usage: ci/nightly.sh    (from the repository root)
#
# A pull request is graded against main as it was when the pull request ran. Two
# pull requests can each pass and still break the system once both are merged: the
# API drops a route while the web app adds a call to it.
# This catches that. It fails when a client calls a route no backend serves, or
# when a rule in an enola-intent.yaml is broken.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
cluster=$(cd "$here/.." && pwd)/cluster.yaml
out=${ENOLA_CI_OUT:-$(mktemp -d)}
mkdir -p "$out"
summary=${GITHUB_STEP_SUMMARY:-$out/summary.md}

enola --generate --force "$cluster" >"$out/generate.log" 2>&1 || { cat "$out/generate.log" >&2; exit 2; }
enola coverage --json "$cluster" >"$out/coverage.json" 2>>"$out/generate.log" || exit 2
enola coverage --unresolved "$cluster" >"$out/unresolved.txt" 2>>"$out/generate.log"
insights=$(ls "$HOME"/.enola/graphs/*/insights.json 2>/dev/null | head -1)

python3 "$here/nightly.py" "$out/coverage.json" "${insights:-}" "$out/unresolved.txt" >>"$summary"
status=$?
if [ -z "${GITHUB_STEP_SUMMARY:-}" ]; then cat "$summary"; fi
exit "$status"
