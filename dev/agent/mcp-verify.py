#!/usr/bin/env python3
"""Verify the local @Human MCP surface end to end.

Usage:
  mcp-verify.py             # all sections
  mcp-verify.py auth        # auth matrix only
  mcp-verify.py schema      # declared-contract checks only
  mcp-verify.py scope       # group filtering and risk ceiling
  mcp-verify.py exercise    # create/read/page/delete against real data
  mcp-verify.py identity    # create/wire/read/delete users, groups, roles
  mcp-verify.py automation  # triggers and the event-type catalogue
  mcp-verify.py scripts     # Corredor script list, test, run and run history
  mcp-verify.py cost        # tool-list size in tokens

Why this exists: unit tests assert what the code declares, not what the server
answers. The /api/mcp auth fix passed its unit tests and did nothing, because
HttpTokenValidator lets a request with no token through — that was only visible
by asking the running server. Run this after every batch.

Exercise mode writes to the dev server and deletes what it creates; nothing it
makes is in the cleanup ledger, so a run that dies mid-way leaves rows to remove
by hand. Local-only.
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
MCP = API + "/mcp"
# The listing summarises every tool by default. Auditing what tools declare
# needs the documented tooling opt-out; agents must never use it.
MCP_ALL = MCP + "?docs=full"


def no_limit_lookups():
    """The lookups registry_test.go exempts from declaring a limit."""
    import re
    path = os.path.join(AGENT_DIR, "..", "..", "server", "tests", "mcp", "registry_test.go")
    with open(path, encoding="utf-8") as f:
        block = re.search(r"noLimit := map\[string\]bool\{(.*?)\n\t\}", f.read(), re.S)
    return set(re.findall(r'"(\w+)":\s*true', block.group(1))) if block else set()


NO_LIMIT = no_limit_lookups()

if urllib.parse.urlparse(API).hostname not in ("localhost", "127.0.0.1", "::1"):
    sys.exit(f"mcp-verify.py is local-only; refusing to touch {API}")

TOKEN = subprocess.run(
    [os.path.join(AGENT_DIR, "token.sh")], capture_output=True, text=True, check=True
).stdout.strip()

PREFIX = f"agent-verify-{int(time.time())}"

failures = []
checks = 0


def check(ok, label, detail=""):
    global checks
    checks += 1
    if ok:
        print(f"  \033[32m✓\033[0m {label}")
    else:
        print(f"  \033[31m✗\033[0m {label}{(' — ' + detail) if detail else ''}")
        failures.append(label)


def post(body, sid=None, token=TOKEN, raw_status=False, url=None):
    h = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
    if token is not None:
        h["Authorization"] = f"Bearer {token}"
    if sid:
        h["Mcp-Session-Id"] = sid
    req = urllib.request.Request(url or MCP, data=json.dumps(body).encode(), headers=h, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            body_text, status, new_sid = r.read().decode(), r.status, r.headers.get("Mcp-Session-Id")
    except urllib.error.HTTPError as e:
        if raw_status:
            return None, None, e.code
        raise
    # Match the reply by id. Since progressive disclosure fires
    # notifications/tools/list_changed, a response frame is no longer
    # necessarily the first data: line in the stream.
    msgs = []
    if body_text.startswith(("event:", "data:")) or "\ndata:" in body_text:
        for line in body_text.splitlines():
            if line.startswith("data:"):
                try:
                    msgs.append(json.loads(line[5:].strip()))
                except json.JSONDecodeError:
                    pass
    elif body_text.strip():
        msgs = [json.loads(body_text)]

    want = body.get("id")
    parsed = next((m for m in msgs if m.get("id") == want), msgs[0] if msgs else None)
    return (parsed, new_sid, status) if raw_status else (parsed, new_sid)


def rpc(method, params, sid=None, rid=1, url=None):
    resp, new_sid = post({"jsonrpc": "2.0", "id": rid, "method": method, "params": params}, sid, url=url)
    if resp and "error" in resp:
        raise RuntimeError(json.dumps(resp["error"]))
    return (resp or {}).get("result"), new_sid


def session(url=None):
    _, sid = rpc(
        "initialize",
        {"protocolVersion": "2025-03-26", "capabilities": {}, "clientInfo": {"name": "mcp-verify", "version": "1"}},
        url=url,
    )
    post({"jsonrpc": "2.0", "method": "notifications/initialized"}, sid, url=url)
    return sid


def list_tools_at(url):
    sid = session(url)
    tools, _ = rpc("tools/list", {}, sid, rid=2, url=url)
    return sid, sorted(tools["tools"], key=lambda t: t["name"])


def call(sid, name, args, rid=90, url=None):
    result, _ = rpc("tools/call", {"name": name, "arguments": args}, sid, rid=rid, url=url)
    text = "".join(c.get("text", "") for c in result.get("content", []))
    if result.get("isError"):
        raise RuntimeError(f"{name}: {text}")
    try:
        return json.loads(text)
    except json.JSONDecodeError:
        return text


# ---------------------------------------------------------------- auth matrix

INIT = {
    "jsonrpc": "2.0", "id": 1, "method": "initialize",
    "params": {"protocolVersion": "2025-03-26", "capabilities": {}, "clientInfo": {"name": "v", "version": "1"}},
}


def status_with(token):
    _, _, status = post(INIT, token=token, raw_status=True)
    return status


def verify_auth():
    print("\nauth matrix")
    check(status_with(None) == 401, "no token is rejected",
          "tool discovery lists every tool and description, so this must not be public")
    check(status_with(TOKEN) == 200, "valid token is accepted")

    # A malformed token used to yield 500: jwtauth's parse error carries no
    # Kind, so it rendered as a server fault rather than a rejected credential.
    check(status_with("not-a-real-token") == 401, "a malformed token is rejected as 401, not 500")


# ------------------------------------------------------------ declared schema


def verify_schema(_sid):
    print("\ndeclared contracts")
    _, tools = list_tools_at(MCP_ALL)
    check(len(tools) > 0, f"the full surface is {len(tools)} tools")

    untagged, bad_annotation, bad_ids, bad_lookup = [], [], [], []

    for t in tools:
        name, meta = t["name"], t.get("_meta") or {}
        risk = meta.get("human.dev/risk")
        groups = meta.get("human.dev/groups")
        ann = t.get("annotations") or {}
        props = (t.get("inputSchema") or {}).get("properties") or {}
        required = (t.get("inputSchema") or {}).get("required") or []

        if not risk or not groups:
            untagged.append(name)

        if ann.get("openWorldHint") is not False:
            bad_annotation.append(f"{name}: openWorldHint")
        if risk == "read" and (ann.get("readOnlyHint") is not True or ann.get("destructiveHint") is not False):
            bad_annotation.append(f"{name}: read tool annotated {ann}")
        if risk == "destructive" and ann.get("destructiveHint") is not True:
            bad_annotation.append(f"{name}: destructive tool not annotated destructive")

        for p, spec in props.items():
            if (p.endswith("ID") or p.endswith("IDs")) and spec.get("type") != "string":
                bad_ids.append(f"{name}.{p} is {spec.get('type')}")

        if name.endswith("_lookup"):
            resource = name[name.index("_") + 1: name.rindex("_")]
            camel = resource.split("_")[0] + "".join(p.title() for p in resource.split("_")[1:])
            for ref in (resource, resource + "ID", camel, camel + "ID"):
                if ref in required:
                    bad_lookup.append(f"{name} requires its own ref {ref}")
            # A lookup must be bounded, not necessarily paged. The exemptions
            # are the ones server/tests/mcp/registry_test.go lists, read from it.
            if "limit" not in props and name not in NO_LIMIT:
                bad_lookup.append(f"{name} declares no limit")

    check(not untagged, "every tool carries group and risk in _meta", ", ".join(untagged))
    check(not bad_annotation, "annotations agree with declared risk", "; ".join(bad_annotation))
    check(not bad_ids, "ID params are declared as strings", "; ".join(bad_ids))
    check(not bad_lookup, "lookups are bounded and their ref is optional", "; ".join(bad_lookup))
    return tools


# ------------------------------------------------------------------- exercise


def verify_exercise(sid):
    """Create real data, read it back, page it, then remove it.

    Paging is the point: a cursor that cannot be fed back is worse than no
    cursor, and that defect shipped once already.
    """
    print("\nexercise (writes to the dev server, cleans up after)")
    load_all(sid)
    ns = mod = None
    try:
        ns = call(sid, "compose_namespace_create", {"name": PREFIX, "slug": PREFIX})
        ns_id = ns.get("namespaceID") or ns.get("ID")
        check(bool(ns_id), "namespace created", json.dumps(ns)[:120])

        mod = call(sid, "compose_module_create", {
            "namespace": PREFIX, "name": f"{PREFIX}-mod", "handle": "agent_verify_mod",
            "fields": json.dumps([{"name": "title", "kind": "String"}]),
        })
        check(bool(mod), "module created")

        for i in range(3):
            call(sid, "compose_record_create", {
                "namespace": PREFIX, "module": "agent_verify_mod",
                "values": json.dumps({"title": f"row {i}"}),
            })

        first = call(sid, "compose_record_lookup", {
            "namespace": PREFIX, "module": "agent_verify_mod", "limit": "2",
        })
        rows = first.get("records") or []
        cursor = first.get("nextPageCursor")
        check(len(rows) == 2, f"limit is honoured (got {len(rows)})")
        check(bool(cursor), "a next-page cursor is returned")

        if cursor:
            second = call(sid, "compose_record_lookup", {
                "namespace": PREFIX, "module": "agent_verify_mod",
                "limit": "2", "pageCursor": cursor,
            })
            check(isinstance(second.get("records"), list),
                  "the cursor round-trips", "a cursor that cannot be fed back is the defect this catches")

        listing = call(sid, "compose_namespace_lookup", {})
        check("namespaces" in listing,
              "namespace list mode is reachable with no ref",
              "it used to be unreachable because the ref was marked required")
    finally:
        if ns is not None:
            try:
                call(sid, "compose_namespace_delete", {"namespace": PREFIX})
                print(f"  \033[90m·\033[0m cleaned up {PREFIX}")
            except Exception as e:  # noqa: BLE001 - cleanup must not mask a real failure
                print(f"  \033[33m·\033[0m cleanup failed, remove {PREFIX} by hand: {e}")


# ----------------------------------------------------------------- token cost


def verify_scope():
    """Group narrows the listing; risk narrows it AND refuses on dispatch.

    The distinction is the point: a filter only affects tools/list, so a client
    that already knew a tool's name could still call it. If the ceiling did not
    refuse at dispatch it would mean nothing.
    """
    print("\nscope (group filtering and risk ceiling)")

    _, all_tools = list_tools_at(MCP_ALL)
    names = {t["name"] for t in all_tools}

    _, configuring = list_tools_at(MCP + "/configuring?docs=full")
    _, usage = list_tools_at(MCP + "/usage?docs=full")

    meta = {"human_tool_search", "human_tool_load"}
    cfg = {t["name"] for t in configuring} - meta
    use = {t["name"] for t in usage} - meta
    names = names - meta
    check(cfg and use, f"group endpoints list subsets (configuring {len(cfg)}, usage {len(use)})")
    check(cfg < names and use < names, "each group is a strict subset of the full list")
    # CONVENTIONS.md §3 allows a tool in more than one group and says to prefer
    # one, because a tool that feels like both is usually two tools. The
    # exception is a tool that is ABOUT the surface rather than part of it:
    # system_skill_lookup documents configuring and usage tools alike, and one
    # group would hide the guidance from exactly the sessions it was written
    # for. An entry here is a claim that the tool is cross-cutting, not a way
    # to quiet a tagging mistake.
    # The four compose lookups are how a usage session finds the namespace,
    # module or chart it then works with.
    cross_cutting = {"system_skill_lookup", "compose_namespace_lookup", "compose_module_lookup",
                     "compose_chart_lookup", "compose_chart_color_scheme_lookup"}
    overlap = (cfg & use) - cross_cutting
    check(not overlap, "configuring and usage overlap only where intended",
          ", ".join(sorted(overlap)))
    # project is a task surface (CONVENTIONS.md §3): every system_project_*
    # tool is in it and in no other group, and the shared tools it also lists
    # keep their own.
    _, project = list_tools_at(MCP + "/project?docs=full")
    proj = {t["name"] for t in project} - meta
    project_extras = {"system_skill_lookup", "system_llm_provider_lookup",
                      "automation_event_type_lookup", "automation_taq_construct_lookup",
                      "automation_workflow_function_lookup", "compose_page_block_schema",
                      "system_theme_lookup"}
    family = {n for n in proj if n.startswith("system_project_")}
    stray = proj - family - project_extras
    check(proj and not stray, f"the project group lists the project family and its extras ({len(proj)})",
          ", ".join(sorted(stray)))
    # site-promotion is a task surface too: the steps of a promotion and the
    # lookups they pick from (CONVENTIONS.md §3)
    _, promo = list_tools_at(MCP + "/site-promotion?docs=full")
    promo = {t["name"] for t in promo} - meta
    promo_want = {"system_export_link", "system_import_fetch", "system_import_plan",
                  "system_import_apply", "system_import_prune", "system_import_discard",
                  "system_project_publish", "system_project_lookup", "system_project_gate_lookup",
                  "system_llm_provider_lookup", "system_skill_lookup"}
    check(promo == promo_want, f"the site-promotion group lists the promotion steps and their lookups ({len(promo)})",
          "extra: " + ", ".join(sorted(promo - promo_want)) + "; missing: " + ", ".join(sorted(promo_want - promo)))
    check(cfg | use | proj | promo == names, "the groups together account for every tool",
          "missing: " + ", ".join(sorted(names - (cfg | use | proj | promo))))
    check(not family & (cfg | use), "a project tool is in no other group",
          ", ".join(sorted(family & (cfg | use))))
    check(proj - family <= cfg | use, "the shared tools the project group lists keep their own group",
          ", ".join(sorted(proj - family - (cfg | use))))

    _, read_only = list_tools_at(MCP + "?maxRisk=read&docs=full")
    risks = {(t.get("_meta") or {}).get("human.dev/risk") for t in read_only}
    check(risks <= {"read"}, f"a read ceiling lists only read tools (saw {sorted(r for r in risks if r)})")

    # The part a filter cannot do: refuse a call by name.
    sid = session(MCP + "?maxRisk=read")
    writer = next((t["name"] for t in all_tools
                   if (t.get("_meta") or {}).get("human.dev/risk") == "destructive"), None)
    if writer:
        try:
            call(sid, writer, {}, url=MCP + "?maxRisk=read")
            check(False, f"a capped session refuses to dispatch {writer}", "the call went through")
        except RuntimeError as e:
            check("capped at" in str(e), f"a capped session refuses to dispatch {writer}", str(e)[:120])


def verify_identity(sid):
    """Exercise the identity tools against real data.

    These 38 tools shipped build-verified only. Identity is the batch where a
    contract mistake is least visible from a schema and most consequential in
    effect, so this creates a user, a group and a role, wires them together,
    reads the wiring back, and removes all three.
    """
    print("\nidentity (writes to the dev server, cleans up after)")
    load_all(sid)

    email = f"{PREFIX}@local.dev"
    created = {}

    try:
        user = call(sid, "system_user_create", {
            "email": email, "handle": PREFIX.replace("-", "_"), "name": "Verify User",
        })
        created["user"] = user.get("userID")
        check(bool(created["user"]), "user created", json.dumps(user)[:120])

        role = call(sid, "system_role_create", {
            "name": f"{PREFIX} role", "handle": PREFIX.replace("-", "_") + "_role",
        })
        created["role"] = role.get("roleID")
        check(bool(created["role"]), "role created")

        # Every non-root group needs a parent — checkPaths rejects a group with
        # no paths — so find the root and hang the test group off it.
        groups = call(sid, "system_user_group_lookup", {"limit": "100"})
        root = next((g for g in (groups.get("userGroups") or groups.get("groups") or [])
                     if g.get("isRoot")), None)
        check(root is not None, "the root user group is discoverable via isRoot",
              json.dumps(groups)[:160])

        if root:
            group = call(sid, "system_user_group_create", {
                "handle": PREFIX.replace("-", "_") + "_grp",
                "short": "verify group",
                "parents": json.dumps([root.get("handle") or root.get("userGroupID")]),
            })
            created["group"] = group.get("userGroupID")
            check(bool(created["group"]), "user group created under the root group")

        # The wiring is the part a schema cannot prove: a member added through
        # one tool must be visible through another.
        call(sid, "system_role_member_add", {"role": created["role"], "user": created["user"]})
        members = call(sid, "system_role_member_list", {"role": created["role"]})
        blob = json.dumps(members)
        check(str(created["user"]) in blob, "an added member shows up in member_list", blob[:160])

        # And the reverse direction, which goes through a different filter path.
        holders = call(sid, "system_user_lookup", {"role": created["role"]})
        check(str(created["user"]) in json.dumps(holders),
              "the member is findable by filtering users on that role")

        found = call(sid, "system_user_lookup", {"user": email})
        check(str(created["user"]) in json.dumps(found), "a user resolves by email")

        # Suspend is not delete, and suspended users are hidden by default.
        call(sid, "system_user_suspend", {"user": created["user"]})
        visible = json.dumps(call(sid, "system_user_lookup", {"query": PREFIX}))
        hidden = str(created["user"]) not in visible
        check(hidden, "a suspended user drops out of the default listing")

        withsusp = call(sid, "system_user_lookup", {"query": PREFIX, "includeSuspended": True})
        check(str(created["user"]) in json.dumps(withsusp), "includeSuspended brings it back")
        call(sid, "system_user_unsuspend", {"user": created["user"]})

    finally:
        for tool, key in (("system_role_delete", "role"),
                          ("system_user_group_delete", "group"),
                          ("system_user_delete", "user")):
            if created.get(key):
                try:
                    call(sid, tool, {_refname(tool): created[key]})
                except Exception as e:  # noqa: BLE001 - cleanup must not mask a failure
                    print(f"  \033[33m·\033[0m cleanup of {key} failed, remove by hand: {e}")
        print(f"  \033[90m·\033[0m cleaned up {PREFIX} user/group/role")


def verify_automation(sid):
    """Exercise the trigger and event-type tools.

    Unlike compose and identity, this cannot create its own subject: there is no
    workflow_create tool, so a trigger has to attach to a workflow that already
    exists. It is created **disabled** so it can never fire, and removed in a
    finally — but it does briefly re-register its workflow's triggers, which is
    why it prefers a workflow named "Test" over a real one.
    """
    print("\nautomation (attaches a disabled trigger to an existing workflow)")
    load_all(sid)

    catalogue = call(sid, "automation_event_type_lookup", {"resourceType": "system"})
    types_ = catalogue.get("eventTypes") or []
    check(bool(types_), "the event type catalogue resolves",
          "trigger create cannot be validated without a valid eventType pair")
    if not types_:
        return

    # onManual is the safest event: it fires only when someone runs the
    # workflow by hand, never on its own.
    pair = next((e for e in types_ if e.get("eventType") == "onManual"), types_[0])

    wfs = (call(sid, "automation_workflow_lookup", {"limit": "50"}) or {}).get("workflows") or []
    if not wfs:
        print("  \033[33m·\033[0m no workflows on this server — skipping the trigger exercise")
        return

    wf = next((w for w in wfs if (w.get("name") or "").strip().lower() == "test"), wfs[0])
    print(f"  \033[90m·\033[0m using workflow {wf['workflowID']} ({wf.get('name') or 'unnamed'!r})")

    trigger_id = None
    try:
        created = call(sid, "automation_trigger_create", {
            "workflow": wf["workflowID"],
            "eventType": pair["eventType"],
            "resourceType": pair["resourceType"],
            "enabled": False,
            "description": f"{PREFIX} verification trigger",
        })
        trigger_id = created.get("triggerID")
        check(bool(trigger_id), "trigger created", json.dumps(created)[:160])

        if trigger_id:
            # includeDisabled, because the trigger is deliberately created
            # disabled and the lookup excludes disabled triggers by default —
            # the same StateExcluded default that TAQ lookup has.
            found = call(sid, "automation_trigger_lookup",
                         {"workflow": wf["workflowID"], "includeDisabled": True})
            check(str(trigger_id) in json.dumps(found),
                  "the new trigger is findable by filtering on its workflow")

            hidden = call(sid, "automation_trigger_lookup", {"workflow": wf["workflowID"]})
            check(str(trigger_id) not in json.dumps(hidden),
                  "a disabled trigger is hidden from the default listing")

            one = call(sid, "automation_trigger_lookup", {"triggerID": trigger_id})
            check(str(trigger_id) in json.dumps(one), "a trigger resolves by id")

            call(sid, "automation_trigger_update", {"triggerID": trigger_id, "enabled": False,
                                                    "description": f"{PREFIX} updated"})
            check(True, "trigger update succeeds")
    finally:
        if trigger_id:
            try:
                call(sid, "automation_trigger_delete", {"triggerID": trigger_id})
                print(f"  \033[90m·\033[0m removed trigger {trigger_id}")
            except Exception as e:  # noqa: BLE001 - cleanup must not mask a failure
                print(f"  \033[33m·\033[0m cleanup failed, remove trigger {trigger_id} by hand: {e}")


PING_SCRIPT = "/server-scripts/SystemPing.js:default"


def verify_scripts(sid):
    """Exercise the Corredor script tools against the fixture extension.

    Needs the worktree's Corredor with dev/fixtures/corredor mounted, which
    `worktree.sh up` does; without it the section says so and stops. The ping
    script only answers, so testing and running it changes nothing.
    """
    print("\nscripts (tests and runs the fixture's SystemPing)")
    load_all(sid)

    listing = call(sid, "system_script_lookup", {"limit": "200"})
    corredor = listing.get("corredor") or {}
    check("scripts" in listing and "enabled" in corredor,
          "script list mode answers with the scripts and Corredor's state", json.dumps(listing)[:160])
    if not corredor.get("enabled"):
        print("  \033[33m·\033[0m Corredor is off on this server — skipping the run exercise")
        return

    names = {s.get("name") for s in listing.get("scripts") or []}
    if PING_SCRIPT not in names:
        print(f"  \033[33m·\033[0m {PING_SCRIPT} is not deployed here — skipping the run exercise")
        return

    one = call(sid, "system_script_lookup", {"script": PING_SCRIPT})
    check(one.get("manual") is True and "references" in one,
          "one script comes back with its definition and references", json.dumps(one)[:160])

    tested = call(sid, "system_script_exec", {"script": PING_SCRIPT, "args": json.dumps({"ping": PREFIX})})
    run = tested.get("run") or {}
    check(run.get("status") == "completed" and PREFIX in json.dumps(tested.get("result")),
          "a test returns what the script returned and its run", json.dumps(tested)[:200])

    ran = call(sid, "system_script_exec", {"script": PING_SCRIPT, "mode": "run"})
    check((ran.get("run") or {}).get("status") == "completed", "a run fires the manual trigger",
          json.dumps(ran)[:200])

    if run.get("runID"):
        stored = call(sid, "system_script_lookup", {"run": run["runID"]})
        check(stored.get("runID") == run["runID"] and stored.get("kind") == "test",
              "the test run is stored and reads back by runID", json.dumps(stored)[:160])

        runs = call(sid, "system_script_lookup", {"runs": True, "script": PING_SCRIPT, "limit": "5"})
        check(any(r.get("runID") == run["runID"] for r in runs.get("runs") or []),
              "the runs listing holds the test run")

    try:
        call(sid, "system_script_exec", {"script": "/server-scripts/agent-verify-missing.js:default"})
        check(False, "an unknown script fails the call", "the call went through")
    except RuntimeError as e:
        check("system_script_exec" in str(e), "an unknown script fails the call", str(e)[:120])


def _refname(tool):
    """The ref param for a delete tool: system_user_group_delete -> userGroup."""
    resource = tool[len("system_"): -len("_delete")]
    head, *rest = resource.split("_")
    return head + "".join(p.title() for p in rest)


def load_all(sid):
    """Pull every tool into this session so the exercises can call them."""
    _, every = list_tools_at(MCP_ALL)
    names = [t["name"] for t in every if not t["name"].startswith("human_tool_")]
    for i in range(0, len(names), 40):
        call(sid, "human_tool_load", {"names": json.dumps(names[i:i + 40])}, rid=80 + i)


def verify_cost(tools):
    print("\ntool-list cost")
    payload = json.dumps({"tools": tools})
    # ~4 chars per token is the usual rule of thumb; exact enough to argue about
    # whether group filtering is worth building.
    approx = len(payload) // 4
    print(f"  full surface: {len(tools)} tools, ~{approx:,} tokens")

    _, initial = list_tools_at(MCP)
    start = len(json.dumps(initial)) // 4
    print(f"  what a session actually starts with: {len(initial)} tools, ~{start:,} tokens"
          f"  ({approx / max(start, 1):.0f}x smaller)")
    if tools:
        worst = max(tools, key=lambda t: len(json.dumps(t)))
        print(f"  largest: {worst['name']} (~{len(json.dumps(worst)) // 4:,} tokens)")

    # Project from the slim listing, which is what a session actually pays.
    # Projecting the full surface answered a question nobody asks and made the
    # slim listing look like it had not helped.
    n = max(len(tools), 1)
    print(f"  projected at 200 tools: ~{start * 200 // n:,} tokens per request"
          f"  (full descriptions would be ~{approx * 200 // n:,})")


def main():
    want = sys.argv[1] if len(sys.argv) > 1 else "all"
    print(f"verifying {MCP}")

    if want in ("all", "auth"):
        verify_auth()

    sid = session()
    tools = []
    if want in ("all", "schema", "cost"):
        tools = verify_schema(sid)
    if want in ("all", "scope"):
        verify_scope()
    if want in ("all", "exercise"):
        verify_exercise(sid)
    if want in ("all", "identity"):
        verify_identity(sid)
    if want in ("all", "automation"):
        verify_automation(sid)
    if want in ("all", "scripts"):
        verify_scripts(sid)
    if want in ("all", "cost"):
        verify_cost(tools)

    print(f"\n{checks - len(failures)}/{checks} checks passed")
    if failures:
        print("failed: " + "; ".join(failures))
        sys.exit(1)


if __name__ == "__main__":
    main()
