---
name: dev-task
description: The task-level workflow — triage, write the task, scout, clarify, investigate, clarify again, implement, verify independently, present. Use when starting any piece of work that is not a one-liner. Calls /dev-change for the per-change mechanics and /intent-task when locked or WIP ground is involved.
---

# /dev-task

The procedure for taking a piece of work from a sentence to something landed.

Four rules govern everything below:

- **Questions are for decisions, not status.** Ask when two readings of the task
  would produce materially different work. Never ask "shall I proceed" — that is
  the human doing your job. `➡️ NEXT` follows the same test — offer the moves
  when there is something to weigh, name the next one when there is not.
  Options arrive priced — AGENTS.md § Conventions, Questions. An offer the human
  cannot act on buys a round trip that decides nothing.
- **Nothing is true because a report said so.** Not a subagent's transcript, not
  a green test, not your own earlier reasoning. Claims get re-run.
- **A statement about what the software does is a claim, and a claim needs the
  file open.** Not the call site skimmed, not the function's name read, not the
  argument list inferred from.
- **Every turn reports in the standard block, and every open thing is asked.**
  Not just the final one — a scouting turn and a verification turn report in the
  same eight sections, sized to what they have.

## How to report

**The format is `.claude/reporting.md`** — read it before your first report and
follow it verbatim: the status line, the eight sections in order, the five-bullet
cap, the confidence rubric, and the rule that anything needed from the human is
an `AskUserQuestion` rather than a sentence.

Count the status line's steps out of 9, and name the step by what it is doing:
`ordinary · step 5/9 · investigating`.

What this skill adds to it:

- **Steps 4 and 6 are interview rounds by name.** If a round turns up nothing
  worth asking, say so in `❓ OPEN` and move on — do not invent a question, and
  do not skip the round silently.
- **`🔍 FOUND` is where step 5's three mandatory checks land** — the governing
  contracts, the baseline, the prior art. All three appear, including the ones
  that came back empty; "no intent doc governs this path" is a finding.
- **The footer names the checkout this task is in**, so the human can open it
  without asking. In a worktree that is its own URL, not the primary's.
- **`📊 CONFIDENCE` is graded against the step-6 criteria**, not against a
  feeling that the change is sound. Criteria unchecked means Medium at best.

## 0. Triage — pick a lane, say which

State the lane in one line and proceed. The human can override in one word.

| Lane            | When                                                                                      | Flow                                                                      |
| --------------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| **trivial**     | Typo, rename, a one-liner whose cause is already known and whose blast radius is one file | → `/dev-change`, no questions                                             |
| **ordinary**    | A bug with a clear cause, or a small addition to an existing pattern                      | Scout → reproduce → **one** question round → implement → verify → present |
| **substantial** | New surface, unclear cause, several files, or anything touching a contract                | The full flow below                                                       |

Under-triaging is the dangerous direction: if scouting turns up a locked
contract or a second cause, re-triage upward and say so.

Then two things before you read a single file.

### Claim a space

`dev/agent/worktree.sh new <name>` gives the task its own checkout, its own
server, its own webapp and its own database — cloned from the dev DB, on ports
derived from its slot, so nothing it does can reach another session and nothing
another session does can change what it is testing. `up` starts it, `down`
stops it, `rm` takes the lot away including the database.

- **substantial** → always. It will run the server, and it will span files.
- **ordinary** → when it needs the server or e2e, or when `dev_branch_status`
  shows the primary already dirty with work that is not yours.
- **trivial** → the primary is fine.

Two things about a worktree that catch people out: it checks out **HEAD**, so
uncommitted work in the primary does not come with it, and its own `up` builds
Go and installs node modules the first time, which is minutes, not seconds.

### Declare it on the board

`dev/agent/board.sh set --task "<outcome in one line>" --files <globs>` — the
files you expect to change, before you have changed them. A peer's edit hook
warns on those from now on, and the board shows the task next to your session.
Read what the start hook printed: a peer already in your files, or an issue
somebody raised, changes the plan before it is made. A bug from the pool gets
`backlog.sh claim <id>`.

### Read the todo

`dev/agent/backlog.sh list` — this checkout's own open items, nothing else. On
a fresh worktree that is empty; where it is not, an item there is either the
task you are actually doing or a piece of it. Say which in `🔍 FOUND`.

The global pool is not read here. It is read when the human asks for it —
`list --global`, or `--global --files <path>` for the files you are about to
change.

## 1. Write the task

Before investigating, write down three things. Two sentences each is plenty.

