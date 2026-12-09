# Watchlist App

Just another watchlist app. For me.

Just for fun, written in TypeScript, using Vue 3, Vuex 4 and some Golang to maintain a movie/documentary/series/game watchlist.

## Go API security and deployment

Set `WATCHLIST_API_USER` and a strong, unique `WATCHLIST_API_PASSWORD` in the
server environment, not in frontend bundles or committed configuration. All
`/api` routes require HTTP Basic authentication. Missing configuration returns
503; missing or invalid credentials return 401. Open `/api/list` directly to
sign in with the browser's native prompt, then return to the app. For Vite
development, use `/api/list` on the Vite server so the browser credentials apply
to the frontend's origin. Use HTTPS in production; local HTTP is for development
only. Static frontend files remain public.

Cross-origin browser writes are rejected and request bodies are limited to
1 MiB. OMDb requests use HTTPS, encoded parameters, cancellation, a 15-second
timeout and bounded responses. Set `OMDB_KEY` through deployment secret
configuration. Rotate the key previously committed in `app.yaml` and remove it
from deployment configuration and repository history.

Storage accepts only the five watchlist filenames. Local writes use atomic
rename and private file permissions; create `data` and initialize `movies.json`,
`series.json`, `documentaries.json`, `games.json` and `franchises.json` with `[]`
for development. Deleting the final item persists `[]`, series updates use one
write, and upload commit errors are reported.

Writes are serialized within each server instance only. Multiple instances can
still overwrite each other's updates; use a single instance until storage has
transactional persistence. No generation preconditions or optimistic concurrency
are used.

## Go storage configuration

Storage is injected through a `Store` interface with `Get` and `Put` operations;
deleting an item still rewrites its collection. Set `WATCHLIST_STORAGE` to `file`
or `gcs` to select a backend explicitly. When unset, the existing default remains:
an empty `ENVIRONMENT` uses local files in `data`, and any nonempty value uses GCS.
File storage still requires the directory and the five initialized JSON files
described above. GCS still uses `CLOUD_STORAGE_BUCKET` and Application Default
Credentials, with unchanged `data/<collection>.json` object names.

The GCS client is created once at startup and shared across requests. Invalid
backend values, an empty GCS bucket, or client initialization errors now prevent
startup rather than failing on the first storage request. Storage operations
receive the request context, including cancellation.

## Project setup

The repository includes lockfiles for both npm and Yarn Classic. Install with
either `npm install` or `yarn install`. The examples below use npm; the
equivalent Yarn commands are `yarn serve`, `yarn build`, `yarn test`,
`yarn test:unit`, and `yarn typecheck`.

```bash
npm install
```

### Compiles and hot-reloads for development

```bash
npm run serve
```

### Compiles and minifies for production

```bash
npm run build
```

### your tests

```bash
npm test
```

### your unit tests

```bash
npm run test:unit
```

### Type-check the app

```bash
npm run typecheck
```

### Release deployment

Run the release script for the desired version bump, for example `yarn minor`
or `npm run minor`; substitute `patch` or `major` as needed. Even when invoked
through npm, the release flow requires Yarn Classic (1.x) on the PATH. It also
requires a clean checkout of `develop` and local `develop` and `master` branches
matching their freshly fetched `origin` counterparts. `master` must also be an
ancestor of `develop`. The release flow creates a
`Release <version>` commit containing `package.json` and `src/version.json`,
creates an annotated `v<version>` tag, pushes the tag and `master`, deploys,
and then updates and pushes `develop`.

The separate `yarn deploy` or `npm run deploy` script builds and deploys the
current checkout only; it does not select a version bump or perform the release
steps above.

The script stops on the first failure without rolling back earlier steps. Before
retrying, inspect the current branch, worktree, release commit and local and
remote tags and branches; a failure may have already pushed or deployed a
release. Resolve any partial release deliberately rather than simply rerunning.
