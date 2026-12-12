# Agent dev toolkit

Deterministic scripts that let an agent (or you) talk to the **local** dev
server API without re-deriving auth every session. Local-only by design:
every script refuses non-localhost `HUMAN_API` hosts, and nothing here is
ever provisioned automatically — `server/provision/` must never reference
`seed/dev-agent.yaml`.

## Setup (once, idempotent)

```sh
dev/agent/bootstrap.sh
```

`make setup-agent` runs this, fills `E2E_PASS` and smokes it; call the script
directly to re-run just this part. Requires the dev server running
(`cd server && make watch`). Creates:

- user `agent@local.dev`, member of `super-admin`, with a password in
  `.state/ui-password` — the one identity for both API and browser
- auth client `dev_agent` (`client_credentials` grant, impersonates
  `agent@local.dev`), managed via REST; its server-generated secret is cached
  in `.state/secret` (gitignored)

Self-healing: re-running bootstrap repairs a misconfigured client (PUT with
the full desired config) and re-caches the secret from the expose endpoint.

Requires: `curl`, `python3` (no jq dependency), a built server binary in
`server/build/` (`make watch` provides one).

Which server it reaches is not typed anywhere. `stack.sh` resolves it from the
checkout's own `server/.env` and `.env.e2e`, so a worktree's scripts answer for
the worktree; every script here sources it through `common.sh`, and the node
ones through `stack.mjs`. Print it to see where a checkout points:

```sh
dev/agent/stack.sh   # HUMAN_API · HUMAN_BASE · HUMAN_AUTH · HUMAN_WEBAPP
```

An exported `HUMAN_API` or `HUMAN_WEBAPP` still overrides it, but nothing in
normal use needs one.

## Daily use

| script                                                                                     | purpose                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `smoke.sh`                                                                                 | server up? version? token OK? who am I? authed API works?                                                                                                                                                                                                                                                                                                                                                            |
| `token.sh`                                                                                 | print a valid bearer token (cached ~2h; oauth2 flow, CLI-jwt fallback)                                                                                                                                                                                                                                                                                                                                               |
| `api.sh [--json] [--pick EXPR] [--all] METHOD PATH [curl args…]`                           | authenticated request; `--pick 'response.set[].email'` projects a path, lists past 20 items are cut with a visible `… N more (--all)` marker, JSON is compact off a terminal; `--json` guarantees whole, parseable JSON on stdout for every outcome                                                                                                                                                                  |
| `seed.sh [--force] [fixture…]`                                                             | import `dev/fixtures/` (skips seeded fixtures unless `--force`)                                                                                                                                                                                                                                                                                                                                                      |
| `cleanup.sh [--all\|--session ID] [--purge]`                                               | delete namespaces recorded in `.state/created.jsonl` for this session (`--all` for every session); `--purge` also hard-deletes soft-deleted corpses (dev-only server CLI, NOT ledger-scoped)                                                                                                                                                                                                                         |
| `logs.sh [-n N] [-w] [-a] [-f] [PATTERN]`                                                  | dev server log, errors first: error-level entries (repeats folded into `×N`) + `[devwatch]` markers, with a count of what was hidden; `-w` adds warnings, `-a` the raw tail; `HUMAN_DEV_LOG=<checkout>/server/build/dev.log` reads another checkout's log                                                                                                                                                            |
| `pagebuild.py SLUG SPEC.json`                                                              | build/refresh charts + pages via REST (spec format in its header)                                                                                                                                                                                                                                                                                                                                                    |
| `mcp.py tools\|schema\|call`                                                               | call @Human's own MCP server; failures print `{"error":{…}}` on stdout and 5xx retries once (`/api/mcp`: compose CRUD incl. charts, TAQ/workflow exec)                                                                                                                                                                                                                                                               |
| `verify-ui.mjs PATH…`                                                                      | render-verify webapp paths in headless Chromium as the agent user; per-path text report (clipped blocks, cut-off columns, raw IDs) + screenshots + console/page errors; `--width N --height N --theme light\|dark` set the window and theme; `--baseline` before an edit and `--compare` after report which regions changed and what is in them, with a diff image (`--mask SELECTOR` hides what changes on its own) |
| `drive.mjs SUITE.mjs [--only N]`                                                           | multi-step browser checks: navigate, click, assert where you landed. Logged in already, dialogs recorded, console/network collected per check; same `--width/--height/--theme` flags, or per check via `drive(name, body, { viewport, theme })`; `page.stub(path, { delay \| error \| status \| abort \| empty \| body })` puts a page into its loading, error or empty state (`stub.mjs`)                           |
| `ids.sh [SLUG…]`                                                                           | handle → ID map for a namespace (modules/pages/charts/records) cached in `.state/ids.json`; `seed.sh` refreshes it                                                                                                                                                                                                                                                                                                   |
| `shape.sh [SERVICE[/GROUP [CALL]]] \| --grep WORD`                                         | the shape of a REST call before making it: method, full path, params by location, and the traps `traps.yaml` knows (POST-not-PUT, error-in-200, client-only requirements); read from `server/*/rest.yaml`, the codegen input                                                                                                                                                                                         |
| `connector.sh appstore up\|down \| point \| resync \| snapshot \| run CONFIG_ID OP [K=V…]` | connector work against a local `human-appstore-api`: build and run it, point this worktree's server at it (restarts the worktree), take its definitions into the installed connectors, refresh the operation harness's snapshots (`server/system/service/testdata/connectors/`), run one operation live through a temporary manual TAQ                                                                               |

