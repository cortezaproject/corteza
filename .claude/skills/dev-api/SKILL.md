---
name: dev-api
description: Make authenticated API calls against the local dev server using the dev/agent toolkit — token minting, curl wrapper, smoke check. Use whenever a task needs to read/write real server data, verify an implementation end-to-end, or inspect API behavior.
---

# /dev-api

Deterministic scripts in `dev/agent/` handle all auth mechanics. Never
hand-roll the oauth dance or guess ports — use the toolkit.

## Workflow

1. **Always start with** `dev/agent/smoke.sh` — answers: server up (which
   version), token mintable, identity, authed API access. If it fails, run
   `dev/agent/bootstrap.sh` (idempotent) and retry; if the server is down,
   tell the user to run `cd server && make watch`.
2. Make calls with `dev/agent/api.sh METHOD PATH [extra curl args…]`:

   ```sh
   dev/agent/api.sh GET '/system/users/?limit=5'
   dev/agent/api.sh POST /compose/namespace/ -d '{"name":"X","slug":"x_probe"}'
   ```

   Paths are relative to this checkout's API base — `dev/agent/stack.sh`
   prints it as `HUMAN_API`, and `api.sh` resolves it the same way, so never
   type a port. Output is pretty JSON;
   API errors exit non-zero with the message on stderr.

3. Raw token when needed (websockets, custom curl): `dev/agent/token.sh`.

## Rules

- **Clean up what you created, and only that**: `api.sh` and `mcp.py` record
  every namespace they create in `dev/agent/.state/created.jsonl`, tagged with
  the session. `dev/agent/cleanup.sh` deletes that session's entries and
  nothing else — anything it did not create is off-limits, whoever made it and
  whatever it is called. Use snake_case handles; no prefix is needed.
- Local-only: the toolkit refuses non-localhost hosts. Never point it (or
  copy its patterns) at shared/production instances.

## Traps

The API's traps — trailing slashes, errors on HTTP 200, POST versus PUT,
token scopes, the CLI printing to stderr — are in `dev/gotchas/server.md`
(REST API section). There is no `jq` here; pipe JSON to `python3`.

## Compose API shapes (module/record work)

- Record values (read AND write) use the array shape
  `values: [{"name": …, "value": …}]`, every value a **string** (Numbers
  too: `"48000"`).
- A `Record`-kind module field targets its module via
  `options: {"moduleID": "<id-as-string>"}`.
- A filter can follow a Record or User field one level (`account.industry =
'Tech'`), and `expand=account.industry` on the record list returns the values
  behind each path as `response.expanded` (`compose/service/record_refs.go`).
- Create responses echo the object under `response`; IDs at
  `response.moduleID` / `response.recordID` etc. DELETE responses have **no**
  `response` key (just `{"success":…}`).
- UI verification needs a browser login: use `agent@local.dev` with the
  password in `dev/agent/.state/ui-password` (created by bootstrap). It is the
  same identity the API calls run as.

Full reference: `dev/agent/README.md`.
