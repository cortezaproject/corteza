// Tests for the peer board and backlog claims. A throwaway repo with two
// worktrees, a session directory standing in for ~/.claude/sessions, no
// server:
//
//   node --test dev/agent/board.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import {
  mkdtempSync,
  mkdirSync,
  rmSync,
  writeFileSync,
  copyFileSync,
  symlinkSync,
  existsSync,
  readFileSync,
  utimesSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const DEAD_PID = 2 ** 22 + 7

function git(cwd, ...args) {
  return execFileSync('git', ['-C', cwd, ...args], {
    env: {
      ...process.env,
      GIT_AUTHOR_NAME: 't',
      GIT_AUTHOR_EMAIL: 't@t',
      GIT_COMMITTER_NAME: 't',
      GIT_COMMITTER_EMAIL: 't@t',
      GIT_AUTHOR_DATE: '2026-01-01T00:00:00Z',
      GIT_COMMITTER_DATE: '2026-01-01T00:00:00Z',
    },
  }).toString()
}

function commit(cwd, file, body) {
  mkdirSync(dirname(join(cwd, file)), { recursive: true })
  writeFileSync(join(cwd, file), body)
  git(cwd, 'add', file)
  git(cwd, 'commit', '-qm', `touch ${file}`)
}

// primary on main; worktree a with one commit; worktree b branched from a,
// so it carries a's commit, plus one of its own; worktree c off main with a
// commit of its own. Sessions a and b are running, session c's process is
// gone, so c is idle.
function fixture() {
  const root = mkdtempSync(join(tmpdir(), 'board-'))
  const primary = join(root, 'primary')
  const agent = join(primary, 'dev', 'agent')
  mkdirSync(agent, { recursive: true })
  for (const f of ['board.py', 'board.sh', 'backlog.sh', 'common.sh', 'stack.sh', 'tty.sh']) {
    copyFileSync(join(HERE, f), join(agent, f))
  }
  writeFileSync(join(primary, '.gitignore'), 'dev/agent/.state\n')
  git(root, 'init', '-q', '-b', 'main', primary)
  commit(primary, 'shared.txt', 'base\n')
  commit(primary, 'other.txt', 'base\n')
  git(primary, 'add', '-A')
  git(primary, 'commit', '-qm', 'toolkit')

  const state = join(agent, '.state')
  mkdirSync(join(state, 'worktrees'), { recursive: true })
  const sessions = join(root, 'sessions')
  mkdirSync(sessions)

  // one file per session, named after its id: several stand in for running
  // sessions with this process's pid
  const session = (sid, pid, sname) =>
    writeFileSync(
      join(sessions, `${sid}.json`),
      JSON.stringify({ pid, sessionId: sid, name: sname, status: 'busy' }),
    )
  const wt = (name, base, sid, pid, sname, created = `${name}-created`) => {
    const path = join(root, name)
    git(primary, 'worktree', 'add', '-q', '-b', name, path, base)
    symlinkSync(state, join(path, 'dev', 'agent', '.state'))
    writeFileSync(
      join(state, 'worktrees', `${name}.json`),
      JSON.stringify({ name, path, session: sid, created }),
    )
    session(sid, pid, sname)
    return path
  }
  const a = wt('a', 'main', 'sid-a', process.pid, 'human-aa')
  commit(a, 'a-only.txt', 'a\n')
  const b = wt('b', 'a', 'sid-b', process.pid, 'human-bb')
  commit(b, 'b-only.txt', 'b\n')
  const c = wt('c', 'main', 'sid-c', DEAD_PID, 'human-cc')
  commit(c, 'c-only.txt', 'c\n')

  const env = {
    ...process.env,
    BOARD_STATE_DIR: state,
    CLAUDE_SESSIONS_DIR: sessions,
    BOARD_CACHE_TTL: '0',
    HUMAN_API: 'http://localhost:1',
    HUMAN_WEBAPP: 'http://localhost:2',
    NO_COLOR: '1',
  }
  delete env.CLAUDE_CODE_SESSION_ID
  delete env.FORCE_COLOR

  const run = (script, args, { session, input, cwd, env: extra } = {}) => {
    const r = spawnSync(join(agent, script), args, {
      cwd: cwd || root,
      input: input ?? '',
      env: { ...env, ...extra, ...(session ? { CLAUDE_CODE_SESSION_ID: session } : {}) },
    })
    return { code: r.status, out: r.stdout.toString(), err: r.stderr.toString() }
  }
  const board = (args, opts) => run('board.sh', args, opts)
  const hook = (kind, session, payload = {}) =>
    board(['hook', kind], { input: JSON.stringify({ session_id: session, ...payload }) })

  return {
    root,
    primary,
    state,
    at: f => join(state, 'board', f),
    a,
    b,
    c,
    wt,
    session,
    board,
    hook,
    run,
    done: () => rmSync(root, { recursive: true, force: true }),
  }
}

