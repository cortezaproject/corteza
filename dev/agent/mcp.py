#!/usr/bin/env python3
"""Call the local @Human MCP server (streamable HTTP at /api/mcp).

Usage:
  mcp.py tools                     # list tool names + one-line descriptions
  mcp.py schema <tool>             # full input schema of one tool
  mcp.py call <tool> ['<json>']    # call a tool with JSON arguments
  mcp.py --group project tools     # any command, in one group's session (/api/mcp/<group>)

Auth: bearer token from token.sh (agent@local.dev identity). Local-only.
Sessions are per-invocation (initialize → call), which is fine for CLI use.
"""

import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

import stack

AGENT_DIR = os.path.dirname(os.path.abspath(__file__))
# Resolved from this checkout, so a worktree talks to its own server rather
# than the primary's; an exported HUMAN_API still wins. See stack.py.
API = stack.api()

# ?docs=full sends complete descriptions. A session normally gets every tool
# summarised to one line and loads the detail it needs; this script exists to
# inspect what the tools declare, so it wants the full text. Agents must not use
# it — it costs ~40k tokens for a surface they can already call in full.
GROUP = ""
if "--group" in sys.argv:
    i = sys.argv.index("--group")
    GROUP = sys.argv[i + 1] if i + 1 < len(sys.argv) else sys.exit("--group needs a name")
    del sys.argv[i : i + 2]

MCP = API + "/mcp" + (f"/{GROUP}" if GROUP else "") + "?docs=full"

if urllib.parse.urlparse(API).hostname not in ("localhost", "127.0.0.1", "::1"):
    sys.exit(f"mcp.py is local-only; refusing to touch {API}")

TOKEN = subprocess.run(
    [os.path.join(AGENT_DIR, "token.sh")], capture_output=True, text=True, check=True
).stdout.strip()


def die(kind, message):
    """One machine-readable failure on stdout, so a parser never sees prose.

    Everything here is consumed by scripts; a traceback on stderr with an empty
    stdout turns a clear server-side cause into a JSONDecodeError at the caller.
    """
    print(json.dumps({"error": {"kind": kind, "message": message}}))
    sys.exit(1)


def post(body, sid=None):
    h = {
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
        "Authorization": f"Bearer {TOKEN}",
    }
    if sid:
        h["Mcp-Session-Id"] = sid
    req = urllib.request.Request(MCP, data=json.dumps(body).encode(), headers=h, method="POST")
    # A rebuild answers 503 for a few seconds. Left to urllib that surfaces
    # as an HTTPError traceback with nothing on stdout, so every caller parsing
    # stdout dies with "Expecting value: line 1 column 1" — a message about the
    # parser rather than about the server being mid-restart.
    # An agent run is one call and can take minutes; the server stops a run
    # whose caller has gone, so the wait covers the longest of them.
    for attempt in range(2):
        try:
            with urllib.request.urlopen(req, timeout=300) as r:
                raw = r.read().decode()
                new_sid = r.headers.get("Mcp-Session-Id")
            break
        except urllib.error.HTTPError as e:
            if e.code >= 500 and attempt == 0:
                time.sleep(5)
                continue
            die("http", f"HTTP {e.code} from the MCP endpoint: {e.read(200).decode(errors='replace')}")
        except urllib.error.URLError as e:
            die("unreachable", f"cannot reach the MCP endpoint: {e.reason}")
    # Unwrap SSE framing if present, and pick the frame that answers *this*
    # request: the server interleaves notifications/tools/list_changed with
    # responses, so taking the first data: line returns a notification with no
    # "result" and the caller sees nothing.
    if raw.startswith(("event:", "data:")) or "\ndata:" in raw:
        frames = []
        for line in raw.splitlines():
            if not line.startswith("data:"):
                continue
            payload = line[5:].strip()
            if not payload:
                continue
            try:
                frames.append(json.loads(payload))
            except json.JSONDecodeError:
                continue
        wanted = body.get("id")
        for frame in frames:
            if wanted is None or frame.get("id") == wanted:
                return frame, new_sid
        return (frames[0] if frames else None), new_sid
    return (json.loads(raw) if raw.strip() else None), new_sid


def rpc(method, params, sid=None, rid=1):
    resp, new_sid = post({"jsonrpc": "2.0", "id": rid, "method": method, "params": params}, sid)
    if resp and "error" in resp:
        die("rpc", json.dumps(resp["error"]))
    return (resp or {}).get("result"), new_sid


def session():
    _, sid = rpc(
        "initialize",
        {"protocolVersion": "2025-03-26", "capabilities": {}, "clientInfo": {"name": "dev-agent-mcp", "version": "1"}},
    )
    post({"jsonrpc": "2.0", "method": "notifications/initialized"}, sid)
    return sid


def ledger_record_namespace(tool, payload):
    """Record a namespace created through MCP, so cleanup.sh can find it.

    Mirrors the hook in api.sh: the ledger is the only thing cleanup deletes on,
    so a creation path that skips it leaves scratch behind forever.
    """
    if tool != "compose_namespace_create" or not isinstance(payload, dict):
        return

    nsid = payload.get("namespaceID")
    if not nsid:
        return

    entry = {
        "kind": "namespace",
        "id": str(nsid),
        "slug": payload.get("slug", ""),
        "session": os.environ.get("CLAUDE_CODE_SESSION_ID", "unknown"),
        "ts": time.strftime("%Y-%m-%dT%H:%M:%S%z"),
    }
    ledger = os.path.join(os.path.dirname(os.path.abspath(__file__)), ".state", "created.jsonl")
    with open(ledger, "a") as fh:
        fh.write(json.dumps(entry) + "\n")


def main():
    if len(sys.argv) < 2 or sys.argv[1] not in ("tools", "schema", "call"):
        sys.exit(__doc__)
    cmd = sys.argv[1]
    sid = session()
    tools, _ = rpc("tools/list", {}, sid, rid=2)

    if cmd == "tools":
        for t in sorted(tools["tools"], key=lambda t: t["name"]):
            desc = (t.get("description") or "").split("\n")[0]
            print(f"{t['name']:36} {desc[:90]}")
        return

    name = sys.argv[2] if len(sys.argv) > 2 else sys.exit("tool name required")

    if cmd == "schema":
        for t in tools["tools"]:
            if t["name"] == name:
                print(json.dumps(t, indent=1))
                return
        sys.exit(f"unknown tool: {name}")

    args = json.loads(sys.argv[3]) if len(sys.argv) > 3 else {}
    result, _ = rpc("tools/call", {"name": name, "arguments": args}, sid, rid=3)
    if result.get("isError"):
        print("TOOL ERROR:", file=sys.stderr)
    for c in result.get("content", []):
        text = c.get("text", "")
        try:
            payload = json.loads(text)
            print(json.dumps(payload, indent=1))
            if not result.get("isError"):
                ledger_record_namespace(name, payload)
        except (json.JSONDecodeError, TypeError):
            print(text)
    if result.get("isError"):
        sys.exit(1)


if __name__ == "__main__":
    main()
