import type { Page } from '@playwright/test'
import { readFileSync } from 'node:fs'
import { byTestId, expect, test } from '../../fixtures'
import { publishThroughOneGate, removeProject } from './_members'

// Project packages (components/packages/InstallPackageDialog, VersionPicker):
// a version exports as one bundle (.zip) from the version picker, and Projects
// installs that bundle as a draft project of its own, or the version's package
// document (.json) as the next draft version of a live project.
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
  // The exported bundle, as the browser saved it.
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
    const mimeType = name.endsWith('.zip') ? 'application/zip' : 'application/json'
    await dialog.locator('input[type="file"]').setInputFiles({ name, mimeType, buffer })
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

    await publishThroughOneGate(
      api,
      browser,
      targetID,
      { email: SIGNER, password: PASSWORD },
      userIDs,
    )
  })

  test.afterAll(async ({ api }) => {
    for (const id of [...installedIDs, sourceID])
      if (id) await api.system('projectDelete', { projectID: id }).catch(() => {})
    await removeProject(api, targetID, userIDs)
  })

  test('More options exports the open version as a package file', async ({ page }) => {
    const path = `/projects/${sourceID}/setup/summary`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'summary-details')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })

    // the version menu no longer exports; More options does
    await byTestId(page, 'version-picker').click()
    await expect(byTestId(page, 'version-v1')).toBeVisible()
    await expect(page.locator('[data-test-id="version-export"]')).toHaveCount(0)
    await page.keyboard.press('Escape')

    await byTestId(page, 'topbar-more').click()
    const row = byTestId(page, 'topbar-more-export')
    await expect(row).toHaveText('Export v1')
    const [download] = await Promise.all([
      page.waitForEvent('download', { timeout: 30000 }),
      row.click(),
    ])
    expect(download.suggestedFilename()).toBe(`e2e_pkgsrc_${STAMP}-v1.zip`)

    // A zip, holding the manifest and the project's package.
    file = readFileSync(await download.path())
    expect(file.subarray(0, 2).toString('latin1')).toBe('PK')
    expect(file.includes(Buffer.from('manifest.json'))).toBe(true)
    expect(file.includes(Buffer.from(`projects/e2e_pkgsrc_${STAMP}/package.json`))).toBe(true)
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
    const dialog = await choose(page, 'source.zip', file)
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
    // The same version as a package document, which the dialog also takes.
    const pkg = await api.system('projectExportPackage', { projectID: sourceID })
    expect(pkg.format).toBe('human-project-package')
    await choose(page, 'source.package.json', Buffer.from(JSON.stringify(pkg)))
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

    // The live version is as it was, and the landing's List view shows its draft.
    const live = await api.system('projectRead', { projectID: targetID })
    expect(live.status).toBe('active')
    expect(await policyTitles(api, targetID)).toEqual([])
    await page.goto('/projects')
    await expect(byTestId(page, `project-card-${targetID}`)).toBeVisible({ timeout: 30000 })
    await byTestId(page, 'landing-view-list').click()
    await expect(byTestId(page, `project-draft-${targetID}`)).toHaveText('v2 in draft')
  })
})