test('show names each worktree by its session and reports a real overlap', t => {
  const f = fixture()
  t.after(f.done)
  writeFileSync(join(f.a, 'shared.txt'), 'a edits\n')
  writeFileSync(join(f.b, 'shared.txt'), 'b edits\n')

  const { code, out } = f.board(['show'])
  assert.equal(code, 0)
  assert.match(out, /^a · human-aa busy · 2 changed/m)
  assert.match(out, /^b · human-bb busy/m)
  assert.match(out, /overlaps b: shared\.txt$/m)
})

test('commits two stacked branches share are not an overlap', t => {
  const f = fixture()
  t.after(f.done)
  const { out } = f.board(['show'])
  assert.match(out, /shares 1 commit with b/)
  assert.doesNotMatch(out, /overlaps b: .*a-only\.txt/)
})

test('the edit hook warns once about a file a peer changes, and not otherwise', t => {
  const f = fixture()
  t.after(f.done)
  writeFileSync(join(f.b, 'shared.txt'), 'b edits\n')
  const edit = file =>
    f.hook('edit', 'sid-a', { tool_name: 'Edit', tool_input: { file_path: join(f.a, file) } })

  const first = edit('shared.txt')
  assert.equal(first.code, 0)
  const ctx = JSON.parse(first.out).hookSpecificOutput
  assert.equal(ctx.hookEventName, 'PostToolUse')
  assert.match(
    ctx.additionalContext,
    /shared\.txt in a is also touched by b \(human-bb busy\) — changed/,
  )

  assert.equal(edit('shared.txt').out, '', 'the same warning is given once')
  assert.equal(edit('other.txt').out, '', 'no peer touches other.txt')
  assert.equal(
    edit('a-only.txt').out,
    '',
    'b carries a-only.txt only through the commit it shares with a',
  )
})

test('a declared file warns before the peer has changed it', t => {
  const f = fixture()
  t.after(f.done)
  assert.equal(
    f.board(['set', '--task', 'Rework other', '--files', 'other.txt'], { session: 'sid-b' }).code,
    0,
  )
  const r = f.hook('edit', 'sid-a', { tool_input: { file_path: join(f.a, 'other.txt') } })
  assert.match(
    JSON.parse(r.out).hookSpecificOutput.additionalContext,
    /b .*"Rework other" — declared/,
  )
})

test('the prompt hook speaks only when something changed', t => {
  const f = fixture()
  t.after(f.done)
  const first = f.hook('prompt', 'sid-a')
  assert.match(first.out, /^Peer board .* you drive: a$/m)
  assert.match(first.out, /^- b · human-bb/m)
  assert.equal(f.hook('prompt', 'sid-a').out, '', 'nothing changed')

  f.board(['set', '--task', 'Fix the tabs'], { session: 'sid-b' })
  assert.match(f.hook('prompt', 'sid-a').out, /"Fix the tabs"/)

  const id = f.board(['issue', 'primary vite is down'], { session: 'sid-b' }).out.trim()
  assert.match(f.hook('prompt', 'sid-a').out, new RegExp(`\\[${id}\\] primary vite is down — b`))
  f.board(['resolve', id])
  assert.doesNotMatch(f.hook('prompt', 'sid-a').out, /vite/)

  assert.match(f.hook('start', 'sid-a').out, /^Peer board/m, 'session start always speaks')
})

test('mail reaches the addressee once, by worktree or by session name', t => {
  const f = fixture()
  t.after(f.done)
  f.hook('prompt', 'sid-a')
  assert.equal(f.board(['send', 'a', 'I am in shared.txt too'], { session: 'sid-b' }).code, 0)
  assert.equal(f.board(['send', 'human-aa', 'and rest.yaml'], { session: 'sid-b' }).code, 0)

  const got = f.hook('prompt', 'sid-a').out
  assert.match(got, /from human-bb \(b\), .*: I am in shared\.txt too/)
  assert.match(got, /from human-bb \(b\), .*: and rest\.yaml/)
  assert.equal(f.hook('prompt', 'sid-a').out, '', 'delivered once')
  assert.match(f.board(['inbox', '--all'], { session: 'sid-a' }).out, /and rest\.yaml/)

  assert.notEqual(f.board(['send', 'primary', 'x']).code, 0, 'the shared primary is not an address')
  assert.notEqual(f.board(['send', 'nobody', 'x']).code, 0)
})

