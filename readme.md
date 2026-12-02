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
generation-match retries or transactional persistence.

## Project setup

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
