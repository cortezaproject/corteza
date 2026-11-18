import type { Page } from '@playwright/test'
import { readFileSync } from 'node:fs'
import { byTestId, contextAs, expect, openApi, test } from '../../fixtures'
import { removeProject } from './_members'

// Project packages (components/packages/InstallPackageDialog, VersionPicker):
// a version exports as one file from the version picker, and Projects installs
// that file as a draft project of its own or as the next draft version of a
// live project.
//
// A source project with one policy and a live target project are made through
// the API; everything installed from the package is removed with them.
const STAMP = Date.now()
const SOURCE = `e2e Package source ${STAMP}`
const TARGET = `e2e Package target ${STAMP}`
const INSTALLED = `e2e Package installed ${STAMP}`
const POLICY = `e2e packaged policy ${STAMP}`
const SIGNER = `e2e-package-dpo-${STAMP}@local.dev`
const PASSWORD = `Package-${STAMP}!A1`

test.describe.serial('Project packages', () => {
  let sourceID = ''
  let targetID = ''
  // The exported package, as the browser saved it.
  let file = Buffer.alloc(0)
  const userIDs: string[] = []
  const installedIDs: string[] = []

  const landing = async (page: Page) => {
    await expect(async () => {
      if (!new URL(page.url()).pathname.endsWith('/projects')) await page.goto('/projects')
      await expect(byTestId(page, 'landing-install')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  // Opens Install a package and hands it `buffer` as the chosen file.
  const choose = async (page: Page, name: string, buffer: Buffer) => {
    await landing(page)
    await byTestId(page, 'landing-install').click()
    const dialog = byTestId(page, 'package-install-dialog')
    await expect(byTestId(page, 'package-install-upload')).toBeVisible()
    await dialog
      .locator('input[type="file"]')
      .setInputFiles({ name, mimeType: 'application/json', buffer })
    return dialog
  }

  // The project the console opened after an install, from its Summary's URL.
  const opened = async (page: Page) => {
    await page.waitForURL(/\/projects\/\d+\/setup\/summary/, { timeout: 30000 })
    await expect(byTestId(page, 'summary-details')).toBeVisible({ timeout: 30000 })
    return page.url().match(/\/projects\/(\d+)\//)![1]
  }

  const policyTitles = async (api: any, projectID: string) =>
    ((await api.system('projectPolicyList', { projectID })).set || []).map((p: any) => p.title)

  test.beforeAll(async ({ api, browser }) => {
    const source = await api.system('projectCreate', {
      handle: `e2e_pkgsrc_${STAMP}`,
      meta: { short: SOURCE },
    })
    sourceID = source.projectID
    await api.system('projectPolicyCreate', {
      projectID: sourceID,
      title: POLICY,
      category: 'use-conduct',
      status: 'draft',
      kind: 'text',
      version: '0.1',
      body: 'Packaged',
      ownerID: '0',
    })

    const target = await api.system('projectCreate', {
      handle: `e2e_pkgdst_${STAMP}`,
      meta: { short: TARGET },
    })
    targetID = target.projectID

    // Published past one gate: a member raises it, the administrator signs.
    const groups = await api.system('userGroupList', { limit: 1 })
    const user = await api.system('userCreate', {
      email: SIGNER,
      name: 'Pat Package',
      userGroupID: groups.set[0].userGroupID,
    })
    userIDs.push(user.userID)
    await api.system('projectAddMember', {
      projectID: targetID,
      userID: user.userID,
      role: 'data-protection-officer',
    })
    await api.system('userSetPassword', { userID: user.userID, password: PASSWORD })
    await api.system('projectUpdateGates', { projectID: targetID, keys: ['comply'], quorum: 'one' })
    const context = await contextAs(browser, SIGNER, PASSWORD)
    try {
      const raised = await (
        await openApi(context)
      ).system('projectRaiseGateRequest', { projectID: targetID, gate: 'comply', note: 'Ready' })
      const gate = raised.gates.find((g: any) => g.key === 'comply').request
      await api.system('projectSignGateRequest', {
        projectID: targetID,
        requestID: gate.id,
        note: 'Reviewed',
      })
    } finally {
      await context.close()
    }
    await api.system('projectPublish', { projectID: targetID, confirm: true })
  })

  test.afterAll(async ({ api }) => {
    for (const id of [...installedIDs, sourceID])
      if (id) await api.system('projectDelete', { projectID: id }).catch(() => {})
    await removeProject(api, targetID, userIDs)
  })

  test('the version picker exports the open version as a package file', async ({ page }) => {
    const path = `/projects/${sourceID}/setup/summary`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'summary-details')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })

    await byTestId(page, 'version-picker').click()
    const row = byTestId(page, 'version-export')
    await expect(row).toHaveText('Export v1 as a package')
    const [download] = await Promise.all([
      page.waitForEvent('download', { timeout: 30000 }),
      row.click(),
    ])
    expect(download.suggestedFilename()).toBe(`e2e_pkgsrc_${STAMP}-v1.package.json`)

    file = readFileSync(await download.path())
    const pkg = JSON.parse(file.toString('utf8'))
    expect(pkg.format).toBe('human-project-package')
    expect(pkg.name).toBe(SOURCE)
    expect(pkg.resources.policies.map((p: any) => p.title)).toEqual([POLICY])
  })

  test('a file that is not a package is refused before anything is asked', async ({ page }) => {
    await choose(page, 'notes.json', Buffer.from(JSON.stringify({ hello: 'world' })))
    await expect(byTestId(page, 'package-install-dialog')).toContainText(
      'This file is not an @Human project package.',
    )
    await expect(byTestId(page, 'package-install-review')).toHaveCount(0)
    await expect(byTestId(page, 'package-install-submit')).toHaveCount(0)
  })

  test('a package installs as a draft project of its own', async ({ page, api }) => {
    const dialog = await choose(page, 'source.package.json', file)
    await expect(byTestId(page, 'package-install-review')).toBeVisible({ timeout: 30000 })
    await expect(dialog).toContainText(SOURCE)
    await expect(byTestId(page, 'package-install-count-policies')).toContainText('1')
    await expect(byTestId(page, 'package-install-target')).toContainText('A project of its own')

    await byTestId(page, 'package-install-name').fill(INSTALLED)
    await byTestId(page, 'package-install-submit').click()

    const id = await opened(page)
    installedIDs.push(id)
    expect(id).not.toBe(sourceID)
    await expect(byTestId(page, 'summary-name')).toHaveValue(INSTALLED)
    await expect(byTestId(page, 'topbar-version')).toHaveText('v1')

    const installed = await api.system('projectRead', { projectID: id })
    expect(installed.status).toBe('draft')
    expect(await policyTitles(api, id)).toEqual([POLICY])
  })

  test('a package installs as the next draft version of a live project', async ({ page, api }) => {
    await choose(page, 'source.package.json', file)
    await expect(byTestId(page, 'package-install-review')).toBeVisible({ timeout: 30000 })

    await byTestId(page, 'package-install-target').click()
    await page.getByRole('option', { name: `Next version of ${TARGET}`, exact: true }).click()
    // A next version keeps the project's name: there is none to give.
    await expect(byTestId(page, 'package-install-name')).toHaveCount(0)
    await byTestId(page, 'package-install-submit').click()

    const id = await opened(page)
    installedIDs.push(id)
    expect(id).not.toBe(targetID)
    await expect(byTestId(page, 'topbar-version')).toHaveText('v2')

    const draft = await api.system('projectRead', { projectID: id })
    expect(draft.status).toBe('draft')
    expect(draft.parentRevisionID).toBe(targetID)
    expect(await policyTitles(api, id)).toEqual([POLICY])

    // The live version is as it was, and the landing shows its draft.
    const live = await api.system('projectRead', { projectID: targetID })
    expect(live.status).toBe('active')
    expect(await policyTitles(api, targetID)).toEqual([])
    await page.goto('/projects')
    await expect(byTestId(page, `project-card-${targetID}`)).toContainText('v1 · v2 in draft', {
      timeout: 30000,
    })
  })
})
