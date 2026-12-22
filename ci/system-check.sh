#!/usr/bin/env bash
# Grade a change against the whole Shopfront system: the API and the three clients.
#
# usage: ci/system-check.sh <base-ref>
#
# Run it from the repository root with the change checked out. It pins the system
# as it was at <base-ref>, puts the change back, and grades it. The exit status is
# enola check's: 0 pass, 1 regression, 2 error, 3 not comparable.
set -uo pipefail

base=${1:?usage: ci/system-check.sh <base-ref>}
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
cluster=$root/cluster.yaml
out=${ENOLA_CI_OUT:-$(mktemp -d)}
mkdir -p "$out"
summary=${GITHUB_STEP_SUMMARY:-$out/summary.md}

# What fails the build. coverage: a client calls a route no backend serves.
# unused-routes: a backend route lost its last caller. constraints: a rule in an
# enola-intent.yaml broke, such as a client calling routes kept for another.
# These findings are measured, not proven, so they sit below enola's default floor of 1.00.
policy=(--fail-on coverage,unused-routes,constraints --min-confidence 0.6)

head=$(git rev-parse HEAD) || exit 2

# The baseline: the system at the base of the change.
git checkout -q --detach "$base" || exit 2
enola --generate --force "$cluster" >"$out/generate.log" 2>&1 &&
  enola baseline pin "$cluster" >"$out/pin.log" 2>&1
pinned=$?
git checkout -q --detach "$head" || exit 2
if [ "$pinned" -ne 0 ]; then
  cat "$out/generate.log" "$out/pin.log" >&2
  exit 2
fi

enola check "${policy[@]}" "$cluster" >"$out/verdict.txt" 2>"$out/check.log"
status=$?
enola coverage --unresolved "$cluster" >"$out/unresolved.txt" 2>>"$out/check.log"
unresolved=$(enola coverage --json "$cluster" 2>>"$out/check.log" |
  python3 -c 'import json,sys; print(sum(s.get("unresolved_total", 0) for s in json.load(sys.stdin)))' 2>/dev/null || echo 0)

# Each finding is annotated on its file and line. A cluster's paths start with the
# member, and every member is a directory here, so they are already repository paths.
enola check "${policy[@]}" --format annotations --host github "$cluster" 2>>"$out/check.log"

{
  echo "## System check"
  echo
  case $status in
    0) echo "Passes: no app calls a route the API stopped serving, and every rule holds." ;;
    1) echo "**Fails:** the change breaks a call between the apps, or a rule." ;;
    3) echo "Not graded: the baseline and this change were indexed differently." ;;
    *) echo "**Could not run** (enola check exited $status)." ;;
  esac
  echo
  echo '```'
  sed -E 's/\x1b\[[0-9;]*m//g' "$out/verdict.txt"
  echo '```'
  if [ "${unresolved:-0}" -gt 0 ]; then
    echo
    echo "Client calls no backend route serves:"
    echo '```'
    cat "$out/unresolved.txt"
    echo '```'
  fi
} >>"$summary"

if [ -z "${GITHUB_STEP_SUMMARY:-}" ]; then cat "$summary"; fi
exit "$status"
