import {
  test as base,
  expect,
  type Browser,
  type BrowserContext,
  type FrameLocator,
  type Locator,
  type Page,
} from '@playwright/test'
import { existsSync, readFileSync } from 'node:fs'

// What every spec shares: the e2e administrator's API, signing a member in,
// and the locators the webapp's markup calls for. A spec imports `test` and
// `expect` from here instead of from @playwright/test.

export const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
export const STORAGE_STATE = 'e2e/.auth/state.json'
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

// The start-up splash over a page that has booted, gone.
export const splashGone = (page: Page) =>
  page.locator('[data-test-id="boot-splash"]').waitFor({ state: 'detached', timeout: 15000 })

// A screenshot of the page once the start-up splash over it has gone.
export const shot = async (page: Page, name: string) => {
  if (!process.env.SHOT_DIR) return
  await splashGone(page)
  await page.screenshot({ path: `${process.env.SHOT_DIR}/${name}.png`, fullPage: true })
}

// `api` is the e2e administrator's, booted once per worker and shared by every
// spec that worker runs. `closeReminders`: a due reminder of the e2e user drops
// its popup over the top bar, so every page closes one in its way; closing only
// hides it in that page. The reminders spec turns it off.
export const test = base.extend<{ closeReminders: boolean }, { api: Api }>({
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
    async ({ browser }, use) => {
      const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
      await use(await openApi(context))
      await context.close()
    },
    { scope: 'worker' },
  ],
})

export { expect }
