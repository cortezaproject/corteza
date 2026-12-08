---
name: dev-task
description: The workflow for any piece of work, one-liners included — triage, write the task, scout, clarify, investigate, clarify again, implement, verify independently, present, commit — driven by the human-dev MCP tools. Hands over to /intent-task when locked or WIP ground is involved.
---

# /dev-task

The procedure for taking a piece of work from a sentence to something landed.
AGENTS.md's conventions apply throughout and are not restated here.

Four rules govern everything below:

- **Questions are for decisions, not status.** Ask when two readings of the task
  would produce materially different work; never "shall I proceed". An offer the
  human cannot act on buys a round trip that decides nothing.
- **Nothing is true because a report said so** — not a subagent's transcript, a
  green test, a gotcha, a backlog entry, or your own earlier reasoning. Claims
  get re-run.
- **A statement about what the software does needs the file open** — not the
  call site skimmed, the function's name read, or a note about it repeated.
- **Every turn reports in the standard block, and every open thing is asked** —
  scouting and verification turns included.
- **No implementation before the go-ahead.** Investigation ends in a plan the
  human approves (step 7); the first edit is never in the same turn as the
  last finding.

**In a worktree, pass `worktree: <name>` to every repo-acting tool** —
`dev_branch_status`, `dev_test_run`, `dev_format_run`, `dev_intent_check`,
`dev_intent_governing`, `dev_intent_affected`, `dev_commit_create`. The server
is one process per session rooted at the checkout it was launched from, so
without the argument a tool reports on the primary while you are editing a
worktree: green tests for a tree you did not change, and a commit on the wrong
branch, both reporting success. If a tool is not available, the server is not
connected — tell the human to restart their MCP client, and fall back to the
shell equivalents (`git status`, `go test`, `gofmt`).

## How to report

**The format is `.claude/reporting.md`**: read it before your first report and
follow it verbatim. Count steps out of 10 and name what is running:
`ordinary · step 5/10 · investigating`.

- **Steps 4 and 6 are interview rounds by name.** If one turns up nothing worth
  asking, say so in `❓ OPEN` and move on; never invent a question, never skip
  the round silently.
- **`🔍 FOUND` carries step 5's three checks** — contracts, baseline, prior art
  — including the ones that came back empty.
- **`🔍 FOUND` carries the contract verbatim** when a locked contract or WIP
  marker is in scope. A contract restated in your own words has stopped being
  the contract.
- **`📊 CONFIDENCE` is graded against the step-6 criteria.** Criteria unchecked
  means Medium at best, and so does a test never broken to prove it asserts.
- **`⚠️ NOT DONE` holds the second problem** you found and did not fold in,
  queued per AGENTS.md § Deferred work.

## 0. Triage — pick a lane, say which

State the lane in one line and proceed; the human can override in one word.

| Lane            | When                                                                                      | Flow                                                                                                           |
| --------------- | ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| **trivial**     | Typo, rename, a one-liner whose cause is already known and whose blast radius is one file | Contracts + baseline → implement → verify → commit, no plan gate, no questions unless the ask has two readings |
| **ordinary**    | A bug with a clear cause, or a small addition to an existing pattern                      | Scout → reproduce → **one** question round → **plan gate** → implement → verify → present                      |
| **substantial** | New surface, unclear cause, several files, or anything touching a contract                | The full flow below                                                                                            |

Under-triaging is the dangerous direction: if scouting turns up a locked
contract or a second cause, re-triage upward and say so.

**Claim a space** (AGENTS.md § Task isolation): **substantial** → always a
worktree; **ordinary** → when it needs the server or e2e, or the primary is
dirty with work that is not yours; **trivial** → the primary. A worktree checks
out HEAD, and its first `up` takes minutes.

**Declare it on the board**: `dev/agent/board.sh set --task "<outcome in one
line>" --files <globs>` — the files you expect to change, before you have
changed them. A peer's edit hook warns on those from now on, and the board
shows the task next to your session; `board.sh done` takes it off once
nothing is open. Read what the start hook printed: a peer
already in your files, or an issue somebody raised, changes the plan before it
is made. A bug from the pool gets `backlog.sh claim <id>`.

**Orient**: `dev_branch_status` — branch, base, how far ahead, what is already
dirty. A tree holding unrelated changes decides whether you can commit staged
files or must name paths explicitly to keep the commit atomic.

