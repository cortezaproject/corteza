// Tests for the peer board and backlog claims. A throwaway repo with two
// worktrees, a session directory standing in for ~/.claude/sessions, no
// server:
//
//   node --test dev/agent/board.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, mkdirSync, rmSync, writeFileSync, copyFileSync, symlinkSync } from 'node:fs'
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
// so it carries a's commit, plus one of its own. Session a is running,
// session b's process is gone.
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

  const wt = (name, base, sid, pid, sname) => {
    const path = join(root, name)
    git(primary, 'worktree', 'add', '-q', '-b', name, path, base)
    symlinkSync(state, join(path, 'dev', 'agent', '.state'))
    writeFileSync(
      join(state, 'worktrees', `${name}.json`),
      JSON.stringify({ name, path, session: sid, created: `${name}-created` }),
    )
    writeFileSync(
      join(sessions, `${pid}.json`),
      JSON.stringify({ pid, sessionId: sid, name: sname, status: 'busy' }),
    )
    return path
  }
  const a = wt('a', 'main', 'sid-a', process.pid, 'human-aa')
  commit(a, 'a-only.txt', 'a\n')
  const b = wt('b', 'a', 'sid-b', DEAD_PID, 'human-bb')
  commit(b, 'b-only.txt', 'b\n')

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

  const run = (script, args, { session, input, cwd } = {}) => {
    const r = spawnSync(join(agent, script), args, {
      cwd: cwd || root,
      input: input ?? '',
      env: session ? { ...env, CLAUDE_CODE_SESSION_ID: session } : env,
    })
    return { code: r.status, out: r.stdout.toString(), err: r.stderr.toString() }
  }
  const board = (args, opts) => run('board.sh', args, opts)
  const hook = (kind, session, payload = {}) =>
    board(['hook', kind], { input: JSON.stringify({ session_id: session, ...payload }) })

  return {
    root,
    primary,
    a,
    b,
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
  assert.match(out, /^b · human-bb \(ended\)/m)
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
    /shared\.txt in a is also touched by b \(human-bb \(ended\)\) — changed/,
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
  assert.equal(f.run('backlog.sh', ['claim', second], { session: 'sid-b', cwd: f.primary }).code, 0)
  assert.doesNotMatch(
    f.board(['show']).out,
    new RegExp(second),
    "sid-b's process is gone, so is its claim",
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
