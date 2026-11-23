import { expect, test as setup } from '@playwright/test'
import { appReady } from './fixtures'

// Logs in through the real auth server form (fields: email/password —
// server/auth/assets/templates/login.html.tpl), so a stack that cannot sign
// anyone in fails here, once, before any spec. Each worker signs in for itself
// (`adminState` in fixtures.ts). Credentials come from .env.e2e, never the repo.
setup('authenticate', async ({ page }) => {
  const user = process.env.E2E_USER
  const pass = process.env.E2E_PASS
  if (!user || !pass)
    throw new Error('E2E_USER / E2E_PASS not set — copy .env.e2e.example to .env.e2e')

  await page.goto('/')
  // Unauthenticated visit redirects to the auth server's login page
  await page.waitForURL(/\/auth\//)
  await page.fill('input[name="email"]', user)
  await page.fill('input[name="password"]', pass)
  await page.click('button[type="submit"]')

  // Back in the app: the topbar renders for authenticated users
  await page.waitForURL(url => !url.pathname.includes('/auth/'))
  await expect(page.getByRole('banner')).toBeVisible()

  // The e2e user's own Home back to none: a run stopped inside home-app.spec
  // leaves one set, and every page of the next run would open on it.
  await appReady(page)
  await page.evaluate(async () => {
    const app = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
    const user = await app.$SystemAPI.userRead({ userID: app.$Auth.user.userID })
    if (!Number(user.meta?.homeApplicationID || 0)) return
    await app.$SystemAPI.userUpdate({ ...user, meta: { ...user.meta, homeApplicationID: '0' } })
  })
})
