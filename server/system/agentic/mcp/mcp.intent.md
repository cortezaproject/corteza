---
kind: folder
covers: recursive
owner: be
depends-on:
  - server/pkg/mcpkit
  - server/system/agentic/runtime
  - server/system/agentic/policy
  - server/pkg/mcpkit/toolkit
touched-by:
  - server/compose/agentic
  - server/automation/agentic
  - server/system/agentic
  - server/app/boot_levels.go
tests:
  - server/tests/mcp
---

# server/system/agentic/mcp

## Responsibility

The single registry of tools @Human exposes to LLM agents, and the HTTP
(streamable MCP) transport in front of it.

Everything an agent can do to @Human passes through here. Tool _implementations_
live beside the services they call — `compose/agentic`, `automation/agentic`,
`system/agentic` — and register at boot.

The machinery those registrations use — the registry, the tagging vocabulary,
scope, the slim listing and the HTTP server — lives in `server/pkg/mcpkit`,
shared with the developer MCP under `dev/`. **`mcpkit` may not import anything
from @Human's domain**, and `pkg/mcpkit/boundary_test.go` enforces that. What
stays in this package is what does know about @Human: the tool families, the
policy that classifies them, and the registry the agentic runtime talks to.

`CONVENTIONS.md` alongside this file is the authoring spec every tool is written
against; `RESOURCES.md` fixes resource naming; `TOOLS.md` is generated coverage.
This document is the contract, those are the procedure.

## Key types & services

Here:

- `Registry` (`registry.go`) — `mcpkit.Registry` plus `GetTools`, which projects
  into the agentic runtime's own `Tool` type. That projection is the one thing
  that cannot live in `mcpkit`, because `mcpkit` cannot name a @Human type;
  `mcpkit.Registry.Select` is the neutral seam it builds on.

In `server/pkg/mcpkit`:

- `Registry` — name → tool, handler, tags. Populated once at boot from
  `app/boot_levels.go`. Duplicate registration panics: two handlers claiming one
  name previously produced a green build with one tool silently missing.
- `Group` / `Risk` (`tool_options.go`) — ride on `mcp.Tool.Meta` via
  `InGroup`/`WithRisk`. `WithRisk` is the **sole** writer of the protocol's four
  annotation hints; authors never set them by hand.
- `Scope` (`scope.go`) — per-request narrowing resolved from the URL.
- `listing.go` — the slim listing: every tool listed and callable, summarised
  to its first sentence; `human_tool_search` and `human_tool_load` return the
  full text.
- `MCPServer` (`server.go`) — wraps mcp-go, applies the filter, the error
  middleware, the risk ceiling and the two meta-tools.
- `errors.go` — every handler error leaves as an `isError` result
  `{"error": {code, message, next}}`. The code comes from the error itself
  (`toolkit.Coded`), else from `ClassifyError` here, which reads the `type`
  meta of @Human's generated action errors and the error kinds; else `failed`.

## Two consumers, one set of handlers

| Surface    | Entry                               | Consumer                                    |
| ---------- | ----------------------------------- | ------------------------------------------- |
| In-process | `Registry.GetTools` / `ExecuteTool` | @Human's own agentic runtime                |
| HTTP       | `/api/mcp`                          | External MCP clients, primarily Claude Code |

They share handler functions. Where they legitimately differ is recorded in
`CONVENTIONS.md` §2.3; where they differed by accident, that was a defect.

## RBAC / permissions surface

**This package performs no authorization of its own, by design.** Handlers pass
the caller's context to the service layer and RBAC decides. Two consequences
that are easy to get wrong:

- **Group is presentation, not a boundary.** It shrinks what `tools/list`
  returns. A caller naming a tool outside its group has done nothing RBAC would
  not already permit. The groups are `configuring`, `usage`, `development`,
  `project` and `site-promotion`. `project` is a task surface laid over the
  others (the project family, the meta-tools, the skill library and a few
  read-only catalogues — `CONVENTIONS.md` §3), and inside it the draft guard
  still decides what a write may touch. `site-promotion` is the task surface for
  moving a release between two instances: each instance serves it, the source
  hands out an export link and the target fetches, compares, applies and
  publishes; the caller's rights on each instance decide what goes.
- **Risk is a ceiling and _is_ enforced** at dispatch, but it is self-selected
  via the URL — a seatbelt against accidents, not a lock against a hostile
  caller.

The premise has documented exceptions (`CONVENTIONS.md` §2.2), and §8.6 gives
tool authors the rule for a service that authorizes nothing.

`/api/mcp` needs **both** `HttpTokenValidator` and `HttpAuthenticatedOnly`: the
former checks a present token's scope but does not require one, and tool
discovery hands back every description before RBAC runs.

## Store / DAL usage

None. This package never touches the store. Handlers reach services, services
reach the store.

## When changing this

- Adding a tool: read `CONVENTIONS.md` first. Every tool needs a group and a
  risk; the structural test in `server/tests/mcp` fails without them.
- Adding a handler: wire it in `app/boot_levels.go` **and** in `buildRegistry`
  in the structural test, or its tools are invisible to every assertion.
- Changing what a session sees: `pkg/mcpkit/scope.go` for group and risk,
  `pkg/mcpkit/listing.go` for what the summary keeps. Every tool is listed;
  a tool whose dropped prose carries rules declares `NeedsFullDocs()`.
- Adding an error kind a model should branch on: a code in
  `toolkit/codes.go`, its mapping in `ClassifyError` (`registry.go`), and a
  case in `tests/mcp/errors_test.go`. Handlers keep returning plain errors;
  `toolkit.WithCode` is for the rare error whose next step only the handler
  knows.
- Needing something from @Human inside `mcpkit`: invert it. Expose a neutral seam
  there and project onto it here, as `GetTools` does over `Select`. Reaching for
  a domain import fails `TestNoDomainImports`, and would drag the server's whole
  object graph into the developer MCP's module.
- Changing anything on the wire: run `dev/agent/mcp-verify.py`. Unit tests
  assert what the code declares, and that has already been insufficient twice —
  the authentication fix passed its tests and did nothing, and the paging cursor
  was declared correctly and unusable.
