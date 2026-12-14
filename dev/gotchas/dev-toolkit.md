# Dev toolkit gotchas

Traps in the `dev/agent` scripts, the dev MCP tools, worktrees and git, tests and e2e, and browser checks — mostly ones that report success while checking nothing.

## Scripts and servers

### The dev watcher is devwatch

`make watch` runs `server/cmd/devwatch` (binary `server/build/dev-bin`, no proxy, no port 3001). It rebuilds on `.go` writes only — `touch` is not a write; rewrite one in place (`cat f.go > f.go` through a copy). A build takes ~15 s while the old server keeps answering; a failed build keeps it up for good, with compiler output in `server/build/dev.log`. `dev_server_status` with `wait` blocks until the process start beats your newest Go source: judge by `processStartedAt`, never `binaryBuiltAt`, and let the log win a disagreement (`dev_server_logs`, `dev/agent/logs.sh`). A locale YAML the server cannot parse (a value holding `: ` left unquoted) stops it at boot (`could not process human-webapp/project.yaml`, in `.run/server.log` for a worktree; `go test ./pkg/locale/` catches it first) and the watcher waits for the next Go write, so after fixing the YAML rewrite a `.go` file the same way, or `worktree.sh down`/`up` your own worktree.

### `stack.sh` resolves which server a checkout talks to

