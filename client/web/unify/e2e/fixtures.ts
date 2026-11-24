import {
  test as base,
  expect,
  type Browser,
  type BrowserContext,
  type FrameLocator,
  type Locator,
  type Page,
} from '@playwright/test'
import { existsSync, mkdirSync, readFileSync, rmSync } from 'node:fs'

// What every spec shares: the e2e administrator's API, signing a member in,
// and the locators the webapp's markup calls for. A spec imports `test` and
// `expect` from here instead of from @playwright/test.

export const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
// The e2e administrator's sign-in, one login session per worker of one run:
// contexts of one session that sign in at the same moment break each other.
export const STORAGE_STATE = `e2e/.auth/${process.ppid}-${process.env.TEST_PARALLEL_INDEX || 0}.json`
export const SIGNED_OUT = { cookies: [], origins: [] }

// The auth server's own address: the API's, from the webapp's public/config.js
// (what vite.config.js reads too), with /api swapped for /auth.
function authBase(): string {
  if (process.env.E2E_AUTH_URL) return process.env.E2E_AUTH_URL.replace(/\/$/, '')
  const config = new URL('../public/config.js', import.meta.url)
  const api = existsSync(config)
    ? readFileSync(config, 'utf8').match(/window\.HumanAPI\s*=\s*['"]([^'"]+)['"]/)?.[1]
    : undefined
  if (!api) throw new Error('no window.HumanAPI in public/config.js — set E2E_AUTH_URL')
  return api.replace(/\/api\/?$/, '') + '/auth'
}

// Skips the test when something it needs is `missing` (the reason, '' when
// nothing is). The whole-suite run starts everything a spec can need, so
// there a missing piece fails the test instead; the one exception is a
// `kind` the run was told it may go without (E2E_ALLOW_SKIP).
export function needs(missing: string, kind = ''): void {
  if (!missing) return
  const allowed = (process.env.E2E_ALLOW_SKIP || '').split(',').includes(kind)
  if (process.env.E2E_STRICT === '1' && !(kind && allowed))
    throw new Error(`the whole-suite run does not skip: ${missing}`)
  test.skip(true, missing)
}

// Saves `value` so that the server's stamp differs from `first`'s. The stamp
// is to the second, and waiting a second by the wall clock does not promise a
// new one: a clock that is stepped back repeats it. A save that changes
// nothing is not stamped, so a retry goes through another value first.
export async function savedLater<T extends { updatedAt?: string }>(
  first: { updatedAt?: string },
  save: (value: string) => Promise<T>,
  value: string,
): Promise<T> {
  for (let tries = 0; ; tries++) {
    const saved = await save(value)
    if (saved.updatedAt !== first.updatedAt) return saved
    if (tries === 9) throw new Error('ten saves in a row carried the same updatedAt')
    await new Promise(r => setTimeout(r, 400))
    await save(`${value} …`)
  }
}

// An LLM provider of the spec's own, for an agent that has to name one. It
// answers nothing; `removeLlmProvider` in `afterAll` takes it away again.
export async function anLlmProvider(api: Api): Promise<{ llmProviderID: string }> {
  return api.system('llmProviderCreate', {
    handle: `e2e_provider_${Date.now()}_${process.env.TEST_PARALLEL_INDEX || 0}`,
    provider: 'other',
    status: 'active',
    meta: { short: `E2E provider ${Date.now()}`, description: '' },
    config: { promptURL: 'http://127.0.0.1:9/', model: 'e2e-stub' },
  })
}

export async function removeLlmProvider(api: Api, provider?: { llmProviderID: string }) {
  if (provider) await api.system('llmProviderDelete', provider).catch(() => {})
}

// Why a PDF cannot be exported, or '' when it can: the server renders one
// through gotenberg at the address in server/.env, a container nothing in the
// stack starts.
export async function pdfRendererDown(): Promise<string> {
  const env = new URL('../../../../server/.env', import.meta.url)
  const address = existsSync(env)
    ? readFileSync(env, 'utf8').match(/^TEMPLATE_RENDERER_GOTENBERG_ADDRESS=(\S+)/m)?.[1]
    : undefined
  if (!address) return ''
  const up = await fetch(`${address.replace(/\/$/, '')}/health`, {
    signal: AbortSignal.timeout(3000),
  }).then(
    res => res.ok,
    () => false,
  )
  return up ? '' : `the PDF renderer is not answering at ${address} — docker start gotenberg`
}

type Args = Record<string, unknown>
type Client = (fn: string, args?: Args) => Promise<any>

export type Api = {
  system: Client
  compose: Client
  automation: Client
  // The signed-in page the calls run on, for anything else in the app.
  page: Page
}

// Waits until the app on `page` has signed in: the API clients are installed
// only once $Auth has handled the session.
export const appReady = (page: Page) =>
  page.waitForFunction(
    () => (document.querySelector('#app') as any)?.__vue_app__?.config.globalProperties.$SystemAPI,
    undefined,
    { timeout: 30000 },
  )

// The app's own API clients on a page that has booted, so a call carries the
// signed-in user's token and the generated client's routes.
export function clientsOn(page: Page): Api {
  const client =
    (name: string): Client =>
    (fn, args = {}) =>
      page.evaluate(
        ({ name, fn, args }) => {
          const api = (document.querySelector('#app') as any).__vue_app__.config.globalProperties[
            name
          ]
          if (typeof api?.[fn] !== 'function') throw new Error(`${name}.${fn} is not an API call`)
          return api[fn](args)
        },
        { name, fn, args },
      )
  return {
    system: client('$SystemAPI'),
    compose: client('$ComposeAPI'),
    automation: client('$AutomationAPI'),
    page,
  }
}