For interactive Claude Code sessions, `make claude MCP=1` attaches
`human-local`, this checkout's `/api/mcp`, through `dev/human-local.mcp.json`
and mints the token it needs — a config file can interpolate an environment
variable but cannot run a command to produce one. `mcp.py` needs none of that;
it authenticates per call and is the better bet from a script.

```sh
dev/agent/smoke.sh
dev/agent/api.sh GET '/system/users/?limit=5'
dev/agent/api.sh POST /compose/namespace/ -d '{"name":"Sandbox","slug":"sandbox_demo"}'
```

## Two browser logins

`bootstrap.sh` provisions both, idempotently; the passwords live in
`.state/` and are gitignored.

| user                 | password file        | sees                                                         |
| -------------------- | -------------------- | ------------------------------------------------------------ |
| `agent@local.dev`    | `.state/ui-password` | everything — super-admin; the default for UI checks          |
| `agent-ro@local.dev` | `.state/ro-password` | users and roles, read only — role `agent_readonly`, no group |

The first is the same user the auth client impersonates, so a browser check and
an API call are one actor. Nothing in the `client_credentials` flow objects to
it also holding a password — it loads the impersonated user by ID.

The read-only user exists to check what someone **without** permission gets,
which a super-admin account cannot show: the admin sidebar drops the entries it
cannot reach (5 of 30 remain), and an editor opened by deep link renders its
banner with every field disabled. A list row does not open the editor at all
for such a user, so deep-link to it.

Its role allows a deliberate SUBSET, so a gate that has stopped working shows up
as entries that should have gone. Two things about the rules are easy to get
wrong: the component resource is `corteza::system/` (`corteza::system:component`
is refused), and without `access` on `corteza::system:application/*` the shell
bounces every admin route to `/?denied=admin`.

## Checking the webapp

`verify-ui.mjs` answers "did this path render clean". Anything needing a second
step — click Back and assert where you land, search and count rows, leave an
editor and see whether it warns — goes through `drive.mjs`:

```js
// dev/agent/checks/mine.mjs
import { drive, check, expectPath, ids } from '../drive.mjs'
const id = ids('catalogue') // handles, not pasted IDs

drive('back from a deep link reaches the list', async page => {
  await page.open(`/compose/namespace/catalogue/admin/modules/${id.module.catalogue_field}/edit`)
  await page.back()
  expectPath(page, '/compose/namespace/catalogue/admin/modules')
})
```

```sh
dev/agent/ids.sh catalogue                       # once, or via seed.sh
node dev/agent/drive.mjs dev/agent/checks/mine.mjs
node dev/agent/drive.mjs dev/agent/checks/mine.mjs --only "back"
```

Each check gets its own browser context, so a deep link genuinely has no
history to go back to. Native dialogs are **recorded, not dismissed** —
playwright's default dismiss turns an unsaved-changes confirm into a phantom
"the button does nothing". Console errors, page errors and HTTP 500s fail the
check unless it passes `{ allowProblems: true }`. Screenshots are written only
on failure.

`after(name, fn)` registers a step that runs once the checks are done, whether
they passed, failed or threw — where a suite deletes what it made. It gets no
page, may call `check()`, and a throw counts as a failed check. The console
suites get theirs from `checks/console/_shared.mjs` (`throwawayProject()`;
`DRIVE_KEEP=1` keeps the project for `--only` runs).

In a dev build the app also exposes `window.__human` — `routes()` (name → path,
so route paths need not be grepped), `stores()` (every Pinia store, state
readable) and `globals()` (`$Settings`, `$Auth`, …). Reach for it instead of
editing a component to park state on `window`:

