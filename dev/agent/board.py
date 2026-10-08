"""The peer board: what every checkout on this machine is doing, and mail
between the sessions driving them.

Three kinds of fact, kept apart because they age differently:

  derived   the files each checkout changes, read from git — true without
            anyone reporting it. A worktree's are everything since its
            merge-base with main, committed or not; the primary's are its
            uncommitted files, whoever made them.
  declared  a checkout's task line and intended files (`set`), the issues a
            session raises for everybody (`issue`), and backlog claims
            (`backlog.sh claim`). Only as true as the last session to write.
  mail      `send` appends to the addressee's inbox; the hook delivers it into
            that session's context once.

Everything lives under the shared .state/board, so every worktree reads and
writes the same board. Writes are single appended lines or whole-file renames,
so two sessions writing at once never leave a torn record.

Which session drives a checkout comes from Claude Code's own session files
(~/.claude/sessions/<pid>.json): the worktree registry records the session that
made a worktree, `set` records the one that last declared, and the session
file turns that id into the name SendMessage addresses and says whether it is
still running.
"""

import fnmatch
import glob
import hashlib
import json
import os
import secrets
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
STATE = os.path.realpath(os.environ.get("BOARD_STATE_DIR") or os.path.join(HERE, ".state"))
BOARD = os.path.join(STATE, "board")
WT_DIR = os.path.join(STATE, "worktrees")
BACKLOG = os.path.join(STATE, "backlog.jsonl")
SESSIONS = os.environ.get("CLAUDE_SESSIONS_DIR") or os.path.expanduser("~/.claude/sessions")
MAIN = os.environ.get("BOARD_MAIN", "main")

# How long a checkout's changed-file list is reused. The hooks run on every
# prompt and every edit; a git walk of each checkout per call is seconds.
CACHE_TTL = float(os.environ.get("BOARD_CACHE_TTL", 30))
ISSUE_TTL = 4 * 3600


def now():
    return time.time()


def stamp(t=None):
    return time.strftime("%Y-%m-%dT%H:%M:%S%z", time.localtime(t or now()))