test('a claim shows against its worktree and lapses with it', t => {
  const f = fixture()
  t.after(f.done)
  const add = f.run('backlog.sh', ['add', 'Tabs flicker', '--global'], { cwd: f.primary }).out
  const id = add.split(' ')[0]
  assert.match(id, /^b[0-9a-f]{8}$/)

  // b's own copy, so the claim is wt:b's
  const claim = spawnSync(join(f.b, 'dev', 'agent', 'backlog.sh'), ['claim', id], {
    env: {
      ...process.env,
      NO_COLOR: '1',
      HUMAN_API: 'http://localhost:1',
      HUMAN_WEBAPP: 'http://localhost:2',
    },
  })
  assert.equal(claim.status, 0, claim.stderr.toString())
  assert.match(f.board(['show']).out, new RegExp(`^b · .*\\n(    .*\\n)*    claimed: ${id}`, 'm'))

  const again = f.run('backlog.sh', ['claim', id], { session: 'sid-a', cwd: f.primary })
  assert.notEqual(again.code, 0)
  assert.match(again.err, /claimed by wt:b/)

  const second = f
    .run('backlog.sh', ['add', 'Chart legend clips', '--global'], { cwd: f.primary })
    .out.split(' ')[0]
  assert.equal(f.run('backlog.sh', ['claim', second], { session: 'sid-c', cwd: f.primary }).code, 0)
  assert.doesNotMatch(
    f.board(['show']).out,
    new RegExp(second),
    "sid-c's process is gone, so is its claim",
  )
  assert.equal(f.run('backlog.sh', ['claim', second], { session: 'sid-a', cwd: f.primary }).code, 0)
  assert.match(
    f.board(['show']).out,
    new RegExp(`^a · .*\\n(    .*\\n)*    claimed: ${second}`, 'm'),
  )

  rmSync(join(f.primary, 'dev', 'agent', '.state', 'worktrees', 'b.json'))
  assert.doesNotMatch(f.board(['show']).out, new RegExp(id), 'b is gone, so is its claim')
  assert.equal(f.run('backlog.sh', ['claim', id], { session: 'sid-a', cwd: f.primary }).code, 0)
})

test('a hook never fails the session', t => {
  const f = fixture()
  t.after(f.done)
  for (const input of ['not json', '[]', '{"tool_input": 5}']) {
    for (const kind of ['prompt', 'edit']) {
      const r = f.board(['hook', kind], { input })
      assert.equal(r.code, 0, `${kind} on ${input}: ${r.err}`)
      assert.equal(r.err, '')
    }
  }
  writeFileSync(join(f.primary, 'dev', 'agent', '.state', 'worktrees', 'broken.json'), '{')
  const edit = f.hook('edit', 'sid-a', { tool_input: { file_path: '/nowhere/x' } })
  assert.equal(edit.code, 0)
  assert.equal(edit.out, '')
  assert.equal(f.hook('prompt', 'sid-a').code, 0)
})

test('sessions on the primary each keep a row of their own', t => {
  const f = fixture()
  t.after(f.done)
  f.session('sid-p1', process.pid, 'human-p1')
  f.session('sid-p2', process.pid, 'human-p2')
  f.board(['set', '--task', 'Task one', '--files', 'shared.txt'], { session: 'sid-p1' })
  f.board(['set', '--task', 'Task two'], { session: 'sid-p2' })

  const show = f.board(['show'], { session: 'sid-p1' }).out
  assert.match(show, /^    human-p1 busy · "Task one"  ← you$/m)
  assert.match(
    show,
    /^    human-p2 busy · "Task two"$/m,
    'the second set did not overwrite the first',
  )

  assert.match(f.hook('prompt', 'sid-p2').out, /^- primary · human-p1 busy · "Task one"$/m)
  const r = f.hook('edit', 'sid-p2', { tool_input: { file_path: join(f.primary, 'shared.txt') } })
  assert.match(
    JSON.parse(r.out).hookSpecificOutput.additionalContext,
    /shared\.txt in primary is also touched by primary \(human-p1 busy\) "Task one" — declared/,
  )
  assert.notEqual(f.board(['set', '--task', 'x', '--wt', 'primary']).code, 0, 'a shell has no row')
})

