import type { Page } from '@playwright/test'
import { byTestId, expect, fillsOnHover, test } from '../../fixtures'

// Contract under test: the admin drawer groups its entries under the colour
// key's concern headings, keeps an entry current on the routes under it, and
// leads to the merged screens. Permissions is one page with a part switch that
// asks before unsaved cells are left behind; the theme, the sign-in screen, the
// top bar and map search are one Appearance page whose one Save writes them all
// in one request, and Security leaves the sign-in screen's settings alone. The
// role made here is deleted and the settings changed here are put back in
// `afterAll`.

const STAMP = Date.now()
const ROLE = `E2E nav role ${STAMP}`
const SETTINGS = [
  'ui.studio.custom-css',
  'auth.ui.styles',
  'ui.topbar',
  'compose.ui.sidebar',
  'ui.location',
]

type Setting = { name: string; value: unknown }

let roleID = ''
let original: Setting[] = []

const nav = (page: Page) => page.locator('[data-grouped-nav]')
const row = (page: Page, key: string) => nav(page).locator(`[data-nav-item="${key}"]`)

test.beforeAll(async ({ api }) => {
  roleID = (await api.system('roleCreate', { name: ROLE, handle: `e2e_nav_role_${STAMP}` })).roleID
  const all: Setting[] = [
    ...(await api.system('settingsList', { prefix: 'ui.' })),
    ...(await api.system('settingsList', { prefix: 'auth.ui.' })),
    ...(await api.system('settingsList', { prefix: 'compose.ui.' })),
  ]
  original = SETTINGS.map(name => ({ name, value: all.find(s => s.name === name)?.value ?? null }))
})

test.afterAll(async ({ api }) => {
  // The server keeps a key a written value leaves out, so the keys the
  // Appearance test sets are written back explicitly.
  const cleared: Record<string, object> = {
    'ui.topbar': { hideProfile: false },
    'compose.ui.sidebar': { hideNamespaceListLink: false },
    'ui.location': { geoSearchProvider: 'openstreetmap' },
  }
  const values = original.map(({ name, value }) =>
    cleared[name]
      ? { name, value: { ...cleared[name], ...((value as object) || {}) } }
      : { name, value },
  )
  if (values.length) await api.system('settingsUpdate', { values })
  if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
})

test('the drawer groups admin under the concern headings, Users current', async ({ page }) => {
  await page.goto('/admin/system/users')
  await expect(nav(page)).toBeVisible({ timeout: 30000 })
  await expect(nav(page).locator('[data-nav-part="heading"]')).toHaveText([
    'Access',
    'AI',
    'Data',
    'Automation',
    'Interfaces',
  ])
  await expect(row(page, 'users')).toHaveAttribute('aria-current', 'page')
  // Access is fuchsia in the colour key; the open row's tile is solid, the
  // others soft.
  await expect(row(page, 'users').locator('[data-entity-part="tile"]')).toHaveClass(
    /bg-fuchsia-600/,
  )
  await expect(row(page, 'roles').locator('[data-entity-part="tile"]')).toHaveClass(
    /bg-fuchsia-100/,
  )
  // The list header's tile is the current row's: the same glyph, solid in the same hue.
  const header = page.locator('[data-page-header] [data-page-part="icon"]')
  await expect(header).toHaveClass(/bg-fuchsia-600/)
  await expect(header.locator('i')).toHaveClass(/pi-user/)
})

test('list headers and section cards start their icons at the same edge', async ({ page }) => {
  await page.goto('/admin/system/data-sources')
  const card = page.locator('[data-section-part="icon"]').first()
  const list = page.locator('[data-page-header] [data-page-part="icon"]')
  await expect(list).toBeVisible({ timeout: 30000 })
  await expect(list).toHaveClass(/bg-indigo-600/)
  // Measured once the drawer has finished sliding the content over.
  const left = async () => {
    const [a, b] = [await card.boundingBox(), await list.boundingBox()]
    return Math.round(a!.x) - Math.round(b!.x)
  }
  await expect.poll(left, { timeout: 5000 }).toBe(0)
})

test('editor cards keep their own colours: grey, coral for the one in view', async ({ page }) => {
  await page.goto('/admin/system/settings')
  const icons = page.locator('[data-section-part="icon"]')
  await expect(icons.first()).toBeVisible({ timeout: 30000 })
  await expect(icons.nth(1)).toHaveClass(/bg-emphasis/)
  await expect(page.locator('[data-section-part="icon"][data-current]')).toHaveClass(/bg-primary/)
})