`dev/agent/stack.sh` sets `HUMAN_API`, `HUMAN_BASE`, `HUMAN_AUTH` and `HUMAN_WEBAPP` from the checkout's own files (`server/.env`, `.env.local`/`.env`, `.env.e2e`, the worktree registry, then 1043/5173); `common.sh`, `stack.mjs` and `dev/mcp/tools` read the same files. Never type a dev port or export `HUMAN_API` for a worktree — a hardcoded port makes its checks pass against the primary's database. Run `stack.sh` bare to see where a checkout points. `server/.env` needs `DOMAIN_WEBAPP` (vite's host:port) or MCP tool result links point at the API.

### `.state/` is shared, and so is its secret and token

`dev/agent/.state/` is one directory for every checkout (worktrees symlink the primary's). `bootstrap.sh` against a non-cloned database replaces the shared `dev_agent` secret, and `token.sh` then silently falls back from `mint_oauth` to `mint_cli`; re-run `bootstrap.sh` from the primary and delete `.state/token*`. Parallel `dev-bin` invocations share a sonyflake machine ID and collide on `_pkey` inserts; mint and run them one at a time.

### The cleanup ledger holds namespaces only

`.state/created.jsonl` records namespace creates from `api.sh` and `mcp.py`, nothing else; `seed.sh` writes nothing to it. A workflow, role, user, agent or auth client you create is yours to delete by hand. When `cleanup.sh` finds nothing for the current session it names the sessions that do hold entries; re-run with `--session <id>` if one is yours, never `--all`. A worktree's `.state` is the primary's, so one session's ledger holds both servers' namespaces, and `cleanup.sh` run in either checkout sends every entry to its own server: run it in the primary for what you made there, and check that a namespace made on the other server is gone.

### Acting as another user

`token.sh` mints only the agent's token. `POST /api/system/auth/impersonate {"userID":"<id>"}` with it returns `response.jwt` for any user under that person's RBAC; end with `POST /api/system/auth/impersonate/end`. `source dev/agent/common.sh; server_cli auth jwt <email> --scope profile --scope api` mints a token for any user and prints it on stderr, which is how a second person grants a publish approval from the toolkit; the token carries the user's roles at minting time. `mcp.py` always speaks as `agent@local.dev` and takes no token: to call as a member or end-user, run it with `subprocess.run` patched to answer the `token.sh` call with the minted token (`runpy.run_path` on `mcp.py`). It prints only a result's `content`, never its `_meta`, so a view's data (links, list) needs the response read another way. Set a password with `POST /system/users/{id}/password` (needs a digit and a symbol). Created users are not ledgered. In the browser, `dev_ui_verify`, `verify-ui.mjs` and `drive.mjs` sign in only as the agent: to see a screen as another user, load `playwright-core` from `node_modules/.pnpm` as `verify-ui.mjs` does and fill the sign-in form with that user's email and password. Such a user also needs `read` and `access` on the section's application (`corteza::system:application/<id>`, listed by `GET /system/application/`), or every route of the section lands on `/?denied=<section>`.

A caller without a right needs a user made for it: `agent-nobody@local.dev` holds the Administrator role, so it has `manage` on every namespace. A probe user needs, besides the resource's `read`, the parent's search op (`modules.search`, `pages.search` on the namespace, `page-layouts.search` on the page), or the lookup is forbidden before any link is built. Impersonating the agent itself fails; call `mcp.py` plainly for its side. A record report also wants `record.value.read` on each field it groups or aggregates (`corteza::compose:module-field/<ns>/<mod>/*`), or it fails with "not allowed to report on field". People's names come back masked (`#####`) to a probe without unmask rights, the same as anywhere else.

### Vite and edits under `lib/`

The unify vite server resolves `human-js`/`human-vue` to their TypeScript sources; the `human:watch-lib-sources` plugin in `client/web/unify/vite.config.js` keeps file edits live. What can still freeze is a barrel `index.ts` already transformed: a new export missing from it blanks the app with `does not provide an export named …`. A `/@fs` curl shows the served file; a `.vue` that will not compile answers HTTP 500 there. Restart vite only in your own task's worktree (`worktree.sh down/up <name>`); verify lib behaviour with the package's own suite meanwhile.

### Vite can serve the old version of a file just written

The running vite can keep serving the previous transform of a file while the disk holds the new one: under WSL after a script rewrote it in place, after an editor-tool write to a `lib/vue/src` file, or after a second write within the same second (a merge rewriting it, then a patch reapplied on top). An e2e teeth run then passes against code without the mutation, and a spec fails as if a change were missing. Ask vite before trusting a run or a screenshot: `curl -s localhost:5173/src/<path>.vue | grep <new text>` (`/@fs/<abs path>` for a lib file). If it is not there, nudge the file — `touch` it, or rewrite it in place (`cp f f.tmp && cat f.tmp > f`) — and curl again; no restart is needed. The same holds the other way: a fix put back with `mv <file>.bak <file>` (in a worktree too) can leave the mutation served, so a screenshot after the teeth check shows the bug.

### One API token per server

`.state` is shared by every worktree, and each worktree's server keeps OAuth tokens in its own database, so it rejects a token another one issued. `token.sh` caches a token per server (`TOKEN_FILE` in `common.sh`, named after `HUMAN_API`) and reads it once; a single shared file had sessions deleting each other's token between a check and a read, which surfaced as `cat: .state/token: No such file or directory` in whatever call came next.

## Dev MCP tools

### Tool edits need an MCP reconnect

`dev/mcp/run.sh` rebuilds `build/dev-mcp` only at server start, and each Claude session runs its own child, so only a reconnecting session gets new code; a failed rebuild keeps serving the old binary (`dev/mcp/build/build.log`). Verify a `dev/mcp/tools` change with a Go test in `package tools`. `dev/mcp/uiverify.mjs` runs per call and takes effect at once, though a new field is dropped until `tools/ui.go` ships it.

### Which checkout a tool acts on

The checkout tools (`dev_format_run`, `dev_test_run`, `dev_e2e_run`, `dev_commit_create`, `dev_branch_status`, the intent tools) take `worktree`; omitted, they act on the launch checkout and report success against files you never edited. `dev_ui_verify`, `dev_server_status`, `dev_server_logs` and `dev_fixture_cleanup` always answer for the launch checkout: `dev_ui_verify` prefixes the primary's URL to `path`, so a full URL comes out as `5173http://…`. For the UI of a worktree run `node dev/mcp/uiverify.mjs '{"root":"<worktree abs path>","baseURL":"http://localhost:<vite>","path":…}'` (`root` is required; playwright resolves through it), or `node dev/agent/verify-ui.mjs --out <dir> '<path>'` from the worktree checkout, which targets that checkout's own webapp. Run by hand, `steps` is a JSON array, where the MCP tool takes a JSON string; a string there fails its first click with "a click step needs a selector".

### `dev_commit_create` fails on a deletion already staged

The tool stages its `files` with `git add -A -- <path>`, which refuses a path `git rm` already removed (`pathspec … did not match any files`): it is in neither the index nor the tree. Unstage the deletions first (`git reset -- <paths>`, or all of them with `git diff --cached --name-only --diff-filter=D | xargs git reset -q HEAD --`) and name them in `files`; the tool stages them again.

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

### `land` folds fixups and merges into the worktree's base

`land` merges into the branch the worktree was made from (`new --base mailbox` → `mailbox`; a worktree recorded with base `HEAD`, as `new` wrote before it kept the branch name, lands on `main`). The target must be the primary's checked-out branch or checked out nowhere; a branch held by another checkout is refused. On the way it rebases with `--autosquash`, so `fixup!` commits fold into the commit they name, and a commit whose fixups cancel it is dropped. A fixup whose commit is not on the branch survives the rebase and `land` refuses, naming it: reword it (`git commit --amend -m` on a tip fixup) or fold it by hand. Without `land`, the same fold is `GIT_SEQUENCE_EDITOR=: git rebase -i --autosquash --empty=drop <base>`, and git stops with "would make it empty" on a cancelled commit: `git reset --soft HEAD^`, then `git rebase --continue`.

### `land` does not install what it brings

A worktree that adds a package lands its `package.json` and lockfile, but the primary's `node_modules` stays as it was, and its vite answers the importing module with a 500 (`Failed to resolve import`). Run `pnpm install --frozen-lockfile` in the primary after landing new dependencies; it restarts nothing.

### `land` tests only the Go a branch changes

`land` runs `go-gate.sh` after `ci.sh`: `go test` on the packages whose `.go` files the branch changes, plus `./tests/...`, on in-memory SQLite, and only when something under `server/` or `locale/` changed. A change that breaks a package it does not touch (a renamed export used elsewhere, an embedded template, a `go.mod` or `vendor/` bump, a query only Postgres rejects) passes the gate and fails only the pull request's server job, which runs `go test ./...` on PostgreSQL 16. `ci.sh` skips that job (it declares `services:`); run the whole set yourself when the change reaches further (`dev/gotchas/server.md` § Tests).

### `pnpm add -w` relinks only the root

On a checkout whose `node_modules` lags the lockfile (a dependency bump pulled in, never installed), `pnpm add -w <pkg>` brings the root up to the lockfile but leaves `lib/*` linked to the old versions. With a Vue bump that is two Vues: vitest mounts fail with "Missing ref owner context" and the webapp with "Cannot read properties of null (reading 'ce')". `pnpm install --frozen-lockfile --force` relinks everything (the plain install also drops `@vue/compiler-dom` from the hidden hoist), and vite still needs a restart for its dep cache. `pnpm add` also writes the lockfile unformatted; run prettier on `pnpm-lock.yaml` before diffing it.

### `land` deletes the demo with the worktree

`land` without `--keep` removes the checkout and drops its database, so the screenshots `uiverify.mjs` wrote under the worktree's `dev/mcp/.state/shots/` and the records the demo showed go with it. Copy the shots to the scratchpad first, or `land --keep` until the human has seen the demo.

### A worktree has the database but not the attachment files

`worktree.sh new` clones the database, not `server/var/store`, so most uploaded avatars and attachments are missing there and answer 404. One written in the last minute is still retried for 3 s (0.5 + 1 + 1.5 s, `objstore.OpenWritten`), so a missing fresh upload is slow, not broken. Copy the primary's `server/var/store` into the worktree when a task needs the pictures.

### Recovering a half-finished `land` or `rm`

An interrupted `land` or `rm` can leave the database, slot file, registry JSON or branch behind. Run both with the primary's `dev/agent/worktree.sh`; never `gc --reap`, which drops any database it thinks unclaimed, a peer's mid-`new` one included. By hand: drop exactly that worktree's DB with the primary DSN's user, remove `.state/worktrees/<name>.json` and `.slot-N`, then `git worktree prune` and `git branch -d <name>`.

### Committed JSON and YAML are prettier-formatted

`pnpm-lock.yaml` is committed prettier-formatted and pnpm writes its own compact layout, so `pnpm add` turns a three-line change into a 7,000-line diff. Add the dependency to `package.json` by hand (pnpm also re-sorts its keys), run `pnpm install`, then `npx prettier --write pnpm-lock.yaml`: the diff is the packages alone. A fixture's `ui.json` is `json.dumps(…, indent=2)` (ASCII escapes, `\u2014`) then prettier; `JSON.stringify` or prettier alone rewrites every line. Check `git diff | grep '^-'` before committing either.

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

`make e2e` and `dev_e2e_run all` run the whole suite through `dev/agent/e2e-stack.sh run`: it builds the API from the checkout's working tree (uncommitted edits included), creates an empty database `<db>_e2e`, lets the CLI provision it and add the e2e administrator of `client/web/unify/.env.e2e` and the `agent-sandbox` fixture (the namespace the Corredor fixture scripts are written against; its pages are built once the API is up), starts Corredor and then the API fifty ports above the checkout's own (federation, the profiler and four languages on), runs playwright against a build of the webapp, and drops it all afterwards. The checkout's own server, vite and data are not used, so the run needs only Postgres. `E2E_KEEP=1` leaves the stack up for a failure to be looked at (`e2e-stack.sh down` removes it); a spec is then re-run against it with `e2e-stack.sh on npx playwright test <spec>`. A run that dies on "port … is in use" met a stack left up.

A named spec (`npx playwright test users.spec`, `dev_e2e_run users.spec.ts`) still runs against the checkout's dev server and data with one worker, and needs `client/web/unify/.env.e2e` (`make setup-agent`, or `worktree.sh new`). There `auth.setup.ts` timing out on `waitForURL` means the auth rate limit (60/min per IP), a restarting server ("@Human server initializing"), or a worktree just brought `up`: wait for `/healthcheck` and re-run.

The two differ in data: a spec can pass on the dev stack's lived-in data and fail on a new instance, or the reverse. What a new instance does that a dev database hides: the first-run setup guide opens over Home for an administrator and Workflows is switched off (both put right for the e2e administrator in `auth.setup.ts`), there is no LLM provider (`anLlmProvider` in the fixtures makes a spec its own), and Corredor's heartbeat script first runs a minute after boot. It also showed that a YAML import left a module's fields unnumbered, so their order (and the value a record picker labels a record by) differed from one new database to the next; the importer numbers them in document order. A service gate is `needs(reason)`: it skips in a named run and fails in the whole suite, except the PDF tests (`needs(down, 'pdf')`), skipped with a warning when gotenberg is down and `docker start gotenberg` does not bring it up.

Time in the suite is app boots: every `page.goto`, `reload` or fresh context loads ~3,400 requests through vite (~2 s signed in, 0.55 s again in the same context), and vite serves them one boot at a time (2, 4, 8 at once take 3.5, 6.3, 12.5 s), so workers on the dev server buy nothing. A production build boots in 0.7 s and 4 at once in 0.95 s. So there are two ways to run, switched by `E2E_BUILD` in `playwright.config.ts`: named specs go to the dev server with one worker; the whole suite builds the webapp into `e2e/.build` (~30 s), serves it five thousand ports above the run's API and runs 4 workers (`E2E_WORKERS`). Measured on a 16-core machine shared with other stacks: serial on vite 46.9 min, serial on the build 26.8 min, 4 workers on the build and the dev database 8.9–10.2 min (2026-11-23, 415 passed, 9 skipped), and on its own stack 9.2 min twice in a row (2026-11-24, 425 passed, none skipped; stack up and down ~1 min of it).

The build is served at its own address, which the run's API is given as `DOMAIN_WEBAPP`, so sign-in redirects and the links the server builds point at it; its `config.js` is written after the build to name the run's API. `vite preview` answers `/p/<key>` through the same plugin as the dev server.

Each worker signs the e2e administrator in for itself (`adminState` in `e2e/fixtures.ts`) and keeps the session in `e2e/.auth/<runner pid>-<worker>.json`, removed when the worker ends: contexts on one login session that sign in at the same moment break each other with "Internal error: invalid_request", which is what a shared `state.json` did. `STORAGE_STATE` is that worker's file. Specs import `test` from `e2e/fixtures.ts`: `api` is the administrator's app booted once per worker, `signIn(context, …)` signs a member in on the auth form without loading the webapp. A page opened after `signIn` still bounces through `/auth/callback`; wait for `appReady` before asserting.

**A spec that is safe beside others:**

- names everything it creates with a per-run stamp (`Date.now()`) and asserts only on those rows: never a total, a "first row", an empty list or a position in a list other specs add to;
- changes nothing instance-wide (settings, the e2e user's own profile or Home, a role every spec holds) without being listed in `ALONE`;
- does not depend on a list of the e2e user's that redraws live while other specs write to it. The messaging room list is one: a popup menu on a row detaches when another spec's room arrives, so `sections/messaging` is its own project with one worker (`ONE_AT_A_TIME` in the config, which also holds the Corredor specs: they share the `agent-sandbox` fixture's few contacts and the one Corredor), and a pick from such a menu reopens it until the pick lands (`pick` in `notifications.spec.ts`, `openRowMenu` in the fixtures);
- aims a drag at the element that takes the drop, not at an offset inside its column;
- never waits out a second by the clock to get a later `updatedAt`: the server stamps to the second, and WSL2 steps a loaded machine's clock back (seen: 1.4 s every 30 s, `journalctl | grep 'Clock change'`), so two saves a second apart can carry one stamp and a stale save goes through. `savedLater` in the fixtures saves until the stamp moves;
- waits on what the screen shows, with no fixed timeout tuned to an idle machine: beside three other workers a test takes about 20% longer, and a screen's first load has passed 5 s (`gates-view`), so the build mode's `expect` timeout is 10 s.

A spec that cannot be made so goes in `ALONE` (`event-log-chain`, which reads the instance's event log; `namespace-import`, backlog b5782c209), which runs as the setup's teardown: after everything else, one worker, whether the rest passed or not. `retries` stays 0: a spec that fails only beside others is fixed or listed, never retried. `--repeat-each` proves nothing for a spec whose `beforeAll` uses a module-level stamp: the repeats share the stamp and collide on the unique handle. In build mode a filtered run still runs the `ALONE` specs at the end.

### A download does not outlive its test

Playwright deletes a download's file when the context that produced it closes, which is at the end of the test. A later test in the same serial block that reads `download.path()` fails with `ENOENT`. Read the bytes in the test that downloads (`readFileSync(await download.path())`) and keep the buffer (`e2e/sections/project/packages.spec.ts`).

### Ways an e2e spec goes green without testing

`getByRole('textbox').first()` is the sidebar search, not the form. `locator.count()` does not auto-wait and `page.goto()` resolves while the SPA boots, so a `test.skip` on a count of 0 skips green. `getByRole(…, { name })` is a case-insensitive substring, so it matches a raw i18n key. `aria-disabled="true"` makes `click()` wait out its timeout. Wait on `getByTestId('app-topbar')`, address controls by id, assert labels exactly, and mutate what a new spec catches to see it fail.

### A second user in an e2e spec

`browser.newContext({ baseURL })` comes back signed in as the e2e user, so `waitForURL(/\/auth\//)` matches the webapp's own `/auth/callback` and the login form never appears. Pass `storageState: { cookies: [], origins: [] }` and wait for `input[name="email"]`. A user created moments earlier lands on `/` behind the splash screen; `goto` a section URL before looking for the topbar. `comment-mentions.spec.ts` does both.

### A deep link's first load can end on the home page

A context's first `page.goto(deepLink)` detours through `/auth/callback` and sometimes lands on `/` instead of the link, the default `page` fixture included; anything the home page also has (the assistant's ProseMirror composer, the topbar) still matches. Wait for something only the target screen has, and go again until it is there (`open()` in `e2e/sections/compose/comment-typing.spec.ts`).

### A due reminder's toast covers the top of every screen

The dev database is shared data, and reminders are the shell's: a reminder of the e2e user (`agent@local.dev`) that has fallen due drops a `role="alert"` card into the toast deck at the top centre of whatever screen a spec opens, and stays there. A click on a topbar tool or the project version picker, or a hover near the top of the page, then times out with "`[data-toast="reminder"]` … intercepts pointer events" (or "toast-stack subtree intercepts pointer events"), after a few tries blamed on `boot-splash`, which reads like a boot that never finished. Specs that count alerts or toasts fail too (`corredor-admin-slots`, `user-password`, `corredor-step`), and a serial block skips the tests after the click (`start-version.spec.ts:70`, `packages.spec.ts:96`; backlog bd044b1ca). Call `closeToastsInTheWay(page)` from `e2e/fixtures.ts` before the click; it closes the toast only in that page. It closes every card, the spec's own too: a spec that asserts a toast it raised leaves the handler out (`messaging/close.spec.ts`), or the trace shows `[data-toast-close]` clicked just before the toast's `toBeVisible` fails with "element(s) not found". A spec that counts deck cards serves an empty reminder list (`toast-stack.spec.ts`). `dev_ui_verify` meets the same toast and has no handler: click its `[data-toast-close]` as a step. Data seeded by hand for the agent user is deleted before e2e runs, in every database cloned from it; in a worktree's own database list reminders with `api.sh GET '/system/reminder/?excludeDismissed=true'` and dismiss one with `PATCH /system/reminder/<id>/dismiss`.

## Browser checks

### `drive.mjs` checks

Import the worktree's own `dev/agent/drive.mjs` by absolute path from a suite in the scratchpad (`.state` is the primary's, so `../drive.mjs` loads the wrong copy). The `page` a check gets is a wrapper (`open`, `click`, `fill`, `back`, `text` and the like); Playwright's own methods (`locator`, `getByRole`, `keyboard`, `waitForTimeout`, `screenshot`) are on `page.raw`, and calling one on the wrapper throws `is not a function` and fails the check. A `hasText` regex sees concatenated `textContent`; filter with `{ has: p.getByText(title, { exact: true }) }`. Never hard-code a user, provider or other row the suite did not make: the database a check runs on is a clone of whatever the primary holds. `suiteUser(n)` in `checks/console/_shared.mjs` makes a uniquely named person per run (a unique email, since users have no hard delete and a soft-deleted email stays taken) and deletes it after. Check `page.path()` after `page.open`: an unknown path settles on `/` with a healthy page. Stub failures through `page.stub`, since the runner retries what looks like a dev-server restart (`Network Error`, HTTP 5xx); API errors travel as HTTP 200 with `{"error":…}`. A same-origin `fetch('/api/…')` hits the SPA fallback and returns `index.html` with 200. The splash (`CLoaderLogo` in `App.vue`) stays over a page already rendered until the shell's preloads settle, several seconds on a database with many users, so an element found in the DOM is no sign a screenshot will show it; wait for the splash to go.

### Console suite state is per session

`checks/console/_state.mjs` `checkDir()` is the session's own folder for a suite's state file, screenshots and `run.mjs` logs (`.state/sessions/<session>/<checkout>/console-checks`). A fixed path under the shared `.state` let a peer's run overwrite the logs being compared and read another session's throwaway project. `api()` in `_shared.mjs` puts the body `api.sh` refused in its error — an automation write is refused on a severity-error item in `response.issues`, not on its status.

### The webapp's theme comes from the user, not the browser

`html.dark` is set at boot from the signed-in user's `theme` in the token response; `prefers-color-scheme` changes nothing. Use `--theme` (verify-ui, drive) or `theme` (`dev_ui_verify`); never change the shared agent user's stored theme.

### Selectors that match nothing without an error

A PrimeVue `<Button icon>` renders a `<span class="p-button-icon …">`, so `button:has(i.pi-cog)` matches nothing — use `button:has(.pi-cog)`. `.p-select.p-disabled` also matches selects on hidden tabs. An SVG `<pattern>` is never visible; wait with `{ state: 'attached' }`. `offsetParent` is null for fixed panels; test visibility with `getClientRects().length > 0`.

### Selecting DataTable rows from one in-page script keeps only one

Calling `.click()` on several rows' `.p-checkbox-input` in one `evaluate` left one row selected. Click each row's `tbody tr:nth-child(n) td:first-child .p-checkbox` as its own Playwright click.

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

### `worktree.sh land` rebases onto code you never checked

`land` rebases onto whatever main holds at that moment, and peers land in between. A change that removes or renames an export passes every check in its worktree and still breaks a file a peer landed minutes earlier (a removed `CARD_WIDTH` took Setup › Connections down with "does not provide an export named"). Vite reports it only in the browser.

**How to apply:** after `land`, grep main for the removed name and load the pages that import the module; or remove the export in a later commit, once nothing on main uses it.

### `pagebuild.py` drops a block's `meta`

`build_blocks` copies only kind, title, xywh, style and options, so `meta` in a spec (`collapsible`, `customID`, `visibility`, `hidden`) never reaches the page.

**How to apply:** set meta through the page builder (a `drive.mjs` check ticking the General tab works), or `api.sh` the page after building it.

### A rebase can leave vite on an intermediate `vite.config.js`

A rebase rewrites `vite.config.js` once per replayed commit, and vite restarts on the first write: it can come back with an intermediate version and not restart again for the final one. A plugin added on the branch (a dev rewrite, a middleware) is then silently missing — `/p/<key>` answered with the SPA's `index.html` after a rebase. After any rebase or checkout that touched `vite.config.js`, `touch` it once and re-check before believing an e2e result.

### Headless Chromium shows a PDF iframe as an empty box

Headless Chromium (`drive.mjs`, `verify-ui.mjs`) has no PDF viewer: an `<iframe>` pointed at a PDF blob screenshots as an empty white box even when the PDF is fine. Assert the bytes instead — `fetch(iframe.src)` in `page.evaluate` and check the text starts with `%PDF-`.

### `drive.mjs` checks do not share `localStorage`, `dev_ui_verify` calls do

Every `drive.mjs` check runs in its own browser context, so `localStorage` written in one check is gone in the next. Test anything remembered in the browser (a per-template setting, a dismissed hint) by reloading inside one check: `page.open()` another route, then back.

`dev_ui_verify` is the opposite: its browser profile outlives the call, so `localStorage` a run writes (a record list's saved filter or record state) is still there on the next call. That makes a reload check two calls — one that sets, one with no steps that looks — and it means a stale run can colour a later screenshot; undo what a run stored before calling the next one a pass.

### `drive.mjs --only` skips the suite's setup step

`--only NAME` runs the checks whose name contains NAME, so the step that makes the throwaway project does not run, and the check fails on "The project ID is missing" instead of on what it asserts. A teeth check run that way proves nothing; break the assertion and run the whole suite. The runner (`checks/console/run.mjs`) writes each suite's log to `.state/sessions/<session>/<checkout>/console-checks/logs/`, not under the checkout's own `.state`.

### `run.mjs console-shell` takes over 20 minutes when it fails

`console-shell` runs about 12 minutes, and the runner runs a failing suite a second time, so a failing run takes about 25 minutes. Run it in the background, never under a `timeout`: when the timeout kills the runner, the suites queued after it never start. Compare a run against a baseline by its `PASS`/`FAIL` lines, since a suite can already fail on main.

## The server does not rebuild for an embedded file

The dev server rebuilds on a `.go` write only. An edit to a file the binary embeds — a skill in `server/system/agentic/skills/library/`, `systemagents/assistant.md`, `runtime/human.md`, a sign-in template under `server/auth/assets/templates` — is not picked up and the old text is served, so a teeth check that removes template code passes against the old page; `touch` on a `.go` file does not trigger the rebuild either. Rewrite a `.go` file in place with it (`cat f.go > f.go` through a copy), or in a worktree `worktree.sh down <name>` then `up <name>`; a shipped agent's stored prompt is rewritten on that boot. Read the change back (`mcp.py call system_skill_lookup '{"skill":"<name>"}'`, the agent's prompt, or `curl` for a template) before testing against it: a restart run with its output silenced once left the old process serving.

## External sign-in can be tested against a mock OIDC provider

No docker here, so `github.com/oauth2-proxy/mockoidc` in a throwaway Go module stands in: it serves discovery at `http://127.0.0.1:<port>/oidc` and approves every authorize without a login screen. Register it in settings as `auth.external.enabled` plus `auth.external.providers.openid-connect.<name>.{enabled,key,secret,issuer,scope}`; the login page then links `/auth/external/openid-connect.<name>`. Three traps: its userinfo carries no `sub`, which the OIDC client refuses, so wrap `/userinfo` in a middleware that adds one matching the queued user's `Subject`; each authorize pops one queued user and falls back to `jane.doe` (`sub` 1234567890) when the queue is empty, so push the user many times; and every user shares the username `jane.doe`, so the second sign-in fails with "username not unique" unless `PreferredUsername` differs. The signed-in user's token is the `Bearer` header on the webapp's API calls; the first `authorization` header seen is the client's Basic auth for the token exchange.

## `make codegen` leaves three generated sets behind

`server/docs/*.yaml` come from `server/build/codegen`, a binary built once and not rebuilt when `server/pkg/codegen` changes: `make -C server clean.codegen-legacy codegen-legacy` rebuilds it. `docs/reference/mcp-tools.gen.md` and the other test-held references are `make -C server docs-reference`; `docs/llms*.txt` are `make docs-llms`, which fails on a frontmatter value starting with `@` until it is quoted. The MCP app bundles (`server/compose/agentic/mcpui/*.gen.html`) are `make mcp-apps`, and a rebuild carries every lib change since the last one, so it is its own commit.

## List arguments to the dev MCP tools go as one space-separated string

`dev_commit_create` `files`, `dev_intent_governing` `files` and `dev_e2e_run` `specs` take one string. A JSON array reaches them stringified: the commit fails with `pathspec '["…"' did not match`, and the intent tool reports "no intent doc governs" for mangled paths, which looks like a real answer, and an e2e run either fails on `Invalid regular expression` with nothing run or ignores the filter and runs the whole suite (205 tests, 22 minutes). `dev_commit_create` takes `a.go b.go` and `dev_e2e_run` `specs: "e2e/a.spec.ts e2e/b.spec.ts"`; for the intent tool, read the paths it echoes back before trusting a "none": brackets in the echo mean it read nothing.

## Claude Code settings `env` reaches the running session's shell

An `env` edit in `.claude/settings.json` is applied live: the session's Bash children inherit the new values at once. A check that removes a setting to prove it bites must also `env -u` the vars, or the "off" run inherits them and passes for the wrong reason. At spawn depth 1 a subagent has no Agent tool at all rather than a refusal.

## `dev_commit_create` with named files drops a `git mv`'s old path

A file moved with `git mv` is staged as a rename, but `dev_commit_create` stages and commits only the paths it is given: name the new path alone and the commit adds the copy while the old path stays staged as `D` and in HEAD, so the commit holds the file twice. Naming the old path fails with `pathspec … did not match any files`, since it is gone from disk. Unstage the old path first (`git reset -q -- <old path>`) and name both paths: the tool then stages the deletion itself, as for a staged `git rm`, and git records the rename. Check `git status --short` after the commit; a leftover `D` goes in with `git commit --amend --no-edit` in the same turn, on `main` only after checking `git rev-parse HEAD` is still the commit you just made.

## `dev_test_run` calls run side by side fail on load, not on the code

Four `dev_test_run` calls sent at once (lib/js, two unify folders, a Go package) came back with a mocha `Timeout of 5000ms exceeded` in an unrelated corredor test, which stopped the bailing lib/js run, and two vitest runs "passed but exited 1". Each run on its own was clean: 1088 compose tests exit 0, and lib/js page-block 533 passing via `npx mocha 'src/compose/types/page-block/**/*.test.ts'`. A `lib/js <folder>` target also runs far more than the folder (120 packages). Run suites one at a time, and re-run any such failure alone before reading anything into it.

## Teeth-check `.bak` copies named by basename collide

Two files with one basename (`calendar/page-block.ts` and `geometry/page-block.ts`) copied to `$SCRATCH/$(basename f).bak` share one backup: the second copy overwrites the first, and the restore writes the geometry class into the calendar file, which then fails tests that have nothing to do with the mutation. Name a backup after its path (`${f//\//_}.bak`), or check `git diff --stat` after a restore before reading the re-run.

## `dev_format_run` with no arguments formats every modified file, a peer's included

"What you changed" is every modified file in the checkout, not this session's: in the shared primary it ran prettier over another live session's in-flight desk files. Check `git status` / `board.sh` first and pass `files` by name whenever a peer is busy in the same checkout. Markdown is included, so a doc that was never prettier-formatted (`.intent/SPEC.md`) comes back re-flowed end to end; restore it from HEAD and re-apply the edit, or pass `skipFormat` on the commit and format the code files by name.

## Playwright hides scrollbars, so layout checks miss what they take up

Chromium under Playwright (`uiverify.mjs`, e2e, any `chromium.launch()`) runs with `--hide-scrollbars`: a scroller's `offsetWidth - clientWidth` is 0, and a column inside a scrolling area measures as wide as one outside it. A browser with classic scrollbars takes 15–17 px off the inner one, so edges that line up in every check sit a scrollbar apart on screen. To measure with them, launch with `chromium.launch({ ignoreDefaultArgs: ['--hide-scrollbars'] })`.

## `uiverify.mjs` steps only wait, fill or click

A step's `action` is `wait`, `fill` or a click, and any other name is a click: a `waitFor`, `type` or `press` step clicks its selector, so a step meant to wait on a toggle opens it before the screenshot. Each step also waits for `networkidle` (up to 15 s), which a live stream holds open. The browser context has no clipboard permission, so `navigator.clipboard.writeText` rejects and a "Copied" confirmation never shows; check copy in a unit test, or run a copy of the script with `permissions: ['clipboard-read', 'clipboard-write']` on `newContext`.

## `dev_e2e_run` saves no `shot()` screenshots

A spec's `shot(page, name)` writes only when `SHOT_DIR` is set, and `dev_e2e_run` does not set it. For a demo screenshot of what a spec drives, run that test directly from the checkout's `client/web/unify`: `SHOT_DIR=<dir> npx playwright test e2e/<spec> -g "<test>"`. `.env.e2e` holds `E2E_BASE_URL`, so in a worktree the run reaches the worktree's own webapp.

### A `.go` write restarts a worktree's server mid-e2e

The worktree server rebuilds and restarts on any `.go` write (about 15 s), whatever the edit is for, including a teeth check's temporary mutation. An e2e run in flight against that worktree then sees requests fail ("human server initializing") or an auth bounce. Do Go teeth checks before or after an e2e run, never during one, and re-run a spec that failed in that window before believing it.

### A browser locale for a check is `--locale`, not a CDP override

`drive.mjs --locale ar` (or `drive(name, body, { locale: 'ar' })`) sets Playwright's context locale, which moves both `navigator.language` and the `Intl` default. CDP `Emulation.setLocaleOverride` sent from inside a check moves only `Intl` (a run showed `Intl` `ar` with `navigator.language` `en-US`), so code reading either source gets a mixed browser.

### `dev_server_status` can say "not answering" while the primary's server serves

On the primary, `dev_server_status` reported `up: false` for minutes after a rebuild (even with `wait`) while `dev/agent/smoke.sh` and `api.sh` calls against `localhost:1043` succeeded. With no process found it has only `binaryBuiltAt` to hold against `newestSourceAt`, the fallback and not the rule: a process it does find is judged by `processStartedAt`. When it says down, run `smoke.sh` before concluding the server is down.

### A rebased worktree keeps the dependencies of its first `up`

`worktree.sh up` runs `pnpm install` only when the worktree has no `node_modules`. After a rebase, reset or fast-forward onto a main that changed dependencies, vitest fails to import whole files (`Missing "./themes/forma" specifier in "@fullcalendar/vue3"`, 158 files), vite answers `504` for optimized deps or fails on `Failed to resolve import "<package>"` for every page that pulls a new one in, and the e2e `auth.setup` times out on the blank webapp, which reads like a server problem. Run `pnpm install --frozen-lockfile` in the worktree, then `worktree.sh down <name>` and `up <name>`: a running vite does not pick up the new package and has to rebuild its dep cache.

### `api.sh` cuts lists at 20, so a count off its output reads 21

`api.sh` prints every list longer than 20 items as the first 20 plus a "… N more (--all)" marker, so a script that counts `response.set` gets 21 whatever the page size was, and one iterating it meets a string. A 50-message page looks like a paging bug. Count with `api.sh --json`, which never truncates, or pass `--all`.

### A cloned worktree database can hold `agent-ro` with no password at all

When the primary's password policy refuses `.state/ro-password`, `bootstrap.sh` still prints `read-only login ready`, and the worktree's clone has no `password` row in `credentials` for `agent-ro`; `POST /system/users/{id}/password` is refused as `passwordNotSecure`. Insert a bcrypt hash of `.state/ro-password` (`golang.org/x/crypto/bcrypt` via `go run` from `server/`) as a `kind = 'password'` row for that user, in that worktree's database only.

### `board.sh set` and `done` act on the worktree a session owns, wherever they run

Run from the primary, `board.sh set` and `done` pick the worktree the session owns before the session's own row on the primary, so a `done` meant to clear the primary's line takes the worktree's task off the board. Run board commands from the checkout they are about, or pass `--wt <name>` (`--wt primary` for the primary's row); a session that owns several worktrees has to pass it. Declare once, from the checkout the work lives in, and run `done` only when nothing is open.

### A project made through `mcp.py` is not in the cleanup ledger

`mcp.py` records only `compose_namespace_create`; `system_project_create` makes a namespace too, but `cleanup.sh` reports 0 for it. Delete a scratch project by hand (`api.sh DELETE /system/projects/{id}`), with the users and auth clients it made.

### `uiverify.mjs` draws colour emoji as empty boxes

The headless browser has no colour emoji font, so a screenshot shows emoji as tofu. Point it at one for that run only: a `fonts.conf` in the scratchpad that includes `/etc/fonts/fonts.conf` and adds a `<dir>` holding a copy of `/mnt/c/Windows/Fonts/seguiemj.ttf`, then `FONTCONFIG_FILE=<that file> node dev/mcp/uiverify.mjs …`.

### Checking the production build means replacing the worktree's vite, child included

`.run/webapp.pid` is the launcher; killing it leaves the vite child on the port, so a `vite preview --strictPort` started next fails quietly and `verify-ui.mjs` passes against the dev server. Kill the vite whose `/proc/<pid>/cwd` is the worktree's `client/web/unify`, start the preview on the worktree's port, and confirm the page serves `/_assets/main-*.js` rather than `/@vite/client` before trusting a check. `worktree.sh down <name> --force` reclaims the port afterwards.

### `pnpm install` rewrites the whole lockfile

`pnpm-lock.yaml` is committed prettier-formatted, and pnpm writes its own format: a plain install after adding one dependency changes thousands of lines. Add the importer entry by hand in the committed format and check it with `pnpm install --frozen-lockfile`.

## `pnpm update` is not a targeted security bump

`pnpm update -r <packages>` rewrites the `^` specifiers in every `package.json` to the newest version, pulls unrelated tooling along and leaves transitive packages where they were. A security bump is a `pnpm.overrides` entry in the root `package.json` (`"pkg@<patched": "^patched"`), `pnpm install`, then prettier on the lockfile. An auto-installed peer (`@modelcontextprotocol/client` under `ext-apps`) ignores the override and stays at its locked version.

## `go mod vendor` sweeps in vendor drift

`server/vendor` and `extra/server-discovery/vendor` hold packages nothing imports any more and a stale copy of the server packages, so `go mod vendor` after a one-module bump deletes and rewrites hundreds of unrelated files. For a single bump, keep the module's own directory and its block in `vendor/modules.txt` and restore the rest; `go build -mod=vendor ./...` confirms it.

## vue 3.5.42 and later break the toast stack's fan-out

With vue at 3.5.42 or later the hovered toast deck stays stacked (`toast-stack.spec.ts`, "fan out on hover"); it passes on 3.5.26. Unit suites do not catch it.

## Two full vitest suites at once fail timing tests

When `dev_test_run` moves a long run to the background, a second full suite started meanwhile (unify and lib/vue together) fails tests that wait on timers or the DOM: `CCodeEditor.theme.test.ts`, `app/hints.test.js` (bridgeAssist), `agentic/views/Editor.test.js` (rail counts). Each passes alone. Run the full suites one after the other, and re-run a failure alone before reading anything into it.

## Deleting claude.ai pages takes the human's click per page

Only the `Artifact` tool's `delete` removes a claude.ai page; no script or API in the repo can, and every delete waits for the human's confirmation. Deletes sent in parallel in one reply are one batch: rejecting one cancels every call after it, and each reports as rejected by the human. Before treating a page as kept, ask whether the rejection meant it; resend the cancelled ones.

## A Go edit in a worktree restarts its server under a running e2e suite

The worktree's `make watch` rebuilds and restarts the server on any Go change. A full `dev_e2e_run` already in flight then fails a dozen specs at once with `ERR_CONNECTION_REFUSED` or `Network Error` against the API port, none of them about the change. Keep Go files untouched while a full run goes, and before starting one, wait until the server process started after the newest Go source (`find server -name '*.go' -newer server/build/dev-bin` empty, `/healthcheck` answering).

## `dev_ui_verify` can fail with a result in hand

It may return `the browser driver produced no result (<nil>)` and still carry the whole run in the error text: every step `ok: true`, no console errors and a `screenshot` path that opens. Read that JSON and the screenshot before treating the check as failed; only a step with `ok: false`, or no screenshot, is a real failure.

## `api.sh` gives up after 30 seconds

`api.sh` runs curl with `-m 30`, so `POST /system/agents/{id}/exec` on anything past a short question exits 28 with no body. Pass a later `-m` among the curl arguments (`api.sh --json POST … -d '…' -m 900`); curl takes the last one.

## `dev_ui_verify` clicks the centre of what it finds

A click step takes a selector only; a `position` in the step is accepted and ignored, so a click on a chart canvas always lands on its middle bucket. To click a point inside an element, drive playwright directly: `locator.boundingBox()`, then `page.mouse.click(x, y)`.

## Timing a cold load needs a signed-in context per run

A `drive.mjs` check that calls `page.raw.goto` itself skips the login `page.open` does, and lands on the sign-in form. Sign in once with `page.open` in a warm-up check, then write `context.storageState()` to the session's `ui-storage.json` after every run: each new context exchanges the refresh token, which the server retires on use, so the next context needs the rotated one. Locally an API call takes ~5 ms and boot is dominated by vite's module loading, so request-order changes barely show; add a delay on API calls with `page.route` to see them, and compare before and after back to back, since the server keeps warming up for a while after `up`.

## A leave prompt in e2e needs typing, and a sign-out spec must not sign out

Chromium asks before leaving only a page the person has used: a field set with `locator.fill()` leaves a dirty `useUnsavedGuard` screen that navigates away without a prompt, so a check that the prompt is skipped passes whether or not it is. Click the field and `page.keyboard.type()`; with no `dialog` listener playwright turns the prompt down and the navigation fails with "navigation cancelled by beforeunload dialog". A spec that drives a sign-out answers `/auth/logout` itself with `context.route`: the real one ends the administrator's server session, which every spec running beside it shares through its storage state (`e2e/sections/shell/idle-sign-out.spec.ts`).

## `dev_ui_verify` presses no keys

Its steps are click, fill and wait, so Ctrl+K never reaches the page: open the spotlight by clicking `[data-testid=app-topbar] button:has(.pi-search)`.

### `board.sh` keys on the session, not the directory

A session holds one board entry. `board.sh set` run in a worktree moves it there, and `board.sh done` takes it off wherever it now is, whichever checkout the command runs in. So `done` run in the primary to clear the primary's old task clears the worktree's live one. To move a task to a worktree, `set` it there and nothing else.

### `worktree.sh up` fails with `pnpm: command not found`

The shell may have node through nvm but no `pnpm` binary, and the first `up` stops at the dependency install. `corepack pnpm` works (the root `package.json` pins `packageManager`): put a two-line `pnpm` shim (`exec corepack pnpm "$@"`) on `PATH` for that one call and re-run `up`; once `node_modules` exists, later `up`s do not need it.

### `api.sh` cannot upload a file

It sends every body as JSON, so a multipart upload (`-F upload=@file`) answers `error parsing http request body: invalid character '-' in numeric literal`. Call curl with the toolkit's token instead: `curl -H "Authorization: Bearer $(dev/agent/token.sh | tail -1)" -H 'Accept: application/json' -F 'upload=@<file>;type=<mimetype>' "$HUMAN_API/system/…"`; without the `Accept` header a refusal comes back as the dev-mode text page with its call stack, not JSON. `uiverify.mjs` has no upload step either: a check that needs a file picked drives playwright's `setInputFiles` itself, or shows what was sent through the API.

## No toolkit command uploads a file

`api.sh` always sends `Content-Type: application/json`, so a multipart upload through it (`-F upload=@…`) fails with "invalid character … in numeric literal", and `dev_ui_verify`'s steps are only click, fill and wait. To put a file somewhere the UI shows it (a message's attachments, a File field, a block's files), write a throwaway spec under `client/web/unify/e2e/` that calls `setInputFiles` on the screen's own file input, run it with `dev_e2e_run`, and delete it; `page.screenshot` in it captures the result at any viewport size. Through the API, raw `curl -F` with `$(dev/agent/token.sh)` as the bearer uploads fine; a `drive.mjs` suite can also call `page.raw.setInputFiles`.

## A `drive.mjs` suite in a worktree's `.state` registers no checks

`dev/agent/.state` is shared across checkouts, so a suite saved there and importing `'../drive.mjs'` loads the primary's runner module while the worktree's runner is the one listening: it prints "No checks registered". Keep the suite in the scratchpad and import the worktree's `drive.mjs` by absolute path. The page a check gets is a wrapper: playwright's own calls (`waitForSelector`, `setInputFiles`, `screenshot`) are on `page.raw`.

## Taking your files out to attribute a failure on the primary

On the shared primary `git diff --name-only` lists the peers' in-flight files beside yours, so resetting "everything changed" to HEAD to re-run a spec without your work wipes theirs. Build the list from the files you edited (the board's `--files`, your own edit history), copy those aside, write `git show HEAD:<file>` over each, run the spec, then copy them back.