**Read the todo**: `dev/agent/backlog.sh list` — this checkout's own items. An
item there is the task or a piece of it; say which in `🔍 FOUND`. The global
pool is read only when the human asks.

## 1. Write the task

Two sentences each: **Outcome** (what is true when done, in the product's
terms), **Non-goals**, **Unknowns** (these seed the first question round). If
the human wrote the task, restate it this way and let them correct it.

## 2. Scout — shallow, and bounded

Enough context to ask good questions, not enough to form a plan. A few files,
the obvious entry points, whatever the human named; stop when you can ask a
sharper question than five minutes ago. Read `server/` and `lib/` before
`client/web/unify` — the app usually inherits what the lower layer decided.
`Explore` or a read-only subagent may cover breadth.

## 3. Reproduce it — before you have a theory

**Required for a defect, before the questions.** Make it fail at the layer the
user hit it: API and service behaviour through `dev/agent/api.sh` or MCP,
anything clicked through the browser, logic in between through a unit test — an
MCP-green result says nothing about a frontend defect. Check
`dev_server_status` first. Failing to reproduce is a result: ask what the human
was doing. Keep the reproduction; step 9 re-runs it.

## 4. Clarify round one — what are we building

Questions that change **what** gets built: scope, behaviour, which reading is
meant, what done looks like. Not implementation.

## 5. Investigate properly

Go deep on the clarified task. Three checks are mandatory:

1. **Contracts** — `dev_intent_governing` on the files you expect to touch.
   Read what it returns verbatim; do not skim it. A locked contract in scope
   means stop: it is an intent change, it moves to `/intent-task`. A WIP marker
   means ask before building on it. `covers: governs` binds the file directly;
   `covers: area-context` is the area's constitution and its contracts still
   hold. "No intent doc governs this path" is a real answer, not a failure.
2. **Baseline** — `dev_test_run` on every suite step 9 will run, e2e included,
   before editing. Breakage already there is not yours to debug, and you cannot
   tell it from your own once you have edited.
3. **Prior art** — solved, half-solved or deliberately not solved nearby: a
   `@todo`, a brief, a comment explaining why not, the git history.

Read-only subagents may fan out here, each with a specific question.

## 6. Clarify round two — how, and how we will know

Questions that change **how**: approach, trade-offs, anything surprising from
step 5. A UX change still open here is drawn, not described: publish the
Artifact page (AGENTS.md § Conventions, CLAUDE.md) and take the pick on it;
the plan waits for the pick. End by agreeing **done-criteria**: which test, which live check, what
the failure would look like if it were still broken. Write them in the reply —
they are step 9's contract.

## 7. Plan — and wait for the go-ahead

**The gate between finding out and changing things; ordinary and substantial
lanes never skip it.** One turn, in the standard block, that puts the whole
picture in front of the human before the first edit:

- **`🔍 FOUND`** — what the investigation established, the step-5 checks, the
  reproduction, and what the two question rounds decided.
- **The plan** — the files to touch, by layer (`server/`, `lib/`, then the
  app), what each change does, and what stays as it is; the UX option
  picked, by its option name; the step-6 done-criteria repeated as written.
- **`➡️ NEXT`** — the go-ahead, asked through `AskUserQuestion`: approve as
  written, or change it. Options carry their cost. A plan the human reshapes
  comes back as a new step-7 turn; one that is approved is set in stone until
  step 9 breaks it.

Findings from an audit are planned one group at a time: a plan gate per
group, and new findings asked at each boundary.

The turn ends there. Nothing is edited, formatted or committed until the
answer arrives. Discovery that ran ahead (a subagent's survey, a helper
written while scouting) is listed in `🔧 CHANGED` and counts as part of the
plan, not as work done.

## 8. Implement

Ordinary Read/Edit, in the main context by default. Edit at the layer that
owns the concept: `server/` and `lib/` are the source of truth and the app
imports them one-way, so check upstream for an existing rule before writing one
in `client/web/unify`. Do what was asked: a second, real problem is finished
after the first, or queued and named in `⚠️ NOT DONE` — never folded in
silently.

Fan out to subagents only when the work splits into slices on disjoint files,
each describable in a precise brief that says what is already known to be
wrong; anything needing judgement, or on locked/WIP ground, stays in the main
context. Require the standard block back from each, and take their grade one
step down until you re-run their claims. After a fan-out, read the diffs together and factor what duplicated.

## 9. Verify — re-run the claims

