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
- **The demo screenshot is asked through `AskUserQuestion`** (AGENTS.md
  § Conventions): the first time a demo has one in the session; remember the
  answer and do not ask again.
- **A UX change is an Artifact** (AGENTS.md § Conventions): a private page
  published with the Artifact tool, `dev_ui_verify`'s screenshot of today's
  screen embedded on top, one mockup per option with its trade-off and cost,
  linked in `🔍 FOUND`. With more than one option the page declares `db` and
  each option has a "Pick this" button writing `picks/<page>`: open the page,
  end the turn asking for the pick there, and read it with `ArtifactData`. No
  `AskUserQuestion` asks for that pick and none carries a `preview` mockup. A
  question that rests on the page (the plan approval of a single design) has
  the page's URL in its `question` text.
- **MCP servers**: `human-dev` (`.mcp.json`) is the repo toolkit —
  `dev_test_run`, `dev_format_run`, `dev_commit_create` (enforces the commit
  convention), `dev_intent_*`, `dev_server_status`, `dev_ui_verify`, `dev_e2e_run`.
  `human-local`, this checkout's own `/api/mcp` with its ~125 configurator
  tools, attaches only with `make claude MCP=1`; `mcp__human-local__*` is the
  one @Human MCP family that reaches the dev server.
- **Dev MCP edits** do not reach the running session; restart the client, or
  verify through a Go test.