test("an ended session's primary row is hidden, and back on resume", t => {
  const f = fixture()
  t.after(f.done)
  f.board(['set', '--task', 'Old work', '--wt', 'primary'], { session: 'sid-c' })
  assert.doesNotMatch(f.board(['show']).out, /Old work/)
  assert.doesNotMatch(f.hook('start', 'sid-a').out, /Old work/)

  f.session('sid-c', process.pid, 'human-cc')
  assert.match(f.board(['show']).out, /human-cc busy · "Old work"/, 'a resumed session has its row')
})

test('idle worktrees sit apart and count unmerged work by patch', t => {
  const f = fixture()
  t.after(f.done)
  const d = f.wt('d', 'main', 'sid-d', DEAD_PID, 'human-dd')
  commit(d, 'landed.txt', 'landed\n')
  commit(f.primary, 'moved.txt', 'main moved\n')
  git(f.primary, 'cherry-pick', git(d, 'rev-parse', 'HEAD').trim())
  f.board(['set', '--task', 'Chart legends'], { session: 'sid-c' })

  const out = f.board(['show']).out
  const idle = out.slice(out.indexOf('idle — no live session:'))
  assert.match(
    idle,
    /^  c · human-cc \(ended\) · last active .* · 1 unmerged commit · "Chart legends"$/m,
  )
  assert.match(idle, /^  d · human-dd \(ended\) · last active .* · merged, clean — nothing open$/m)
  assert.doesNotMatch(out.slice(0, out.indexOf('idle')), /^[cd] · /m, 'not among the active')

  writeFileSync(join(f.c, 'shared.txt'), 'c edits\n')
  const r = f.hook('edit', 'sid-a', { tool_input: { file_path: join(f.a, 'shared.txt') } })
  assert.doesNotMatch(r.out, /touched by c/, 'an idle worktree never warns')
})

test('done takes a declaration off the board, and so does a Done: task', t => {
  const f = fixture()
  t.after(f.done)
  f.hook('prompt', 'sid-a')
  f.board(['set', '--task', 'Fix the tabs'], { session: 'sid-b' })
  assert.match(f.hook('prompt', 'sid-a').out, /"Fix the tabs"/)
  assert.equal(f.board(['done'], { session: 'sid-b' }).code, 0)
  assert.equal(existsSync(f.at('status/b.json')), false)
  assert.doesNotMatch(f.hook('prompt', 'sid-a').out, /Fix the tabs/)

  f.board(['set', '--task', 'Fix the chips'], { session: 'sid-b' })
  f.board(['set', '--task', 'Done: chips fixed (on main)'], { session: 'sid-b' })
  assert.doesNotMatch(f.board(['show']).out, /chips/)

  f.session('sid-p1', process.pid, 'human-p1')
  f.board(['set', '--task', 'Primary work'], { session: 'sid-p1' })
  f.board(['done'], { session: 'sid-p1' })
  assert.doesNotMatch(f.board(['show']).out, /Primary work/)
})

test('prune drops what nothing can show and keeps what still can', t => {
  const f = fixture()
  t.after(f.done)
  const old = Date.now() / 1000 - 8 * 86400
  const put = (file, body = '{}', aged = false) => {
    mkdirSync(dirname(f.at(file)), { recursive: true })
    writeFileSync(f.at(file), body)
    if (aged) utimesSync(f.at(file), old, old)
  }
  put('status/gone.json')
  put('status/primary.json', '{"task": "Done: #90"}')
  put('cache/gone.json')
  put('cache/gone.cherry.json')
  put('inbox/wt-gone.jsonl')
  put('inbox/wt-gone.jsonl.read')
  put('status/primary/sid-old.json', '{"task": "x"}', true)
  put('seen/sid-old.json', '{}', true)
  put('seen/sid-old.edits.json', '[]', true)
  put('inbox/s-sid-old.jsonl', '', true)
  put('status/primary/sid-c.json', '{"task": "resumable"}')
  put('inbox/s-sid-c.jsonl', '')
  f.board(['set', '--task', 'Keep me'], { session: 'sid-a' })
  f.hook('prompt', 'sid-a')
  const id = f.board(['issue', 'vite down'], { session: 'sid-a' }).out.trim()
  f.board(['resolve', id])
  f.board(['issue', 'still open'], { session: 'sid-a' })

  assert.equal(f.board(['prune'], { session: 'sid-a' }).code, 0)
  for (const gone of [
    'status/gone.json',
    'status/primary.json',
    'cache/gone.json',
    'cache/gone.cherry.json',
    'inbox/wt-gone.jsonl',
    'inbox/wt-gone.jsonl.read',
    'status/primary/sid-old.json',
    'seen/sid-old.json',
    'seen/sid-old.edits.json',
    'inbox/s-sid-old.jsonl',
  ]) {
    assert.equal(existsSync(f.at(gone)), false, `${gone} pruned`)
  }
  for (const kept of [
    'status/a.json',
    'status/primary/sid-c.json',
    'inbox/s-sid-c.jsonl',
    'seen/sid-a.json',
  ]) {
    assert.equal(existsSync(f.at(kept)), true, `${kept} kept`)
  }
  const issues = readFileSync(f.at('issues.jsonl'), 'utf8').trim().split('\n')
  assert.equal(issues.length, 1)
  assert.match(issues[0], /still open/)

  f.board(['send', 'b', 'hello'], { session: 'sid-a' })
  f.board(['set', '--task', 'B work'], { session: 'sid-b' })
  assert.equal(f.board(['forget', 'b']).code, 0)
  assert.equal(existsSync(f.at('status/b.json')), false)
  assert.equal(existsSync(f.at('inbox/wt-b.jsonl')), false)
})

