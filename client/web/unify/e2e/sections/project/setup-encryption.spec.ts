import type { Page } from '@playwright/test'
import { appReady, byTestId, expect, signIn, SIGNED_OUT, test } from '../../fixtures'
import { addOwnerAndBuilder, removeProject } from './_members'

// Setup › Encryption (components/encryption/EncryptionReport): how a project's
// data is protected, read-only. A builder of the project, who is no
// administrator, reads what the server reports of its own configuration and
// what the organisation declared in Admin › Security; a row nobody declared
// reads as not known. The e2e administrator declares a value in Admin ›
// Settings and is linked there from the page.
//
// The project, its members and the declared value are made and removed here,
// through the API; the declaration is cleared to an empty value.
const STAMP = Date.now()
const OWNER = `e2e-enc-owner-${STAMP}@local.dev`
const BUILDER = `e2e-enc-builder-${STAMP}@local.dev`
const PASSWORD = `Members-${STAMP}!A1`
const BACKUPS = `Nightly, kept 35 days ${STAMP}`

test.describe.serial('Setup › Encryption', () => {
  let projectID = ''
  const userIDs: string[] = []

  // A first load can end on the home page; go again until the report shows.
  const open = async (page: Page) => {
    const path = `/projects/${projectID}/setup/encryption`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'enc-transit')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_enc_${STAMP}`,
      meta: { name: `e2e Encryption ${STAMP}` },
    })
    projectID = project.projectID
    await addOwnerAndBuilder(
      api,
      projectID,
      { owner: OWNER, builder: BUILDER, password: PASSWORD },
      userIDs,
    )
    await api.system('settingsUpdate', {
      values: [
        { name: 'encryption.backups', value: BACKUPS },
        { name: 'encryption.key-rotation', value: '' },
      ],
    })
  })

  test.afterAll(async ({ api }) => {
    await api.system('settingsUpdate', { values: [{ name: 'encryption.backups', value: '' }] })
    await removeProject(api, projectID, userIDs)
  })

  test.describe('as the builder', () => {
    test.use({ storageState: SIGNED_OUT })

    test('reads what the server reports and the organisation declared', async ({ page, api }) => {
      const report = await api.system('settingsEncryption')
      await signIn(page.context(), BUILDER, PASSWORD)
      await open(page)

      await expect(byTestId(page, 'section-placeholder')).toHaveCount(0)
      await expect(byTestId(page, 'enc-transit-chip')).toHaveText(
        report.https ? 'HTTPS' : 'No HTTPS declared',
      )
      await expect(byTestId(page, 'enc-rest-chip')).toHaveText(
        report.filesEncrypted ? 'Files encrypted' : 'Not encrypted by @Human',
      )
      await expect(byTestId(page, 'enc-row-records')).toContainText('Not encrypted by @Human')
      await expect(byTestId(page, 'enc-row-passwords')).toContainText('bcrypt')
      await expect(byTestId(page, 'enc-row-backups')).toContainText(BACKUPS)
      await expect(byTestId(page, 'enc-row-backups')).toContainText('Declared by your organisation')
      await expect(byTestId(page, 'enc-row-keyRotation')).toContainText('Not known to @Human')
      await expect(byTestId(page, 'enc-admin-link')).toHaveCount(0)
    })
  })

  test('the administrator declares it in Admin › Projects, in a new tab', async ({ page }) => {
    await open(page)
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'enc-admin-link').click(),
    ])
    await expect(tab).toHaveURL(/\/compose\/projects#transit$/)
    await expect(page).toHaveURL(/\/setup\/encryption/)
    await appReady(tab)
    await expect(byTestId(tab, 'projects-encryption-backups')).toHaveValue(BACKUPS)
  })
})