```js
const ns = await page.evaluate(() => window.__human.stores().namespace.set.length)
```

Shell landmarks carry test ids: `app-sidebar`, `app-topbar`, `editor-actions`,
`editor-back`.

`open-shot.sh <png>...` opens screenshots on the human's screen (the Windows
viewer on WSL, `open` on macOS, `xdg-open` elsewhere) — once the human has said
yes to demo screenshots for the session, the demo of a report opens what
`dev_ui_verify` captured rather than only naming its path.

Read a container's text with `textContent`, not `innerText`. `innerText` is
layout-dependent and returns only part of the subtree for panels inside a
dialog — a check asking "does this form have a Page Layout field" answers no
while the screenshot of the same moment shows the field. `textContent` sees the
DOM as it is; use a visibility assertion when visibility is the question.

## Gotchas

Traps in the API, the scripts and the dev tools are in `dev/gotchas/` by area
(`server.md` for the REST surface, `dev-toolkit.md` for these scripts).

## Conventions for agent-created data

- **Clean up what you created, and only that.** `api.sh` and `mcp.py` record
  every namespace they create in `.state/created.jsonl`, tagged with the
  session, and `cleanup.sh` deletes that session's entries and nothing else.
  Anything the session did not create is off-limits, whoever made it and
  whatever it is called. No name prefix is needed or wanted.
- **Names are snake_case** — namespace slugs, module and page and chart and
  TAQ handles, and every module field name. A hyphen is the subtraction
  operator wherever an identifier is parsed, so `close-date` lexes as `close`
  minus `date`.
- Good agent-built systems get harvested into fixtures:
  `server_cli export compose-namespace <handle>` (see `common.sh` for
  `server_cli`).

## Your own space: `worktree.sh`

One task, one checkout, one server, one webapp, one database. Nothing a
worktree does reaches another session, and nothing another session does can
change what it is testing.

```
worktree.sh new  NAME [--base REF]   checkout + DB clone + ports + env files
worktree.sh up   [NAME]              start its server and webapp
worktree.sh down [NAME] [--force]    stop them
worktree.sh list                     every slot and what is running
worktree.sh land NAME [--keep]       rebase onto main, run ci.sh + go-gate.sh, merge, remove
worktree.sh gc   [--reap]            find abandoned worktrees and databases
worktree.sh rm   NAME                stop, drop the DB, remove the checkout
```

Ports come from the slot, so two worktrees cannot collide — API `+slot*100`
and vite `+slot`, counted off whatever the primary itself serves rather than
off a fixed number. The primary is slot 0 and is never reassigned. `new` writes
`server/.env`, `public/config.js`, `.env.local` (the vite port) and `.env.e2e`
pointed at those ports; all four are gitignored, so nothing shows up in the
worktree's `git status`, and they are what `stack.sh` reads back — so a
worktree needs no `make setup` and no `HUMAN_API` in its environment.

The whole flow works in there — unit tests, API, browser, and e2e. Playwright
reads `E2E_BASE_URL` from the worktree's `.env.e2e`, so `npx playwright test`
run from the worktree hits the worktree.

### Nothing cleans itself up

Closing a tab reaps none of this. The checkout, branch, database and slot all
survive, and the servers are their own process group, so they outlive the
terminal too. Only `rm` and `land` remove anything, and a session that ends
mid-task calls neither.

`worktree.sh gc` is what finds the leftovers — an entry whose checkout is gone,
a database no entry claims, a worktree that is clean and fully merged and
serving nothing. It reports; `--reap` removes. A worktree holding uncommitted
work or unmerged commits is reported in full and never touched: that work
exists nowhere else.

### Getting the work onto main

A worktree commits to its **own branch**, never to main. `land` is the whole
sequence: rebase onto current main, run `ci.sh` and `go-gate.sh` on the
rebased branch, merge fast-forward, remove the worktree.

It is mostly refusals, and deliberately so — main lives in the primary's
working tree, which usually holds another session's uncommitted work. `land`
stops before touching anything if the worktree is dirty, if there is nothing to
land, if the branch does not rebase cleanly, **if the primary has
uncommitted changes in a file the branch also touches**, or **if the rebased
branch fails `ci.sh`**: every step of `.github/workflows/checks.yml` (lint,
format, typecheck and unit tests of `lib/js`, `lib/vue` and the webapp), jobs
side by side as on GitHub, about two and a half minutes. `ci.sh [CHECKOUT]` runs
the same on its own, logs in `.state/ci/<checkout>/`; it skips a job that
declares `services:`, the server job, which runs the whole Go set on
PostgreSQL on GitHub only. It also refuses **if the rebased branch fails
`go-gate.sh`**: `go test` on the Go packages whose `.go` files the branch
changes, plus `./tests/...`, on in-memory SQLite with the Go test cache kept;
a branch that changes nothing under `server/` or `locale/` skips it.
`go-gate.sh CHECKOUT [BASE]` runs it on its own and names the failing packages
and tests, log in `.state/go-gate/<checkout>.log`; `go-gate.sh --packages ROOT`
prints the packages for a file list on stdin. `--keep` merges but leaves the
worktree running, for landing an increment and carrying on.

