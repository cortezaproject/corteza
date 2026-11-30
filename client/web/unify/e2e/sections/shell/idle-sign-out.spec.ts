import type { BrowserContext, Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Auto logout (shell/IdleSignOutDialog, useIdleSignOut): once no tab of the
// browser has seen activity for the timeout set in Admin › Security, a dialog
// counts down a minute and then signs the person out, past any unsaved changes.
//
// The setting is switched on for this spec's pages only, by answering
// /settings/current for them: a stored setting would time out every other
// spec's pages too. The sign-out request is answered here as well, so the
// administrator's session that the other specs share stays alive. Time moves
// through the page clock.

const TIMEOUT = 120
const START = new Date('2026-11-30T09:00:00Z')

const withAutoLogout = async (context: BrowserContext) => {
  await context.route(/\/api\/system\/settings\/current(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    const settings = body.response || {}
    settings.auth = { ...(settings.auth || {}), autoLogout: { enabled: true, timeout: TIMEOUT } }
    await route.fulfill({ response: res, json: body })
  })
  await context.route(/\/auth\/logout(\?.*)?$/, route =>
    route.fulfill({ contentType: 'text/html', body: '<p id="signed-out">Signed out</p>' }),
  )
}

const openShell = async (page: Page, path = '/admin/system/users') => {
  await page.clock.install({ time: START })
  await page.goto(path)
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
}

const seconds = (page: Page, s: number) => page.clock.fastForward(s * 1000)

test.describe.configure({ timeout: 120_000 })

test('warns after the idle timeout and signs out a minute later', async ({ page, context }) => {
  await withAutoLogout(context)
  await openShell(page)

  await seconds(page, TIMEOUT - 5)
  await expect(byTestId(page, 'idle-sign-out')).toHaveCount(0)

  await seconds(page, 6)
  const dialog = byTestId(page, 'idle-sign-out')
  await expect(dialog).toBeVisible()
  await expect(dialog).toContainText('inactive for 2 minutes')
  await expect(byTestId(page, 'idle-sign-out-countdown')).toHaveText(/^0:5\d$|^1:00$/)

  const signOut = page.waitForURL(/\/auth\/logout/)
  await seconds(page, 61)
  await signOut
  await expect(page.locator('#signed-out')).toBeVisible()
})

test('stay signed in ends the warning and restarts the wait', async ({ page, context }) => {
  await withAutoLogout(context)
  await openShell(page)

  await seconds(page, TIMEOUT + 2)
  await expect(byTestId(page, 'idle-sign-out')).toBeVisible()

  await byTestId(page, 'idle-sign-out-stay').click()
  await expect(byTestId(page, 'idle-sign-out')).toBeHidden()

  await seconds(page, TIMEOUT - 10)
  await expect(byTestId(page, 'idle-sign-out')).toHaveCount(0)
  expect(page.url()).not.toMatch(/\/auth\/logout/)
})

test('activity in another tab keeps an idle tab signed in', async ({ page, context }) => {
  await withAutoLogout(context)
  await openShell(page)
  const other = await context.newPage()
  await openShell(other)

  for (let i = 0; i < 6; i++) {
    await seconds(page, 30)
    await seconds(other, 30)
    await other.mouse.move(100 + i * 10, 200)
    await other.mouse.move(120 + i * 10, 220)
  }
  await seconds(page, 2)

  await expect(byTestId(page, 'idle-sign-out')).toHaveCount(0)
  expect(page.url()).not.toMatch(/\/auth\/logout/)
  await other.close()
})

test('unsaved changes do not hold the sign-out back', async ({ page, context }) => {
  await withAutoLogout(context)
  await openShell(page, '/admin/system/user-groups/new')

  // Typed with the keyboard: the browser asks before leaving only a page the
  // person has used. Its leave prompt, were it to come, is turned down.
  const prompts: string[] = []
  page.on('dialog', d => {
    prompts.push(d.type())
    d.dismiss().catch(() => {})
  })
  await page.locator('input#name').click()
  await page.keyboard.type('Idle sign-out draft')
  await seconds(page, TIMEOUT + 2)
  await expect(byTestId(page, 'idle-sign-out')).toBeVisible()

  const signOut = page.waitForURL(/\/auth\/logout/)
  await seconds(page, 61)
  await signOut
  await expect(page.locator('#signed-out')).toBeVisible()
  expect(prompts).toEqual([])
})
