# e2e

End-to-end browser tests plus the sandboxed app instance they run against.
Everything for browser e2e lives in this folder.

SwiftAI supports exactly one browser e2e implementation: the pure-Go
[chromedp](https://github.com/chromedp/chromedp) suite in `chromedp/`. It uses
Chrome on `PATH`, `CHROME_BIN`, or an already-present cached Chromium headless
shell; it does not require Node and does not download browser helper binaries.

## Layout

- `browser/` — `e2e-browser` Go command: sandboxed app on
  `http://127.0.0.1:34757` with a disposable SQLite DB (`tmp/e2e-browser.db`).
  Unlike `cmd/ai-browser` it uses the **regular router** (no auto-login), so
  tests exercise real auth flows. Seeded users: `e2e-admin@blueprint.local`
  (admin) and `e2e-user@blueprint.local` (regular user), both
  `password123`. Flags: `-reset` wipes the DB before start; `-with-user` and
  `-admin` mirror ai-browser. Never runs when `APP_ENV=production`.
- `chromedp/` — supported chromedp suite; builds and starts `browser/` itself.

## Run

No install step is needed beyond the Go module dependencies:

```bash
go test -v ./e2e/chromedp    # or: task e2e:chromedp
```

`task e2e` is a shorthand alias for the same chromedp suite.

Manual server (for iterating on selectors):

```bash
go run ./e2e/browser -reset   # from repo root, or: task e2e-browser
```

The suite covers the login page, admin/user redirects, `/admin` authorization,
and the SwiftAI home page through the production static-fallback wrapper.
