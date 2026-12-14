# L1 — the developer MCP

The developer layer. Standardises how AI-assisted work on this repository is
done: investigate, verify, review, commit, and exercise a running @Human.

Not to be confused with the configurator MCP (`server/system/agentic/mcp`),
which is product code that configures a running @Human for its users. This one
configures nothing; it operates on the repository and on a local dev server.

## Why it is a separate binary

L1 tools shell out to `git`, `go`, `npx`, `prettier` and `.intent/intent.mjs`.
That capability must not exist inside the binary customers run, and a build tag
is a weaker guarantee than a separate module — a tag has to be correct in every
build path, whereas a module that nothing imports cannot be linked in by
accident.

L1 also has to work with the @Human server down. Investigating, reviewing and
committing do not need an API, and making them depend on a booted server with a
database would be a self-inflicted wound.

`dev/mcp/` is its own Go module with `replace github.com/crusttech/human/server
=> ../../server`, following the precedent already set by
`extra/server-discovery/`.

## What it shares with L2

Everything structural, nothing domain. The registry, the toolkit, group/risk
tagging, progressive disclosure, scope, the structural test and the generated
`TOOLS.md` are factored into `server/pkg/mcpkit/` and imported by both servers.

**`mcpkit` may not import any @Human domain package.** That is the constraint
that keeps the vendor tree of this module small and the boundary honest. If a
piece of the current MCP package resists the move because it knows about
@Human's types, it belongs on the L2 side of the line.

## What is a tool and what is a skill

Skills own procedure; tools own primitives.

A skill is markdown, changes in seconds, and encodes how this team works —
`/intent-task`'s five phases are exactly the kind of thing that should stay
editable without a rebuild. A tool is the expensive primitive underneath: the
one that runs a test suite and returns three failures instead of four thousand
lines, or resolves which contracts govern a file without six greps.

The token saving comes from the primitives. The repeatability comes from the
skills. Neither replaces the other.

## Tools

Naming follows `RESOURCES.md`: `dev_<resource>_<verb>`, snake_case, singular.
All in group `development`.

### Which checkout a tool acts on

The server is a stdio child launched once per client session from that session's
working directory, and that directory is its root for the life of the process. A
session working in the repo root wants exactly that. A session sitting in the
primary checkout while its work lives in a git worktree — any task driving a
branch checked out elsewhere — does not: with no answer per call, every tool
here runs against the primary, so the task's tests pass on the wrong tree and
its commit lands on the wrong branch, both reporting success.

Every tool that acts on the repository therefore takes an optional `worktree`: a
directory name, a branch, or an absolute path, resolved against `git worktree
list` and refused when it names no checkout of this repository. Stateless on
purpose — a "current checkout" the session could set would be read by every lane
in that session at once, so one lane switching it would redirect another lane's
commit.

The tools that drive the dev server and the webapp do not take it. Their answer
depends on the ports that checkout's server was started on, which `devServerURL`
reads from the checkout's own `server/.env` — so they answer for the checkout
this session was launched in, and a session driving a lane from elsewhere is
told about the wrong server rather than refused.

### Investigate

| Tool                   | Risk | Does                                                                                      |
| ---------------------- | ---- | ----------------------------------------------------------------------------------------- |
| `dev_intent_governing` | read | ✅ Which intent docs govern these files, with the locked-contract and WIP blocks verbatim |
| `dev_intent_affected`  | read | ✅ Which e2e specs a change affects                                                       |

A `dev_convention_lookup` was planned and dropped: the conventions live in
CLAUDE.md, which every session already reads, so a tool would have restated
context the caller had. What was genuinely hard to answer — which _contract_
governs a file — is `dev_intent_governing`.

### Verify

| Tool               | Risk  | Does                                                                                               |
| ------------------ | ----- | -------------------------------------------------------------------------------------------------- |
| `dev_test_run`     | read  | ✅ Runs the touched package's suite, Go or vitest, and returns **only failures** with `file:line`  |
| `dev_intent_check` | read  | ✅ Drift check, separating your drift from the repo's baseline                                     |
| `dev_format_run`   | write | ✅ gofmt/prettier on changed files only — never a directory, which has caused reverted churn twice |
| `dev_lint_run`     | read  | Lints changed files only                                                                           |

### Review

| Tool              | Risk | Does                                                                                        |
| ----------------- | ---- | ------------------------------------------------------------------------------------------- |
| `dev_diff_survey` | read | The branch's changed surface: files, hunk summary, governing contracts, conventions in play |

### Commit

