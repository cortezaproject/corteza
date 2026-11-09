# Claude Code in this repo

@AGENTS.md

The shared rules above apply in full. What follows is only what Claude Code adds.

- **Skills** carry the procedures: `/dev-task` (any piece of work, one-liners
  included), `/intent-task` and `/intent-audit` (the intent system's opt-in),
  `/dev-api`, `/dev-seed`, `/sys-design` (building whole systems in @Human),
  `/corredor-script`. Each skill says when it may hand work to subagents.
- **Subagent caps** are `env` in `.claude/settings.json`: one subagent at a
  time, no nesting, workflows one agent at a time. A refused spawn is the cap
  working — do the work in the main context, never retry.
- **Reporting**: `/dev-task` replies in the standard block — sections,
  confidence grade, demo, summary, open things asked as an interview. The
  format is `.claude/reporting.md`. Questions go through `AskUserQuestion`, priced.
- **Visuals are asked through `AskUserQuestion`** (AGENTS.md § Conventions):
  the UX-options artifact and the demo screenshot each get their own question
  the first time one is due in the session; remember the answer and do not ask
  again.
- **UX options are an Artifact, given a yes**: a private page published with
  the Artifact tool, `dev_ui_verify`'s screenshot of today's screen embedded on
  top, one mockup per option with its trade-off and cost, linked in
  `🔍 FOUND`. The `AskUserQuestion` that asks for the pick offers the same
  options, in the same order and under the same names. Without a yes, the
  options are that question's `preview` mockups and nothing is published.
- **MCP servers**: `human-dev` (`.mcp.json`) is the repo toolkit —
  `dev_test_run`, `dev_format_run`, `dev_commit_create` (enforces the commit
  convention), `dev_intent_*`, `dev_server_status`, `dev_ui_verify`, `dev_e2e_run`.
  `human-local`, this checkout's own `/api/mcp` with its ~125 configurator
  tools, attaches only with `make claude MCP=1`; `mcp__human-local__*` is the
  one @Human MCP family that reaches the dev server.
- **Dev MCP edits** do not reach the running session; restart the client, or
  verify through a Go test.
