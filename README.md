# Shopfront: enola in CI across several apps

Shopfront is a small shop built the way real products are: a Go API and three
clients that call it. Every app builds and has its own tests, and none of that
notices when a change in one app breaks another. The API renames a route the web
app calls, or the web app stops calling a route and leaves it serving nobody, and
every build stays green.

[enola](https://github.com/enola-labs/enola) sees across them. [`cluster.yaml`](cluster.yaml)
lists the four apps as one system, and enola joins every client call to the backend
route it reaches. This repository shows that in CI: a pull request is graded on
each app alone and on the system as a whole. Each scenario below is an open pull
request.

| Directory | What it is | Calls |
|---|---|---|
| [`api`](api) | Go, chi, every route under `/api/v1` | nothing |
| [`web`](web) | TypeScript, React, axios | the API |
| [`ios`](ios) | Swift, SwiftUI, an endpoint enum per feature | the API |
| [`android`](android) | Kotlin, Compose, Retrofit | the API |
| [`ci`](ci) | the scripts the workflows run | |

## What runs

**On every pull request** ([`.github/workflows/enola.yml`](.github/workflows/enola.yml)):

- `architecture`, once per app, with [enola-action](https://github.com/enola-labs/enola-action)
  and `working-directory` set to the app. It pins the app as it was at the pull
  request's base and grades the change against it. It
  fails on a new cycle, or a new import against the layer order the app's
  `enola-intent.yaml` declares. Findings that were already there do not fail it:
  `web` has a directory cycle today (`src/App.tsx` imports the pages, the pages
  import `src/useAsync.ts`), and pull requests pass until they make it worse.
- `system`, the four apps together ([`ci/system-check.sh`](ci/system-check.sh)). It
  pins the system at the base, puts the change back, and runs `enola check` over
  `cluster.yaml`. It fails when:
  - a client calls a route no backend serves (`coverage`);
  - a backend route loses the last client that called it (`unused-routes`);
  - a rule in an `enola-intent.yaml` breaks (`constraints`). The API declares one:
    the admin endpoints are for the web back office, so the iOS app must not call
    them.

  Each finding is annotated on the line it is about, in whichever app that is, and
  the verdict goes to the job summary.

**Every night** ([`.github/workflows/nightly.yml`](.github/workflows/nightly.yml)):
the system as it is on main ([`ci/nightly.sh`](ci/nightly.sh)). Pull requests are
graded one at a time, against main as it was when each ran, so two can each pass
and still break the system once both are merged. The nightly job fails when a
client call reaches no route, or a rule is broken.

## The scenarios

Each is a branch with one commit on main and an open pull request against it. The
pull requests stay open and are never merged here: every scenario is graded against
the same main, and some of them are alternatives to each other. To try merging them,
use a fork (see [Try it on GitHub](#try-it-on-github)).

Five of them fail, each on one check; every other check on them passes. A failing
check is enola stopping the change, which is what those scenarios are for.

| Pull request | The change | Result |
|---|---|---|
| [#8](https://github.com/enola-labs/enola-demo/pull/8) `scenario/rename-promotions` | the API serves `/promotions` at `/offers` | **fails** in `system`: `web/src/api/catalog.ts:15` still calls `GET /api/v1/promotions` |
| [#13](https://github.com/enola-labs/enola-demo/pull/13) `scenario/rename-promotions-everywhere` | the same rename, with the web app's call changed in the same commit | passes |
| [#3](https://github.com/enola-labs/enola-demo/pull/3) `scenario/drop-promotions` | the web app removes the promotions banner and its API call | **fails** in `system`: `GET /api/v1/promotions` lost its last caller |
| [#10](https://github.com/enola-labs/enola-demo/pull/10) `scenario/show-wishlist` | the Android app shows a wishlist from `GET wishlist` | **fails** in `system`: no backend serves `/api/v1/wishlist` |
| [#12](https://github.com/enola-labs/enola-demo/pull/12) `scenario/serve-wishlist` | the API serves `GET /api/v1/wishlist` | passes |
| [#7](https://github.com/enola-labs/enola-demo/pull/7) `scenario/admin-orders` | the iOS app lets staff list every order through an admin endpoint | **fails** in `system`: rule `admin-is-web-only` |
| [#11](https://github.com/enola-labs/enola-demo/pull/11) `scenario/login-redirect` | the web app's HTTP client sends an expired session to the login page | **fails** in `architecture (web)`: `api` imports `pages`, and a new file cycle |
| [#9](https://github.com/enola-labs/enola-demo/pull/9) `scenario/drop-recommendations` | the API removes `/products/{id}/recommendations`, which nothing calls | passes |
| [#14](https://github.com/enola-labs/enola-demo/pull/14) `scenario/show-recommendations` | the web app shows related products from that route | passes |

In a fork, `scenario/show-wishlist` passes once `scenario/serve-wishlist` is
merged. The last two pass one at a time; merged together, the nightly job fails,
because the web app calls a route the API no longer serves. Some branches edit the
same lines, so once one is merged the other no longer merges cleanly:
`drop-promotions` with `rename-promotions-everywhere` or `show-recommendations`,
and `drop-recommendations` with either promotions rename.

## Try it on your machine

You need git, bash, python3 and [enola](https://github.com/enola-labs/enola#quickstart)
on your `PATH`, 0.5.10 or later (see [Requirements](#requirements)). From the repository root:

```sh
ci/try-locally.sh scenario/rename-promotions
ci/try-locally.sh --nightly scenario/drop-recommendations scenario/show-recommendations
```

The first form is a pull request from that branch: it runs `architecture` for each
app, then `system`, and exits non-zero if either fails. The second is the nightly
job after merging those branches into main. Both clone the committed state of this
repository into a scratch folder and point `HOME` there, so your checkout and your
own enola state are never touched. Commit before you try a change of your own.

To look at the system without CI:

```sh
enola --generate cluster.yaml        # index the four apps as one system
enola coverage cluster.yaml          # every client call, and whether a route serves it
enola baseline pin cluster.yaml      # pin it, change something, then:
enola check cluster.yaml
```

## Try it on GitHub

In this repository, open any of the pull requests above: the `enola` workflow has
run both jobs, failing findings appear as annotations on the pull request's files,
and each job's summary has the verdict.

To merge scenarios and see what happens next:

1. Fork this repository, or push it to one of your own.
2. Push the scenario branches too: `git push origin 'refs/heads/scenario/*:refs/heads/scenario/*'`.
3. Open a pull request from a scenario branch into main, and merge the ones you
   want. Every pull request is graded as merged into main as it is now.
4. Run the `nightly` workflow by hand (Actions, nightly, Run workflow) after merging
   `scenario/drop-recommendations` and `scenario/show-recommendations`.

No secrets are needed: every job reads only this repository, with the default token.

## Requirements

[`ci/install-enola.sh`](ci/install-enola.sh) installs the latest enola release and
checks its checksum, and enola-action installs the latest release too. Both jobs need
enola 0.5.10 or later, the first release with:

- the `requests` relation between a client call and the route it reaches, which
  `api/enola-intent.yaml` uses in a rule, and the finding for a route that lost its
  last caller;
- a coverage finding that names the call that did not resolve, with its file and
  line, so it can be annotated.

Older releases stop with an error on `via: requests`.

## Building the apps

Each app's README has its build command: [`api`](api/README.md),
[`web`](web/README.md), [`ios`](ios/README.md), [`android`](android/README.md). The
iOS project is generated with XcodeGen from `ios/project.yml`.

## What enola does not do here yet

- enola-action, run with `working-directory`, writes annotation paths relative to
  that directory (`src/api/http.ts` for `web/src/api/http.ts`), so GitHub lists
  them on the run but not on the pull request's files. The `system` job's
  annotations are placed correctly.
