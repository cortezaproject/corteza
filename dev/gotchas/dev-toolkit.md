# Dev toolkit gotchas

Traps in the `dev/agent` scripts, the dev MCP tools, worktrees and git, tests and e2e, and browser checks — mostly ones that report success while checking nothing.

## Scripts and servers

### The dev watcher is devwatch

`make watch` runs `server/cmd/devwatch` (binary `server/build/dev-bin`, no proxy, no port 3001). It rebuilds on `.go` writes only — `touch` is not a write, and a `go:embed`ded file (skills in `server/system/agentic/skills/library/*.md`) serves its old text until some `.go` file is written; rewrite one (`cat f.go > f.go` through a copy). A build takes ~15 s while the old server keeps answering; a failed build keeps it up for good, with compiler output in `server/build/dev.log`. `dev_server_status` with `wait` blocks until the process start beats your newest Go source: judge by `processStartedAt`, never `binaryBuiltAt`, and let the log win a disagreement (`dev_server_logs`, `dev/agent/logs.sh`). Any Go edit in a worktree restarts its server, so a model eval or e2e run against it fails midway with "human server initializing". A locale YAML the server cannot parse stops it at boot (`could not process human-webapp/project.yaml`, in `.run/server.log` for a worktree) and the watcher waits for the next Go write, so after fixing the YAML rewrite a `.go` file the same way, or `worktree.sh down`/`up` your own worktree.

### `stack.sh` resolves which server a checkout talks to