test('dashboard tiles draw their icon as the drawer does, soft in the concern hue', async ({
  page,
}) => {
  await page.goto('/admin/dashboard')
  const icon = (key: string) =>
    page.locator(`[data-testid="dashboard-tile-${key}"] [data-entity-part="tile"]`)
  await expect(icon('users')).toBeVisible({ timeout: 30000 })
  await expect(icon('users')).toHaveClass(/bg-fuchsia-100/)
  await expect(icon('users').locator('i')).toHaveClass(/pi-user/)
  await expect(icon('namespaces')).toHaveClass(/bg-blue-100/)
  await expect(icon('projects')).toHaveClass(/bg-emerald-100/)
})

test('an entry stays current on the routes under it', async ({ page }) => {
  await page.goto('/admin/system/users')
  await row(page, 'roles').click()
  await expect(page).toHaveURL(/\/admin\/system\/roles(\?|$)/)
  await expect(row(page, 'roles')).toHaveAttribute('aria-current', 'page')
  await page.goto('/admin/system/roles/new')
  await expect(row(page, 'roles')).toHaveAttribute('aria-current', 'page')
})

test('a drawer tile rests soft and fills while its row is hovered; the current one is solid', async ({
  page,
}) => {
  await page.goto('/admin/system/users')
  const tile = (key: string) => row(page, key).locator('[data-entity-part="tile"]')
  await expect(tile('roles')).toHaveClass(/(^| )bg-fuchsia-100( |$)/, { timeout: 30000 })
  await expect(tile('users')).toHaveClass(/(^| )bg-fuchsia-600( |$)/)
  await fillsOnHover(row(page, 'roles'), tile('roles'))
})

test('an editor rail tile fills in the primary colour while its row is hovered', async ({
  page,
}) => {
  // The rail shows beside the cards only on a wide screen.
  await page.setViewportSize({ width: 1920, height: 1080 })
  await page.goto('/admin/ui/appearance')
  const rail = page.locator('[data-editor-sections-rail]')
  const current = rail.locator('[data-editor-sections-item][aria-current] span').first()
  const other = rail.locator('[data-editor-sections-item]:not([aria-current])').last()
  await expect(current).toBeVisible({ timeout: 30000 })
  const tile = other.locator('span').first()
  await fillsOnHover(other, tile)
  const fill = (l: typeof tile) => l.evaluate(e => getComputedStyle(e).backgroundColor)
  await expect.poll(() => fill(tile)).toBe(await fill(current))
})

test('an old permissions link opens its part, and leaving unsaved cells asks first', async ({
  page,
}) => {
  await page.addInitScript(
    ([id, name]) =>
      localStorage.setItem(
        'permissionList.roles',
        JSON.stringify([{ mode: 'edit', ID: id, roleID: id, name: [name] }]),
      ),
    [roleID, ROLE],
  )
  await page.goto('/admin/compose/permissions')
  await expect(page).toHaveURL(/\/admin\/permissions\/compose$/)
  await expect(byTestId(page, 'permission-part-compose')).toHaveAttribute('aria-checked', 'true')
  await expect(byTestId(page, 'permissions-header').locator('[data-page-part="icon"]')).toHaveClass(
    /bg-fuchsia-600/,
  )
  await expect(row(page, 'permissions')).toHaveAttribute('aria-current', 'page')

  // One cell of the role's column cycled to allow: the grid is unsaved.
  const operation = page.getByText('Create namespaces', { exact: true })
  await operation.locator('xpath=..').locator('.cursor-pointer').first().click()

  await byTestId(page, 'permission-part-system').click()
  await expect(byTestId(page, 'leave-keep')).toBeVisible()
  await byTestId(page, 'leave-keep').click()
  await expect(page).toHaveURL(/\/admin\/permissions\/compose$/)

  await byTestId(page, 'permission-part-system').click()
  await byTestId(page, 'leave-discard').click()
  await expect(page).toHaveURL(/\/admin\/permissions\/system$/)
  await expect(page.getByText('Grant permission on system component')).toBeVisible()
})