- **Outcome** — what is true when this is done, in the product's terms, not the
  code's.
- **Non-goals** — what this deliberately does not change.
- **Unknowns** — what you would need to know to be confident. These become the
  first question round.

If the human wrote the task, restate it in these three parts and let them
correct the restatement.

## 2. Scout — shallow, and bounded

Enough context to ask good questions. Not enough to form a plan.

A few files, the obvious entry points, whatever the human named. **Stop when you
can ask a sharper question than you could five minutes ago.**

**Read down the dependency tree: `server/` and `lib/` before
`client/web/unify`.** The higher layer is the single source of truth; the app
usually inherits what it already decided.

Use `Explore` or a read-only subagent for breadth; keep the depth for step 5.

## 3. Reproduce it — before you have a theory

**For a defect this is required, and it comes before the questions.**

Make it fail in front of you, at the layer the user hit it. Stand up whatever
state that needs; `dev/agent/api.sh` and `mcp.py` record what you create in
`dev/agent/.state/created.jsonl`, and step 9's cleanup deletes exactly that. The
ledger is the only thing that decides — do **not** prefix things `agent-`
expecting it to matter.

- **Match the instrument to the layer.** API and service behaviour → MCP or
  `dev/agent/api.sh`. Anything the user clicks → the browser. Logic in between →
  a unit test. The MCP tools never load the webapp, so an MCP-green result says
  nothing about a frontend defect.
- **`dev_server_status` first** — a reproduction against a stale binary looks
  like evidence and is not.
- **Failing to reproduce is a result, not a blocker.** Ask what the human was
  doing when it happened.

Keep the reproduction. Step 8 re-runs the same steps against the fix, in the
same environment.

## 4. Clarify round one — what are we building

Questions that change **what** gets built. Scope, behaviour, which of two
readings is meant, what "done" looks like in the product.

Do not ask about implementation here — it gets re-opened at step 6.

## 5. Investigate properly

Now go deep, on the _clarified_ task. Three things are mandatory:

1. **Contracts** — `dev_intent_governing` on the files you expect to touch. A
   locked contract in scope means **stop**: it is an intent change, the human
   rules on it, and the work moves to `/intent-task`. A WIP marker means the
   ground is undecided — ask before building on it.
2. **Baseline** — `dev_test_run` on the packages involved. Know what green looks
   like before you change anything; pre-existing breakage is not yours to debug.
3. **Prior art** — has this been solved, half-solved, or deliberately not solved
   nearby? Look for a `@todo`, a brief, or a comment explaining why not.

Fan out read-only subagents for breadth here. Give each a specific question, not
a topic.

## 6. Clarify round two — how, and how we will know

Questions that change **how** it gets built: approach, trade-offs, what to do
about anything surprising step 5 turned up.

**End this round by agreeing done-criteria, concretely.** Not "it works" —
_which_ test, _which_ live check, what the failure would look like if it were
still broken. Ask "how would I know if this were wrong" and answer it in the
criteria.

Write the criteria down in the reply. They are the contract for step 8.

## 7. Implement

Main context by default.

**Fan out to subagents when** the work splits into slices that touch disjoint
files and each slice is describable in a precise brief. Model: Opus 5 unless the
slice is a mechanical sweep.

**A brief is only good enough if it says what is already known to be wrong** —
specific enough for the agent to come back and falsify it.

**Require the standard block back from every subagent**, confidence included.
Their grade is theirs: it comes down one step in your report until you have
re-run the claim yourself.

**Consolidation is yours, and it is a named step, not a hope.** After every
fan-out, read the diffs together and factor what duplicated.

Fan out only on disjoint files. Anything needing judgement, or touching
locked/WIP ground, stays in the main context.

## 8. Verify and review — re-run the claims

Review means exercising the claims, not reading the diff.

- **Re-run the step-3 reproduction against the fix**, in the same environment.
- **Prove the environment is running the fix before you believe the re-run.**
  `dev_server_status` decides staleness from the running process's start time,
  and its `wait` argument blocks until that start time beats your edit — use it
  rather than polling. The watcher rebuilds and restarts on its own and cannot
  miss a write, so waiting is the whole remedy; do nothing to the server. A wait
  that times out means the build failed — `dev_server_logs` has the compiler
  output, and the previous process is still serving.
- Run `/dev-change`'s verify sequence: tests, format, intent drift, affected
  specs.
- **Check against the step-6 criteria**, one at a time, out loud.
- **Prove the tests have teeth**: break what they cover, watch them fail, put it
  back.
