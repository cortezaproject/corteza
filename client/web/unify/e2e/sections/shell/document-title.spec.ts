import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// The browser tab names where you are: the shell mirrors whatever heading the
// active view teleports into #topbar-title into document.title
// (contract: App.intent.md; the helper is src/utils/documentTitle.js).
//
// The assertion reads the RENDERED topbar text rather than the extraction
// helper — comparing the helper against itself would pass with the mirroring
// switched off.

const BASE_TITLE = '@Human'

// One context walks every route, a full page load each; the default per-test
// budget runs out mid-run.
test.describe.configure({ timeout: 180_000 })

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

// Routes whose heading is plain text with nothing beside it. The first two are
// also the navigation that must leave nothing stale behind.
const MIRRORED = [
  '/admin/system/users',
  '/taq',
  '/admin/system/roles',
  '/compose/namespaces',
  '/workflow/list',
  '/agentic',
  '/chatbot',
  '/projects',
]

test('the tab title is the topbar heading, follows navigation, and falls back to the app name', async ({
  page,
}) => {
  const seen: string[] = []

  for (const path of MIRRORED) {
    await test.step(`tab title is the topbar heading at ${path}`, async () => {
      await openShell(page, path)
      await headingArrives(page)

      const title = await tabHeading(page)
      expect(title, `tab title at ${path}`).toBe(await heading(page))
      seen.push(title)
    })
  }

  await test.step('the title follows navigation, leaving nothing stale behind', async () => {
    const [first, second] = seen
    expect(second, `tab title at ${MIRRORED[1]} after ${MIRRORED[0]}`).not.toBe(first)
  })

  await test.step('a route that states no heading keeps the app name', async () => {
    await openShell(page, '/')

    expect(await heading(page)).toBe('')
    await expect.poll(() => tabHeading(page)).toBe(BASE_TITLE)
  })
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