test('on a wide screen the Permissions header spans the list column, over the grid', async ({
  page,
}) => {
  // Below ~1550px wide every column is the full width, so only a wide screen tells.
  await page.setViewportSize({ width: 1920, height: 1080 })
  await page.goto('/admin/permissions/compose')
  const header = byTestId(page, 'permissions-header')
  const cards = page.locator('[data-editor-sections-content]')
  await expect(page.locator('[data-editor-sections-rail]')).toBeVisible({ timeout: 30000 })
  // Edges sit on fractional pixels at this width, so within one pixel is flush.
  const flush = (dx: number, dw: number) => Math.abs(dx) <= 1 && Math.abs(dw) <= 1
  const edges = async () => {
    const [h, c] = [await header.boundingBox(), await cards.boundingBox()]
    return flush(h!.x - c!.x, h!.width - c!.width)
  }
  await expect.poll(edges, { timeout: 5000 }).toBe(true)

  await page.goto('/admin/system/users')
  const list = page.locator('[data-page-header]')
  await expect(list).toBeVisible({ timeout: 30000 })
  // Measured once the drawer has finished sliding the content over.
  let users = await list.boundingBox()
  await expect
    .poll(async () => {
      const [was, now] = [users, await list.boundingBox()]
      users = now
      return was!.x === now!.x && was!.width === now!.width
    })
    .toBe(true)
  await page.goto('/admin/permissions/compose')
  await expect(header).toBeVisible({ timeout: 30000 })
  await expect
    .poll(async () => {
      const h = await header.boundingBox()
      return flush(h!.x - users!.x, h!.width - users!.width)
    })
    .toBe(true)
})

test('System permissions group their types, each with its icon and its own create and list rows', async ({
  page,
}) => {
  // The rail shows from ~1550px wide.
  await page.setViewportSize({ width: 1920, height: 1080 })
  await page.goto('/admin/permissions/system')
  const rail = page.locator('[data-editor-sections-rail]')
  await expect(rail).toBeVisible({ timeout: 30000 })
  await expect(rail.locator('[data-editor-sections-group]')).toHaveText([
    'Platform',
    'Access',
    'AI',
    'Chatbots',
    'Data',
    'Automation',
    'Interfaces',
    'Projects',
  ])
  const items = rail.locator('[data-editor-sections-item]')
  await expect(items.first()).toHaveText('General')
  expect(await items.count()).toBe(await rail.locator('[data-editor-sections-item] i').count())
  await expect(rail.getByText('DPIAs', { exact: true })).toBeVisible()

  const users = page.locator('[data-permission-card="user"]')
  await expect(users.locator('[data-permission-band="component"]')).toHaveText(
    /Creating and finding Users/i,
  )
  await expect(users.locator('[data-permission-row="user.create"]')).toHaveCount(1)
  const general = page.locator('[data-permission-card="component"]')
  await expect(general.locator('[data-permission-row="grant"]')).toHaveCount(1)
  await expect(general.locator('[data-permission-row="user.create"]')).toHaveCount(0)

  // The card in view fills its icon in the primary colour; the others stay grey.
  await rail.locator('[data-editor-sections-item="corteza::system:user"]').click()
  await expect(users.locator('[data-permission-card-icon]')).toHaveClass(/bg-primary/)
  await expect(general.locator('[data-permission-card-icon]')).toHaveClass(/bg-emphasis/)
})

