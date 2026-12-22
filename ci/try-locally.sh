#!/usr/bin/env bash
# Run the CI jobs on your machine, as GitHub would.
#
# usage: ci/try-locally.sh <branch>
#          a pull request from <branch>, e.g. scenario/rename-promotions
#        ci/try-locally.sh --nightly [<branch> ...]
#          the nightly job, after merging each <branch> into main
#
# Clones this repository's committed state into a scratch folder, so your checkout
# is never touched. For a pull request it runs both jobs of .github/workflows/enola.yml:
#   architecture  ci/app-check.sh, each app on its own
#   system        ci/system-check.sh, the four apps as one system
# enola must be on PATH. HOME points at the scratch folder, so nothing outside it is
# written, as on a fresh CI runner.
set -uo pipefail

root=$(git -C "$(dirname "$0")" rev-parse --show-toplevel) || exit 2
work=$(mktemp -d)
git clone -q "$root" "$work/shopfront" || exit 2
repo=$work/shopfront
export HOME=$work/home
mkdir -p "$HOME"

if [ "${1:-}" = --nightly ]; then
  shift
  for b in "$@"; do
    git -C "$repo" -c user.name=ci -c user.email=ci@localhost merge -q --no-edit "origin/$b" || exit 2
    echo "merged $b into main"
  done
  cd "$repo" || exit 2
  ENOLA_CI_OUT=$work/out bash ci/nightly.sh
  status=$?
  echo "exit $status"
  echo "workspace: $work"
  exit "$status"
fi

branch=${1:?usage: try-locally.sh <branch> | --nightly [<branch> ...]}
git -C "$repo" checkout -q "$branch" || exit 2
base=$(git -C "$repo" merge-base origin/main HEAD)
cd "$repo" || exit 2

arch=0
for app in api web ios android; do
  echo "=== architecture: $app on its own"
  ENOLA_CI_OUT=$work/out bash ci/app-check.sh "$app" "$base" | sed -n '1,30p'
  s=${PIPESTATUS[0]}
  echo "exit $s"
  [ "$s" -eq 0 ] || arch=$s
done
echo
echo "=== system: the four apps together"
ENOLA_CI_OUT=$work/out bash ci/system-check.sh "$base"
system=$?
echo "exit $system"
echo
echo "workspace: $work"
[ "$arch" -eq 0 ] && [ "$system" -eq 0 ]