def ago(t):
    s = int(now() - t)
    if s < 90:
        return "%ds ago" % s
    if s < 5400:
        return "%dm ago" % (s // 60)
    if s < 129600:
        return "%dh ago" % (s // 3600)
    return "%dd ago" % (s // 86400)


def read_json(path, default=None):
    try:
        with open(path) as fh:
            return json.load(fh)
    except (OSError, ValueError):
        return default


def write_json(path, data):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    tmp = "%s.%s.tmp" % (path, secrets.token_hex(3))
    with open(tmp, "w") as fh:
        json.dump(data, fh)
    os.replace(tmp, path)


def append(path, record):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "a") as fh:
        fh.write(json.dumps(record) + "\n")


def read_lines(path):
    out = []
    try:
        with open(path) as fh:
            for line in fh:
                line = line.strip()
                if line:
                    try:
                        out.append(json.loads(line))
                    except ValueError:
                        pass
    except OSError:
        pass
    return out


def git(path, *args):
    r = subprocess.run(["git", "-C", path] + list(args), capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def die(msg):
    sys.stderr.write("board: %s\n" % msg)
    sys.exit(1)


# --- sessions ----------------------------------------------------------------


def alive(pid):
    try:
        os.kill(int(pid), 0)
        return True
    except (OSError, ValueError, TypeError):
        return False


def sessions():
    """sessionId -> {name, status, live}. A resumed session has one file per
    process it ran in; the live one wins."""
    out = {}
    for f in glob.glob(os.path.join(SESSIONS, "*.json")):
        d = read_json(f) or {}
        sid = d.get("sessionId")
        if not sid:
            continue
        s = {
            "name": d.get("name") or sid[:8],
            "status": d.get("status") or "?",
            "live": alive(d.get("pid")),
        }
        if sid not in out or (s["live"] and not out[sid]["live"]):
            out[sid] = s
    return out


# --- checkouts ---------------------------------------------------------------


def primary_path():
    for line in git(REPO, "worktree", "list", "--porcelain").splitlines():
        if line.startswith("worktree "):
            return line[len("worktree ") :]
    return REPO


def checkouts():
    """The primary, then every registered worktree whose checkout exists."""
    out = [{"name": "primary", "path": primary_path(), "session": None, "created": None}]
    for f in sorted(glob.glob(os.path.join(WT_DIR, "*.json"))):
        m = read_json(f) or {}
        if m.get("name") and m.get("path") and os.path.isdir(m["path"]):
            out.append(
                {
                    "name": m["name"],
                    "path": m["path"],
                    "session": m.get("session"),
                    "created": m.get("created"),
                }
            )
    return out


def entry(co):
    """A checkout's declared state, or None when it was written for an earlier
    worktree of the same name."""
    e = read_json(os.path.join(BOARD, "status", co["name"] + ".json"))
    if not e or (co["name"] != "primary" and e.get("created") != co["created"]):
        return None
    return e


def owner(co, e):
    if e and e.get("session"):
        return e["session"]
    return co.get("session")


def work(co, fresh=False):
    """What this checkout changes: {"commits": {sha: [file]}, "dirty": [file]}.
    A worktree's commits are main..HEAD; the primary has none of its own.
    Kept per commit so two branches stacked on each other do not report the
    commits they share as an overlap."""
    cache = os.path.join(BOARD, "cache", co["name"] + ".json")
    c = read_json(cache)
    if not fresh and c and c.get("path") == co["path"] and now() - c.get("ts", 0) < CACHE_TTL:
        return c["work"]
    p = co["path"]
    commits = {}
    if co["name"] != "primary":
        sha = None
        for line in git(p, "log", "--name-only", "--format=%x00%H", MAIN + "..HEAD").split("\n"):
            if line.startswith("\0"):
                sha = line[1:]
                commits[sha] = []
            elif line and sha:
                commits[sha].append(line)
    dirty = set(git(p, "diff", "--name-only", "HEAD").split("\n"))
    dirty |= set(git(p, "ls-files", "--others", "--exclude-standard").split("\n"))
    w = {"commits": commits, "dirty": sorted(f for f in dirty if f)}
    try:
        write_json(cache, {"path": p, "ts": now(), "work": w})
    except OSError:
        pass
    return w


def changed(co, fresh=False):
    """Every file this checkout changes, relative to its root."""
    w = work(co, fresh)
    files = set(w["dirty"])
    for fs in w["commits"].values():
        files.update(fs)
    return sorted(files)


def own(co, against):
    """Files co changes that against does not already carry: its uncommitted
    files, and those of its commits against's branch does not contain."""
    a, b = work(co), work(against)
    files = set(a["dirty"])
    for sha, fs in a["commits"].items():
        if sha not in b["commits"]:
            files.update(fs)
    return files


def overlap(x, y):
    return sorted(own(x, y) & own(y, x))


def mine(cos, me):
    """The checkouts this session drives: the one this script was run from,
    when that is a worktree, else every worktree the session owns, else the
    primary."""
    for co in cos:
        if co["name"] != "primary" and os.path.realpath(co["path"]) == os.path.realpath(REPO):
            return [co]
    owned = [co for co in cos if co["name"] != "primary" and me and owner(co, entry(co)) == me]
    return owned or [cos[0]]


def pick(cos, me, wt):
    if wt:
        for co in cos:
            if co["name"] == wt:
                return co
        die("no checkout named %s — worktree.sh list" % wt)
    m = mine(cos, me)
    if len(m) > 1:
        die("this session drives %s — pick one with --wt" % ", ".join(c["name"] for c in m))
    return m[0]


def declared_match(rel, globs):
    return any(rel == g or fnmatch.fnmatch(rel, g) or rel.startswith(g.rstrip("/") + "/") for g in globs)


def touching(cos, co_of_file, rel):
    """Other checkouts whose diff or declared files hold rel."""
    hits = []
    for co in cos:
        if co["name"] == co_of_file["name"]:
            continue
        e = entry(co)
        why = []
        if rel in own(co, co_of_file):
            why.append("changed")
        if e and declared_match(rel, e.get("files") or []):
            why.append("declared")
        if why:
            hits.append((co, e, why))
    return hits


def checkout_of(cos, path):
    path = os.path.realpath(path)
    best = None
    for co in cos:
        root = os.path.realpath(co["path"])
        if path == root or path.startswith(root + os.sep):
            if not best or len(root) > len(os.path.realpath(best["path"])):
                best = co
    return best


# --- issues, claims, mail ----------------------------------------------------


def fold(records):
    items = {}
    for r in records:
        if "id" in r:
            items.setdefault(r["id"], {}).update(r)
    return list(items.values())


def issues():
    t = now()
    return [
        i
        for i in fold(read_lines(os.path.join(BOARD, "issues.jsonl")))
        if not i.get("resolved") and i.get("expires", 0) > t
    ]


def claims(cos, sess):
    """Open backlog items under a claim whose owner can still act, as checkout
    name -> [item]. A session's claim sits with the one worktree it drives,
    else with the primary. A claim lapses with its session; a removed
    worktree's never shows, since the worktree is no longer a checkout."""
    out = {}
    for i in fold(read_lines(BACKLOG)):
        by = i.get("claimed_by") or ""
        if i.get("status") != "open":
            continue
        if by.startswith("wt:"):
            where = by[3:]
        elif by.startswith("s:") and (sess.get(by[2:]) or {}).get("live"):
            owned = [c["name"] for c in cos if c["name"] != "primary" and owner(c, entry(c)) == by[2:]]
            where = owned[0] if len(owned) == 1 else "primary"
        else:
            continue
        out.setdefault(where, []).append(i)
    return out


def inbox_path(addr):
    return os.path.join(BOARD, "inbox", addr + ".jsonl")


def my_inboxes(cos, me):
    out = ["wt-" + c["name"] for c in mine(cos, me) if c["name"] != "primary"]
    if me:
        out.append("s-" + me)
    return out


def unread(addr):
    msgs = read_lines(inbox_path(addr))
    cursor = read_json(inbox_path(addr) + ".read", {}) or {}
    return msgs[cursor.get("n", 0) :], len(msgs)


def mark_read(addr, n):
    write_json(inbox_path(addr) + ".read", {"n": n, "ts": now()})


# --- rendering ---------------------------------------------------------------


def who(sid, sess):
    if not sid:
        return "unowned"
    s = sess.get(sid)
    if not s:
        return "session %s (ended)" % sid[:8]
    return "%s %s" % (s["name"], s["status"] if s["live"] else "(ended)")


def peer_lines(cos, me, sess, cl):
    """One line per checkout other than mine, plus the overlaps with mine.
    Returns (lines, stable) — stable is what the change detector hashes:
    no clocks, no busy/idle flicker, no file counts."""
    my = mine(cos, me)
    lines, stable = [], []
    for co in cos:
        if co in my:
            continue
        e = entry(co)
        files = changed(co)
        if not files and not e and co["name"] == "primary":
            continue
        sid = owner(co, e)
        task = (e or {}).get("task")
        hits = set()
        for c in my:
            hits.update(overlap(c, co))
            if e:
                hits.update(f for f in own(c, co) if declared_match(f, e.get("files") or []))
        hits = sorted(hits)
        head = "- %s · %s" % (co["name"], who(sid, sess) if co["name"] != "primary" else "shared, uncommitted")
        if task:
            head += ' · "%s"' % task
        head += " · %d file%s" % (len(files), "" if len(files) == 1 else "s")
        lines.append(head)
        if e and e.get("files"):
            lines.append("    intends: %s" % ", ".join(e["files"]))
        if hits:
            lines.append("    OVERLAPS YOURS: %s" % ", ".join(hits[:8]) + (" …" if len(hits) > 8 else ""))
        cs = cl.get(co["name"], [])
        if cs:
            lines.append("    claimed: %s" % ", ".join("%s %s" % (i["id"], i["text"][:60]) for i in cs))
        name = (sess.get(sid) or {}).get("name") if sid else None
        stable.append([co["name"], name, task, (e or {}).get("files"), hits, [i["id"] for i in cs]])
    return lines, stable


def digest(me, always=False, consume=True):
    """What the prompt hook injects: peers, issues, unread mail. Empty when
    none of it changed since this session last saw it, unless always."""
    cos = checkouts()
    sess = sessions()
    cl = claims(cos, sess)
    peers, stable = peer_lines(cos, me, sess, cl)
    iss = issues()
    mail = []
    for addr in my_inboxes(cos, me):
        msgs, n = unread(addr)
        mail += msgs
        if msgs and consume:
            mark_read(addr, n)

    stable.append(sorted(i["id"] for i in iss))
    h = hashlib.sha1(json.dumps(stable, sort_keys=True).encode()).hexdigest()
    seen = os.path.join(BOARD, "seen", (me or "anon") + ".json")
    last = (read_json(seen) or {}).get("hash")
    if consume:
        write_json(seen, {"hash": h, "ts": now()})
    if not always and h == last and not mail:
        return ""

    my = mine(cos, me)
    out = ["Peer board (dev/agent/board.sh) — you drive: %s" % ", ".join(c["name"] for c in my)]
    out += peers or ["- no other checkout is changing anything"]
    if iss:
        out.append("Issues raised by sessions:")
        for i in iss:
            out.append("- [%s] %s — %s, %s" % (i["id"], i["text"], i.get("by"), ago(i["at"])))
    if mail:
        out.append("Messages for you (answer with SendMessage while the sender is live, else board.sh send):")
        for m in mail:
            out.append("- from %s (%s), %s: %s" % (m.get("from"), m.get("checkout"), ago(m["at"]), m["text"]))
    return "\n".join(out)


# --- commands ----------------------------------------------------------------


def opts(argv, flags, bools=()):
    pos, kv = [], {}
    i = 0
    while i < len(argv):
        a = argv[i]
        if a in bools:
            kv[a] = True
            i += 1
        elif a in flags:
            if i + 1 >= len(argv):
                die("%s needs a value" % a)
            kv[a] = argv[i + 1]
            i += 2
        elif a.startswith("--"):
            die("unknown flag %s" % a)
        else:
            pos.append(a)
            i += 1
    return pos, kv


def me_env():
    return os.environ.get("CLAUDE_CODE_SESSION_ID") or None


def csv(s):
    return [x.strip() for x in (s or "").split(",") if x.strip()]


def cmd_show(argv):
    _, kv = opts(argv, (), ("--json", "--fresh"))
    me = me_env()
    cos = checkouts()
    sess = sessions()
    cl = claims(cos, sess)
    my = mine(cos, me)
    rows = []
    for co in cos:
        work(co, kv.get("--fresh"))
        e = entry(co)
        sid = owner(co, e)
        rows.append(
            {
                "checkout": co["name"],
                "path": co["path"],
                "session": sid,
                "sessionName": (sess.get(sid) or {}).get("name") if sid else None,
                "sessionLive": bool((sess.get(sid) or {}).get("live")) if sid else False,
                "task": (e or {}).get("task"),
                "intends": (e or {}).get("files") or [],
                "changed": changed(co),
                "claims": [i["id"] for i in cl.get(co["name"], [])],
                "mine": co in my,
            }
        )
    if kv.get("--json"):
        print(json.dumps({"checkouts": rows, "issues": issues()}, indent=2))
        return
    for n, r in enumerate(rows):
        co = cos[n]
        tag = "  ← you" if r["mine"] else ""
        if r["checkout"] == "primary":
            by = "shared, uncommitted"
        else:
            by = who(r["session"], sess)
        print("%s · %s · %d changed%s" % (r["checkout"], by, len(r["changed"]), tag))
        if r["task"]:
            print("    task:    %s" % r["task"])
        if r["intends"]:
            print("    intends: %s" % ", ".join(r["intends"]))
        if r["claims"]:
            print("    claimed: %s" % ", ".join(r["claims"]))
        mine_c = work(co)["commits"]
        for other in cos[n + 1 :]:
            shared = len(set(mine_c) & set(work(other)["commits"]))
            if shared:
                print("    shares %d commit%s with %s" % (shared, "" if shared == 1 else "s", other["name"]))
            both = overlap(co, other)
            if both:
                print("    overlaps %s: %s%s" % (other["name"], ", ".join(both[:6]), " …" if len(both) > 6 else ""))
    iss = issues()
    if iss:
        print("issues:")
        for i in iss:
            print("  [%s] %s — %s, %s" % (i["id"], i["text"], i.get("by"), ago(i["at"])))


def cmd_set(argv):
    _, kv = opts(argv, ("--task", "--files", "--wt"))
    if "--task" not in kv and "--files" not in kv:
        die("usage: board.sh set --task T [--files GLOB,GLOB] [--wt NAME]")
    me = me_env()
    co = pick(checkouts(), me, kv.get("--wt"))
    e = entry(co) or {}
    if "--task" in kv:
        e["task"] = kv["--task"]
    if "--files" in kv:
        e["files"] = csv(kv["--files"])
    e.update({"session": me or e.get("session"), "created": co["created"], "ts": now()})
    write_json(os.path.join(BOARD, "status", co["name"] + ".json"), e)
    print("%s: %s" % (co["name"], e.get("task") or "(no task)"))


def cmd_clear(argv):
    _, kv = opts(argv, ("--wt",))
    co = pick(checkouts(), me_env(), kv.get("--wt"))
    try:
        os.remove(os.path.join(BOARD, "status", co["name"] + ".json"))
    except OSError:
        pass
    print("%s: cleared" % co["name"])


def cmd_issue(argv):
    pos, kv = opts(argv, ("--ttl", "--files", "--wt"))
    if not pos:
        die('usage: board.sh issue TEXT [--ttl 4h] [--files F,F]')
    ttl = kv.get("--ttl", "")
    secs = ISSUE_TTL
    if ttl:
        unit = {"m": 60, "h": 3600, "d": 86400}.get(ttl[-1])
        if not unit or not ttl[:-1].isdigit():
            die("--ttl takes 30m, 4h or 2d")
        secs = int(ttl[:-1]) * unit
    me = me_env()
    co = pick(checkouts(), me, kv.get("--wt"))
    i = {
        "id": "i" + secrets.token_hex(3),
        "text": " ".join(pos),
        "files": csv(kv.get("--files")) or None,
        "by": co["name"],
        "session": me,
        "at": now(),
        "expires": now() + secs,
    }
    append(os.path.join(BOARD, "issues.jsonl"), i)
    print(i["id"])


def cmd_resolve(argv):
    pos, kv = opts(argv, ("--note",))
    if not pos:
        die("usage: board.sh resolve ID [--note N]")
    path = os.path.join(BOARD, "issues.jsonl")
    if not any(r.get("id") == pos[0] for r in read_lines(path)):
        die("no issue %s" % pos[0])
    append(path, {"id": pos[0], "resolved": now(), "note": kv.get("--note"), "resolved_by": me_env()})
    print("%s resolved" % pos[0])


def address(cos, to):
    """A worktree name, or a session name as ListAgents prints it."""
    for co in cos:
        if co["name"] == to and to != "primary":
            return "wt-" + to, to
    if to == "primary":
        die("the primary is shared by several sessions — address the session by name (ListAgents)")
    for sid, s in sessions().items():
        if s["name"] == to:
            owned = [co for co in cos if co["name"] != "primary" and owner(co, entry(co)) == sid]
            if len(owned) == 1:
                return "wt-" + owned[0]["name"], owned[0]["name"]
            return "s-" + sid, "primary"
    die("no worktree or session named %s — board.sh shows both" % to)


def cmd_send(argv):
    pos, kv = opts(argv, ("--wt",))
    if len(pos) < 2:
        die("usage: board.sh send TO TEXT  (TO: worktree name or session name)")
    me = me_env()
    cos = checkouts()
    addr, where = address(cos, pos[0])
    co = pick(cos, me, kv.get("--wt"))
    s = sessions().get(me) if me else None
    msg = {
        "id": "m" + secrets.token_hex(3),
        "from": (s or {}).get("name") or (me or "a shell")[:8],
        "checkout": co["name"],
        "to": pos[0],
        "text": " ".join(pos[1:]),
        "at": now(),
    }
    append(inbox_path(addr), msg)
    print("%s → %s (%s)" % (msg["id"], pos[0], where))


def cmd_inbox(argv):
    _, kv = opts(argv, (), ("--all",))
    me = me_env()
    cos = checkouts()
    shown = 0
    for addr in my_inboxes(cos, me):
        msgs, n = unread(addr)
        if kv.get("--all"):
            msgs = read_lines(inbox_path(addr))
        for m in msgs:
            print("%s  from %s (%s), %s: %s" % (m["id"], m.get("from"), m.get("checkout"), ago(m["at"]), m["text"]))
            shown += 1
        mark_read(addr, n)
    if not shown:
        print("no unread messages" if not kv.get("--all") else "no messages")


def hook_input():
    try:
        return json.load(sys.stdin)
    except ValueError:
        return {}


def cmd_hook(argv):
    """Hook entry points. They never fail the session: any error is silence."""
    kind = argv[0] if argv else ""
    try:
        data = hook_input()
        me = data.get("session_id") or me_env()
        if kind in ("start", "prompt"):
            text = digest(me, always=(kind == "start"))
            if text:
                print(text)
        elif kind == "edit":
            ti = data.get("tool_input") or {}
            path = ti.get("file_path") or ti.get("notebook_path")
            if not path:
                return
            cos = checkouts()
            co = checkout_of(cos, path)
            if not co:
                return
            rel = os.path.relpath(os.path.realpath(path), os.path.realpath(co["path"]))
            hits = touching(cos, co, rel)
            if not hits:
                return
            sess = sessions()
            key = "%s:%s:%s" % (co["name"], rel, ",".join(sorted(h[0]["name"] for h in hits)))
            seen_path = os.path.join(BOARD, "seen", (me or "anon") + ".edits.json")
            seen = read_json(seen_path, []) or []
            if key in seen:
                return
            write_json(seen_path, (seen + [key])[-500:])
            parts = []
            for peer, e, why in hits:
                desc = peer["name"]
                if peer["name"] != "primary":
                    desc += " (%s)" % who(owner(peer, e), sess)
                if e and e.get("task"):
                    desc += ' "%s"' % e["task"]
                parts.append("%s — %s" % (desc, " and ".join(why)))
            note = "Peer board: %s in %s is also touched by %s. Expect a conflict at land, or coordinate (SendMessage / board.sh send)." % (
                rel,
                co["name"],
                "; ".join(parts),
            )
            print(
                json.dumps(
                    {
                        "systemMessage": note,
                        "hookSpecificOutput": {"hookEventName": "PostToolUse", "additionalContext": note},
                    }
                )
            )
    except Exception:
        if os.environ.get("BOARD_DEBUG"):
            raise


COMMANDS = {
    "show": cmd_show,
    "set": cmd_set,
    "clear": cmd_clear,
    "issue": cmd_issue,
    "resolve": cmd_resolve,
    "send": cmd_send,
    "inbox": cmd_inbox,
    "hook": cmd_hook,
}


def main(argv):
    if not argv or argv[0].startswith("--"):
        return cmd_show(argv)
    fn = COMMANDS.get(argv[0])
    if not fn:
        die("unknown command %s — board.sh show|set|clear|issue|resolve|send|inbox" % argv[0])
    fn(argv[1:])


if __name__ == "__main__":
    main(sys.argv[1:])
