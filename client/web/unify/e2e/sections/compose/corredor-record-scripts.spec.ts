import type { Locator, Page } from '@playwright/test'
import { BASE_URL, expect, STORAGE_STATE, test, watchForCrashes } from '../../fixtures'

// Contract under test:
// - components/PageBlocks/PageBlocks.intent.md: a page button naming a `script`
//   goes through `$ScriptBus.Dispatch`, which runs a client script in the browser
//   and forwards a server script to the API; the record a server script returns
//   is applied to the one on the page, NOT saved.
// - views/Pages/RecordView.intent.md: the `ui:compose:record-page`
//   `beforeFormSubmit` event runs on the very record that is then saved, so a
//   script may correct it.
//
// The scripts are the fixture extension's `agent-sandbox` set against the seeded
// `agent-contact` module.
//
// What each group would have caught:
// - greet: the compose script context is what gives a client script its toast and
//   its router; handed the plain webapp context instead, `ComposeUI` was
//   undefined and the button failed silently. Ending on the record VIEWER also
//   proves `gotoRecordViewer` still reaches the router.
// - activate: the trigger endpoint answers a record payload the caller has to
//   apply — a dispatch that dropped the response left the page showing the old
//   status, and one that saved it would persist a change the author never asked
//   for. The reload asserts both halves.
// - email: `beforeFormSubmit` must run on the record that is then saved, not on a
//   clone taken before it; against a clone the script's correction was thrown
//   away and the typed value was stored as typed. Note the browser's own email
//   input strips the padding, so what the script is proved by here is the
//   lower-casing: the server trims but never lower-cases.
//
// Nothing is restored for the activate case, because the contract is that nothing
// was stored — the reload that proves it is the restore. The email case does
// store, and `afterAll` puts the address back.
//
// The contact is found through the API; the greet and activate cases run on
// one page, the second where the first leaves it.
//
// A button naming a script that is NOT loaded renders danger-outlined with its
// tooltip; that case is not asserted here. The fixture record page carries
// exactly the two buttons below, and the Automation configurator only offers
// scripts the registry already has, so the case cannot be built through the UI
// without editing the fixture page. AutomationButtons.test.js covers it.

const SLUG = 'agent-sandbox'
const GREET = 'Greet contact (client)'
const ACTIVATE = 'Activate contact (server)'
const PROBE_EMAIL = '  Probe@Example.COM  '
const STORED_EMAIL = 'probe@example.com'

/** One field row of the record form, addressed by the field's own label. Label
 *  and control are not associated, so the row — `field-item`, the field
 *  renderer's own class — is the scope, and `field-value` holds what the field
 *  shows or offers. */
function fieldRow(page: Page, field: string): Locator {
  return page.locator('.field-item').filter({ has: page.getByText(field, { exact: true }) })
}

/** The editable control of a record form field. */
function recordInput(page: Page, field: string): Locator {
  return fieldRow(page, field).getByRole('textbox')
}

/** What a field shows on the record viewer. */
function recordField(page: Page, field: string): Locator {
  return fieldRow(page, field).locator('.field-value')
}

