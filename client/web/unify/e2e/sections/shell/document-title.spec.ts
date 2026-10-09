import { expect, test } from '@playwright/test'

// The browser tab names where you are: the shell mirrors whatever heading the
// active view teleports into #topbar-title into document.title
// (contract: App.intent.md; the helper is src/utils/documentTitle.js).
//
// The assertion reads the RENDERED topbar text rather than the extraction
// helper — comparing the helper against itself would pass with the mirroring
// switched off.

const BASE_TITLE = 'Human'

type Page = import('@playwright/test').Page

// Every test here navigates two or three times, and a fresh context pays for an
// oauth roundtrip on the first one; the default per-test budget runs out mid-run.
test.describe.configure({ timeout: 90_000 })

// The shell landmark, not `header`: vite compiles a route the first time it is
// asked for, so the default expect timeout calls a cold route a broken one.
const openShell = async (page: Page, path: string) => {
  await page.goto(path)
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
}

const heading = (page: Page) =>
  page.evaluate(() => document.getElementById('topbar-title')?.innerText.trim() ?? '')

// The tab title carries the unread-notification count in front of the heading
// (`composeTitle` in src/utils/documentTitle.js), and a stack in use always has
// some. These tests are about the heading half, so the count is split off by a
// shape that only a count matches rather than assumed to be absent.
const UNREAD_PREFIX = /^\(\d+\) /

const tabHeading = async (page: Page) => (await page.title()).replace(UNREAD_PREFIX, '')

// A heading arrives with the data behind it (a project name, a page title), so
// it is polled for rather than read once.
const headingArrives = (page: Page) =>
  expect.poll(() => heading(page), { timeout: 20_000 }).not.toBe('')

// Routes whose heading is plain text with nothing beside it.
const MIRRORED = [
  '/admin/system/users',
  '/admin/system/roles',
  '/taq',
  '/compose/namespaces',
  '/workflow/list',
  '/agentic',
  '/chatbot',
  '/projects',
]

for (const path of MIRRORED) {
  test(`tab title is the topbar heading at ${path}`, async ({ page }) => {
    await openShell(page, path)
    await headingArrives(page)

    expect(await tabHeading(page)).toBe(await heading(page))
  })
}

test('a route that states no heading keeps the app name', async ({ page }) => {
  await openShell(page, '/')

  expect(await heading(page)).toBe('')
  await expect.poll(() => tabHeading(page)).toBe(BASE_TITLE)
})

test('the title follows navigation, leaving nothing stale behind', async ({ page }) => {
  await openShell(page, '/admin/system/users')
  await headingArrives(page)
  const first = await tabHeading(page)

  await openShell(page, '/taq')
  await headingArrives(page)
  const second = await tabHeading(page)

  expect(second).not.toBe(first)
  expect(second).toBe(await heading(page))
})

test('the project dashboard tab title is the project name and its version', async ({ page }) => {
  // Tolerates a stack with no projects (e2e never seeds), but only after the
  // list has had a chance to load — an empty grid is also what a still-
  // fetching one looks like. The card is the first element its prefix matches;
  // its parts (status, avatars) sit inside it.
  await openShell(page, '/projects')
  const card = page.locator('[data-test-id^="project-card-"]').first()
  await card.waitFor({ state: 'visible', timeout: 15_000 }).catch(() => {})
  test.skip(!(await card.isVisible()), 'no project on this stack')

  await card.click()
  await page.waitForURL(/\/projects\/\d+/)
  await headingArrives(page)

  // The topbar's modes and version switcher are left out; a hidden label
  // carries the version.
  const name = (await page.locator('[data-test-id="topbar-project-name"]').textContent())?.trim()
  await expect.poll(() => tabHeading(page)).toMatch(/ · v\d+$/)
  expect((await tabHeading(page)).startsWith(`${name} · v`)).toBe(true)
  expect(await tabHeading(page)).not.toMatch(/Operations|Draft|Current/)
})