- **Verify at the layer the bug lives in** — pick the instrument as in step 3,
  e2e included: run the specs and report which ones and what they said. Handing
  a list to the human is not verification.
- **`dev_intent_affected` names too many specs and misses the right one.** It
  reads the dependency graph, not the screens. Add the spec that drives what
  changed, drop the ones that only import something nearby, run that set.
- **On the shared primary a peer's rebuild fails a spec exactly like a
  regression.** Re-run against a settled server (`dev_server_status`) before
  believing one; a spec that still fails and cannot be reached from the change
  is its own task, named in `⚠️ NOT DONE`, not absorbed into this one.
- **Attributing a late failure costs one spec, not the whole set.** Revert your
  files, re-run that spec alone, restore — AGENTS.md § Conventions, Tests. The
  step-5 baseline is what makes this unnecessary; take it on every suite you
  will verify with, e2e included.
- **Re-run anything a subagent claimed.** Their transcripts are evidence, not
  proof.
- For substantial work, consider a cold adversarial pass: a fresh agent, no
  context, told to break it.

Anything that fails here goes back to step 7 — or further, per the loop rules.

## 9. Present, and record what surprised you

**The full block, every section, per `.claude/reporting.md`.** Failures and
skipped work go in `⚠️ NOT DONE` plainly, with the output — a task that half
worked reports as a task that half worked. The report is where a task ends: the
issue tracker is never yours to close, comment on, or ask about (AGENTS.md
§ Commit convention).

**Queue what you are not doing.** Every `⚠️ NOT DONE` entry that should outlive
the turn goes to `dev/agent/backlog.sh add`, with `--why`, `--files` and
`--task`, before you write the report — not after, and not "I'll remember".
What belongs to this task stays local; anything else takes `--global`, which
files it without putting it in front of the next turn.

**Remove what you created.** `dev_fixture_cleanup` (or `dev/agent/cleanup.sh`)
deletes what this session's ledger records and nothing else — data the session
did not create is off-limits whatever it is called, and data it did create goes
whatever it is named. A worktree needs none of this: `worktree.sh rm` drops its
whole database, so nothing it made can outlive it.

Then **write down what surprised you**, in the repo, where the next session will
find it: a wrong assumption in a brief, an endpoint that is not what its name
suggests, a check that reported success without checking.

Finally, `➡️ NEXT`. Anything the human could weigh in on — a decision, a
preference, which of the moves below — is an `AskUserQuestion`, never a written
question. If there is genuinely nothing, name the next move and stop.

**In a worktree, the confidence grade decides whether landing is a question.**
`worktree.sh land <name>` rebases onto main, merges fast-forward and takes the
worktree away; `--keep` lands an increment and leaves it running.

- **High, with every step-6 criterion checked** → land, and say in `🔧 CHANGED`
  that you did. No question.
- **Medium or Low** → offer it in the interview instead. The grade exists to
  flag work whose verification has a hole in it, and main is the branch every
  other session builds from.
- **`land` refuses** → report its reason verbatim and stop. Never work around a
  refusal; each one is protecting somebody's uncommitted work.

Pushing is not on the menu at any grade.

**Once the task is fully finished, this checkout's todo is part of that
question.** Read `backlog.sh list` — local only — and offer those items as
options so the human picks which one continues. Never pick for them, never
start one unasked, and do not reach into the global pool to fill the list out.
Where more is needed, loop:

- **New information changes the plan** → back to step 5.
- **The plan was wrong** → back to step 6.
- **The task was wrong** → back to step 1.

The loop is bounded by the step-6 criteria: when they are met, the work is done.
If they keep moving, that is the task changing — go back to step 1 openly rather
than absorbing it as another iteration.

## Committing

**The rule is AGENTS.md § Commit convention** — authorship, message, atomicity,
intent docs riding with their code, and never pushing. Use `dev_commit_create`.

What this skill adds is what its two conditions mean in terms of these steps:

- **Verified** = step 8 actually happened: the reproduction re-run against the
  fix, the step-6 criteria checked one at a time, the touched package's tests
  green.
- **Nothing still open** = step 9's report would raise nothing you then act on:
  no question waiting on the human, no intent doc you noticed had drifted, no
  check you named and skipped. Those belong in the commit, not after it. If
  reconciling a doc needs the human's ruling, that is an open thread — get the
  ruling, then commit the lot.

One thing worth stating twice: work the human is still turning over — changing
the values, the shape, the scope — is not done however green it is. Let it
settle, then commit once.
