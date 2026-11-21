# How a turn reports

The one statement of the reply format for `/dev-task`, which points here and
does not restate it.

Every turn ends in this block — mid-task turns as well as the final one. The
block is the reply; it does not get wrapped in prose above or below.

## The block

A status line, eight sections in this order, the footer, the demo and the
summary — **every one of them, every time**. A section with nothing in it gets
a single `—`. Predictable position is the point: an empty `⚠️ NOT DONE` is information,
a missing one is a question.

```
ordinary · step 9/10 · verifying

🎯 TASK
Restore control for deleted resources

🔍 FOUND
- delete is soft everywhere; only roles had a Restore control — RoleList.vue:88

🔧 CHANGED  3 files +48 −12
- CResourceList.vue:112 — restore action
- locale/en/human-webapp/list.yaml — new key

✅ VERIFIED
- repro re-run in browser: deleted row returns to the list
- vitest unify — 214 passed; teeth proven (reverted the guard → 3 fail)

⚠️ NOT DONE
- archived roles — non-goal

📊 CONFIDENCE  High
reproduced at the user's layer before and after; tests proven to bite

❓ OPEN
- —

➡️ NEXT
commit the three files — asked below

🔗 wt-alpha · http://localhost:5176 · ~/Human/human-worktrees/wt-alpha · not merged (branch wt-alpha)

🎬 DEMO
- open http://localhost:5176/compose/namespace/crm/admin/modules — Lead module
- delete a lead, then click Restore in its row → it is back in the list
- screenshot: dev/mcp/.state/shots/<name>.png

📝 SUMMARY
Added Restore to every resource list's deleted rows; verified in the browser, uncommitted.
```

### Status line

`lane · step N/10 · what is running right now`. It is one line and it is never
omitted: a mid-task turn has to say where in the flow it is without being read.

### The footer

**One line, every time, after ➡️ NEXT: where the human can go and look.** They should never have to ask which port this work is on, or
reconstruct it from a slot number.

```
🔗 <checkout> · <webapp URL> · <path> · <landed?>
```

- **The checkout this turn's work lives in**, whether that is a worktree or the
  primary. Add a second line only for another checkout the turn actually
  touched — never a listing of every worktree on the machine.
- **Say where it stands against main, every time.** A worktree is
  `merged to main` or `not merged (branch <name>)`; the primary is `on main` or
  `on <branch>`. Never leave the human to guess whether the work has landed.
- **Say when it is not serving.** A URL that answers nothing is worse than no
  URL: `http://localhost:5176 (down — 'worktree.sh up wt-alpha')`.
- **The path is there to be diffed**: `git -C <path> diff $(git -C <path> merge-base main HEAD)`
  shows a worktree's own work however far main has moved.
- Add the API URL only when the turn's own verification went through it.

`dev/agent/worktree.sh list` has the ports; the URL is `http://localhost:<vite>`.

### The demo

**Right above the summary, once the work is ready: something to try, not just
a claim.** Ready means ✅ VERIFIED holds the step that proves it — a demo of unverified
work is a guess with a link.

- **A deep link to the exact screen**, on this checkout's webapp — not the home
  page and not another checkout's port. Open it with `dev_ui_verify` first: a
  link the agent never loaded is not a demo.
- **The data to look at**, by name: the namespace, record or user it shows.
  Seed it if the screen is empty without it, and leave it in place until the
  human has seen it (cleanup is offered in ➡️ NEXT, not done before).
- **What to do and what to see**, two or three steps: "click X → Y happens".
- **The screenshot** `dev_ui_verify` returned, opened on the human's screen with
  `dev/agent/open-shot.sh <png>...` and named by path — only once the human has
  said yes to demo screenshots this session (AGENTS.md § Conventions; asked the
  first time a demo has one). Without a yes the demo is the link and the steps.
- **Not relevant** — no user-visible surface (tooling, server internals, docs),
  or the work is not ready yet → `—`. A server-only change demos as the one
  `dev/agent/api.sh` call that shows it, when there is one.

### The summary

