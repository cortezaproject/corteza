---
name: dev-task
description: The task-level workflow — triage, write the task, scout, clarify, investigate, clarify again, implement, verify independently, present. Use when starting any piece of work that is not a one-liner. Calls /dev-change for the per-change mechanics and /intent-task when locked or WIP ground is involved.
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

## How to report

**The format is `.claude/reporting.md`**: read it before your first report and
follow it verbatim. Count steps out of 9 and name what is running:
`ordinary · step 5/9 · investigating`.

- **Steps 4 and 6 are interview rounds by name.** If one turns up nothing worth
  asking, say so in `❓ OPEN` and move on; never invent a question, never skip
  the round silently.
- **`🔍 FOUND` carries step 5's three checks** — contracts, baseline, prior art
  — including the ones that came back empty.
- **`📊 CONFIDENCE` is graded against the step-6 criteria.** Criteria unchecked
  means Medium at best.

## 0. Triage — pick a lane, say which

State the lane in one line and proceed; the human can override in one word.

| Lane            | When                                                                                      | Flow                                                                      |
| --------------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| **trivial**     | Typo, rename, a one-liner whose cause is already known and whose blast radius is one file | → `/dev-change`, no questions                                             |
| **ordinary**    | A bug with a clear cause, or a small addition to an existing pattern                      | Scout → reproduce → **one** question round → implement → verify → present |
| **substantial** | New surface, unclear cause, several files, or anything touching a contract                | The full flow below                                                       |

Under-triaging is the dangerous direction: if scouting turns up a locked
contract or a second cause, re-triage upward and say so.

**Claim a space** (AGENTS.md § Task isolation): **substantial** → always a
worktree; **ordinary** → when it needs the server or e2e, or the primary is
dirty with work that is not yours; **trivial** → the primary. A worktree checks
out HEAD, and its first `up` takes minutes.

**Declare it on the board**: `dev/agent/board.sh set --task "<outcome in one
line>" --files <globs>` — the files you expect to change, before you have
changed them. A peer's edit hook warns on those from now on, and the board
shows the task next to your session. Read what the start hook printed: a peer
already in your files, or an issue somebody raised, changes the plan before it
is made. A bug from the pool gets `backlog.sh claim <id>`.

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
was doing. Keep the reproduction; step 8 re-runs it.

## 4. Clarify round one — what are we building

Questions that change **what** gets built: scope, behaviour, which reading is
meant, what done looks like. Not implementation.

## 5. Investigate properly

Go deep on the clarified task. Three checks are mandatory:

1. **Contracts** — `dev_intent_governing` on the files you expect to touch. A
   locked contract in scope means stop: it is an intent change, it moves to
   `/intent-task`. A WIP marker means ask before building on it.
2. **Baseline** — every suite step 8 will run, e2e included, before editing.
3. **Prior art** — solved, half-solved or deliberately not solved nearby: a
   `@todo`, a brief, a comment explaining why not, the git history.

Read-only subagents may fan out here, each with a specific question.

## 6. Clarify round two — how, and how we will know

Questions that change **how**: approach, trade-offs, anything surprising from
step 5. End by agreeing **done-criteria**: which test, which live check, what
the failure would look like if it were still broken. Write them in the reply —
they are step 8's contract.

## 7. Implement

Main context by default, through `/dev-change`. Fan out to subagents only when
the work splits into slices on disjoint files, each describable in a precise
brief that says what is already known to be wrong; anything needing judgement,
or on locked/WIP ground, stays in the main context. Require the standard block
back from each, and take their grade one step down until you re-run their
claims. After a fan-out, read the diffs together and factor what duplicated.

## 8. Verify — re-run the claims

- **Re-run the step-3 reproduction against the fix**, in the same environment,
  after proving that environment runs the fix (`dev_server_status` `wait`; in a
  worktree, the server's start time against your edit).
- **Run `/dev-change` steps 5–6**: tests, format, intent drift, affected specs,
  teeth.
- **Check the step-6 criteria one at a time, out loud.**
- **Verify at the layer the bug lives in**, e2e included; handing a list of
  specs to the human is not verification.
- **A late failure costs one spec, not the set**: revert your files, re-run
  that spec alone, restore. A spec that still fails and cannot be reached from
  the change is its own task, named in `⚠️ NOT DONE`.
- For substantial work, consider a cold adversarial pass by a fresh agent.

Anything that fails goes back to step 7 or further.

## 9. Present, and record what surprised you

- **The full block.** Failures and skipped work go in `⚠️ NOT DONE` with their
  output; a task that half worked reports as one.
- **Queue what you are not doing** before writing the report (AGENTS.md
  § Deferred work).
- **Stage the demo** (`.claude/reporting.md` § The demo) whenever the change
  has a surface the human can see: a deep link opened through `dev_ui_verify`,
  the data it shows, the steps, the screenshot.
- **Remove what you created**: `dev/agent/cleanup.sh` or `dev_fixture_cleanup`
  for the ledger, by hand for anything else; `worktree.sh rm` drops a
  worktree's whole database. Data the demo shows stays until the human has
  seen it; offer its cleanup in `➡️ NEXT`.
- **Write down what surprised you**, in the repo (`dev/gotchas/`), where the
  next session finds it — and correct an entry that turned out wrong.

**In a worktree, the grade decides whether landing is a question.** High with
every step-6 criterion checked → `worktree.sh land <name>` and say so in
`🔧 CHANGED`. Medium or Low → offer it in the interview. `land` refuses → report
its reason verbatim and stop.

**Once the task is fully finished**, read `backlog.sh list` and offer its items
as options in `➡️ NEXT`; never pick one for the human or reach into the global
pool.

Loop when needed: new information → step 5; the plan was wrong → step 6; the
task was wrong → step 1. The step-6 criteria bound the loop; if they keep
moving, the task is changing — go back to step 1 openly.

## Committing

AGENTS.md § Commit convention, through `dev_commit_create`. **Verified** means
step 8 happened; **nothing open** means the report raises nothing you then act
on. Work the human is still reshaping is not done however green it is.
