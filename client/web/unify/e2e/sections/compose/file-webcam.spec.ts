import { appReady, browserArgs, byTestId, expect, shot, test } from '../../fixtures'

// A File field with webcam capture on takes a photo from the camera and saves
// it with the record. Chromium's fake camera stands in for a real one.
//
// The namespace and everything in it are made through the API and deleted
// again in `afterAll`.

test.use({
  launchOptions: {
    args: browserArgs('--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'),
  },
  permissions: ['camera'],
})

const STAMP = Date.now()

test.describe.serial('file field webcam capture', () => {
  let namespaceID = ''
  let slug = ''
  let moduleID = ''

  test.beforeAll(async ({ api }) => {
    slug = `e2e-webcam-${STAMP}`
    const ns = await api.compose('namespaceCreate', { name: slug, slug, enabled: true, meta: {} })
    namespaceID = ns.namespaceID

    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Site visit',
      handle: 'site_visit',
      meta: {},
      fields: [
        {
          name: 'photos',
          label: 'Photos',
          kind: 'File',
          isMulti: true,
          options: { enableWebcam: true },
        },
      ],
    })
    moduleID = mod.moduleID
  })

  test('captures two photos and saves them with the record', async ({ page, api }) => {
    await page.goto(`/compose/namespace/${slug}/admin/modules/${moduleID}/records/create`)
    await appReady(page)

    await byTestId(page, 'file-webcam').click()
    const capture = byTestId(page, 'webcam-capture')
    await expect(capture).toBeEnabled()
    await capture.click()
    await capture.click()
    await expect(byTestId(page, 'webcam-shots').locator('img')).toHaveCount(2)
    await shot(page, 'webcam-dialog')

    await byTestId(page, 'webcam-add').click()
    await expect(page.getByText(/^webcam-.*\.jpg$/)).toHaveCount(2)

    await page.getByRole('button', { name: 'Save' }).last().click()
    await page.waitForURL(/\/records\/\d+$/)
    const recordID = page.url().split('/').pop()!

    const record = await api.compose('recordRead', { namespaceID, moduleID, recordID })
    const ids = record.values.filter(v => v.name === 'photos').map(v => v.value)
    expect(ids).toHaveLength(2)

    for (const attachmentID of ids) {
      const att = await api.compose('attachmentRead', { kind: 'record', namespaceID, attachmentID })
      expect(att.name).toMatch(/^webcam-.*\.jpg$/)
      expect(att.meta?.original?.mimetype).toBe('image/jpeg')
    }
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best-effort: an e2e- leftover is noise, not a failure.
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })
})
