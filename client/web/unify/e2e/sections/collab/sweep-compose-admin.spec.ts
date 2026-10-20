import type { Browser, BrowserContext, Page } from '@playwright/test'
import {
  appReady,
  BASE_URL,
  byTestId,
  clientsOn,
  contextAs,
  expect,
  test,
  type Api,
} from '../../fixtures'

// The three collaboration behaviours — presence pill, live change strip and
// save conflict dialog — on every compose and admin editor that carries them.
// Each test opens one editor as the e2e administrator and as Bo, lets Bo save
// through the API as himself, and walks the same ladder: pill, strip, Reload,
// conflict, Reload. Every test creates its own resource so a retry or a
// different order changes nothing; only the namespace is shared.
const STAMP = Date.now().toString(36)
const SLUG = `e2e_sweep_${STAMP}`
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-sweep-bo-${STAMP}@local.dev` }
const NS_NAME = 'E2E sweep'

type Sweep = {
  path: string
  // The editor's name field and what it holds when the editor opens.
  field: string
  initial: string
  // The word the strip and the dialog call the resource.
  subject: string
  // Bo's save, run with API clients that carry his token; resolves to what
  // the server stored.
  saveAs: (bo: Api, value: string) => Promise<Stamped>
}
type Stamped = { updatedAt?: string }

test.describe.serial('collaboration sweep: compose and admin editors', () => {
  let namespaceID: string
  let moduleID: string
  let boID: string
  let boContext: BrowserContext | undefined
  const cleanups: Array<() => Promise<unknown>> = []

  const saveButton = (p: Page) => p.getByRole('button', { name: 'Save', exact: true })

  // Stamps are whole seconds, so a second save inside the same second as the
  // first is not stale to the server. Waits until that second has passed.
  const nextSecondAfter = async ({ updatedAt }: Stamped) => {
    const wait = updatedAt ? Date.parse(updatedAt) + 1100 - Date.now() : 0
    if (wait > 0) await new Promise(r => setTimeout(r, wait))
  }
  const nsPath = (tail: string) => `/compose/namespace/${SLUG}/admin/${tail}`

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NS_NAME,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Thing',
      handle: 'thing',
      meta: {},
      fields: [{ name: 'title', kind: 'String', label: 'Title' }],
    })
    moduleID = mod.moduleID

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })
  })

  test.afterEach(async () => {
    await boContext?.close().catch(() => {})
    boContext = undefined
  })

  test.afterAll(async ({ api }) => {
    for (const undo of cleanups.reverse()) await undo().catch(() => {})
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  // Bo opens `path` in a context of his own; the pill on both sides proves
  // the two sessions see each other. Returns Bo's page and his API clients.
  async function boOpens(page: Page, browser: Browser, path: string) {
    await expect(byTestId(page, 'presence-pill')).toBeHidden()
    boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}${path}`)
    await appReady(boPage)

    await expect(byTestId(page, 'presence-pill')).toBeVisible({ timeout: 10000 })
    await expect(
      byTestId(page, 'presence-pill').locator('[data-avatar-part="person"]'),
    ).toHaveAttribute('aria-label', BO.name)
    await expect(byTestId(boPage, 'presence-pill')).toBeVisible({ timeout: 10000 })
    return { boPage, bo: clientsOn(boPage) }
  }

  // Bo saves; the strip names him on the other side only.
  async function boSaves(page: Page, boPage: Page, subject: string) {
    const strip = byTestId(page, 'live-change-strip')
    await expect(strip).toBeVisible({ timeout: 10000 })
    await expect(byTestId(page, 'live-change-body')).toContainText(
      `${BO.name} saved changes to this ${subject}`,
    )
    await expect(byTestId(boPage, 'live-change-strip')).toBeHidden()
  }

  async function sweep(page: Page, browser: Browser, s: Sweep) {
    await page.goto(s.path)
    const field = page.locator(s.field)
    await expect(field).toHaveValue(s.initial)
    await expect(byTestId(page, 'live-change-strip')).toBeHidden()

    const { boPage, bo } = await boOpens(page, browser, s.path)
    await expect(boPage.locator(s.field)).toHaveValue(s.initial)

    // Bo saves: the strip on this side, none on his. Reload takes his value.
    const first = await s.saveAs(bo, 'Renamed by Bo')
    await boSaves(page, boPage, s.subject)
    await byTestId(page, 'live-change-reload').click()
    await expect(byTestId(page, 'live-change-strip')).toBeHidden()
    await expect(field).toHaveValue('Renamed by Bo')

    // Bo saves again; my save over his version opens the conflict instead of
    // a toast, and Reload shows his second value.
    await nextSecondAfter(first)
    await s.saveAs(bo, 'Bo again')
    await expect(byTestId(page, 'live-change-strip')).toBeVisible({ timeout: 10000 })
    await field.fill('Mine')
    await saveButton(page).click()
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible()
    await expect(page.locator('.p-toast-message-success')).toBeHidden()
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    await expect(field).toHaveValue('Bo again')

    // Bo leaves and the pill goes with him.
    await boContext!.close()
    boContext = undefined
    await expect(byTestId(page, 'presence-pill')).toBeHidden({ timeout: 10000 })
  }

  test('namespace editor', async ({ page, browser, api }) => {
    // The namespace is shared, so every run starts it from the same name.
    const current = await api.compose('namespaceRead', { namespaceID })
    await api.compose('namespaceUpdate', { ...current, name: NS_NAME })

    await sweep(page, browser, {
      path: `/compose/namespaces/edit/${SLUG}`,
      field: '#name',
      initial: NS_NAME,
      subject: 'namespace',
      saveAs: async (bo, name) => {
        const cur = await bo.compose('namespaceRead', { namespaceID })
        return bo.compose('namespaceUpdate', { ...cur, name })
      },
    })
  })

  test('page editor', async ({ page, browser, api }) => {
    const created = await api.compose('pageCreate', {
      namespaceID,
      title: 'E2E sweep page',
      blocks: [],
    })
    const pageID = created.pageID
    cleanups.push(() => api.compose('pageDelete', { namespaceID, pageID }))

    await sweep(page, browser, {
      path: nsPath(`pages/${pageID}/edit`),
      field: '#title',
      initial: 'E2E sweep page',
      subject: 'page',
      saveAs: async (bo, title) => {
        const cur = await bo.compose('pageRead', { namespaceID, pageID })
        return bo.compose('pageUpdate', { ...cur, title })
      },
    })
  })

  // The builder has no name field, so this covers the pill, the strip with
  // Reload, and the conflict on Save; what the field shows is not checked.
  test('page builder', async ({ page, browser, api }) => {
    const created = await api.compose('pageCreate', {
      namespaceID,
      title: 'E2E sweep builder',
      blocks: [],
    })
    const pageID = created.pageID
    cleanups.push(() => api.compose('pageDelete', { namespaceID, pageID }))
    const path = nsPath(`pages/${pageID}/builder`)
    const retitle = async (bo: Api, title: string): Promise<Stamped> => {
      const cur = await bo.compose('pageRead', { namespaceID, pageID })
      return bo.compose('pageUpdate', { ...cur, title })
    }

    await page.goto(path)
    await expect(saveButton(page)).toBeVisible()
    await expect(byTestId(page, 'live-change-strip')).toBeHidden()

    const { boPage, bo } = await boOpens(page, browser, path)
    await expect(saveButton(boPage)).toBeVisible()

    const first = await retitle(bo, 'Renamed by Bo')
    await boSaves(page, boPage, 'page')
    await byTestId(page, 'live-change-reload').click()
    await expect(byTestId(page, 'live-change-strip')).toBeHidden()
    await expect(saveButton(page)).toBeVisible()

    // The stale check needs no local edit: Save over Bo's second version
    // opens the conflict.
    await nextSecondAfter(first)
    await retitle(bo, 'Bo again')
    await expect(byTestId(page, 'live-change-strip')).toBeVisible({ timeout: 10000 })
    await saveButton(page).click()
    const dialog = byTestId(page, 'save-conflict-dialog')
    await expect(dialog).toBeVisible()
    await byTestId(page, 'save-conflict-reload').click()
    await expect(dialog).toBeHidden()
    expect((await api.compose('pageRead', { namespaceID, pageID })).title).toBe('Bo again')

    await boContext!.close()
    boContext = undefined
    await expect(byTestId(page, 'presence-pill')).toBeHidden({ timeout: 10000 })
  })

  test('chart editor', async ({ page, browser, api }) => {
    const formatting = { presetFormat: 'custom', prefix: '', suffix: '', format: '' }
    const created = await api.compose('chartCreate', {
      namespaceID,
      name: 'E2E sweep chart',
      config: {
        colorScheme: '',
        noAnimation: false,
        toolbox: { saveAsImage: false, timeline: '' },
        reports: [
          {
            moduleID,
            filter: '',
            dimensions: [{ conditions: {}, meta: {}, rotateLabel: 0 }],
            metrics: [{ formatting }],
            yAxis: {
              axisType: 'linear',
              axisPosition: 'left',
              labelPosition: 'end',
              rotateLabel: 0,
              formatting,
            },
            tooltip: {},
          },
        ],
      },
    })
    const chartID = created.chartID
    cleanups.push(() => api.compose('chartDelete', { namespaceID, chartID }))

    await sweep(page, browser, {
      path: nsPath(`charts/${chartID}/edit`),
      field: '#name',
      initial: 'E2E sweep chart',
      subject: 'chart',
      saveAs: async (bo, name) => {
        const cur = await bo.compose('chartRead', { namespaceID, chartID })
        return bo.compose('chartUpdate', { ...cur, name })
      },
    })
  })

  test('user editor', async ({ page, browser, api }) => {
    const created = await api.system('userCreate', {
      name: 'E2E sweep user',
      email: `e2e-sweep-cy-${STAMP}@local.dev`,
      userGroupID: '0',
    })
    const userID = created.userID
    cleanups.push(() => api.system('userDelete', { userID }))

    await sweep(page, browser, {
      path: `/admin/system/users/${userID}`,
      field: '#name',
      initial: 'E2E sweep user',
      subject: 'user',
      saveAs: async (bo, name) => {
        const cur = await bo.system('userRead', { userID })
        return bo.system('userUpdate', { ...cur, name, userGroupID: cur.userGroupID || '0' })
      },
    })
  })

  test('role editor', async ({ page, browser, api }) => {
    const created = await api.system('roleCreate', {
      name: 'E2E sweep role',
      handle: `e2e_sweep_role_${STAMP}`,
    })
    const roleID = created.roleID
    cleanups.push(() => api.system('roleDelete', { roleID }))

    await sweep(page, browser, {
      path: `/admin/system/roles/${roleID}`,
      field: '#name',
      initial: 'E2E sweep role',
      subject: 'role',
      saveAs: async (bo, name) => {
        const cur = await bo.system('roleRead', { roleID })
        return bo.system('roleUpdate', { ...cur, name })
      },
    })
  })

  test('application editor', async ({ page, browser, api }) => {
    const created = await api.system('applicationCreate', {
      name: 'E2E sweep app',
      enabled: true,
      unify: { name: 'E2E sweep app', listed: true, url: 'taq/' },
    })
    const applicationID = created.applicationID
    cleanups.push(() => api.system('applicationDelete', { applicationID }))

    await sweep(page, browser, {
      path: `/admin/system/applications/${applicationID}`,
      field: '#name',
      initial: 'E2E sweep app',
      subject: 'application',
      saveAs: async (bo, name) => {
        const cur = await bo.system('applicationRead', { applicationID })
        return bo.system('applicationUpdate', { ...cur, name })
      },
    })
  })

  test('auth client editor', async ({ page, browser, api }) => {
    const created = await api.system('authClientCreate', {
      handle: `e2e_sweep_client_${STAMP}`,
      meta: { name: 'E2E sweep client', description: '' },
      validGrant: 'authorization_code',
      redirectURI: `${BASE_URL}/auth/callback`,
      scope: 'profile api',
      enabled: true,
      trusted: false,
      security: { impersonateUser: '0', permittedRoles: [], prohibitedRoles: [], forcedRoles: [] },
    })
    const clientID = created.authClientID
    cleanups.push(() => api.system('authClientDelete', { clientID }))

    await sweep(page, browser, {
      path: `/admin/system/auth-clients/${clientID}`,
      field: '#name',
      initial: 'E2E sweep client',
      subject: 'auth client',
      saveAs: async (bo, name) => {
        const cur = await bo.system('authClientRead', { clientID })
        return bo.system('authClientUpdate', { ...cur, clientID, meta: { ...cur.meta, name } })
      },
    })
  })
})
