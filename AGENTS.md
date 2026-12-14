# Working in this repo

The rules for any coding agent in this checkout. Tool-specific notes for Claude
Code are in `CLAUDE.md`, which imports this file.

## Intent system (opt-in)

The intent system (`.intent/SPEC.md`, `*.intent.md` contract docs) is
**opt-in**: it applies only when the human asks for an intent-governed change or
a drift audit. When not opted in, do not edit `*.intent.md` files or run intent
tooling. `node .intent/intent.mjs check` fails on the baseline and is not run
in CI; `check --changed` is the scoped form.

## Dev server & agent toolkit

- To call the local dev API (verify implementations, inspect data): use
  `dev/agent/` — `smoke.sh` first, `shape.sh compose/record update` for a
  call's method, path, params and traps, then `api.sh METHOD PATH`. Setup:
  `bootstrap.sh` (idempotent). Reference: `dev/agent/README.md`.
- **Start what is down; restart only your own task's dev server.** The
  servers of the worktree your task works in are yours:
  `dev/agent/worktree.sh down <name>` then `up <name>` when one is stale or
  misbehaving. A server that is not running anywhere — the primary's vite or
  `make watch`, the `gotenberg` container — start it when the task or its demo
  needs it, detached so it outlives the turn, and say so in the report. One
  that is running — the primary's, another worktree's — may be another
  session's: never stop or restart it; say what is wrong and let the human
  relaunch it.
- **Other sessions are on the board**: `dev/agent/board.sh` shows every
  checkout, the session driving it, its task and where its files overlap yours;
  hooks print it at session start and when it changes, and warn on an edit to
  a peer's file. Declare your task with `board.sh set`, raise a machine-wide
  problem with `board.sh issue`, message a peer with `SendMessage` (live) or
  `board.sh send` (durable).
- **Non-obvious behaviour by area lives in `dev/gotchas/`** (server, compose,
  TAQ, agentic, project, frontend, dev-toolkit, intent). Read the area file
  before working in it; add an entry when something cost a turn. `docs/` is the
  product documentation for people who use, deploy or configure @Human; nothing
  developer-facing goes there.
