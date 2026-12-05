# e2e/chromedp

SwiftAI's supported browser end-to-end suite. It is pure Go and does not
require Node or an npm install.

## How it works

- [chromedp](https://github.com/chromedp/chromedp) drives a headless Chrome
  over CDP. It does not download a browser — it uses Chrome on PATH,
  `CHROME_BIN`, or an already-present cached Chromium headless shell
  (Windows, WSL, and Linux paths are probed).
- `TestMain` builds `../browser` to `tmp/e2e-browser-bin`, starts it with
  `-reset` (fresh SQLite DB), waits for `http://127.0.0.1:34757`, then kills
  it after the run.
- One shared headless browser serves the whole run; each test gets a fresh
  tab via `newTab(t)` with a 30s deadline.
- Seeded credentials: `e2e-admin@blueprint.local` (admin) and
  `e2e-user@blueprint.local` (regular user), both `password123`.
- The sandbox server uses the production static-fallback wrapper, and the
  home-page assertion verifies the embedded SwiftAI product page.

## Run

```bash
go test -v ./e2e/chromedp     # or: task e2e:chromedp
```

## Gotchas learned

- Build the sandbox to a binary and run that — killing `go run` only kills
  the wrapper and leaves the child server holding the DB.
- The dracory/auth login button is `button.ButtonLogin` (JS onclick, not a
  submit input).
- The login page waits ~2s on success before redirecting — poll the URL
  (`waitForPath`) instead of asserting immediately.
- An admin-seeded user lands on `/admin`, not `/user`.
