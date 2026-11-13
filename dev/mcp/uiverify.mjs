// Browser driver for dev_ui_verify.
//
// Lives in JS because playwright does, and is invoked by the Go tool with one
// JSON argument on argv[2], answering with one JSON object on stdout. Anything
// diagnostic goes to stderr — stdout is the protocol.
//
// It logs in as agent@local.dev with the password dev/agent/bootstrap.sh caches
// in .state/ui-password, so the browser acts as the same identity the rest of
// the toolkit uses. The session is reused across calls via a saved
// storage state; a stale one is detected by being bounced back to /auth/.
import { createRequire } from 'node:module'
import { mkdirSync, existsSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { pathToFileURL } from 'node:url'
import { pruneShots, shotName } from './shots.mjs'
import { appliedDisplay, forceTheme, size, theme } from '../agent/display.mjs'

const input = JSON.parse(process.argv[2] || '{}')
const root = input.root

// playwright is a dependency of the webapp workspace, not of this directory,
// and ESM resolves imports relative to the importing FILE rather than the
// working directory. Resolving through the workspace's own package.json is what
// lets this script live in dev/ without adding a node package there.
const webapp = join(root, 'client', 'web', 'unify', 'package.json')
const requireFromWebapp = createRequire(webapp)
//
// @playwright/test is CommonJS, so importing it from ESM wraps the exports in
// .default — reading chromium off the namespace directly yields undefined.
const playwright = await import(pathToFileURL(requireFromWebapp.resolve('@playwright/test')).href)
const chromium = playwright.chromium ?? playwright.default?.chromium
if (!chromium) {
  console.log(JSON.stringify({ error: 'could not load playwright from the webapp workspace' }))
  process.exit(0)
}
const baseURL = input.baseURL || 'http://localhost:5173'
const email = input.email || 'agent@local.dev'
// Keyed on the origin and the user: each worktree runs its own server against
// its own database, so a session minted against one is worthless against
// another, and a session is only ever reused for the user it signed in.
const sessionKey = `${baseURL}-${email}`.replace(/[^a-z0-9]+/gi, '-').replace(/^-|-$/g, '')
const statePath = join(root, 'dev', 'mcp', '.state', `ui-session-${sessionKey}.json`)

const out = {
  url: null,
  title: null,
  requestedPath: input.path || '/',
  landedPath: null,
  consoleErrors: [],
  failedRequests: [],
  steps: [],
  screenshot: null,
  display: null,
}

// Assigned once the page's event collectors exist. Declared out here so the
// catch below can call it: the failure path is the one where the console
// matters most, and a block-scoped helper would be invisible from it.
let finalize = () => {}

function fail(message, hint) {
  console.log(JSON.stringify({ error: message, hint }))
  process.exit(0)
}

function credentials() {
  const passwordFile = join(root, 'dev', 'agent', '.state', 'ui-password')
  if (!existsSync(passwordFile)) {
    fail(
      'no UI password for the agent user',
      'run dev/agent/bootstrap.sh — it provisions one and caches it in dev/agent/.state/ui-password',
    )
  }

  // One identity for both paths: bootstrap.sh sets a password on the same user
  // the auth client impersonates, so the browser and the API act as one actor.
  return {
    email,
    password: readFileSync(passwordFile, 'utf8').trim(),
  }
}

// settle waits for the app to actually render.
//
// networkidle is not enough: it fires during the lull while the SPA boots, so
// the page is still showing its splash. Screenshotting there produced a
// convincing picture of an app that "never boots" — it had simply not been
// given the three seconds it takes. The header is what auth.setup.ts waits for
// too, and the fallback keeps a page without one from failing the whole run.
async function settle(page, selector) {
  const target = selector || input.waitFor || 'header'

  // The app exchanges its session for a token through a full-page oauth
  // handshake on every load: a deep link bounces through /auth/callback and
  // then back to where it was going, and the whole trip takes seconds. Reading
  // the URL before it lands reports the callback, or the home page, and makes
  // working deep links look broken — which is exactly what it did.
  try {
    await page.waitForURL(url => !url.pathname.startsWith('/auth/'), { timeout: 30000 })
  } catch {
    out.consoleErrors.push(
      '(driver) still on the auth server after 30s; the login may not have completed',
    )
    return
  }

  try {
    await page.locator(target).first().waitFor({ state: 'visible', timeout: 15000 })
  } catch {
    out.consoleErrors.push(
      `(driver) never saw "${target}"; the page may not have finished rendering`,
    )
  }

  // Then wait for the URL to stop moving. The app rewrites it after mount —
  // adding list query parameters, for one — so a URL read the instant the
  // header appears is not the URL the user ends up on.
  let previous = ''
  for (let i = 0; i < 20; i++) {
    const current = page.url()
    if (current === previous) return
    previous = current
    await page.waitForTimeout(400)
  }
}

async function login(page) {
  const { email, password } = credentials()

  await page.goto(baseURL + '/')
  await page.waitForURL(/\/auth\//, { timeout: 15000 })
  await page.fill('input[name="email"]', email)
  await page.fill('input[name="password"]', password)
  await page.click('button[type="submit"]')

  // Back in the app once the auth server hands the session over.
  await page.waitForURL(url => !url.pathname.includes('/auth/'), { timeout: 20000 })
}

// Launch inside the guard: a missing browser binary is the most likely failure
// on a fresh checkout, and it deserves an answer the caller can act on rather
// than an uncaught exception.
let browser
try {
  browser = await chromium.launch()
} catch (e) {
  const missing = String(e.message || e).includes("Executable doesn't exist")
  fail(
    missing ? 'the chromium browser is not installed' : String(e.message || e).slice(0, 300),
    missing
      ? 'run: cd client/web/unify && npx playwright install chromium (this is what make setup does)'
      : undefined,
  )
}

try {
  const hasState = existsSync(statePath)
  const wantTheme = theme(input.theme)
  const context = await browser.newContext({
    viewport: size(input.width, input.height),
    ...(hasState ? { storageState: statePath } : {}),
  })
  await forceTheme(context, wantTheme)
  const page = await context.newPage()

  // Collected for the whole run: a console error explains a click that
  // "did nothing" far better than the final URL does.
  //
  // Everything is tagged with the document it came from. Vite full-reloads the
  // page whenever a watched source changes, which aborts the bootstrap already
  // in flight — the locale fetch is cancelled, setupAndAuthenticate rejects, and
  // main.js logs "App setup failed". None of that describes the page that ends
  // up on screen, but reporting it flat put a stack trace at the top of every
  // single run of a page that renders perfectly, which is the fastest way to
  // teach a caller to stop reading the field that exists to be read.
  let generation = 0
  page.on('framenavigated', frame => {
    if (frame === page.mainFrame()) generation++
  })

  const events = []
  const record = (kind, text) => events.push({ generation, kind, text: text.slice(0, 500) })

  page.on('console', msg => {
    if (msg.type() === 'error') record('console', msg.text())
  })
  page.on('requestfailed', req => {
    record('request', `${req.method()} ${req.url()} — ${req.failure()?.errorText || 'failed'}`)
  })
  page.on('response', res => {
    if (res.status() >= 400)
      record('request', `${res.status()} ${res.request().method()} ${res.url()}`)
  })

  // index.html references these unconditionally and a stock checkout has
  // neither, so they 404 on every run everywhere. They are customisation hooks,
  // and their absence is the normal state rather than a finding.
  const expectedMissing = ['/custom.css', '/code-snippets.js']
  const isExpected = text => expectedMissing.some(name => text.includes(name))

  // Sorting the collected events into what belongs to the page that survived
  // and what does not. Called on the way out of BOTH the success and the failure
  // path: a run that threw is exactly when the console is worth reading, and
  // building this only on success would have emptied the field that explains the
  // throw.
  finalize = () => {
    // Driver notes are pushed straight onto out by settle() and belong to no
    // document; they lead, because they say the page never got where it was going.
    const driver = out.consoleErrors.filter(t => t.startsWith('(driver)'))
    const live = events.filter(e => e.generation === generation && !isExpected(e.text))

    out.consoleErrors = [...driver, ...live.filter(e => e.kind === 'console').map(e => e.text)]
    out.failedRequests = live.filter(e => e.kind === 'request').map(e => e.text)

    const superseded = events.filter(e => e.generation !== generation && !isExpected(e.text))
    if (superseded.length) {
      out.supersededErrors = superseded.map(e => e.text)
      out.supersededNote =
        'from a page load that was replaced before this one finished — usually a vite hot reload ' +
        'aborting the previous bootstrap. Not this page unless it is also empty or broken.'
    }
  }

  await page.goto(baseURL + (input.path || '/'), { waitUntil: 'networkidle', timeout: 30000 })

  // A saved session that has expired lands back on the auth server; logging in
  // again is cheaper than making the caller notice and retry.
  if (page.url().includes('/auth/')) {
    await login(page)
    await page.goto(baseURL + (input.path || '/'), { waitUntil: 'networkidle', timeout: 30000 })
  }

  await settle(page)

  // Where the app actually ended up, recorded BEFORE any step runs — a step is
  // allowed to navigate, the initial load is not. A path the router does not
  // recognise is not an error anywhere: the catch-all route redirects it to the
  // home section and the app renders perfectly, just not the page that was
  // asked for. Reporting only console errors made that look like a pass, so a
  // caller could "verify" a page it never opened.
  out.landedPath = new URL(page.url()).pathname
  out.display = await appliedDisplay(page).catch(() => null)
  if (wantTheme && out.display && out.display.theme !== wantTheme)
    out.consoleErrors.push(
      `(driver) asked for the ${wantTheme} theme, the page rendered ${out.display.theme}`,
    )

  for (const step of input.steps || []) {
    const target = step.selector ? page.locator(step.selector).first() : null

    try {
      if (step.action === 'wait') {
        // A wait holds the run until the selector shows, or for value ms when
        // there is none; either way at most 15 s.
        const ms = Math.min(Number(step.value) || 15000, 15000)
        if (target) await target.waitFor({ state: 'visible', timeout: ms })
        else await page.waitForTimeout(ms)
      } else if (!target) {
        throw new Error(`a ${step.action || 'click'} step needs a selector`)
      } else if (step.action === 'fill') {
        await target.fill(step.value ?? '', { timeout: 10000 })
      } else {
        await target.click({ timeout: 10000 })
      }
      // urlAfter is read AFTER the page settles, not immediately: a click that
      // navigates has not navigated yet when click() resolves, so recording it
      // straight away reports the URL the caller already knew.
      await page.waitForLoadState('networkidle', { timeout: 15000 }).catch(() => {})
      await settle(page)

      out.steps.push({ ...step, ok: true, urlAfter: page.url() })
    } catch (e) {
      // A failed step is a result, not a crash: what the page looked like when
      // it failed is the thing the caller wants.
      out.steps.push({ ...step, ok: false, error: String(e.message || e).slice(0, 300) })
      break
    }
  }

  out.url = page.url()
  out.title = await page.title()

  finalize()

  if (input.screenshot !== false) {
    const shots = join(root, 'dev', 'mcp', '.state', 'shots')
    const shot = join(shots, shotName())
    mkdirSync(shots, { recursive: true })
    await page.screenshot({ path: shot, fullPage: false })
    out.screenshot = shot

    // Swept after the write, so this call's own picture is the newest and never
    // the one that goes. A directory that cannot be swept fills up; a sweep
    // that ends the run costs the caller the answer it came for.
    try {
      pruneShots(shots)
    } catch {}
  }

  mkdirSync(dirname(statePath), { recursive: true })
  await context.storageState({ path: statePath })

  console.log(JSON.stringify(out))
} catch (e) {
  try {
    finalize()
  } catch {
    // finalize is a best effort here: if the run threw before the collectors
    // were even attached, whatever out already holds is still worth printing.
  }
  console.log(JSON.stringify({ ...out, error: String(e.message || e).slice(0, 500) }))
} finally {
  await browser.close()
}