test.describe.serial('corredor scripts on a compose record page', () => {
  let unavailable = ''
  let recordPath = ''
  let contactName = ''
  let originalEmail = ''
  let contact = { namespaceID: '', moduleID: '', recordID: '' }
  // The page the greet case leaves on the record viewer, where the activate
  // case starts.
  let viewer: Page
  let errors: string[] = []

  test.beforeAll(async ({ api, browser }) => {
    const { set: namespaces } = await api.compose('namespaceList', { slug: SLUG })
    const namespaceID = namespaces[0]?.namespaceID
    const { set: modules } = namespaceID
      ? await api.compose('moduleList', { namespaceID, handle: 'agent-contact' })
      : { set: [] }
    const moduleID = modules[0]?.moduleID
    if (!moduleID) {
      unavailable =
        'the agent-sandbox namespace and its contacts are not on this stack — seed it with dev/agent/seed.sh agent-sandbox'
      return
    }

    // The server script activates a lead, so the spec needs one.
    const { set: leads } = await api.compose('recordList', {
      namespaceID,
      moduleID,
      query: "status = 'lead'",
      limit: 1,
    })
    const { set: pages } = await api.compose('pageList', { namespaceID, moduleID })
    if (!leads.length || !pages.length) {
      unavailable =
        'no agent-contact record has status lead on this stack — reseed agent-sandbox so the activate script has something to change'
      return
    }

    const lead = leads[0]
    const value = (name: string) => lead.values.find((v: any) => v.name === name)?.value || ''
    contact = { namespaceID, moduleID, recordID: lead.recordID }
    recordPath = `/compose/namespace/${SLUG}/pages/${pages[0].pageID}/records/${lead.recordID}`
    contactName = value('name')
    originalEmail = value('email')
    if (!contactName || !originalEmail) {
      unavailable = 'the contact this spec picked has no name or email to assert on'
    }

    const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
    viewer = await context.newPage()
    errors = watchForCrashes(viewer)
  })

  test.afterAll(async ({ api }) => {
    await viewer?.context().close()
    if (!recordPath || !originalEmail) return

    const record = await api.compose('recordRead', contact)
    const values = record.values as { name: string; value: string }[]
    if (values.find(v => v.name === 'email')?.value === originalEmail) return
    await api.compose('recordUpdate', {
      ...contact,
      updatedAt: record.updatedAt,
      values: [...values.filter(v => v.name !== 'email'), { name: 'email', value: originalEmail }],
    })
  })

  test('the client script greets the contact and leaves the record viewer open', async () => {
    test.skip(!!unavailable, unavailable)
    const page = viewer
    const seen = errors.length

    // From the editor, so the script's `gotoRecordViewer` has somewhere to go.
    await page.goto(`${recordPath}?edit=1`)
    // The buttons appear once the client bundle is registered, after boot.
    const greet = page.getByRole('button', { name: GREET })
    const wired = await greet
      .waitFor({ state: 'visible', timeout: 30000 })
      .then(() => true)
      .catch(() => false)
    if (!wired) {
      unavailable =
        "the contact page's Automation block has no fixture script buttons — Corredor is off, or dev/fixtures/agent-sandbox predates the block"
    }
    test.skip(!wired, unavailable)
    await greet.click()

    const toast = page.getByRole('alert')
    await expect(toast).toContainText(contactName)
    await expect(toast).toContainText('(client script)')

    // Same record, now on its viewer.
    await page.waitForURL(url => !url.searchParams.has('edit'), { timeout: 30000 })
    expect(new URL(page.url()).pathname).toBe(recordPath)
    expect(errors.slice(seen)).toEqual([])
  })

  test('the server script activates the lead on the page without storing it', async () => {
    test.skip(!!unavailable, unavailable)
    const page = viewer
    const seen = errors.length

    const url = new URL(page.url(), BASE_URL)
    if (url.pathname !== recordPath || url.searchParams.has('edit')) await page.goto(recordPath)
    const status = recordField(page, 'status')
    await expect(status).toContainText('Lead', { timeout: 30000 })

    await page.getByRole('button', { name: ACTIVATE }).click()

    // The endpoint answers the record the script returned; the page adopts it.
    await expect(status).toContainText('Active')
    await expect(status).not.toContainText('Lead')
    expect(errors.slice(seen)).toEqual([])

    // And only the page: a manual trigger never writes the record.
    await page.reload()
    await expect(recordField(page, 'status')).toContainText('Lead', { timeout: 30000 })
  })

  test('the client script normalises the email the form submits', async ({ page }) => {
    test.skip(!!unavailable, unavailable)
    const crashes = watchForCrashes(page)

    await page.goto(`${recordPath}?edit=1`)
    const email = recordInput(page, 'email')
    await expect(email).toBeVisible({ timeout: 30000 })

    await email.fill(PROBE_EMAIL)
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await page.waitForURL(url => !url.searchParams.has('edit'), { timeout: 30000 })

    await expect(recordField(page, 'email')).toContainText(STORED_EMAIL)
    expect(crashes).toEqual([])

    // Stored, not merely displayed: the script corrected the record that was sent.
    await page.reload()
    await expect(recordField(page, 'email')).toContainText(STORED_EMAIL, { timeout: 30000 })
  })
})
