import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// The privacy notice editor lists what GDPR Arts. 13–14 ask a notice to say
// beside its text; the ticks are saved with the draft and shown read-only on
// the published version.

const STAMP = Date.now()

test.describe('privacy notice checklist', () => {
  let projectID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_pn_checklist_${STAMP}`,
      meta: { name: `e2e notice checklist ${STAMP}` },
    })
    projectID = project.projectID
    await api.system('projectSavePrivacyNoticeDraft', {
      projectID,
      title: 'How we use your data',
      body: 'We keep your email address for a year.',
    })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('ticks are saved with the draft and kept by the published version', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/context/privacyNotice?notice=edit`)
    await appReady(page)

    await expect(byTestId(page, 'pn-not-consent')).toContainText('not that they consent')
    const count = byTestId(page, 'pn-checklist-count')
    await expect(count).toHaveText('0 of 12 covered')
    for (const key of ['controller', 'purposes', 'retention']) {
      await byTestId(page, `pn-checklist-${key}`).click()
    }
    await expect(count).toHaveText('3 of 12 covered')
    await byTestId(page, 'pn-editor-save').click()
    await expect(byTestId(page, 'pn-publish')).toBeVisible()

    await page.reload()
    await appReady(page)
    await expect(count).toHaveText('3 of 12 covered')
    await expect(byTestId(page, 'pn-checklist-purposes').locator('input')).toBeChecked()
    await expect(byTestId(page, 'pn-checklist-rights').locator('input')).not.toBeChecked()

    const published = await api.system('projectPublishPrivacyNotice', { projectID })
    await page.goto(
      `/projects/${projectID}/context/privacyNotice?notice=${published.projectPrivacyNoticeVersionID}`,
    )
    await appReady(page)
    await expect(byTestId(page, 'pn-read-body')).toContainText('for a year')
    await expect(byTestId(page, 'pn-checklist-retention')).toHaveAttribute('data-state', 'on')
    await expect(byTestId(page, 'pn-checklist-rights')).toHaveAttribute('data-state', 'off')
    await expect(count).toHaveText('3 of 12 covered')
    expect(crashes).toEqual([])
  })
})