// Boots the app once in a context of its own and hands back its API clients.
export async function openApi(context: BrowserContext): Promise<Api> {
  const page = await context.newPage()
  await page.goto('/')
  await appReady(page)
  return clientsOn(page)
}

// Signs `email` in on the auth server's own form, without loading the webapp.
// The next page the context opens still bounces through /auth/callback before
// it lands, so wait for `appReady` before the first assertion on it.
export async function signIn(context: BrowserContext, email: string, password: string) {
  const page = await context.newPage()
  try {
    await page.goto(`${authBase()}/login`)
    await page.fill('input[name="email"]', email)
    await page.fill('input[name="password"]', password)
    await page.click('button[type="submit"]')
    await page.waitForURL(url => !url.pathname.endsWith('/auth/login'))
  } finally {
    await page.close()
  }
}

// A new context signed in as `email`.
export async function contextAs(
  browser: Browser,
  email: string,
  password: string,
): Promise<BrowserContext> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: SIGNED_OUT })
  await signIn(context, email, password)
  return context
}

export const byTestId = (page: Page | FrameLocator, id: string) =>
  page.locator(`[data-test-id="${id}"]`)

// An icon tile that rests in its tint fills with its hue while its row (or
// card) is hovered.
export const fillsOnHover = async (row: Locator, tile: Locator) => {
  const fill = () => tile.evaluate(e => getComputedStyle(e).backgroundColor)
  const rest = await fill()
  await row.first().hover()
  await expect.poll(fill).not.toBe(rest)
}

// The custom application sandbox: the outer srcdoc frame holds the inner
// script-only one the app's own code runs in.
export const appFrame = (page: Page) =>
  page
    .frameLocator('iframe[srcdoc]')
    .first()
    .frameLocator('iframe[sandbox^="allow-scripts"]')
    .first()

// Collects the uncaught errors a page throws while a test runs.
export function watchForCrashes(page: Page): string[] {
  const errors: string[] = []
  page.on('pageerror', e => errors.push(String(e)))
  return errors
}

// A toast dropped over the page (a reminder falling due for the e2e user, from
// whatever data the instance holds) is closed whenever it stands in the way of
// an action; closing one only hides it in this page.
export const closeToastsInTheWay = (page: Page) =>
  page.addLocatorHandler(page.locator('[data-toast-stack] [data-toast]').first(), async toast => {
    await toast.locator('[data-toast-close]').click()
  })

// A list row's menu, open on `item`. A list still loading redraws its rows,
// which closes a menu opened a moment too early, so it is opened again until
// the item is there.
export const openRowMenu = async (page: Page, row: Locator, item: string) => {
  const entry = page.getByRole('menuitem', { name: item })
  await expect(async () => {
    if (!(await entry.isVisible())) await row.locator('.row-action-btn').click()
    await expect(entry).toBeVisible({ timeout: 2000 })
  }).toPass({ timeout: 20000 })
  return entry
}

// The start-up splash over a page that has booted, gone.
export const splashGone = (page: Page) =>
  page.locator('[data-test-id="boot-splash"]').waitFor({ state: 'detached', timeout: 15000 })

// A screenshot of the page once the start-up splash over it has gone.
export const shot = async (page: Page, name: string) => {
  if (!process.env.SHOT_DIR) return
  await splashGone(page)
  await page.screenshot({ path: `${process.env.SHOT_DIR}/${name}.png`, fullPage: true })
}

// `adminState` signs the e2e administrator in once per worker and keeps the
// session in STORAGE_STATE, which every page and `api` of that worker starts
// from. `api` is the e2e administrator's app, booted once per worker and shared
// by every spec that worker runs. `closeReminders`: a due reminder of the e2e user drops
// its popup over the top bar, so every page closes one in its way; closing only
// hides it in that page. The reminders spec turns it off.
export const test = base.extend<{ closeReminders: boolean }, { api: Api; adminState: string }>({
  adminState: [
    async ({ browser }, use) => {
      const user = process.env.E2E_USER
      const pass = process.env.E2E_PASS
      if (!user || !pass)
        throw new Error('E2E_USER / E2E_PASS not set — copy .env.e2e.example to .env.e2e')
      const context = await browser.newContext({ baseURL: BASE_URL, storageState: SIGNED_OUT })
      await signIn(context, user, pass)
      const page = await context.newPage()
      await page.goto('/')
      await appReady(page)
      mkdirSync('e2e/.auth', { recursive: true })
      await context.storageState({ path: STORAGE_STATE })
      await context.close()
      await use(STORAGE_STATE)
      rmSync(STORAGE_STATE, { force: true })
    },
    { scope: 'worker', auto: true },
  ],
  storageState: ({ adminState }, use) => use(adminState),
  closeReminders: [true, { option: true }],
  page: async ({ page, closeReminders }, use) => {
    if (closeReminders)
      await page.addLocatorHandler(
        page.locator('[data-toast="reminder"]').first(),
        async reminder => {
          await reminder.locator('[data-toast-close]').click()
        },
        { noWaitAfter: true },
      )
    await use(page)
  },
  api: [
    async ({ browser, adminState }, use) => {
      const context = await browser.newContext({ baseURL: BASE_URL, storageState: adminState })
      await use(await openApi(context))
      await context.close()
    },
    { scope: 'worker' },
  ],
})

export { expect }
