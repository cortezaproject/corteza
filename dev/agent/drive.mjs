#!/usr/bin/env node
// Drive the webapp in a real browser: multi-step checks, not just "does it render".
//
// verify-ui.mjs answers "did this path load clean". Anything that needs a
// second step — click Back and assert where you land, search and count rows,
// leave an editor and see whether it warns — meant hand-writing a script with
// ~80 lines of launch/login/listener preamble, every time. This is that
// preamble, once.
//
//   import { drive, check, expectPath } from './drive.mjs'
//
//   drive('back leaves the editor', async page => {
//     await page.open('/compose/namespaces/edit/catalogue')
//     await page.back()
//     expectPath(page, '/compose/namespaces')
//   })
//
// Run it: node dev/agent/drive.mjs my-checks.mjs [--only NAME] [--headed]
//                                 [--width N] [--height N] [--theme light|dark]
//                                 [--locale TAG]
// Size, theme and locale apply to every check; a check overrides them with
// drive(name, body, { viewport: { width, height }, theme: 'dark', locale: 'ar' }).
// The locale is the browser's own (navigator.language and the Intl default),
// which the webapp reads as the system's locale.
// The runner calls run() once the suite is loaded; a suite never calls it.
//
// What a suite makes it deletes in an after() step, which runs once the
// checks are done whether they passed, failed or threw:
//
//   after('delete the throwaway project', () => check('deleted', remove(id)))
//
// What you get for free, because each cost a wrong answer once:
//  - logged in already, and the session is cached so later runs skip the form
//  - dialogs are RECORDED, not auto-dismissed (playwright's default dismiss
//    turns an unsaved-changes confirm into a phantom "the button is broken")
//  - console errors, page errors and HTTP >= 500 collected per check and
//    failing the check unless it opts out
//  - screenshots only on failure, because reading one costs more than the
//    assertion it replaces
import { readFileSync, readdirSync, mkdirSync, existsSync, writeFileSync } from 'node:fs'
import { basename, dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'
import { stack } from './stack.mjs'
import { failing, installStub } from './stub.mjs'
import {
  DEFAULT_VIEWPORT,
  appliedDisplay,
  displayArgs,
  forceTheme,
  locale as localeOf,
  size,
  theme as themeOf,
} from './display.mjs'

const AGENT_DIR = dirname(fileURLToPath(import.meta.url))
const REPO_DIR = resolve(AGENT_DIR, '..', '..')
const STATE_DIR = join(AGENT_DIR, '.state')
// Scratch is per-session: .state is shared across worktrees, so a fixed name
// here means a peer session's screenshot arrives under your filename.
const SESSION = process.env.CLAUDE_CODE_SESSION_ID || 'unknown'
const SCRATCH = join(STATE_DIR, 'sessions', SESSION, basename(REPO_DIR))
const SHOT_DIR = join(SCRATCH, 'drive')
const STORAGE = join(SCRATCH, 'ui-storage.json')

const { HUMAN_WEBAPP: WEBAPP, HUMAN_BASE: API_BASE, HUMAN_API } = stack()

// Per-action ceiling. Long enough for a slow render, short enough that a
// selector matching nothing reports as a failure rather than a hang.
const ACTION_TIMEOUT = Number(process.env.DRIVE_TIMEOUT || 8000)

// What an element is given to appear before it counts as absent. Higher than
// the action ceiling on purpose: waiting for something to render and asserting
// it exists are different questions, and a cold vite compiling a route for the
// first time answers the first one slowly without changing the second.
const RENDER_TIMEOUT = Number(process.env.DRIVE_RENDER_TIMEOUT || 20000)

// What a step sleeps when it is not told what to wait for. Every locator waits
// for its own target before touching it, so this covers only the reads that
// wait for nothing — dialog(), problems(), sidebarRows() — and the app answers
// those in single-digit milliseconds. Prefer `until` and leave this alone.
const SETTLE = Number(process.env.DRIVE_SETTLE || 150)

for (const u of [WEBAPP]) {
  if (!['localhost', '127.0.0.1', '::1'].includes(new URL(u).hostname)) {
    console.error(`drive is local-only; refusing ${u}`)
    process.exit(1)
  }
}

const pnpmDir = join(REPO_DIR, 'node_modules', '.pnpm')
const pwDir = readdirSync(pnpmDir).find(d => d.startsWith('playwright-core@'))
if (!pwDir) {
  console.error('playwright-core not found in node_modules/.pnpm — run pnpm install')
  process.exit(1)
}
const require = createRequire(
  join(pnpmDir, pwDir, 'node_modules', 'playwright-core', 'package.json'),
)
const { chromium } = require(join(pnpmDir, pwDir, 'node_modules', 'playwright-core'))

// --- ids ---------------------------------------------------------------------

// The handle → ID map ids.sh writes. Checks address fixtures by handle so an
// ID never has to be pasted into a script (and never goes stale in one).
export function ids(slug) {
  const path = join(STATE_DIR, 'ids.json')
  if (!existsSync(path)) {
    throw new Error(`no ${path} — run: dev/agent/ids.sh ${slug || ''}`.trim())
  }
  const all = JSON.parse(readFileSync(path, 'utf8'))
  if (!slug) return all
  if (!all[slug]) {
    throw new Error(`no ids for '${slug}' — run: dev/agent/ids.sh ${slug}`)
  }
  return all[slug]
}

// --- checks ------------------------------------------------------------------

const cases = []
const results = []
const afters = []

/** Register a check. Body receives a driven page. */
export function drive(name, body, opts = {}) {
  // Checked at registration, so a typo fails the suite before a browser starts.
  if (opts.viewport) opts.viewport = size(opts.viewport.width, opts.viewport.height)
  if (opts.theme) opts.theme = themeOf(opts.theme)
  if (opts.locale) opts.locale = localeOf(opts.locale)
  cases.push({ name, body, opts })
}

/** Register a step that runs after every check, pass or fail, with no page:
 *  the place a suite deletes what it made. It may call check(), and a throw
 *  counts as a failed check. */
export function after(name, body) {
  afters.push({ name, body })
}

let current = null

/** Assert, with the failure detail that makes it diagnosable. */
export function check(name, ok, detail = '') {
  const entry = checkEntry(name, ok, detail)
  current.checks.push(entry)
  return entry.ok
}

/** One check's record. The name comes first; a condition passed in its place
 *  fails rather than passing on a truthy name. */
export function checkEntry(name, ok, detail = '') {
  if (typeof name !== 'string') {
    return { name: String(name), ok: false, detail: 'check(name, ok): the name must come first' }
  }
  return { name, ok: !!ok, detail }
}

/** Assert the app settled on a path (the query string is ignored). */
export function expectPath(page, expected, name = `settles on ${expected}`) {
  const at = page.path()
  return check(name, at === expected, at === expected ? '' : `at ${at}`)
}

// --- the driven page ---------------------------------------------------------

function drivePage(page, state, context) {
  const api = {
    raw: page,

    path: () => new URL(page.url()).pathname,
    url: () => page.url(),

    /** Navigate, then wait for the shell to actually be up.
     *
     *  networkidle is deliberately not used: editors holding a live connection
     *  (the chatbot inbox) never reach it. Nor is a fixed sleep enough on its
     *  own — vite compiles a route the first time it is asked for, so the first
     *  check of a run waits seconds longer than the rest and a timeout tuned to
     *  the warm case reports a cold one as a missing element. The topbar
     *  landmark is the honest signal that the app has mounted.
     *
     *  A session that is absent or stale is answered here rather than ahead of
     *  every check: where an unauthenticated browser lands is decided by the
     *  app's auth handshake, so the URL straight after domcontentloaded is
     *  mid-flight and says nothing. Racing the shell against the auth redirect
     *  reads whichever arrives, and a check that needs no login pays for none. */
    async open(path, { settle = 800, until } = {}) {
      let landed = await api._land(path)

      if (landed === 'auth') {
        // The auth server is a separate app and a cold one is slow; the check
        // timeout would call its form missing rather than late.
        context.setDefaultTimeout(RENDER_TIMEOUT * 2)
        try {
          await login(context, page)
        } finally {
          context.setDefaultTimeout(ACTION_TIMEOUT)
        }
        landed = await api._land(path)
        // The detour through auth is not the check's business.
        state.problems.length = 0
        state.dialog = null
      }

      if (landed === 'auth') {
        throw new Error('the app bounced back to auth after logging in')
      }
      if (landed !== 'app') {
        state.neverMounted = true
        throw new Error(`the app never mounted at ${path}`)
      }

      // The shell mounting and the route's own content arriving are different
      // moments; this covers the second, which no landmark of the shell's can
      // stand in for.
      await api._after(settle, until)
      return api
    },

    /** Go to a path and report what rendered: the app shell, the auth form, or
     *  neither.
     *
     *  A login is recognised by the form, not by the URL. The app's auth
     *  handshake passes a valid session through /auth/ on its way in, so a URL
     *  seen mid-flight calls a working session a logged-out one; the form is
     *  drawn only where a login is genuinely wanted. Both arms are held to the
     *  same ceiling and neither may answer early, or a losing arm resolves
     *  first and decides the race on its own absence. */
    async _land(path) {
      await page.goto(WEBAPP + path, { waitUntil: 'domcontentloaded', timeout: 30000 })
      return Promise.race([
        page
          .locator('[data-testid="app-topbar"]')
          .waitFor({ state: 'visible', timeout: 30000 })
          .then(
            () => 'app',
            () => 'none',
          ),
        page
          .waitForFunction(
            () =>
              !!document.querySelector('input[name="email"]') && location.href.includes('/auth/'),
            null,
            { timeout: 30000 },
          )
          .then(
            () => 'auth',
            () => 'none',
          ),
      ])
    },

    /** Click, then wait for what the click was for.
     *
     *  `until` is a selector the click is expected to bring on screen; where
     *  one is given nothing is slept at all. Without it the step falls back to
     *  SETTLE, which covers the gap until the next step's own wait — every
     *  locator here waits for its target before touching it, so a step that is
     *  followed by another step is already covered. What SETTLE really buys is
     *  the reads that wait for nothing: dialog(), problems(), sidebarRows(). */
    async click(selector, { hasText, nth, settle = SETTLE, until } = {}) {
      let loc = page.locator(selector)
      if (hasText) loc = loc.filter({ hasText })
      const pick = await api._one(loc, nth, selector, hasText)
      await pick.waitFor({ state: 'visible', timeout: RENDER_TIMEOUT })
      await pick.click()
      await api._after(settle, until)
      return api
    },

    async fill(selector, value, { nth, settle = SETTLE, until } = {}) {
      const loc = page.locator(selector)
      const pick = await api._one(loc, nth, selector)
      await pick.waitFor({ state: 'visible', timeout: RENDER_TIMEOUT })
      await pick.fill(value)
      await api._after(settle, until)
      return api
    },

    /** The one element a step means, or a failure naming the others.
     *
     *  A selector matching several and being silently served the first is the
     *  cheapest way to check the wrong thing: the sidebar's picker answers for
     *  a form's, a stale dialog's Save answers for the open one, and the check
     *  passes or fails on an element nobody meant. Saying `nth` makes the
     *  choice deliberate; saying nothing makes ambiguity a failure. */
    async _one(loc, nth, selector, hasText) {
      if (nth !== undefined) return loc.nth(nth)
      // A count of 0 is not ambiguity: leave it to waitFor, which is allowed
      // to wait for something that has not rendered yet.
      const n = await loc.count()
      if (n <= 1) return loc.first()
      const texts = (await loc.allInnerTexts())
        .map(s => s.replace(/\s+/g, ' ').trim().slice(0, 40))
        .map((s, i) => `  [${i}] ${s || '(no text)'}`)
      throw new Error(
        `'${selector}'${hasText ? ` (hasText: ${hasText})` : ''} matches ${n} elements; ` +
          `pass nth to say which:\n${texts.join('\n')}`,
      )
    },

    /** Either wait for the named landmark, or sleep the fallback. */
    async _after(settle, until) {
      if (until) {
        await page.locator(until).first().waitFor({ state: 'visible', timeout: RENDER_TIMEOUT })
        return
      }
      if (settle) await page.waitForTimeout(settle)
    },

    /** Click an editor's Back button. The commonest interaction there is, and
     *  the one whose selector was guessed at most often before the shell grew
     *  a test id for it. */
    async back({ settle = SETTLE, until } = {}) {
      const loc = page.locator('[data-testid="editor-back"]').first()
      await loc.waitFor({ state: 'visible', timeout: RENDER_TIMEOUT })
      await loc.click()
      await api._after(settle, until)
      return api
    },

    /** The element's text, or '' if it is genuinely absent.
     *
     *  Waited for rather than read straight away: an element still rendering
     *  reads as '' the same as one that will never exist, and a check
     *  comparing that '' against an expectation reports a wrong answer instead
     *  of a failure. `missing` distinguishes the two for a caller that cares. */
    async text(selector, { timeout = RENDER_TIMEOUT, missing = '' } = {}) {
      const loc = page.locator(selector).first()
      const there = await loc.waitFor({ state: 'visible', timeout }).then(
        () => true,
        () => false,
      )
      if (!there) return missing
      return (await loc.innerText()).trim()
    },

    /** Visible rows of the shell's left sidebar — a PrimeVue Drawer, so the
     *  landmark carries data-testid="app-sidebar".
     *
     *  The drawer slides open after the route renders, and on a cold vite it is
     *  slower than any fixed settle: reading straight away returns [] and the
     *  check reports an empty nav that is merely late. So it waits for a row,
     *  and only an empty sidebar actually returns nothing. */
    async sidebarRows({ expectRows = true } = {}) {
      if (expectRows) {
        await page
          .locator('[data-testid="app-sidebar"] button')
          .first()
          .waitFor({ state: 'visible' })
          .catch(() => {})
      }
      const rows = await page.locator('[data-testid="app-sidebar"] button').allInnerTexts()
      return rows.map(s => s.trim()).filter(Boolean)
    },

    /** The shell remembers sidebar expansion per section; a section whose
     *  default is collapsed renders zero rows and reads as a broken nav.
     *
     *  Usually called before the first open(), where the page may still be on
     *  about:blank — and localStorage there is a SecurityError, not an empty
     *  store. So the app origin is established first. */
    async expandSidebar(section) {
      // Always navigated, never conditionally: the page may be on about:blank,
      // on the auth server's origin, or midway through a redirect that swaps
      // the document out from under evaluate() — and all three raise a
      // SecurityError on localStorage rather than returning an empty store.
      // Landing on the app root first makes the origin a fact, not a guess.
      await api.open('/')
      await page.evaluate(
        s => localStorage.setItem('ui.sidebar.expanded', JSON.stringify({ [s]: true })),
        section,
      )
      return api
    },

    /** The last native dialog seen, or null. Dialogs are accepted so the flow
     *  continues, and recorded so a check can assert on them. */
    dialog: () => state.dialog,
    clearDialog: () => {
      state.dialog = null
    },

    problems: () => state.problems.slice(),
    /** Every console error, including those a failing stub excused. */
    consoleErrors: () => state.consoleErrors.slice(),
    clearProblems: () => {
      state.problems.length = 0
    },

    evaluate: (...a) => page.evaluate(...a),
    locator: (...a) => page.locator(...a),

    /** Delay, fail, empty or reshape the app's calls to one API path, from
     *  the next request on; see stub.mjs for patterns and options. A stub's
     *  own failures are not problems, and once a failing stub has fired the
     *  app's console errors are not either; an uncaught page error still is. */
    stub: (pattern, opts) =>
      installStub(page, pattern, opts, {
        apiPrefix: new URL(HUMAN_API).pathname,
        onFire: (req, o) => {
          state.stubbed.add(req)
          if (failing(o)) state.stubFailed = true
        },
      }),
  }

  return api
}

// index.html requests both of these unconditionally — they are the deployment's
// optional CSS and JS customization hooks — and the dev server answers 500 when
// none is configured. Every page load in dev carries them, so treating them as
// failures would fail every check forever and teach the reader to ignore the
// one line that matters.
const DEV_NOISE = ['/custom.css', '/code-snippets.js']

function isKnownDevNoise(url) {
  const { pathname } = new URL(url)
  return DEV_NOISE.includes(pathname)
}

// A repo edited underneath a run breaks the app in ways that are not results:
// the API restarting mid-request (a concurrent session rebuilding Go), or vite
// serving a module halfway through someone's save. Both leave every check
// failing on a page that never mounted, both read as product bugs, and both
// cost a full diagnosis to disprove. So they are named instead.
const CHURN = [
  'App setup failed',
  'Network Error',
  'ERR_CONNECTION',
  'does not provide an export named',
  'Failed to fetch dynamically imported module',
]

// The loud kind names itself in the console. The quiet kind renders a blank
// page and logs nothing at all, so the symptom is the only evidence there is:
// a shell that never mounted is churn whatever the console says, and a check
// that reports it as a result sends someone to diagnose a defect that is not
// there.
function looksLikeEnvironmentChurn(state) {
  if (state.neverMounted) return true
  // A failure the check stubbed on purpose is not the environment.
  if (state.stubFailed) return false
  return state.problems.some(p => CHURN.some(sig => p.includes(sig)))
}

// --- session -----------------------------------------------------------------

async function login(context, page) {
  const email = 'agent@local.dev'
  const password = readFileSync(join(STATE_DIR, 'ui-password'), 'utf8').trim()

  // The caller has already loaded the app and seen it bounce to auth. Loading
  // it again from here restarts that redirect chain underneath the page we are
  // about to type into, and the form goes out from under the locator.
  if (!page.url().includes('/auth/')) {
    await page.goto(WEBAPP, { waitUntil: 'domcontentloaded' })
    await page.waitForURL(/\/auth\//, { timeout: 20000 }).catch(() => {})
  }
  if (!page.url().includes('/auth/')) return false

  // The form is server-rendered by the auth app after its own redirect, so it
  // is waited for rather than assumed present the moment the URL matches.
  await page
    .locator('input[name="email"]')
    .waitFor({ state: 'visible', timeout: 30000 })
    .catch(() => {
      throw new Error(`the auth form never appeared; the page settled on ${page.url()}`)
    })
  await page.fill('input[name="email"]', email)
  if (!(await page.locator('input[name="password"]').count())) {
    await page.click('button[type="submit"]')
  }
  await page.fill('input[name="password"]', password)
  await page.click('button[type="submit"]')
  await page.waitForURL(u => !u.href.includes('/auth/'), { timeout: 20000 })

  // Cached so later runs skip the form. It also removes a race that reads as a
  // product bug: a fresh context deep-linked before its session settled lands
  // on /auth/login, which looks exactly like a route that refuses to open.
  writeFileSync(STORAGE, JSON.stringify(await context.storageState()))
  return true
}

// --- runner ------------------------------------------------------------------

function report(r) {
  const bad = r.checks.filter(c => !c.ok)
  console.log(`${bad.length ? 'FAIL' : 'PASS'}  ${r.name}`)
  for (const c of r.checks) {
    // Skips print on a green run too. A hole in the coverage that only shows up
    // under VERBOSE is one nobody sees, and silence then reads as "covered".
    if (!c.ok || process.env.VERBOSE || c.name.startsWith('SKIPPED')) {
      console.log(`   ${c.ok ? 'ok  ' : 'BAD '} ${c.name}${c.detail ? ' — ' + c.detail : ''}`)
    }
  }
  if (r.shot) console.log(`   screenshot: ${r.shot}`)
}

// Whether the checks have already been run in this process. The CLI reads it
// to keep a suite that runs itself from being run a second time.
let hasRun = false

export async function run({
  only = null,
  headed = false,
  viewport = DEFAULT_VIEWPORT,
  theme = null,
  locale = null,
} = {}) {
  hasRun = true
  const picked = only ? cases.filter(c => c.name.toLowerCase().includes(only.toLowerCase())) : cases

  if (!picked.length) {
    console.error(only ? `no check matches --only ${only}` : 'no checks registered')
    process.exit(1)
  }

  // A dev server that is mid-restart — another session rebuilding Go, most
  // often — makes every check fail on a page whose API calls never landed.
  // Those failures look exactly like product bugs and cost a full diagnosis
  // before the cause turns out to be the clock. Say it up front instead.
  for (const [what, url] of [
    ['the webapp (vite)', WEBAPP],
    ['the API', API_BASE],
  ]) {
    const reachable = await fetch(url, { method: 'HEAD' }).then(
      () => true,
      () => false,
    )
    if (!reachable) {
      console.error(`${what} is not answering at ${url} — is it restarting? Nothing was checked.`)
      process.exitCode = 1
      return false
    }
  }

  mkdirSync(SHOT_DIR, { recursive: true })
  const browser = await chromium.launch({ headless: !headed })

  let failed = 0
  let churn = false

  // Anything thrown outside a check body — a login that never finds its form,
  // a browser that dies — must still close the browser, or node keeps its
  // handle open and never exits. A finished run that cannot exit is
  // indistinguishable from a hung one, and costs the same to wait on.
  // One attempt at one check, in its own browser context.
  async function runCase(c) {
    // A context per check: no state bleeds between them, and a check that
    // needs a virgin history (a deep link with nothing to go Back to) gets one
    // without saying so.
    const wantTheme = c.opts.theme || theme
    const wantLocale = c.opts.locale || locale
    const context = await browser.newContext({
      viewport: c.opts.viewport || viewport,
      ...(wantLocale ? { locale: wantLocale } : {}),
      ...(existsSync(STORAGE) && !c.opts.freshLogin
        ? { storageState: JSON.parse(readFileSync(STORAGE, 'utf8')) }
        : {}),
    })

    await forceTheme(context, wantTheme)

    const page = await context.newPage()

    // A due reminder of the user the database was cloned with, and the boot
    // splash, sit over the page and take its clicks: the reminder is closed
    // (closing only hides it) and the splash waited out, whenever one is in
    // the way of an action.
    await page.addLocatorHandler(
      page.locator('[data-toast-stack] [data-toast="reminder"]').first(),
      async toast => {
        await toast.locator('[data-toast-close]').click()
      },
    )
    await page.addLocatorHandler(page.locator('[data-test-id="boot-splash"]'), async splash => {
      await splash.waitFor({ state: 'detached', timeout: 15000 })
    })

    const state = {
      dialog: null,
      problems: [],
      neverMounted: false,
      stubbed: new WeakSet(),
      stubFailed: false,
      consoleErrors: [],
    }
    page.on('dialog', async d => {
      state.dialog = d.message()
      await d.accept()
    })
    page.on('pageerror', e => state.problems.push(`pageerror: ${e.message}`))
    page.on('console', m => {
      if (m.type() === 'error') state.consoleErrors.push(m.text().slice(0, 300))
      if (
        m.type() === 'error' &&
        !state.stubFailed &&
        !m.text().startsWith('Failed to load resource')
      ) {
        state.problems.push(`console.error: ${m.text().slice(0, 300)}`)
      }
    })
    page.on('response', r => {
      if (r.status() >= 500 && !isKnownDevNoise(r.url()) && !state.stubbed.has(r.request())) {
        state.problems.push(`HTTP ${r.status()}: ${r.url()}`)
      }
    })

    const driven = drivePage(page, state, context)
    current = { name: c.name, checks: [] }

    // Checks are held to the fast timeout, where a miss means a wrong selector
    // rather than a slow page. open() raises it around a login, which is the
    // one step whose slowness is not the check's fault.
    context.setDefaultTimeout(ACTION_TIMEOUT)

    try {
      await c.body(driven)
    } catch (e) {
      current.checks.push({ name: 'threw', ok: false, detail: e.message })
    }

    const result = current
    result.churn = looksLikeEnvironmentChurn(state)

    if (wantTheme && page.url().startsWith(WEBAPP)) {
      const shown = await appliedDisplay(page).catch(() => null)
      if (shown && shown.theme !== wantTheme)
        result.checks.push({
          name: `renders in the ${wantTheme} theme`,
          ok: false,
          detail: `the page rendered ${shown.theme}`,
        })
    }

    if (!c.opts.allowProblems && state.problems.length) {
      result.checks.push({
        name: 'no console or network errors',
        ok: false,
        detail: state.problems.slice(0, 5).join(' | '),
      })
    }

    if (result.checks.some(x => !x.ok)) {
      const shot = join(SHOT_DIR, c.name.replace(/[^a-z0-9]+/gi, '-') + '.png')
      await page.screenshot({ path: shot, fullPage: true }).catch(() => {})
      result.shot = shot
    }

    await context.close()
    return result
  }

  try {
    for (const c of picked) {
      let result = await runCase(c)

      // vite re-optimizes its dependency set the moment a new dependency shows
      // up, invalidating every module URL already served, and swaps modules
      // under a running page on each save. Either leaves the app unable to boot
      // for exactly one load. A reload is the recovery — verify-ui.mjs has
      // retried once for the same reason for as long as it has existed — so a
      // churned check gets a second attempt before it counts as a result.
      if (result.churn) {
        console.log(`RETRY ${c.name} — the app did not load; dev server churn, not a result`)
        result = await runCase(c)
        if (result.churn) churn = true
      }

      if (result.checks.some(x => !x.ok)) failed++

      // Reported as it finishes, not collected for the end: a check that hangs
      // should leave a trail of what already passed, otherwise a stuck run and a
      // slow one look identical from outside.
      report(result)
      results.push(result)
    }
  } finally {
    await browser.close().catch(() => {})
    for (const a of afters) {
      current = { name: `after: ${a.name}`, checks: [] }
      try {
        await a.body()
      } catch (e) {
        current.checks.push({ name: 'threw', ok: false, detail: e.message })
      }
      if (current.checks.some(x => !x.ok)) failed++
      report(current)
      results.push(current)
    }
  }

  const total = results.reduce((n, r) => n + r.checks.length, 0)
  console.log(
    failed ? `\n${failed}/${results.length} checks FAILED` : `\nall ${total} assertions passed`,
  )

  if (churn) {
    console.log(
      '\nThe app failed to load for at least one check: the API was unreachable, or vite served a\n' +
        'module mid-save. Another session was editing or restarting the server while this ran.\n' +
        'These failures are NOT results — check dev_server_status and run it again.',
    )
  }

  process.exitCode = failed ? 1 : 0
  return failed === 0
}

// --- cli ---------------------------------------------------------------------

// `node drive.mjs suite.mjs --only foo` loads the suite then runs it, so a
// check file needs no boilerplate of its own.
//
// The dispatch is deferred rather than awaited here: the suite imports this
// module back, and awaiting it mid-evaluation deadlocks the two against each
// other. Letting this module finish first makes the suite's import resolve.
if (process.argv[1] && resolve(process.argv[1]) === resolve(fileURLToPath(import.meta.url))) {
  let display
  try {
    display = displayArgs(process.argv.slice(2))
  } catch (e) {
    console.error(e.message)
    process.exit(1)
  }
  const args = display.rest
  const only = args.includes('--only') ? args[args.indexOf('--only') + 1] : null
  const file = args.find((a, i) => !a.startsWith('--') && args[i - 1] !== '--only')

  if (!file) {
    console.error(
      'usage: drive.mjs SUITE.mjs [--only NAME] [--headed] [--width N] [--height N] [--theme light|dark] [--locale TAG]',
    )
    process.exit(1)
  }

  setImmediate(async () => {
    try {
      await import(resolve(file))
      // A suite that calls run() itself has already run by the time the import
      // resolves. Running it again here executes every check a second time and
      // adds those assertions to the totals, so the run reads as passing twice
      // as much as it checked.
      if (hasRun) {
        console.error(
          `${file} calls run() itself, so the runner did not run it again` +
            (only ? ` (--only ${only} was ignored)` : '') +
            '\nDrop the run() call from the suite: the runner is what runs it.',
        )
      } else {
        await run({
          only,
          headed: args.includes('--headed'),
          viewport: display.viewport,
          theme: display.theme,
          locale: display.locale,
        })
      }
    } catch (e) {
      console.error(e)
      process.exitCode = 1
    }
  })
}
