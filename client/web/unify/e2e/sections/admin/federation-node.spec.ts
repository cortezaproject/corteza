import type { Page } from '@playwright/test'
import { expect, needs, test } from '../../fixtures'

// Contract under test: sections/admin/views/federation/Node — a deleted node is
// listed under the Deleted status and restored from its row or its editor, and
// the pairing link dialog previews the invitation email the server renders from
// its template and has it sent to the node's contact.
//
// Federation's API exists only where FEDERATION_ENABLED is on; elsewhere the
// spec skips. Nodes are soft-deleted, so the node is left deleted afterwards.

const STAMP = Date.now()
const NAME = `e2e-node-${STAMP}`
const CONTACT = `ops-${STAMP}@partner.e2e.test`

// The app's federation client on a booted page.
const federation = (page: Page, fn: string, args: Record<string, unknown> = {}) =>
  page.evaluate(
    ({ fn, args }) => {
      const api = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
        .$FederationAPI
      return api[fn](args)
    },
    { fn, args },
  )

let nodeID = ''

test.describe('federation nodes', () => {
  test.beforeAll(async ({ api }) => {
    try {
      const node = await federation(api.page, 'nodeCreate', {
        name: NAME,
        baseURL: 'https://partner.e2e.test/api/federation',
        contact: CONTACT,
      })
      nodeID = node.nodeID
    } catch {
      // No federation API on this stack.
    }
  })

  test.afterAll(async ({ api }) => {
    if (!nodeID) return
    await federation(api.page, 'nodeDelete', { nodeID }).catch(() => {})
  })

  test('a deleted node is listed under Deleted and restored from its row', async ({
    page,
    api,
  }) => {
    needs(nodeID ? '' : 'federation is disabled on this stack')
    await federation(api.page, 'nodeDelete', { nodeID })

    await page.goto('/admin/federation/nodes')
    const row = page.locator('tbody tr').filter({ hasText: NAME })
    await expect(page.locator('[data-test-id="node-list-filter"]')).toBeVisible({ timeout: 30000 })
    await expect(row).toHaveCount(0)

    await page.locator('[data-test-id="node-list-filter"]').click()
    await page.locator('#resource-status-filter').click()
    await page.getByRole('option', { name: 'Deleted', exact: true }).click()
    await page.keyboard.press('Escape')

    await expect(row).toHaveCount(1)
    await row.hover()
    await row.locator('td').last().locator('button').last().click()
    await page.getByRole('menuitem', { name: 'Restore' }).click()

    await expect(page.getByText('Node restored')).toBeVisible()
    await expect(row).toHaveCount(0)
    const node = await federation(api.page, 'nodeRead', { nodeID })
    expect(node.deletedAt).toBeFalsy()
  })

  test('a deleted node is restored from its editor', async ({ page, api }) => {
    needs(nodeID ? '' : 'federation is disabled on this stack')
    await federation(api.page, 'nodeDelete', { nodeID })

    await page.goto(`/admin/federation/nodes/${nodeID}`)
    const restore = page.locator('[data-test-id="node-restore"]')
    await expect(restore).toBeVisible({ timeout: 30000 })
    await expect(page.locator('[data-test-id="node-pairing-generate"]')).toHaveCount(0)

    await restore.click()

    await expect(page.getByText('Node restored')).toBeVisible()
    await expect(restore).toHaveCount(0)
    await expect(page.locator('[data-test-id="node-pairing-generate"]')).toBeVisible()
  })

  test("the pairing link is emailed to the node's contact", async ({ page }) => {
    needs(nodeID ? '' : 'federation is disabled on this stack')

    // The preview is the server's own render; the send is answered here,
    // since whether this stack has mail set up is not what the screen decides.
    let sent: any = null
    await page.route('**/federation/nodes/*/invitation', async route => {
      if (route.request().method() !== 'POST') return route.fallback()
      sent = route.request().postDataJSON()
      await route.fulfill({ json: { success: { message: 'OK' } } })
    })

    await page.goto(`/admin/federation/nodes/${nodeID}`)
    await page.locator('[data-test-id="node-pairing-generate"]').click({ timeout: 30000 })

    const dialog = page.getByRole('dialog', { name: 'Pairing link' })
    await expect(dialog).toBeVisible()
    const link = await dialog.locator('[data-test-id="node-pairing-link"]').inputValue()
    expect(link).toContain(`${nodeID}:`)
    await expect(dialog.locator('[data-test-id="node-invite-to"]')).toHaveValue(CONTACT)

    await expect(dialog.locator('[data-test-id="node-invite-preview"]')).toContainText(
      'Invitation to pair with',
    )
    const email = dialog.frameLocator('[data-test-id="node-invite-frame"]')
    await expect(email.locator('h1')).toContainText('Pair your server with')
    await expect(email.locator('body')).toContainText(link)

    await dialog.locator('[data-test-id="node-invite-send"]').click()

    await expect(page.getByText(`Invitation sent to ${CONTACT}`)).toBeVisible()
    await expect(dialog).toBeHidden()
    expect(sent).toEqual({ email: CONTACT })
  })
})