- **Re-run the step-3 reproduction against the fix**, in the same environment,
  after proving that environment runs the fix (`dev_server_status` `wait`; in a
  worktree, the server's start time against your edit).
- **Run the checks in this order**, since each can invalidate the next:
  1. `dev_test_run` on the touched package — failures only; green is one line.
  2. `dev_format_run` with no arguments formats what you changed. **Never
     format a directory**: it sweeps up files already unformatted.
  3. `dev_intent_check` — reconcile the docs under `yours`; leave the
     repo's baseline alone.
  4. `dev_intent_affected` — run its `unitTests` and its e2e specs; naming them
     and stopping is not verification. The list comes off the dependency graph:
     it names specs that only import something nearby and can miss the one
     that drives the changed screen. In the primary a peer's rebuild fails a
     spec exactly like a regression; re-run against a settled server first.
- **Prove the test has teeth.** Break what it covers — revert the fix, flip a
  condition — watch the suite fail, put it back. A test that logs instead of
  asserting reports `passed: true`; "it passed first time" is a question.
- **Check the step-6 criteria one at a time, out loud.**
- **Verify at the layer the bug lives in**, e2e included; handing a list of
  specs to the human is not verification.
- **A late failure costs one spec, not the set**: revert your files, re-run
  that spec alone, restore. A spec that still fails and cannot be reached from
  the change is its own task, named in `⚠️ NOT DONE`.
- For substantial work, consider a cold adversarial pass by a fresh agent.
- **While a design is still being iterated with the human**, a tweak is
  checked by screenshot only; nothing is committed, and the suites run once,
  after the human confirms. Show the screenshot and wait; never ask whether it
  looks good.

Anything that fails goes back to step 8 or further.

## 10. Present, and record what surprised you

- **The full block.** Failures and skipped work go in `⚠️ NOT DONE` with their
  output; a task that half worked reports as one.
- **Queue what you are not doing** before writing the report (AGENTS.md
  § Deferred work).
- **Stage the demo** (`.claude/reporting.md` § The demo) whenever the change
  has a surface the human can see: a deep link opened through `dev_ui_verify`,
  the data it shows, the steps, and — given a yes to demo screenshots this
  session, asked the first time a demo has one — the screenshot opened with
  `dev/agent/open-shot.sh`.
- **Remove what you created**: `dev/agent/cleanup.sh` or `dev_fixture_cleanup`
  for the ledger, by hand for anything else; `worktree.sh rm` drops a
  worktree's whole database. Data the demo shows stays until the human has
  seen it; offer its cleanup in `➡️ NEXT`.
- **Write down what surprised you**, in the repo (`dev/gotchas/`), where the
  next session finds it — and correct an entry that turned out wrong.

**In a worktree, landing is the agent's call.** Once the work is verified and
committed, `dev/agent/ci.sh <worktree path>` runs what GitHub's checks run;
the branch is landed, or offered for landing, only once that is green, and a
red step is fixed first. Then `worktree.sh land <name>`, which runs the checks
again on the rebased branch, and say so in `🔧 CHANGED`. `land` refuses →
report its reason verbatim and stop.

**Once the work has landed, its claude.ai pages are asked about**: on
`worktree.sh land`, or the last commit of a task on the primary. List the
pages this task published — the publish results in the conversation, else
`Artifact` `list` back to the task's start — and ask about each in
`AskUserQuestion`, one question per page, Delete or Keep, saying what the
page holds. Delete the picked ones with `Artifact` `delete`. A handoff page,
and a page a memory note or a handoff links, is kept and not asked about. A
worktree removed without landing keeps its pages: list them and offer their
deletion in `➡️ NEXT`.

**Once the task is fully finished**, read `backlog.sh list` and offer its items
as options in `➡️ NEXT`; never pick one for the human or reach into the global
pool.

Loop when needed: new information → step 5; the plan was wrong → step 6 and
a fresh step 7; the task was wrong → step 1. The step-6 criteria bound the loop; if they keep
moving, the task is changing — go back to step 1 openly.

## Committing

AGENTS.md § Commit convention, through `dev_commit_create` — it enforces the
mechanical half (message shape, no AI attribution, formatting before staging)
and warns on the rest. **Verified** means step 9 happened, teeth included;
**nothing open** means the report raises nothing you then act on. Work the
human is still reshaping is not done however green it is. If the human asks
for a commit anyway, say plainly what is still open in `⚠️ NOT DONE`, then do
as they asked.
