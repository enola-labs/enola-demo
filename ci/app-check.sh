#!/usr/bin/env bash
# Grade a change to one app on its own: the layer order and cycles its
# enola-intent.yaml declares. This is what enola-action does in the architecture
# job, for ci/try-locally.sh to run without GitHub.
#
# usage: ci/app-check.sh <app> <base-ref>
#
# Run it from the repository root with the change checked out. It pins <app> as it
# was at <base-ref>, puts the change back, and grades it. The exit status is enola
# check's: 0 pass, 1 regression, 2 error, 3 not comparable.
#
# `enola check --base` would do this in one step, but run in a subdirectory it
# labels the base by the git remote and the change by the directory, and declines
# to compare them. Pinning from the app's directory on both sides, as enola-action
# does, gives both the same label.
set -uo pipefail

app=${1:?usage: ci/app-check.sh <app> <base-ref>}
base=${2:?usage: ci/app-check.sh <app> <base-ref>}
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
out=${ENOLA_CI_OUT:-$(mktemp -d)}/$app
mkdir -p "$out"
summary=${GITHUB_STEP_SUMMARY:-$out/summary.md}

head=$(git rev-parse HEAD) || exit 2
git checkout -q --detach "$base" || exit 2
(cd "$app" && enola --generate --force . && enola baseline pin .) >"$out/pin.log" 2>&1
pinned=$?
git checkout -q --detach "$head" || exit 2
if [ "$pinned" -ne 0 ]; then
  cat "$out/pin.log" >&2
  exit 2
fi

(cd "$app" && enola check --fail-on layers,cycles .) >"$out/verdict.txt" 2>"$out/check.log"
status=$?
(cd "$app" && enola check --fail-on layers,cycles --format annotations --host github .) 2>>"$out/check.log" |
  sed -E "s#::(error|warning|notice) file=#::\\1 file=$app/#"

{
  echo "## Architecture: $app"
  echo
  echo '```'
  sed -E 's/\x1b\[[0-9;]*m//g' "$out/verdict.txt"
  echo '```'
} >>"$summary"
if [ -z "${GITHUB_STEP_SUMMARY:-}" ]; then cat "$summary"; fi
exit "$status"