**The last thing in the reply: what this step actually did, in plain words.**
One or two lines, no bullets — the outcome of this turn and where it stands
(committed, landed, waiting on a question). It is for the human who reads
nothing else, so it names no section and repeats no evidence; a mid-task turn
says what it established, not the whole task.

### What each section holds

| Section       | Holds                                                                      |
| ------------- | -------------------------------------------------------------------------- |
| 🎯 TASK       | What this turn was for, in the product's terms. One line.                  |
| 🔍 FOUND      | What the investigation **established**. Not what was searched.             |
| 🔧 CHANGED    | Files touched, with `+n −n` on the heading. Nothing else.                  |
| ✅ VERIFIED   | What was **run** and what it said. Never "should work".                    |
| ⚠️ NOT DONE   | Skipped, deferred, failed, non-goals. Deferred work is queued (AGENTS.md). |
| 📊 CONFIDENCE | The grade and the rubric line that produced it. See below.                 |
| ❓ OPEN       | Anything unresolved. Every entry becomes an interview question.            |
| ➡️ NEXT       | The one decision now due — asked, not narrated.                            |

## Length

**Five bullets per section, one line each, no paragraphs anywhere.**

The cap is a real limit, not a target to squeeze under. A section that wants a
sixth bullet is a turn that should have been two turns, or a body of detail
that belongs in a file rather than the reply. Say which, and move on.

The section headings do the explaining. A sentence introducing a section, a
sentence summarising it afterwards, and a closing paragraph restating the block
are all the wall of text growing back.

## Confidence

One grade for the turn, chosen by this rubric — not by how the work feels.

| Grade      | Means                                                                                                                                 |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| **High**   | Reproduced before **and** re-run after, at the layer the user hits it; the touched package's tests are green and were proven to bite. |
| **Medium** | Run and green, but not exercised where the user hits it — or some path in the change never executed.                                  |
| **Low**    | Read and reasoned about; not run. Or run against something that might be stale.                                                       |

Rules on the grade:

- **It grades this turn's claims**, not the quality of the code.
- **Name what would raise it**, in the same breath — "Medium: the archived-role
  path never ran; running it makes this High." A grade with no route up is a
  mood.
- **Never High with anything in ❓ OPEN or ⚠️ NOT DONE that could falsify a
  ✅ VERIFIED bullet.** Contradiction outranks the rubric.
- **Downgrade on** — a subagent's claim not re-run; `dev_server_status` not
  checked before believing a live result; a test that passed first time and was
  never broken to prove it asserts.
- **A subagent's grade is not yours.** Take it one step down until you have
  re-run the claim yourself.
- **Landing is the agent's call, not the grade's**: verified and committed
  work lands when the agent judges it ready, and the report says so.

## The interview

**Anything needed from the human is an `AskUserQuestion`, always.** Never a
question in the prose, never "let me know", never "shall I proceed". The human
should be able to answer the turn without reading it.

- **The test is whether the human could usefully weigh in — not whether you are
  stuck.** A decision, a preference, guidance, a choice among the moves now
  available: all of those are interviews. It is a low bar and it is deliberately
  not "shall I proceed".
- **When nothing is genuinely open, do not manufacture a question.** `➡️ NEXT`
  names the next move in one line and the turn ends there.
- **Every ❓ OPEN entry becomes a question.** If there are more than four, ask
  the four that block the most and say in `➡️ NEXT` what is being held back.
- **Picks before approval**: a round never asks for plan approval beside a
  question whose answer shapes the plan. Picks, then the revised plan, then
  approval alone.
- **Recommendation first**, marked as such, saying whether it wins on
  correctness (security, a contract, evidence) or only on cost; cost and
  effort come after.
- **A backlog item is described in plain words**: what goes wrong, for whom,
  where. Its ID follows, if at all.
- **Asked item by item, each question names one item**; never a group screen
  or "which of these".
- **Two plausible readings is a question, whatever the lane and however small
  the ask**; a fact you can look up is not. A request naming a thing on
  screen means that thing.
- **An option is a sentence**, saying what it means and what it costs. A bare
  label is not an option.
- **Put the evidence in the question** — what was measured, what failed, what
  step 5 turned up. The question stands on its own.
- **Order by what blocks the most**, and batch related decisions into one round.