- Test data: versioned fixtures in `dev/fixtures/`; `dev/agent/seed.sh` /
  `cleanup.sh`. Pages/charts are built via `dev/agent/pagebuild.py` (never
  via envoy YAML — block refs don't resolve).
- **Only `dev/agent/api.sh`, `dev/agent/mcp.py` and this checkout's own MCP
  server reach the local dev server.** Any other MCP server offering @Human
  tools is a remote instance: it writes to somebody's live data, and nothing it
  creates is in the cleanup ledger. Use one only when the remote instance is
  the point.
- `api.sh` and `mcp.py` record the **namespaces** a session creates in
  `dev/agent/.state/created.jsonl`, and `cleanup.sh` deletes only what that
  ledger holds for the current session. Anything else you create (a user, a
  role, a workflow) is yours to delete by hand. No name prefix is needed or
  wanted; data the session did not create is off-limits, whatever it is called.
- **Testing is scripts and code.** Never build or propose a check that runs a
  model; a skill or a tool description is held to the code by a deterministic
  test and reviewed by hand.

## Conventions

- **Formatting**: prettier (FE) / gofmt (Go) on changed files only, after edits.
- **Comments** (code and templates): short, and about what the thing **is** —
  never why it changed. No "used to", no "now that", no dated rulings, no
  pointer to the decision that produced the line. History is git's job and
  rationale is the intent doc's; a comment earns its place only by saying
  something the code next to it cannot.
- **Task isolation**: a task that runs the server or spans files gets its own
  checkout, server, webapp and database — `dev/agent/worktree.sh new <name>`,
  then `up`/`down`/`rm`. The primary is slot 0 and is never reassigned.
- **Deferred work**: `dev/agent/backlog.sh add` queues anything left undone
  that should outlive the turn. An item is **local** — this checkout's todo —
  only when doing it would change a file the task is already changing.
  Everything else is `--global`: filed, named in the report, and read only when
  the human asks for the pool.
- **Questions**: a hand-back costs the human's turnaround, not yours — ~8 min
  median, more than a full e2e run. So never ask what you could have priced:
  every option carries its cost, its effort, and your confidence in that
  number. Batch questions into rounds rather than asking as things occur to you.
- **Commits**: see **[Commit convention](#commit-convention)** below — the one
  statement of it.
- **Teeth checks**: undo a mutation from a `.bak` copy you took first, never
  `git checkout <file>` (reverts your own edits to HEAD) or `git stash` (sweeps a
  peer session's in-flight files along with yours).
- **Editors open clean**: an editor for an existing resource must not start
  dirty. Resolve defaults for display (a computed with a fallback getter), never
  write them into the draft on load; only create forms may start dirty.
- **Visuals for the human**: a UX change is always drawn (the next rule) and
  never asked about. The demo screenshot is asked about once per session, the
  first time one would be made, and the answer — yes or no — holds for the
  rest of it. Screenshots taken to verify (`dev_ui_verify` as a check,
  `verify-ui.mjs`) are checks, not visuals, and are never asked about. A
  subagent never asks and never draws for the human: its brief carries the
  session's demo-screenshot answer, a brief that does not say means no, and a
  UX choice it meets goes back to the session that briefed it.
- **A UX change is drawn, not described**: anything that changes how a screen
  looks or behaves is drawn on a page the human opens before the plan is
  approved — today's screen as a screenshot, then each option as a mockup in
  that screen's own look (its fonts, colours and controls, not grey boxes),
  with its trade-off and cost and the recommended one marked. One design is
  drawn the same way as several. The human picks on the page, and a picked
  option is everything its mockup draws. Never a text or ASCII mockup, in a
  question or anywhere else. Only a bug fix that leaves the look as it was has
  nothing to draw. Choices with no visible effect (scope, order, defaults)
  stay plain questions.
- **A visible demo opens its screenshot, given a yes**: when a report demos
  something that can be seen and the human said yes to demo screenshots,
  `dev/agent/open-shot.sh <png>...` puts the screenshot on the human's screen;
  without a yes the demo is the link and its steps. Only screenshots are
  opened: the webapp stays a link in the report, never a tab opened for the
  human.
- **Never truncate text, wrap it**: `whitespace-normal break-words` inside a
  bounded width, not Tailwind's `truncate`. An ellipsis hides exactly what
  distinguishes two similar options; dense ID or filename chips are the one
  arguable exception.
- **The product is @Human**, written so everywhere: interface text, emails,
  docs, prompts, comments, dev notes. In a webapp message it is
  `{'@'}Human` (vue-i18n reserves `@`), and a YAML or frontmatter value that
  starts with `@` is quoted. On GitHub a plain @Human links to the user of
  that name: issues, PRs, comments and release notes write `@<!-- -->Human`,
  and a commit message or a repo or org description, where the comment would
  show as typed, leaves the name out. Repo files keep @Human. The word
  meaning a person (oversight, dignity, review) keeps its plain form, listed
  in `dev/mcp/tools/brand-name.json`.
  `client/web/unify/src/brand-name.test.js` holds both, and
  `dev_commit_create` warns on a commit that adds either.
- **Square chips name a type, rounded pills a status or a scale**: what kind
  of thing something is (a field type, a record page's module, a kind) is a
  square `CTypeChip`; a state it is in (Hidden, Draft, Active, Enabled), or
  its place on a coloured scale (priority, severity, sensitivity level), is a
  rounded tone pill (`CPill`, `StatusPill` or a `rounded` Tag). Never one
  shape for both.
- **A card's top right is its status**: the one status every card in the
  register has (status, state, stage) sits top right in `CCard`'s `aside`,
  and a register without one leaves it empty. An item's ⋮ menu (`menu`)
  shares that spot: the status at rest, the ⋮ on hover or focus and while
  its menu is open (its button `aria-expanded`), both side by side on touch;
  without a status the ⋮ shows alone. The ⋮ holds the item's actions and
  ends with Permissions and Delete, as the rights and the version allow: a
  card passes them as `CCard` `items`, built by `useItemMenu`'s
  `registerMenu` (`recordsMenu` on `useRecords`), and its list row's last
  column draws the same list in a `CItemMenu`. `register-menus.test.js`
  fails an item card or row without it. The footer holds no buttons, save a
  register's rare primary action (Install, Update). The item's own facts sit
  bottom left: kind and counts as square chips, priority, severity and level
  as rounded tone pills.
- **A register item opens in the pane**: through `useOpenPanel`, and the
  toolbar's New opens a blank pane, its one way to start. A dialog only for
  an item edited outside the console (agents, chatbots, automations), one
  generated from choices (Comply submissions), and labels, which match
  Admin › Labels.
- **Register filters live in the Filter popover**: `RegisterToolbar`'s
  popover, with chips and Reset beneath; never an inline row of selects, even
  where a design draws one. A filter arriving through a link is a toolbar spec
  with its chip in that row. A register may show its most useful filter
  outside as a quick switch, picked per register; a quick switch shows labels
  without counts, the popover's options keep theirs. A scope for a whole shell
  (the Service Desk's project and version) is picked in the top bar only.
- **A list toolbar keeps `CResourceList`'s order**: the `#header` slot on the
  left; on the right the Filter button, then search last; active filters as
  chips above the table. Mockups too.
- **A project editor saves from its header**: a manual Save top right in the
  header card, the saved status beside it (`PanelHeader`; `projectPaneActions`
  with `SaveStatus` for a whole section). Never a bottom save bar, an
  unsaved-changes band or a Discard button. Leaving with edits goes through
  `useUnsavedGuard`; section tabs are `PanelTabs`.
- **One icon system**: every resource's icon comes from `ITEM_ICONS`, is set
  through `ItemTileInput` and stored as `icon` + `color`. No section-local
  list, picker or meta key, no guessing from a name. Nothing is written at
  creation: a resource starts with no icon, and where one is drawn without
  it, its kind's icon stands in, save on the item's own page: its header
  draws a tile only for an icon it has. Only the shipped applications come
  with one.
- **The built-in app icon is the same on both themes**: only the wordmark
  ships a dark twin; `IconLogoDark` has no default.
- **A read-only line says why**: the person's access ("Your access to this
  project lets you read …, but not change …"), never the right or role it
  would take. On a live or archived project version the shell's lock band is
  the only message.
- **Tests**: run the touched package's suite (e.g. `cd client/web/unify && npx
vitest run`) before committing behavior changes. Baseline every suite you will
  verify with, e2e included, **before** editing — a failure first seen
  afterwards costs a revert and a second run to attribute, and an e2e suite is
  minutes. When one does surface late, revert and re-run **that spec alone**;
  never the whole set twice.
- **i18n**: single merged `human-webapp` bundle — edit `locale/en/human-webapp/`;
  prefer verbose, explicit wording.
- **Codegen**: `make codegen` (server first, then lib). Never hand-edit
  generated files (`*.gen.*`, `lib/js/src/api-clients/`, `server/docs/*.yaml`,
  `docs/public/schemas/`, `docs/llms*.txt`); regenerate and commit.
- **Vocabulary**: TAQ = Trigger Action Query (never "Task Queue"); the glossary
  is `docs/get-started/glossary.md`.
- **Compose routes are frozen** — renames require redirects (see
  `sections/compose/compose.intent.md`).

## Commit convention

The whole rule lives here.

- **Author**: the human user. No `Co-Authored-By`, no generated-with line, no
  robot emoji, anywhere in the message.
- **Message**: one imperative subject, capitalised, under 72 characters, no
  trailing period — usually the whole message. A body is at most **one short
  sentence naming what changed**, for when the subject cannot hold it. Never
  prose, never the reasoning: why belongs in the intent doc, the diff shows
  what.
- **Atomic**: docs, bugfix and cleanup are separate commits. A product fix and
  a tooling fix are two commits even when made in one sitting. Name the files
  rather than sweeping the tree — it often holds someone else's in-flight edits.
- **History**: a task branch `worktree.sh new` made belongs to its session
  until it lands. Amend, squash, reorder or drop its commits so that each one
  that lands reads on its own, never below the base it was made from; or
  commit a correction as a fixup (`dev_commit_create` `fixup`), which
  `worktree.sh land` folds into the commit it names, and a commit its fixups
  cancel lands as nothing. Every other branch (`main`, `mailbox`, any branch
  others land on or branch from) is append-only, pushed or not; the one
  exception is amending your own last commit on `main` in the same turn,
  guarded by `[ "$(git rev-parse HEAD)" = "$EXPECT" ]`. A peer's commit, and
  one whose hash is already written anywhere (a report, a tracker, memory,
  the backlog), is never rewritten: a slip there gets a follow-up commit or a
  `git revert`.
- **Except intent**: `*.intent.md` and `.intent/intent.lock.json` go in the
  **same** commit as the code they govern, the way tests do. A doc states what
  its change made true, so splitting them leaves history self-contradicting.
  Reconcile the doc, `node .intent/intent.mjs sync <files>`, commit the lot.
- **Except translations**: `locale/` strings go in the **same** commit as the
  code that reads them. A commit adding a key nothing uses, or using a key it
  has not added, is broken at that commit.
- **Except generated references**: a change that moves `server/docs/*.yaml`,
  `docs/public/schemas/`, `docs/llms*.txt`, `TOOLS.md` or `mcp-tools.gen.md`
  carries the regenerated file in the same commit; a test fails otherwise.
- **When**: once the work is verified _and_ nothing about it is still open — no
  question waiting on the human, no doc flagged and left, no check named and
  skipped. Verified is not the same as finished, and a commit made over a live
  thread is one the next turn has to amend. Judge the scope: something
  unrelated that surfaced is the next task, not an open thread. Commit then,
  without being asked.
- **Never push, never touch the tracker.** A local commit is reversible;
  publishing is not. Pushes, PRs, and closing or commenting on an issue are the
  human's call, every time — a fix landing locally is not the issue's verdict,
  so don't ask about closing it either. Naming the issue a commit addresses is
  enough.

## Layout

- `client/web/unify` — the webapp (sections: home, agentic, workflow, taq,
  admin, compose, chatbot, project); `lib/vue` + `lib/js` — shared libraries
  (one-way dependency: apps import libs, never the reverse); `server` — Go
  backend (documented by intent docs, not enforced); `def/` — cue codegen
  sources; `dev/` — developer tooling and notes; `docs/` — the product site.