test('Appearance saves all its sections in one request', async ({ page, api }) => {
  await page.goto('/admin/ui/location')
  await expect(page).toHaveURL(/\/admin\/ui\/appearance#map-search$/)
  await expect(row(page, 'appearance')).toHaveAttribute('aria-current', 'page')
  const save = byTestId(page, 'appearance-save')
  // Save is offered only once something has changed.
  await expect(save).toBeDisabled({ timeout: 30000 })
  await expect(page.locator('#section-theme textarea').first()).toBeVisible({ timeout: 30000 })

  const css = `/* e2e ${STAMP} */`
  await page.locator('#section-theme textarea').first().fill(css)
  await byTestId(page, 'sign-in-styles').fill(css)
  await page
    .locator('#section-top-bar')
    .getByText(/hide profile$/i)
    .click()
  await page
    .locator('#section-records')
    .getByText(/hide link to list of all namespaces$/i)
    .click()
  await page.locator('#section-map-search [data-pc-name="select"]').click()
  await page.getByRole('option', { name: 'Esri' }).click()
  await expect(save).toBeEnabled()

  const writes: string[] = []
  page.on('request', r => {
    if (r.method() !== 'GET' && /\/system\/settings\/?$/.test(new URL(r.url()).pathname)) {
      writes.push(r.postData() || '')
    }
  })
  await save.click()
  await expect(page.getByText('Appearance settings saved')).toBeVisible()
  expect(writes).toHaveLength(1)
  for (const name of SETTINGS) expect(writes[0]).toContain(name)

  const saved: Setting[] = await api.system('settingsList', { prefix: 'ui.' })
  const value = (name: string): any => saved.find(s => s.name === name)?.value
  expect(value('ui.location').geoSearchProvider).toBe('esri')
  expect(value('ui.topbar').hideProfile).toBe(true)
  expect(JSON.stringify(value('ui.studio.custom-css'))).toContain(css)
  const signIn: Setting[] = await api.system('settingsList', { prefix: 'auth.ui.' })
  expect(signIn.find(s => s.name === 'auth.ui.styles')?.value).toBe(css)
  const records: Setting[] = await api.system('settingsList', { prefix: 'compose.ui.' })
  expect(
    (records.find(s => s.name === 'compose.ui.sidebar')?.value as any).hideNamespaceListLink,
  ).toBe(true)
})

// The save a page sends, caught and refused so the stored settings stay as they are.
const caughtSave = (page: Page) =>
  new Promise<string>(resolve =>
    page.route(/\/system\/settings\/?$/, route => {
      if (route.request().method() === 'GET') return route.continue()
      resolve(route.request().postData() || '')
      return route.abort()
    }),
  )

test('Files and Projects each write only their own settings', async ({ page, api }) => {
  // A stored Records pages setting, which Files would write back if it loaded it.
  await api.system('settingsUpdate', {
    values: [{ name: 'compose.ui.sidebar', value: { hideNamespaceListLink: false } }],
  })

  await page.goto('/admin/compose/settings')
  await expect(row(page, 'files')).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  // A size it does not hold yet, so Save is offered.
  await byTestId(page, 'compose-settings-namespace-max-size')
    .locator('input')
    .fill(String(100 + (STAMP % 900)))
  await page.keyboard.press('Tab')
  let body = caughtSave(page)
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  let written = await body
  expect(written).toContain('compose.namespace.attachments.max-size')
  expect(written).not.toContain('compose.ui.')
  expect(written).not.toContain('governed-only')

  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await page.goto('/admin/compose/projects')
  await expect(row(page, 'projects')).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await byTestId(page, 'compose-settings-governed-only')
    .getByText(/only allow governed projects/i)
    .click()
  body = caughtSave(page)
  await byTestId(page, 'projects-save').click()
  written = await body
  expect(JSON.parse(written).values.map((v: Setting) => v.name)).toEqual([
    'compose.namespace.governed-only',
    'encryption.cipher-suites',
    'encryption.hsts',
    'encryption.internal-traffic',
    'encryption.backups',
    'encryption.key-rotation',
    'encryption.secrets',
    'encryption.deletion',
    'promotion.fetch-hosts',
  ])
})

test('Projects declares encryption and the import hosts in one save', async ({ page, api }) => {
  const names = ['encryption.backups', 'promotion.fetch-hosts']
  const before: Setting[] = [
    ...(await api.system('settingsList', { prefix: 'encryption.' })),
    ...(await api.system('settingsList', { prefix: 'promotion.' })),
  ]
  const was = (name: string) => before.find(s => s.name === name)?.value ?? null
  try {
    await page.goto('/admin/compose/projects')
    const backups = byTestId(page, 'projects-encryption-backups')
    await expect(backups).toBeVisible({ timeout: 30000 })
    // What the server reports reads as on a project's Setup › Encryption.
    await expect(byTestId(page, 'projects-enc-row-passwords')).toContainText('bcrypt')

    await backups.fill(`e2e nightly ${STAMP}`)
    await byTestId(page, 'projects-import-add').click()
    const rows = page.locator('[data-test-id^="projects-import-host-"]')
    const last = (await rows.count()) - 1
    await byTestId(page, `projects-import-host-${last}`).fill(`e2e-${STAMP}.localhost:1043`)
    await byTestId(page, `projects-import-http-${last}`).click()
    await byTestId(page, 'projects-save').click()

    await expect
      .poll(async () => {
        const saved: Setting[] = [
          ...(await api.system('settingsList', { prefix: 'encryption.' })),
          ...(await api.system('settingsList', { prefix: 'promotion.' })),
        ]
        const v = (name: string) => saved.find(s => s.name === name)?.value
        return [v('encryption.backups'), v('promotion.fetch-hosts')]
      })
      .toEqual([
        `e2e nightly ${STAMP}`,
        expect.arrayContaining([`http://e2e-${STAMP}.localhost:1043`]),
      ])
  } finally {
    await api.system('settingsUpdate', { values: names.map(name => ({ name, value: was(name) })) })
  }
})

test('Security neither shows nor writes the sign-in screen or encryption settings', async ({
  page,
  api,
}) => {
  // A stored sign-in setting, which Security would write back if it loaded it.
  await api.system('settingsUpdate', {
    values: [{ name: 'auth.ui.styles', value: `/* e2e ${STAMP} */` }],
  })
  await page.goto('/admin/system/settings')
  await expect(page.locator('#section-externalProviders')).toBeVisible({ timeout: 30000 })
  await expect(page.locator('#section-background, #section-sign-in')).toHaveCount(0)
  // A change, so Save is offered; the write below is refused either way.
  await page.getByText('Profile avatar enabled', { exact: true }).click()

  // The write is caught and refused, so the stored settings stay as they are.
  const body = new Promise<string>(resolve =>
    page.route(/\/system\/settings\/?$/, route => {
      if (route.request().method() === 'GET') return route.continue()
      resolve(route.request().postData() || '')
      return route.abort()
    }),
  )
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  const written = await body
  expect(
    (JSON.parse(written).values as { name: string }[]).map(v => v.name),
    'Save writes only the setting that changed',
  ).toEqual(['auth.internal.profile-avatar.enabled'])
  expect(written).not.toContain('auth.ui.')
  expect(written).not.toContain('encryption.')
})

test('the sign-in background image uploads and clears from Appearance', async ({ page, api }) => {
  const KEY = 'auth.ui.background-image-src'
  const stored = async (): Promise<unknown> =>
    ((await api.system('settingsList', { prefix: 'auth.ui.' })) as Setting[]).find(
      s => s.name === KEY,
    )?.value ?? null
  const before = await stored()
  try {
    await page.goto('/admin/ui/appearance#sign-in')
    const zone = byTestId(page, 'sign-in-image')
    await expect(zone).toBeVisible({ timeout: 30000 })

    // A 1×1 PNG.
    const png = Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg==',
      'base64',
    )
    await zone.locator('input[type="file"]').setInputFiles({
      name: 'sign-in.png',
      mimeType: 'image/png',
      buffer: png,
    })
    await expect(zone.locator('img')).toBeVisible()
    await expect.poll(stored).toMatch(/^attachment:\d+/)

    await zone.locator('img').locator('xpath=..').getByRole('button').click()
    await expect(zone.locator('img')).toHaveCount(0)
    await expect.poll(stored).toBeFalsy()
  } finally {
    await api.system('settingsUpdate', { values: [{ name: KEY, value: before }] })
  }
})

test('a settings page header keeps the width of its cards, the rail level with it', async ({
  page,
}) => {
  await page.setViewportSize({ width: 2400, height: 900 })
  const pages = [
    ['/admin/system/settings', 'security-header'],
    ['/admin/system/email', 'email-header'],
    ['/admin/system/assistant', 'assistant-header'],
    ['/admin/compose/settings', 'files-header'],
    ['/admin/compose/projects', 'projects-header'],
    ['/admin/ui/appearance', 'appearance-header'],
  ]
  for (const [path, header] of pages) {
    await page.goto(path)
    const head = byTestId(page, header)
    const card = page.locator('[data-editor-section]').first()
    const rail = page.locator('[data-editor-sections] nav').first()
    await expect(card).toBeVisible({ timeout: 30000 })
    // The drawer slides in on load, so the boxes are compared once they settle.
    const edges = async () => {
      const [h, c] = [await head.boundingBox(), await card.boundingBox()]
      // A page of one section has no rail.
      const r = (await rail.count()) ? await rail.boundingBox() : h
      return [h!.x - c!.x, h!.width - c!.width, h!.y - r!.y].map(Math.round)
    }
    await expect.poll(edges, { message: path, timeout: 5000 }).toEqual([0, 0, 0])
  }
})