| Tool                | Risk  | Does                                                                                                                   |
| ------------------- | ----- | ---------------------------------------------------------------------------------------------------------------------- |
| `dev_commit_create` | write | ✅ Stages and commits with the discipline enforced: imperative short subject, no AI trailers, formatted before staging |
| `dev_branch_status` | read  | ✅ Branch, base, ahead/behind, working tree state                                                                      |

The convention itself is stated once, in **CLAUDE.md § Commit convention**, and
not repeated here. What belongs here is which half of it this tool enforces and
how.

**Refusals** are the mechanical half — message shape, AI attribution, nothing
staged. These are decidable from the input, so the tool says no and the caller
fixes it.

**`fixup`** commits a correction as `fixup! <subject>` for `worktree.sh land`
to fold. It is refused unless the branch is in the worktree registry and the
commit it names is above that branch's recorded base, which keeps the history
rule's line between task branches and shared ones in code.

**Warnings** are everything a path heuristic can only guess at. Mixing unrelated
changes is one: no heuristic can tell a documented fix from a doc change that
happens to sit beside it, and refusing on a guess would make the tool something
to route around. The intent pairing is the other, and it warns in both
directions — an intent doc alongside code is not mixing and never warns, while
code whose governing doc has drifted, committed with no intent change, is told
what it left behind.

The commit tool writes to history, which is worth being explicit about. It
changes whether the conventions are followed by an agent remembering CLAUDE.md
or by code that refuses — enforcement, not judgement. _When_ to commit is not
the tool's call either; it states the rule in its description and leaves the
judgement where it belongs. The line that stays with the human is **push**,
because a local commit is reversible and publishing is not.

### Exercise a running @Human

The purpose is narrow and worth stating exactly: **when working on a feature or
an issue, be able to test that feature.** That usually means standing up a
namespace and a configuration built for the thing under test — not a generic
demo — and then either running e2e specs against it or driving it by hand.

These tools drive the dev server and the frontend. They do **not** configure
@Human: the L2 tools already create namespaces, modules, pages, records and
automation, and both servers are connected at once, so the configuration is
composed from L2 and the environment from L1. Duplicating the configurator here
would be two implementations of one thing, drifting.

| Tool                  | Risk        | Does                                                                                                                                                           |
| --------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dev_server_status`   | read        | Is it up, which build, how stale — `wait` blocks until it is running your code                                                                                 |
| `dev_server_logs`     | read        | Filtered tail                                                                                                                                                  |
| `dev_fixture_seed`    | write       | Versioned fixtures from `dev/fixtures/`                                                                                                                        |
| `dev_fixture_cleanup` | destructive | Removes `agent-` prefixed data only                                                                                                                            |
| `dev_scratch_build`   | write       | Stands up a scratch environment for the feature under test — pages and charts via `pagebuild.py`, never envoy YAML, because block refs do not resolve that way |
| `dev_ui_verify`       | read        | Drives the frontend to check what a change actually looks like                                                                                                 |
| `dev_e2e_run`         | write       | Runs named e2e specs, returns failures and trace paths                                                                                                         |

## Rules that carry over from L2

- Declarations in `*_tools.go`, handlers in `*_handler.go`.
- `WithRisk` is the sole writer of the protocol annotation hints.
- Every ID-shaped parameter is a JSON string.
- Anything created on the dev server is `agent-` prefixed and disposable;
  unprefixed data is off-limits.
- The structural test covers this server too. The generated `TOOLS.md` does
  not: its generator is `server/tests/mcp/matrix_test.go`, and there is no
  `dev/mcp/TOOLS.md` to keep in step.

## Order of work

1. ✅ Factor `mcpkit` out of `server/system/agentic/mcp`, with the
   no-domain-imports rule enforced by a test.
2. ✅ Stand up `dev/mcp` — module, vendor, boot, `.mcp.json` registration.
3. ✅ Verify family.
4. ✅ Investigate and commit families.
5. Review: `dev_diff_survey`.
6. The dev-server/FE family last, since it is the one with a dependency on a
   booted server.

## What testing these tools taught

Every bug found in building this family was the same shape: **a tool reporting
success without having checked**. `TrimSpace` ate the leading space git uses to
mean "not staged", so unstaged files reported as staged. `run` discarded stdout
on a non-zero exit, and `intent check` exits non-zero exactly when it has drift,
so it reported a clean tree against 51 drifted files — and then it turned out
the whole report goes to stderr. vitest reported `passed: true` when zero tests
matched a mistyped path.

None of these would have been caught by reading the code, and all of them would
have produced confident wrong answers. A tool in this family is only worth
having if its failure mode is loud, so test each one against a real failure
before believing it.
