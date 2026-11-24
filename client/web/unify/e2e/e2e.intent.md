---
kind: folder
covers: recursive
owner: fe
depends-on: []
touched-by:
  - client/web/unify/playwright.config.ts
tests: []
---

# E2E suite (Playwright)

## Intention

Browser-level verification of the intent docs' UX contracts. Specs mirror the
section tree (`e2e/sections/<section>/…`) so every intent doc's `tests:` field
can point at the spec covering its screen; `intent affected` maps changed files
to the specs to run.

## Contract

- Specs attach to a running dev stack (`E2E_BASE_URL`, default localhost:5173)
  — they never seed anything, and must tolerate existing dev data
  (skip, don't fail, when required data is absent). The stack must run with
  `AUTH_REQUEST_RATE_LIMIT=0`: full-suite runs trip the default 60/min per-IP
  auth limit (every fresh context does an oauth roundtrip) and fail on blank
  429 pages.
- Specs that create data use an `e2e-` name prefix and delete what they
  created in teardown hooks (hooks, not tests — a failing test inside a
  serial block skips the remaining tests but hooks still run).
- Auth: `auth.setup.ts` logs in once via the real auth form (credentials from
  gitignored `.env.e2e`), so a stack that signs nobody in fails before any
  spec. Each worker then signs the e2e administrator in for itself and keeps
  its own login session: contexts of one session that sign in at the same
  moment break each other.
- Specs import `test` from `fixtures.ts`: the e2e administrator's API is one
  app booted per worker, and a member signs in on the auth form without
  loading the webapp. A spec never boots the app only to reach the API.
- The shared data can hold a reminder falling due for the e2e user, whose
  toast drops over the topbar: every spec's page closes a reminder's toast in
  its way (`closeReminders`, off only in the reminders spec), which only hides
  it in that page. Another toast in the way is closed with
  `closeToastsInTheWay`.
- The login step leaves the e2e administrator as one of a used instance has
  it: their own Home set to none (a run stopped inside the Home application
  spec cannot redirect the next), the first-run setup guide closed, and the
  Workflows application, which a new instance ships switched off, on.
- Two ways to run, one config. Named specs run on the checkout's dev server
  and data with one worker. The whole suite (`make e2e`, `dev_e2e_run` `all`)
  runs through `dev/agent/e2e-stack.sh`: the checkout's working tree, built,
  on a stack of its own — an empty database the API provisions, Corredor,
  federation on — with four workers (`E2E_WORKERS`) against a build of the
  webapp. Nothing of the checkout's own server or data is used.
- The whole suite's database holds what a new instance does, the e2e
  administrator, and the `agent-sandbox` fixture the Corredor fixture scripts
  work on. Everything else a spec needs it creates and removes itself.
- A spec that needs a service (Corredor, federation, the profiler, the PDF
  renderer) gates on it with `needs`: skipped in a named run, a failure in the
  whole suite, which starts them all. The PDF renderer is the exception: a
  container the stack does not own, whose tests are skipped, with a warning,
  when it is not running and docker cannot start it.
- Spec files run beside each other; a file's tests run in order on one
  worker. The stack's data is shared, so a spec names what it creates
  uniquely per run and asserts only on that. A spec that must assert on data
  every spec writes to (the instance's event log) is listed in `ALONE` in
  the config and runs after the rest, by itself. Specs that share something
  only one may work on at a time run one at a time, each group its own
  project beside the rest: messaging (one live list of the e2e user's, the
  room list) and the Corredor specs (the fixture's few contacts).
- No retries: a spec that fails beside others is fixed or listed in `ALONE`.
- A spec asserts the CONTRACT of a screen (what its intent doc locks), not
  implementation details — prefer roles/labels over CSS internals.

## When changing this

- New specs must be referenced from the `tests:` field of the intent doc(s)
  they verify — an unreferenced spec is invisible to `intent affected`.
- CI cannot run these yet (no boot/seed story) — see .intent/TODO.md.
- The `corredor-*` specs need more than a stack: Corredor must be serving
  `dev/fixtures/corredor` (what `worktree.sh up` starts) and the `agent-sandbox`
  fixture must be seeded. Each gates on the admin script inventory and skips
  with the command that fixes it, so a checkout without Corredor reports
  skipped rather than broken.