An agent lands verified, committed work itself when it judges it ready, and
says so. A refusal is always reported, never worked around.

If you `rm` before landing, the branch survives with your commits and `rm`
says so, with the command to merge it.

What catches people out:

- **A worktree checks out HEAD.** Uncommitted work in the primary does not come
  with it. `new` warns and names the count.
- **First `up` is minutes, not seconds** — `pnpm install` and a Go build. After
  that it is seconds.
- **Do not pipe `up` into `tail` or `head`.** The server it starts keeps the
  pipe open, so the pipeline never ends and anything chained after it never
  runs. Redirect to a file instead.
- **The server rebuilds and restarts itself**, here as on the primary. Judge by
  the process start time, as on the primary. `touch` on a `.go` file does not
  restart it; to check what survives a restart, `worktree.sh down` then `up`.
- **The shared token works against every worktree** — same JWT secret, and the
  cloned DB has the same user IDs. No re-bootstrap for the API.
- **A browser login to a fresh worktree can be refused** ("invalid username and
  password combination") while the token works. `bootstrap.sh` run from the
  worktree resets `agent@local.dev`'s password in its database to `.state/`'s.
  The primary can drift the same way (`page.waitForURL` timeout from
  `dev_ui_verify`); `bootstrap.sh` from the primary is the same fix. It prints
  `read-only login ready` for `agent-ro` even when the server refuses that
  password as not secure enough, so an `agent-ro` login that still fails needs
  its password set by hand, on that checkout's database only.
- **`dev_ui_verify` takes no worktree argument.** It drives the webapp named in
  the `.env.e2e` of the checkout its MCP server was started from — the primary,
  for a session launched there. Against a worktree, run
  `node dev/mcp/uiverify.mjs` with `baseURL` in its JSON argument;
  `npx playwright test` run from the worktree already reads the worktree's own
  `.env.e2e`.
- **`up` also starts Corredor** when the checkout has `corredor/`: on the
  slot's gRPC port (API port + 50000), before the server, with
  `CORREDOR_ENABLED=true` and `CORREDOR_ADDR` written into the slot's
  `server/.env`. It mounts `dev/fixtures/corredor` (scripts against the
  `agent-sandbox` namespace — seed it) plus `corredor/usr/*`; log at
  `.run/corredor.log`. `down` stops it last.
- **`rm` refuses while the checkout is dirty.** It will not discard your work.
- **A worktree needs no `cleanup.sh`** — `rm` drops its whole database, so
  nothing it created can outlive it.
- **`rm` hands the checkout's open todo to the global pool**, so the queue is
  the one thing it does not take with it.

## Does a skill still work?

A skill is text under `server/system/agentic/skills/library/`, embedded into the
server and handed to an assistant by `system_skill_lookup`. It is held to the
code by tests, never by running a model: `server/system/agentic/skills` checks
the frontmatter and body shape, and `server/tests/mcp` checks that every
trigger is a registered tool and that every block option a skill shows exists.
After changing a skill, run both and read the skill against the tool
descriptions it names; the server embeds skills at build time and the watcher
rebuilds on `.go` writes only, so rebuild before checking it live.

## Deferred work: `backlog.sh`

The queue of things a task decided not to do, so they survive the turn that
found them. It has two tiers, and which one an item lands in is the whole
design.

```
backlog.sh add TEXT [--why W] [--files F,F] [--task T] [--global]
backlog.sh promote ID                       local → global
backlog.sh list [--global|--both|--orphaned] [--closed] [--files F]
backlog.sh show ID
backlog.sh done ID [--note N]   /   backlog.sh drop ID [--note N]
backlog.sh claim ID [--steal]   /   backlog.sh unclaim ID
```

**Local is this checkout's todo.** An item belongs there when doing it would
change a file the current task is already changing, or when it follows
directly from that change. `list` with no flags shows exactly that, and it is
what triage and the end of a task read.

**Everything else is `--global`.** A real defect found while looking at
something else is filed, named in the report, and then out of the way. The
pool is read when somebody asks for it — `list --global`.

The two tiers are one file, so nothing is lost by filing globally; it is only
not put in front of the next turn.

**A worktree owns its local items**, so the queue survives the session that
opened the checkout, and `worktree.sh rm` promotes what is still open rather
than dropping it with the directory. On the primary there is no such boundary,
so the owner is the session.

Every scope the current script did not write is global: the old shared pool,
and the per-session items from before the tiers. `--orphaned` is the recovery
path for local items whose worktree is gone or whose session ended.

It lives in the shared `.state`, which every worktree symlinks, so both tiers
are one file for every session on this machine. Append-only JSONL: two sessions
writing at once interleave lines rather than corrupting each other, and closing
an item is another append, not a rewrite.

Each item records where it came from — the task, the session, the commit HEAD
was on. `--files` is what makes it findable later, and `list --global --files
<path>` is the deliberate check for whether anyone deferred something where you
are about to work.

**A claim says who is working an item**, so two sessions do not fix the same
bug. `claim` refuses an item a live checkout already holds; a claim held by a
removed worktree or an ended session lapses on its own. `board.sh` shows each
claim next to its checkout.

## Who else is working: `board.sh`

The work open on this machine right now: every checkout, the session driving
it, what it changes and where that overlaps yours — plus issues raised for
everybody, and mail. It holds live work only; nothing on it is history.

```
board.sh [--json] [--fresh]                 every checkout, its session, overlaps
board.sh set --task T [--files G,G]         declare your task and files
board.sh done                               take the declaration off the board
board.sh issue TEXT [--ttl 4h]  /  resolve ID      something is wrong for everyone
board.sh send TO TEXT  /  inbox [--all]     mail a worktree or session by name
board.sh prune  /  forget WORKTREE          drop what nothing can show any more
```

**What a checkout changes is read from git**, not reported: a worktree's
commits since main plus its uncommitted files, the primary's uncommitted files.
It is kept per commit, so a branch stacked on another shows `shares N commits`
rather than an overlap on every file the two have in common.

**A declaration belongs to the work, not the session.** A worktree has one,
kept while the worktree exists, whoever drives it. The primary has one row per
session, shown while that session runs and back on `--resume`. `done` — or a
`set` whose task starts with "Done" — takes it off; declare again when the
session takes up something new. The first edit by a session with nothing
declared for that checkout adds one note asking it to.

**Which session drives a worktree** is the one that made it (the registry's
`session`) or the last to `set` it, named the way `ListAgents` names it — read
from `~/.claude/sessions/<pid>.json`, which also says whether it still runs. A
worktree no running session drives is **idle**: listed apart with its open
task, how long it has been quiet and what it still holds (commits main lacks
by patch, uncommitted files), and never compared for overlaps or warned about.

**Three hooks in `.claude/settings.json` put this in front of every session.**
Session start prunes, reaps and prints the board; each prompt prints it again
only when a peer's task, declared files, overlap with yours, claims, the idle
list or the issue list changed, and delivers unread mail once; an edit to a
file a peer changes or declared adds one warning to the context. Nothing
blocks — conflicts are settled at `land`.

**What cleans itself up.** `worktree.sh rm` (and so `land`) forgets the
worktree's declaration, caches and mail. Session start runs `prune` — entries
of worktrees no longer registered, closed issues, and an ended session's row,
inbox and seen state once 7 days have passed without a resume — then reaps,
through `worktree.sh rm` in the background, each idle worktree that holds
nothing: over an hour old, clean, no commits ahead of main, not serving, and
with no open task unless quiet for 2 days. `.state/board/reap.log` says what
went.

**Messaging:** `SendMessage` reaches a running peer at once. `board.sh send`
is the durable form — to a worktree name, or a session name whose session
has ended — delivered by the prompt hook to whoever drives it next.

All of it is under the shared `.state/board`. Hooks reuse a checkout's git
read for 30 s, so the board can trail a peer's last edit by that much.

## State

`.state/` (gitignored): client secret, cached token, the backlog, and the
worktree registry. Delete the secret and token any time; `bootstrap.sh`
regenerates them.

Scratch inside it is **per session** — `.state/sessions/<session>/` holds
screenshots, browser storage and drive output. A fixed name there means a peer
session's screenshot arrives under your filename, which has happened.

A worktree's `dev/agent/.state` is a **symlink** to the primary's, so token,
ledger and backlog are shared while scratch stays split. That is why
`dev/agent/.gitignore` says `.state` and not `.state/` — a trailing slash
matches directories only, and git sees a symlink as a file.