`dev/agent/stack.sh` sets `HUMAN_API`, `HUMAN_BASE`, `HUMAN_AUTH` and `HUMAN_WEBAPP` from the checkout's own files (`server/.env`, `.env.local`/`.env`, `.env.e2e`, the worktree registry, then 1043/5173); `common.sh`, `stack.mjs` and `dev/mcp/tools` read the same files. Never type a dev port or export `HUMAN_API` for a worktree — a hardcoded port makes its checks pass against the primary's database. Run `stack.sh` bare to see where a checkout points. `server/.env` needs `DOMAIN_WEBAPP` (vite's host:port) or MCP tool result links point at the API.

### `.state/` is shared, and so is its secret and token

`dev/agent/.state/` is one directory for every checkout (worktrees symlink the primary's). `bootstrap.sh` against a non-cloned database replaces the shared `dev_agent` secret, and `token.sh` then silently falls back from `mint_oauth` to `mint_cli`; re-run `bootstrap.sh` from the primary and delete `.state/token*`. Parallel `dev-bin` invocations share a sonyflake machine ID and collide on `_pkey` inserts; mint and run them one at a time.

### The cleanup ledger holds namespaces only

`.state/created.jsonl` records namespace creates from `api.sh` and `mcp.py`, nothing else; `seed.sh` writes nothing to it. A workflow, role, user, agent or auth client you create is yours to delete by hand. When `cleanup.sh` finds nothing for the current session it names the sessions that do hold entries; re-run with `--session <id>` if one is yours, never `--all`. A worktree's `.state` is the primary's, so one session's ledger holds both servers' namespaces, and `cleanup.sh` run in either checkout sends every entry to its own server: run it in the primary for what you made there, and check that a namespace made on the other server is gone.

### Acting as another user from the shell

`token.sh` mints only the agent's token. `POST /api/system/auth/impersonate {"userID":"<id>"}` with it returns `response.jwt` for any user under that person's RBAC; end with `POST /api/system/auth/impersonate/end`. `source dev/agent/common.sh; server_cli auth jwt <email> --scope profile --scope api` prints a token on stderr. Set a password with `POST /system/users/{id}/password` (needs a digit and a symbol). Created users are not ledgered.

### Vite and edits under `lib/`

The unify vite server resolves `human-js`/`human-vue` to their TypeScript sources; the `human:watch-lib-sources` plugin in `client/web/unify/vite.config.js` keeps file edits live. What can still freeze is a barrel `index.ts` already transformed: a new export missing from it blanks the app with `does not provide an export named …`. A `/@fs` curl shows the served file; a `.vue` that will not compile answers HTTP 500 there. Restart vite only in your own task's worktree (`worktree.sh down/up <name>`); verify lib behaviour with the package's own suite meanwhile.

### A teeth mutation vite has not picked up passes

Under WSL the primary's vite can keep serving the previous version of a file a script rewrote in place, so an e2e teeth run passes against code without the mutation. Before trusting the run, curl the module (`curl -s localhost:5173/src/<path>.vue | grep <mutated text>`); `touch` the file if it is not there yet. The same holds the other way: a fix put back with `mv <file>.bak <file>` (in a worktree too) can leave the mutation served, so a screenshot after the teeth check shows the bug; `touch` the restored file.

### A `claude -p` user run reads its working directory

A Claude-as-user eval started beside the other test users' tokens noticed `tok_manager` there; a less careful model could have used it, and the run is meant to hold one user's rights. Start every `claude -p` eval from an empty directory, with the `--mcp-config` file and any tokens outside it.

### One API token per server

`.state` is shared by every worktree, and each worktree's server keeps OAuth tokens in its own database, so it rejects a token another one issued. `token.sh` caches a token per server (`TOKEN_FILE` in `common.sh`, named after `HUMAN_API`) and reads it once; a single shared file had sessions deleting each other's token between a check and a read, which surfaced as `cat: .state/token: No such file or directory` in whatever call came next.

## Dev MCP tools

### Tool edits need an MCP reconnect

`dev/mcp/run.sh` rebuilds `build/dev-mcp` only at server start, and each Claude session runs its own child, so only a reconnecting session gets new code; a failed rebuild keeps serving the old binary (`dev/mcp/build/build.log`). Verify a `dev/mcp/tools` change with a Go test in `package tools`. `dev/mcp/uiverify.mjs` runs per call and takes effect at once, though a new field is dropped until `tools/ui.go` ships it.

### Which checkout a tool acts on

The checkout tools (`dev_format_run`, `dev_test_run`, `dev_e2e_run`, `dev_commit_create`, `dev_branch_status`, the intent tools) take `worktree`; omitted, they act on the launch checkout and report success against files you never edited. `dev_ui_verify`, `dev_server_status`, `dev_server_logs` and `dev_fixture_cleanup` always answer for the launch checkout. For the UI of a worktree run `node dev/mcp/uiverify.mjs '{"root":"<worktree abs path>","baseURL":"http://localhost:<vite>","path":…}'` (`root` is required). Its `steps` is a JSON array, where the MCP tool takes a string; a string there is read character by character and fails as `locator('undefined')`.

### Deletions and unformatted docs through the commit tools

`dev_commit_create` stages its `files` with `git add -A -- <path>`, which fails with "pathspec did not match" on a deletion already staged by `git rm`: the path is in neither the index nor the tree. `git reset -- <paths>` first, then name them; the tool stages the deletion itself. `dev_format_run` with no arguments hands every modified file to prettier, markdown included, so a doc that was never prettier-formatted (`.intent/SPEC.md`) comes back re-flowed end to end; restore it from HEAD and re-apply the edit, or pass `skipFormat` on the commit and format the code files by name.

### Committing part of a file

`dev_commit_create` with `files` re-stages each named file whole, so a hunk staged alone with `git apply --cached` (a regenerated `docs/llms-full.txt` holding a peer's sections beside yours) goes in with all of its hunks. Stage the files and the partial patch yourself and call the tool without `files`: it commits what is staged. Check `git show --stat HEAD` afterwards.

### `dev_ui_verify` is for one-shot checks

Its `steps` grammar is `wait`, `click` and `fill` only and it returns no DOM state. For anything longer drive playwright directly, resolving `@playwright/test` through `client/web/unify/package.json` and reusing `dev/mcp/.state/ui-session-<origin>-<email>.json` as `storageState`. A page opened with that session renders, bounces through `/auth/callback` and renders again: wait for `networkidle` and await the selector again before acting.

A drag driven with `page.mouse` needs both rows inside the viewport: Chromium delivers no pointer event at a coordinate past the viewport's edge, so a `boundingBox()` below the fold gives a `mouse.down` that grabs nothing and a drop that saves nothing, with no error. Open the page with a viewport tall enough for the whole tree, or scroll the row into view before reading its box.

The chatbot editor never reaches `networkidle` — its live widget preview keeps the network busy — so `dev_ui_verify` and `uiverify.mjs` time out on `/chatbot/<id>/edit` after 30 s without a screenshot. Drive it with playwright directly: `waitUntil: 'load'`, then wait for `[data-editor-sections-rail]`.

## Worktrees and git

### Every session's cwd is the primary

Sessions start in the primary and reach worktrees by path, so `cwd` (and
`ListAgents`) cannot tell which worktree a session drives. The join is the
registry's `session` or the last `board.sh set`, against `sessionId` in
`~/.claude/sessions/<pid>.json` — Claude Code's internal file, so `board.py`
is the one place that reads it.

### The shared primary moves under you

A peer that names a file in its commit takes your uncommitted edits in it; a peer's `--amend` or `reset` can swallow your commit; the index is shared, so a bare `git commit` or `git revert --no-edit` commits whatever a peer staged. On the primary: commit with `git commit -- <paths>` (or `dev_commit_create` with `files`), re-check `git diff --quiet -- "$f"` just before, guard a rewrite with `[ "$(git rev-parse HEAD)" = "$EXPECT" ]`, and read `git reflog` if a commit goes missing. Report a swept change rather than rewriting the peer's commit. A peer can edit the primary without a board entry, so `git diff` there holds its files too: to set your change aside for a spec, copy your files by name, never `git apply -R` the whole diff. A worktree avoids the whole class.

### Main rewritten under a kept worktree

A session that rebases `main` on the primary gives every landed commit a new hash, so a worktree kept with `land --keep` still carries the old copies and the next `land` refuses ("does not rebase cleanly"). Confirm each old commit is on main by patch (`git diff c^ c | git patch-id --stable` on both sides), then move only your new commits: `git rebase --onto main <last landed old hash> <branch>`, and re-run what main's new commits could touch before landing.

### `land` does not install what it brings

A worktree that adds a package lands its `package.json` and lockfile, but the primary's `node_modules` stays as it was, and its vite answers the importing module with a 500 (`Failed to resolve import`). Run `pnpm install --frozen-lockfile` in the primary after landing new dependencies; it restarts nothing.

### `land` deletes the demo with the worktree

`land` without `--keep` removes the checkout and drops its database, so the screenshots `uiverify.mjs` wrote under the worktree's `dev/mcp/.state/shots/` and the records the demo showed go with it. Copy the shots to the scratchpad first, or `land --keep` until the human has seen the demo.

### A worktree has the database but not the attachment files

`worktree.sh new` clones the database, not `server/var/store`, so most uploaded avatars and attachments are missing there and answer 404. One written in the last minute is still retried for 3 s (0.5 + 1 + 1.5 s, `objstore.OpenWritten`), so a missing fresh upload is slow, not broken. Copy the primary's `server/var/store` into the worktree when a task needs the pictures.

### Recovering a half-finished `land` or `rm`

An interrupted `land` or `rm` can leave the database, slot file, registry JSON or branch behind. Run both with the primary's `dev/agent/worktree.sh`; never `gc --reap`, which drops any database it thinks unclaimed, a peer's mid-`new` one included. By hand: drop exactly that worktree's DB with the primary DSN's user, remove `.state/worktrees/<name>.json` and `.slot-N`, then `git worktree prune` and `git branch -d <name>`.

### Committed JSON and YAML are prettier-formatted

`pnpm add` rewrites `pnpm-lock.yaml` compact, a 7,000-line diff; run prettier on it and the diff is the packages alone. A fixture's `ui.json` is `json.dumps(…, indent=2)` (ASCII escapes, `\u2014`) then prettier; `JSON.stringify` or prettier alone rewrites every line. Check `git diff | grep '^-'` before committing either.

### Shell scripts must run on macOS

macOS has bash 3.2, where `"${arr[@]}"` on an empty array is an unbound-variable error under `set -u` (write `${arr[@]+"${arr[@]}"}`), and no `setsid` or `ss`, which fail quietly behind `2>/dev/null`. Use `port_busy`, `port_holder` and `new_session` from `common.sh`; rewrite files with `sed … >f.tmp && mv f.tmp f` (BSD `sed -i -E` takes `-E` as a suffix); list processes with `ps -axo args=`. `docker run --rm -v "$PWD":/w -w /w bash:3.2 bash <script>` checks a script.

### A cherry-pick in a pinned-date fixture can be a no-op

A test repo whose commits pin `GIT_AUTHOR_DATE` and `GIT_COMMITTER_DATE` gives a cherry-pick onto the commit it was branched from the very same SHA, so "landed by patch" and "already an ancestor" look alike and a check meant to tell them apart passes either way. Move the target branch with another commit first (`board.test.mjs`, idle worktrees).

### `git apply --3way` stages what it applies

A patch applied with `--3way` lands in the index, so a following `git commit -m ...` without pathspecs commits every file the earlier patches staged under the one subject. Commit each concern with its paths (`git commit -m ... -- <files>`) or `dev_commit_create` with `files`, and check `git show --stat HEAD` before landing.

## Tests and e2e

### Runners per package

`client/web/unify` and `lib/vue` run vitest; `lib/js` runs mocha with `bail: true` (`npx vitest run` there fails every suite with `describe is not defined`), so later tests after a failure are absent, not passing. `lib/vue` collects `src/**/*.test.ts` only — a `*.test.js` is silently skipped — and its setup does not stub `matchMedia`, which PrimeVue overlays need on mount. `node --test` hangs silently on any open socket, timer or stream.

### Vitest's exit code is the verdict

An unhandled rejection after the assertions makes vitest exit 1 with every test passed, and the json reporter does not mention it. Judge a teeth check by the exit code (`npx vitest run <file> >/dev/null 2>&1; echo $?`); `dev_test_run` does.

### Vitest's worker count is set by RAM

Each jsdom worker holds ~250–300 MB, and vitest's own default (one per CPU thread but one) took ~4 GB at peak on a 16-thread machine, enough to freeze a WSL that has the default half of the host's RAM. Both `vitest.config`s cap it at one worker per 2 GB of total RAM; `VITEST_MAX_WORKERS=<n>` or `--maxWorkers=<n>` overrides the cap.

### Mounting in unit tests

The compose view suites mount `shallow: true` without PrimeVue, so `Button`, `Message` and `Form` render as lowercase tags with props as attributes (`findAll('button')` + `attributes('label')`); only mocked `human-vue` components get `-stub` tags, and the mock needs `CViewContainer: { template: '<div><slot /></div>' }` or the view renders nothing. A PrimeVue component registered in `global.components` without `plugins: [PrimeVue]` throws reading `config`. A stub declaring props as an array receives `''`, never `true`, for a bare attribute — declare `{ type: Boolean }`.

### Running the unify e2e suite

Playwright runs against the live stack and needs `client/web/unify/.env.e2e` (`make setup-agent`, or `worktree.sh new`). `auth.setup.ts` timing out on `waitForURL` means the auth rate limit (60/min per IP), a restarting server ("@Human server initializing"), or a worktree just brought `up` — wait for `/healthcheck` and re-run once. A `beforeAll` timeout often means a missing fixture: `dev/agent/ids.sh <slug>`, `seed.sh <slug>`. Use `dev_e2e_run`. Playwright empties `e2e/.results` on every run.

Time in the suite is app boots: every `page.goto`, `reload` or fresh context loads ~2,000 modules through vite (~3.5 s signed in), and vite serves them one boot at a time, so more workers barely help (4 at once take 12 s, 8 take 24 s). Specs import `test` from `e2e/fixtures.ts`: `api` is the administrator's app booted once per worker, `signIn(context, …)` signs a member in on the auth form without loading the webapp. A page opened after `signIn` still bounces through `/auth/callback`; wait for `appReady` before asserting. Two playwright runs at once share `e2e/.auth/state.json`, and contexts on one login session that sign in at the same moment break each other with "Internal error: invalid_request" (backlog b22b548d1) — run one suite at a time against a stack.

### A download does not outlive its test

Playwright deletes a download's file when the context that produced it closes, which is at the end of the test. A later test in the same serial block that reads `download.path()` fails with `ENOENT`. Read the bytes in the test that downloads (`readFileSync(await download.path())`) and keep the buffer (`e2e/sections/project/packages.spec.ts`).

### Ways an e2e spec goes green without testing

`getByRole('textbox').first()` is the sidebar search, not the form. `locator.count()` does not auto-wait and `page.goto()` resolves while the SPA boots, so a `test.skip` on a count of 0 skips green. `getByRole(…, { name })` is a case-insensitive substring, so it matches a raw i18n key. `aria-disabled="true"` makes `click()` wait out its timeout. Wait on `getByTestId('app-topbar')`, address controls by id, assert labels exactly, and mutate what a new spec catches to see it fail.

### A second user in an e2e spec

`browser.newContext({ baseURL })` comes back signed in as the e2e user, so `waitForURL(/\/auth\//)` matches the webapp's own `/auth/callback` and the login form never appears. Pass `storageState: { cookies: [], origins: [] }` and wait for `input[name="email"]`. A user created moments earlier lands on `/` behind the splash screen; `goto` a section URL before looking for the topbar. `comment-mentions.spec.ts` does both.

### A deep link's first load can end on the home page

A context's first `page.goto(deepLink)` detours through `/auth/callback` and sometimes lands on `/` instead of the link, the default `page` fixture included; anything the home page also has (the assistant's ProseMirror composer, the topbar) still matches. Wait for something only the target screen has, and go again until it is there (`open()` in `e2e/sections/compose/comment-typing.spec.ts`).

### A due reminder's toast covers the topbar

The dev database is shared data, and a reminder of the e2e user's that has fallen due drops a toast over the middle of the topbar and stays there. A click on a topbar tool, or a hover near the top of the page, then times out with "`[data-toast="reminder"]` … intercepts pointer events", after a few tries blamed on `boot-splash`, which reads like a boot that never finished. Call `closeToastsInTheWay(page)` from `e2e/fixtures.ts` before the click; it closes the toast only in that page. `dev_ui_verify` meets the same toast and has no handler: click its `[data-toast-close]` as a step.

## Browser checks

### `drive.mjs` checks

Import the worktree's own `dev/agent/drive.mjs` by absolute path from a suite in the scratchpad (`.state` is the primary's, so `../drive.mjs` loads the wrong copy). Playwright's own methods (`locator`, `getByRole`, `waitForTimeout`) are on `page.raw`. A `hasText` regex sees concatenated `textContent`; filter with `{ has: p.getByText(title, { exact: true }) }`. Never hard-code a user, provider or other row the suite did not make: the database a check runs on is a clone of whatever the primary holds. `suiteUser(n)` in `checks/console/_shared.mjs` makes a uniquely named person per run (a unique email, since users have no hard delete and a soft-deleted email stays taken) and deletes it after. Check `page.path()` after `page.open`: an unknown path settles on `/` with a healthy page. Stub failures through `page.stub`, since the runner retries what looks like a dev-server restart (`Network Error`, HTTP 5xx); API errors travel as HTTP 200 with `{"error":…}`. A same-origin `fetch('/api/…')` hits the SPA fallback and returns `index.html` with 200. The splash (`CLoaderLogo` in `App.vue`) stays over a page already rendered until the shell's preloads settle, several seconds on a database with many users, so an element found in the DOM is no sign a screenshot will show it; wait for the splash to go. The app marks its test hooks `data-test-id`, which Playwright's `getByTestId` (`data-testid`) does not read.

### Console suite state is per session

`checks/console/_state.mjs` `checkDir()` is the session's own folder for a suite's state file, screenshots and `run.mjs` logs (`.state/sessions/<session>/<checkout>/console-checks`). A fixed path under the shared `.state` let a peer's run overwrite the logs being compared and read another session's throwaway project. `api()` in `_shared.mjs` puts the body `api.sh` refused in its error — an automation write is refused on a severity-error item in `response.issues`, not on its status.

### The webapp's theme comes from the user, not the browser

`html.dark` is set at boot from the signed-in user's `theme` in the token response; `prefers-color-scheme` changes nothing. Use `--theme` (verify-ui, drive) or `theme` (`dev_ui_verify`); never change the shared agent user's stored theme.

### Selectors that match nothing without an error

A PrimeVue `<Button icon>` renders a `<span class="p-button-icon …">`, so `button:has(i.pi-cog)` matches nothing — use `button:has(.pi-cog)`. `.p-select.p-disabled` also matches selects on hidden tabs. An SVG `<pattern>` is never visible; wait with `{ state: 'attached' }`. `offsetParent` is null for fixed panels; test visibility with `getClientRects().length > 0`.

### The unify sidebar in headless checks

The sidebar is a PrimeVue `Drawer` (`data-testid="app-sidebar"`) whose open state is per section in `localStorage` `ui.sidebar.expanded`, so a fresh context can show zero rows (`page.expandSidebar(section)`); open, its search box is the first textbox in the DOM. Scrolling a long `CResourceList` to a row's menu item closes the popup; narrow the list with its search box first.

### `dev_ui_verify` and `drive.mjs` lay a screen out ~300px apart

`dev_ui_verify` renders with the agent user's stored projects sidebar open; a `drive.mjs` context starts with it closed. The same window width gives a project screen about 300px more room under `drive.mjs`, so a narrow-width fault seen in one needs a smaller width to show in the other.

### Probes that stop testing

A loop exercising one control against one resource hits domain rules after the first pass (a workflow trigger holds one outbound edge), and reads as a broken control; give each attempt fresh state and run the probe on unmodified code first. `verify-ui.mjs` reports a lone iframe-backed block as empty; read its screenshot. `--mask` hides paint, not size, so pass the same masks to `--baseline` and `--compare`. `performance.getEntriesByType('resource')` holds 250 entries and a cold vite page fills it; raise the buffer before asking whether a request was made.

### `make docs-reference` runs its tests with `-trimpath`

`server/Makefile.inc` exports `GOFLAGS=-trimpath`, so under `make` a test that finds the repository from its own source path gets the module path instead. `TestDocsCatalog` then fails opening `github.com/crusttech/human/locale/…`, and the schemas test writes its JSON into a new `server/tests/schemas/github.com/` directory rather than `docs/public/schemas/`.

**How to apply:** run the three tests directly, `HUMAN_UPDATE_DOCS=1 go test ./tests/mcp/ -run TestToolReferenceIsCurrent` (and `./tests/automation/ -run TestDocsCatalog`, `./tests/schemas/`) from `server/`, and delete a stray `tests/schemas/github.com/` if a `make` run left one.

### An MCP tool description also lives in `docs/llms-full.txt`

`make docs-reference` regenerates `docs/reference/mcp-tools.gen.md` and `tests/mcp` goes green, but the docs build copies the same text into `docs/llms-full.txt`, which only `make docs-llms` rebuilds (a vitepress build, about a minute). The check that fails is `node dev/agent/docs-llms.test.mjs`, which no Go suite runs. An expression function added to `pkg/expr/expr_functions.yaml` moves it the same way, after `make codegen-legacy`.

**How to apply:** after changing a tool description or an expression function, run `make docs-llms` and the llms test, and commit `docs/llms-full.txt` with the change it reflects.

### A second person's token comes from `server_cli`

`server_cli auth jwt <email> --scope profile --scope api` mints a token for any user, which is how a second person grants a publish approval from the toolkit.

### `worktree.sh land` rebases onto code you never checked

`land` rebases onto whatever main holds at that moment, and peers land in between. A change that removes or renames an export passes every check in its worktree and still breaks a file a peer landed minutes earlier (a removed `CARD_WIDTH` took Setup › Connections down with "does not provide an export named"). Vite reports it only in the browser.

**How to apply:** after `land`, grep main for the removed name and load the pages that import the module; or remove the export in a later commit, once nothing on main uses it.

### `pagebuild.py` drops a block's `meta`

`build_blocks` copies only kind, title, xywh, style and options, so `meta` in a spec (`collapsible`, `customID`, `visibility`, `hidden`) never reaches the page.

**How to apply:** set meta through the page builder (a `drive.mjs` check ticking the General tab works), or `api.sh` the page after building it.

A rebase rewrites `vite.config.js` once per replayed commit, and vite restarts on the first write: it can come back with an intermediate version and not restart again for the final one. A plugin added on the branch (a dev rewrite, a middleware) is then silently missing — `/p/<key>` answered with the SPA's `index.html` after a rebase. After any rebase or checkout that touched `vite.config.js`, `touch` it once and re-check before believing an e2e result.

Headless Chromium (`drive.mjs`, `verify-ui.mjs`) has no PDF viewer: an `<iframe>` pointed at a PDF blob screenshots as an empty white box even when the PDF is fine. Assert the bytes instead — `fetch(iframe.src)` in `page.evaluate` and check the text starts with `%PDF-`.

Every `drive.mjs` check runs in its own browser context, so `localStorage` written in one check is gone in the next. Test anything remembered in the browser (a per-template setting, a dismissed hint) by reloading inside one check: `page.open()` another route, then back.

`dev_ui_verify` is the opposite: its browser profile outlives the call, so `localStorage` a run writes (a record list's saved filter or record state) is still there on the next call. That makes a reload check two calls — one that sets, one with no steps that looks — and it means a stale run can colour a later screenshot; undo what a run stored before calling the next one a pass.

`api.sh` shortens long arrays in its output to 20 items and a `"… N more (--all)"` string; a script iterating `set` then meets a string. Pass `--all` when the whole list matters.

### human-dev tools take a list as one string, not a JSON array

A JSON array passed to a list parameter arrives as its own text. `dev_intent_governing` then looks up one path named `["a.vue"]` and answers "no intent doc governs this path" for a file a doc does govern; `dev_e2e_run` fails with an invalid regular expression.

**How to apply:** pass a single path as a plain string and several as one space-separated string (`specs: "e2e/a.spec.ts e2e/b.spec.ts"`). An answer that echoes the brackets back means it read nothing.

### `drive.mjs` hands a check a wrapper, not the Playwright page

The `page` a check gets has `open`, `click`, `fill`, `back`, `text` and the like, but no `locator`, `keyboard`, `waitForTimeout` or `screenshot`; calling one throws `is not a function` and fails the check. `page.raw` is the Playwright page.

### `drive.mjs --only` skips the suite's setup step

`--only NAME` runs the checks whose name contains NAME, so the step that makes the throwaway project does not run, and the check fails on "The project ID is missing" instead of on what it asserts. A teeth check run that way proves nothing; break the assertion and run the whole suite. The runner (`checks/console/run.mjs`) writes each suite's log to `.state/sessions/<session>/<checkout>/console-checks/logs/`, not under the checkout's own `.state`.

### `run.mjs console-shell` takes over 20 minutes when it fails

`console-shell` runs about 12 minutes, and the runner runs a failing suite a second time, so a failing run takes about 25 minutes. Run it in the background, never under a `timeout`: when the timeout kills the runner, the suites queued after it never start. Compare a run against a baseline by its `PASS`/`FAIL` lines, since a suite can already fail on main.

## A worktree server does not rebuild for an embedded file

The worktree server rebuilds on a `.go` write only. An edit to a file the binary embeds — a skill in `server/system/agentic/skills/library/`, `systemagents/assistant.md`, `runtime/human.md` — is not picked up, and `touch` on a `.go` file does not trigger the rebuild either. `worktree.sh down <name>` then `up <name>` does; a shipped agent's stored prompt is rewritten on that boot. Read the change back (`mcp.py call system_skill_lookup '{"skill":"<name>"}'`, or the agent's prompt) before testing against it: a restart run with its output silenced once left the old process serving.

## External sign-in can be tested against a mock OIDC provider

No docker here, so `github.com/oauth2-proxy/mockoidc` in a throwaway Go module stands in: it serves discovery at `http://127.0.0.1:<port>/oidc` and approves every authorize without a login screen. Register it in settings as `auth.external.enabled` plus `auth.external.providers.openid-connect.<name>.{enabled,key,secret,issuer,scope}`; the login page then links `/auth/external/openid-connect.<name>`. Three traps: its userinfo carries no `sub`, which the OIDC client refuses, so wrap `/userinfo` in a middleware that adds one matching the queued user's `Subject`; each authorize pops one queued user and falls back to `jane.doe` (`sub` 1234567890) when the queue is empty, so push the user many times; and every user shares the username `jane.doe`, so the second sign-in fails with "username not unique" unless `PreferredUsername` differs. The signed-in user's token is the `Bearer` header on the webapp's API calls; the first `authorization` header seen is the client's Basic auth for the token exchange.

## `pnpm add` rewrites the whole lockfile

`pnpm-lock.yaml` is committed prettier-formatted, and pnpm writes its own layout, so `pnpm add` turns a three-line change into thousands. Add the dependency to `package.json` by hand (pnpm also re-sorts its keys), run `pnpm install`, then `npx prettier --write pnpm-lock.yaml`.

## `make codegen` leaves three generated sets behind

`server/docs/*.yaml` come from `server/build/codegen`, a binary built once and not rebuilt when `server/pkg/codegen` changes: `make -C server clean.codegen-legacy codegen-legacy` rebuilds it. `docs/reference/mcp-tools.gen.md` and the other test-held references are `make -C server docs-reference`; `docs/llms*.txt` are `make docs-llms`, which fails on a frontmatter value starting with `@` until it is quoted. The MCP app bundles (`server/compose/agentic/mcpui/*.gen.html`) are `make mcp-apps`, and a rebuild carries every lib change since the last one, so it is its own commit.

## List arguments to the dev MCP tools go as one space-separated string

`dev_commit_create` `files`, `dev_intent_governing` `files` and `dev_e2e_run` `specs` take one string. A JSON array reaches them stringified: the commit fails with `pathspec '["…"' did not match`, and the intent tool reports "no intent doc governs" for mangled paths, which looks like a real answer, and an e2e run either fails on `Invalid regular expression` with nothing run or ignores the filter and runs the whole suite (205 tests, 22 minutes). `dev_commit_create` takes `a.go b.go`; for the intent tool, read the paths it echoes back before trusting a "none".

## Claude Code settings `env` reaches the running session's shell

An `env` edit in `.claude/settings.json` is applied live: the session's Bash children, and any `claude -p` they start, inherit the new values at once. A check that removes a setting to prove it bites must also `env -u` the vars, or the "off" run inherits them and passes for the wrong reason. The subagent caps there are checked headless: two parallel Agent calls with `--output-format stream-json --verbose`, then grep for `Concurrent subagent limit reached`; at spawn depth 1 a subagent has no Agent tool at all rather than a refusal.

## A worktree brought up to a main that changed the lockfile needs `pnpm install` and a restart

Resetting or fast-forwarding a worktree onto a main whose `pnpm-lock.yaml` gained a package leaves `node_modules` behind: vite fails on `Failed to resolve import "<package>"` for every page that pulls it in, and the e2e `auth.setup` times out on the blank webapp, which reads like a server problem. Run `pnpm install --frozen-lockfile` in the worktree, then `worktree.sh down <name>` and `up <name>`; a running vite does not pick up the new package.

## `dev_ui_verify` only drives the primary's webapp

It prefixes the primary's URL (`http://localhost:5173`) to `path`, so a worktree's page can't be reached through it, and a full URL comes out as `5173http://…`. In a worktree, run `node dev/agent/verify-ui.mjs --out <dir> '<path>'` from the worktree checkout, which targets that checkout's own webapp. `board.sh set` and `done` act on the worktree a session owns before its primary row, so run board commands from the checkout they are about, or pass `--wt primary`.

## Acting as another user over MCP

`mcp.py` always speaks as `agent@local.dev`. To call as a member or end-user, mint that user's token with `server_cli auth jwt <email> --scope profile --scope api` (from `common.sh`) and hand it to `mcp.py` in place of `token.sh`'s; the token carries the user's roles at minting time.

## `dev_commit_create` with named files drops a `git mv`'s old path

A file moved with `git mv` is staged as a rename, but `dev_commit_create` stages and commits only the paths it is given: name the new path alone and the commit adds the copy while the old path stays staged as `D` and in HEAD, so the commit holds the file twice. Naming the old path fails with `pathspec … did not match any files`, since it is gone from disk. Check `git status --short` after the commit; a leftover `D` goes in with `git commit --amend --no-edit` while the commit is local.

## `dev_test_run` calls run side by side fail on load, not on the code

Four `dev_test_run` calls sent at once (lib/js, two unify folders, a Go package) came back with a mocha `Timeout of 5000ms exceeded` in an unrelated corredor test, which stopped the bailing lib/js run, and two vitest runs "passed but exited 1". Each run on its own was clean: 1088 compose tests exit 0, and lib/js page-block 533 passing via `npx mocha 'src/compose/types/page-block/**/*.test.ts'`. A `lib/js <folder>` target also runs far more than the folder (120 packages). Run suites one at a time, and re-run any such failure alone before reading anything into it.

## Teeth-check `.bak` copies named by basename collide

Two files with one basename (`calendar/page-block.ts` and `geometry/page-block.ts`) copied to `$SCRATCH/$(basename f).bak` share one backup: the second copy overwrites the first, and the restore writes the geometry class into the calendar file, which then fails tests that have nothing to do with the mutation. Name a backup after its path (`${f//\//_}.bak`), or check `git diff --stat` after a restore before reading the re-run.

## `dev_format_run` with no arguments formats a peer's files in the primary

"What you changed" is every modified file in the checkout, not this session's: in the shared primary it ran prettier over another live session's in-flight desk files. Check `git status` / `board.sh` first and pass `files` by name whenever a peer is busy in the same checkout.

## Playwright hides scrollbars, so layout checks miss what they take up

Chromium under Playwright (`uiverify.mjs`, e2e, any `chromium.launch()`) runs with `--hide-scrollbars`: a scroller's `offsetWidth - clientWidth` is 0, and a column inside a scrolling area measures as wide as one outside it. A browser with classic scrollbars takes 15–17 px off the inner one, so edges that line up in every check sit a scrollbar apart on screen. To measure with them, launch with `chromium.launch({ ignoreDefaultArgs: ['--hide-scrollbars'] })`.

## `uiverify.mjs` steps only wait, fill or click

A step's `action` is `wait`, `fill` or a click, and any other name is a click: a `waitFor` or `press` step clicks its selector, so a step meant to wait on a toggle opens it before the screenshot. Each step also waits for `networkidle` (up to 15 s), which a live stream holds open. The browser context has no clipboard permission, so `navigator.clipboard.writeText` rejects and a "Copied" confirmation never shows; check copy in a unit test, or run a copy of the script with `permissions: ['clipboard-read', 'clipboard-write']` on `newContext`.

## `dev_e2e_run` saves no `shot()` screenshots

A spec's `shot(page, name)` writes only when `SHOT_DIR` is set, and `dev_e2e_run` does not set it. For a demo screenshot of what a spec drives, run that test directly from the checkout's `client/web/unify`: `SHOT_DIR=<dir> npx playwright test e2e/<spec> -g "<test>"`. `.env.e2e` holds `E2E_BASE_URL`, so in a worktree the run reaches the worktree's own webapp.

### A `.go` write restarts a worktree's server mid-e2e

The worktree server rebuilds and restarts on any `.go` write (about 15 s), whatever the edit is for, including a teeth check's temporary mutation. An e2e run in flight against that worktree then sees requests fail or an auth bounce. Do Go teeth checks before or after an e2e run, never during one, and re-run a spec that failed in that window before believing it.

### `board.sh done` acts on the session's task, not the checkout it runs in

A session that declared a task on the primary and then again in a worktree has one board task. `board.sh done` run from the primary to clear the primary's line takes the worktree's task off the board too. Run `set` from the worktree once the work moves there and leave `done` until the task is finished.

### Toasts are `[role="alert"]`, not `.p-toast-message`

The webapp draws toasts with `CToastStack` (`lib/vue`), one `role="alert"` element each; PrimeVue's `.p-toast-message` never appears. A check that counts `.p-toast-message` sees zero every time: a "no toast" assertion passes whatever happens, and a "toast shown" one always fails. Find a toast by `[role="alert"]` and its text.

### A browser locale for a check is `--locale`, not a CDP override

`drive.mjs --locale ar` (or `drive(name, body, { locale: 'ar' })`) sets Playwright's context locale, which moves both `navigator.language` and the `Intl` default. CDP `Emulation.setLocaleOverride` sent from inside a check moves only `Intl` (a run showed `Intl` `ar` with `navigator.language` `en-US`), so code reading either source gets a mixed browser.

### `dev_server_status` can say "not answering" while the primary's server serves

On the primary, `dev_server_status` reported `up: false` for minutes after a rebuild (even with `wait`) while `dev/agent/smoke.sh` and `api.sh` calls against `localhost:1043` succeeded. With no process found it has only `binaryBuiltAt` to hold against `newestSourceAt`, the fallback and not the rule: a process it does find is judged by `processStartedAt`. When it says down, run `smoke.sh` before concluding the server is down.

### A rebased worktree keeps the dependencies of its first `up`

`worktree.sh up` runs `pnpm install` only when the worktree has no `node_modules`. After a rebase onto a main that changed dependencies, vitest fails to import whole files (`Missing "./themes/forma" specifier in "@fullcalendar/vue3"`, 158 files) and vite answers `504` for optimized deps. Run `pnpm install` in the worktree, then `worktree.sh down`/`up` so vite rebuilds its dep cache.

### `api.sh` cuts lists at 20, so a count off its output reads 21

`api.sh` prints every list longer than 20 items as the first 20 plus a "… N more (--all)" marker, so a script that counts `response.set` gets 21 whatever the page size was. A 50-message page looks like a paging bug. Count with `api.sh --json`, which never truncates, or pass `--all`.

### `uiverify.mjs` run by hand takes `steps` as an array

`dev/agent/README.md` says to run `dev/mcp/uiverify.mjs` directly against a worktree. Called that way, `steps` is a JSON array, not the JSON string the `dev_ui_verify` tool takes; a string fails its first click with "a click step needs a selector". Run it from the worktree's `client/web/unify`, since playwright resolves from there.

### A cloned worktree database can hold `agent-ro` with no password at all

When the primary's password policy refuses `.state/ro-password`, `bootstrap.sh` still prints `read-only login ready`, and the worktree's clone has no `password` row in `credentials` for `agent-ro`; `POST /system/users/{id}/password` is refused as `passwordNotSecure`. Insert a bcrypt hash of `.state/ro-password` (`golang.org/x/crypto/bcrypt` via `go run` from `server/`) as a `kind = 'password'` row for that user, in that worktree's database only.

### `board.sh done` takes off the session's entry, wherever it was set

The board keys an entry by session, not by checkout: `board.sh set` from a new worktree moves the session's task there, and a `board.sh done` run afterwards from the primary removes the worktree's entry. Declare once, from the checkout the work lives in, and run `done` only when nothing is open.

### A project made through `mcp.py` is not in the cleanup ledger

`mcp.py` records only `compose_namespace_create`; `system_project_create` makes a namespace too, but `cleanup.sh` reports 0 for it. Delete a scratch project by hand (`api.sh DELETE /system/projects/{id}`), with the users and auth clients it made.

### `uiverify.mjs` draws colour emoji as empty boxes, and knows only wait, fill and click

The headless browser has no colour emoji font, so a screenshot shows emoji as tofu. Point it at one for that run only: a `fonts.conf` in the scratchpad that includes `/etc/fonts/fonts.conf` and adds a `<dir>` holding a copy of `/mnt/c/Windows/Fonts/seguiemj.ttf`, then `FONTCONFIG_FILE=<that file> node dev/mcp/uiverify.mjs …`. A step's `action` is `wait`, `fill` or a click; any other name, `type` or `press` included, runs as a click on its selector.

### `dev_commit_create` fails on a deletion already staged

The tool runs `git add -A -- <files>`, which refuses a path `git rm` already removed from the index (`pathspec … did not match any files`). Unstage the deletions first (`git diff --cached --name-only --diff-filter=D | xargs git reset -q HEAD --`) and name them in `files`; the tool stages them again.

## `pnpm update` is not a targeted security bump

`pnpm update -r <packages>` rewrites the `^` specifiers in every `package.json` to the newest version, pulls unrelated tooling along and leaves transitive packages where they were. A security bump is a `pnpm.overrides` entry in the root `package.json` (`"pkg@<patched": "^patched"`), `pnpm install`, then prettier on the lockfile. An auto-installed peer (`@modelcontextprotocol/client` under `ext-apps`) ignores the override and stays at its locked version.

## `go mod vendor` sweeps in vendor drift

`server/vendor` and `extra/server-discovery/vendor` hold packages nothing imports any more and a stale copy of the server packages, so `go mod vendor` after a one-module bump deletes and rewrites hundreds of unrelated files. For a single bump, keep the module's own directory and its block in `vendor/modules.txt` and restore the rest; `go build -mod=vendor ./...` confirms it.

## vue 3.5.42 and later break the toast stack's fan-out

With vue at 3.5.42 or later the hovered toast deck stays stacked (`toast-stack.spec.ts`, "fan out on hover"); it passes on 3.5.26. Unit suites do not catch it.