test('worktree.sh rm forgets the worktree on the board', () => {
  const sh = readFileSync(join(HERE, 'worktree.sh'), 'utf8')
  const rm = sh.slice(sh.indexOf('cmd_rm() {'), sh.indexOf('\n}\n', sh.indexOf('cmd_rm() {')))
  assert.match(rm, /board\.sh" forget "\$name"/)
})

test('the first undeclared edit nudges once; a declared session is not nudged', t => {
  const f = fixture()
  t.after(f.done)
  const edit = (sid, path) => f.hook('edit', sid, { tool_input: { file_path: path } })
  const first = edit('sid-a', join(f.a, 'other.txt'))
  assert.match(JSON.parse(first.out).systemMessage, /nothing is declared for your work in a/)
  assert.equal(edit('sid-a', join(f.a, 'a-only.txt')).out, '', 'once per checkout')

  f.board(['set', '--task', 'B work'], { session: 'sid-b' })
  assert.equal(edit('sid-b', join(f.b, 'b-only.txt')).out, '')
})

test('session start reaps idle worktrees that hold nothing, and only those', async t => {
  const f = fixture()
  t.after(f.done)
  const log = join(f.root, 'reaped.log')
  const stub = join(f.root, 'worktree-stub.sh')
  writeFileSync(stub, `#!/usr/bin/env bash\necho "$@" >>"${log}"\n`, { mode: 0o755 })
  const longAgo = '2026-01-02T00:00:00+0000'
  f.wt('e', 'main', 'sid-e', DEAD_PID, 'human-ee', longAgo)
  // an open task protects a worktree until it has been quiet for two days
  const declare = (name, task, hoursAgo) =>
    writeFileSync(
      f.at(`status/${name}.json`),
      JSON.stringify({ task, created: longAgo, ts: Date.now() / 1000 - hoursAgo * 3600 }),
    )
  f.wt('g', 'main', 'sid-g', DEAD_PID, 'human-gg', longAgo)
  f.wt('m', 'main', 'sid-m', DEAD_PID, 'human-mm', longAgo)
  mkdirSync(f.at('status'), { recursive: true })
  declare('g', 'Still going', 3)
  declare('m', 'Long forgotten', 72)
  f.wt('h', 'main', 'sid-h', DEAD_PID, 'human-hh', longAgo)
  writeFileSync(join(f.root, 'h', 'wip.txt'), 'wip\n')
  f.wt('k', 'main', 'sid-a', process.pid, 'human-aa', longAgo)

  const r = f.board(['hook', 'start'], {
    input: JSON.stringify({ session_id: 'sid-a' }),
    env: { BOARD_WORKTREE_SH: stub },
  })
  assert.match(r.out, /^- e · .*merged, clean — being reaped$/m)
  assert.match(r.out, /^- g · .*merged, clean · "Still going"$/m)
  for (let i = 0; i < 50 && !existsSync(log); i++) await new Promise(res => setTimeout(res, 100))
  await new Promise(res => setTimeout(res, 200))
  assert.equal(
    readFileSync(log, 'utf8'),
    'rm e\nrm m\n',
    'g has a recent open task, h uncommitted work, k a live session, c a commit',
  )
})
