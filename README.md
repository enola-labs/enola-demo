# Shopfront: enola in CI across several apps

Shopfront is a small shop built the way real products are: a Go API and three
clients that call it. Every app builds and has its own tests, and none of that
notices when a change in one app breaks another. The API renames a route the web
app calls, or the web app stops calling a route and leaves it serving nobody, and
every build stays green.

[enola](https://github.com/enola-labs/enola) sees across them. [`cluster.yaml`](cluster.yaml)
lists the four apps as one system, and enola joins every client call to the backend
route it reaches. This repository shows that in CI: a pull request is graded on
each app alone and on the system as a whole, and the scenario branches are pull
requests waiting to be opened.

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

Each is a branch with one commit on main.

| Branch | The change | architecture | system |
|---|---|---|---|
| `scenario/rename-promotions` | the API serves `/promotions` at `/offers` | passes | **fails**: `web/src/api/catalog.ts:15` still calls `GET /api/v1/promotions` |
| `scenario/rename-promotions-everywhere` | the same rename, with the web app's call changed in the same commit | passes | passes |
| `scenario/drop-promotions` | the web app removes the promotions banner and its API call | passes | **fails**: `GET /api/v1/promotions` lost its last caller |
| `scenario/show-wishlist` | the Android app shows a wishlist from `GET wishlist` | passes | **fails**: no backend serves `/api/v1/wishlist` |
| `scenario/serve-wishlist` | the API serves `GET /api/v1/wishlist` | passes | passes |
| `scenario/admin-orders` | the iOS app lets staff list every order through an admin endpoint | passes | **fails**: rule `admin-is-web-only` |
| `scenario/login-redirect` | the web app's HTTP client sends an expired session to the login page | **fails** in `web`: `api` imports `pages`, and a new file cycle | passes |
| `scenario/drop-recommendations` | the API removes `/products/{id}/recommendations`, which nothing calls | passes | passes |
| `scenario/show-recommendations` | the web app shows related products from that route | passes | passes |

`scenario/show-wishlist` passes once `scenario/serve-wishlist` is merged. The last
two pass one at a time; merged together, the nightly job fails, because the web
app calls a route the API no longer serves.

## Try it on your machine

You need git, bash, python3 and [enola](https://github.com/enola-labs/enola#quickstart)
on your `PATH`, at a release that includes the fixes listed under
[Requirements](#requirements). From the repository root:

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

1. Fork this repository, or push it to one of your own.
2. Push the scenario branches too: `git push origin 'refs/heads/scenario/*:refs/heads/scenario/*'`.
3. Open a pull request from a scenario branch into main. The `enola` workflow runs
   both jobs; failing findings appear as annotations on the pull request's files
   and in each job's summary.
4. Run the `nightly` workflow by hand (Actions, nightly, Run workflow) after merging
   `scenario/drop-recommendations` and `scenario/show-recommendations`.

No secrets are needed: every job reads only this repository, with the default token.

## Requirements

[`ci/install-enola.sh`](ci/install-enola.sh) installs the latest enola release and
checks its checksum. The `system` job needs a release that includes:

- enola #814: the `requests` relation between a client call and the route it
  reaches, and the finding for a route that lost its last caller;
- the fixes for enola #840 to #844: a coverage finding names the call that did not
  resolve, with its file and line, so it can be annotated.

## Building the apps

Each app's README has its build command: [`api`](api/README.md),
[`web`](web/README.md), [`ios`](ios/README.md), [`android`](android/README.md). The
iOS project is generated with XcodeGen from `ios/project.yml`.

## What enola does not do here yet

- enola-action, run with `working-directory`, writes annotation paths relative to
  that directory (`src/api/http.ts` for `web/src/api/http.ts`), so GitHub lists
  them on the run but not on the pull request's files. The `system` job's
  annotations are placed correctly.
- `enola check --base` run in an app's directory labels the base by the git remote
  and the change by the directory, and declines to compare them. enola-action, and
  [`ci/app-check.sh`](ci/app-check.sh) which stands in for it locally, pin the base
  from the app's directory instead.
