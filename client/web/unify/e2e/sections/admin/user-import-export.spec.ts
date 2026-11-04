import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/User/List.intent.md — the
// user list exports users (alone, with role memberships, or with the roles too)
// as users.zip, and imports such a file, creating the users it does not have.
//
// The imported user is deleted again in `afterAll`.

const STAMP = Date.now()
const EMAIL = `e2e-import-${STAMP}@local.dev`
const NAME = `e2e-import-${STAMP}`

// A zip holding the given files uncompressed (stored), enough for the server's
// importer; e2e has no zip library.
function zip(files: Record<string, string>): Buffer {
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
    return c >>> 0
  })
  const crc32 = (b: Buffer) => {
    let c = 0xffffffff
    for (const byte of b) c = crcTable[(c ^ byte) & 0xff] ^ (c >>> 8)
    return (c ^ 0xffffffff) >>> 0
  }

  const locals: Buffer[] = []
  const centrals: Buffer[] = []
  let offset = 0
  for (const [name, text] of Object.entries(files)) {
    const nameBuf = Buffer.from(name)
    const data = Buffer.from(text)
    const crc = crc32(data)

    const local = Buffer.alloc(30)
    local.writeUInt32LE(0x04034b50, 0)
    local.writeUInt16LE(20, 4)
    local.writeUInt32LE(crc, 14)
    local.writeUInt32LE(data.length, 18)
    local.writeUInt32LE(data.length, 22)
    local.writeUInt16LE(nameBuf.length, 26)
    locals.push(local, nameBuf, data)

    const central = Buffer.alloc(46)
    central.writeUInt32LE(0x02014b50, 0)
    central.writeUInt16LE(20, 4)
    central.writeUInt16LE(20, 6)
    central.writeUInt32LE(crc, 16)
    central.writeUInt32LE(data.length, 20)
    central.writeUInt32LE(data.length, 24)
    central.writeUInt16LE(nameBuf.length, 28)
    central.writeUInt32LE(offset, 42)
    centrals.push(central, nameBuf)

    offset += local.length + nameBuf.length + data.length
  }

  const dir = Buffer.concat(centrals)
  const end = Buffer.alloc(22)
  end.writeUInt32LE(0x06054b50, 0)
  end.writeUInt16LE(Object.keys(files).length, 8)
  end.writeUInt16LE(Object.keys(files).length, 10)
  end.writeUInt32LE(dir.length, 12)
  end.writeUInt32LE(offset, 16)

  return Buffer.concat([...locals, dir, end])
}

// The URLs the list hands to window.open, in order.
async function captureOpens(page: Page) {
  await page.evaluate(() => {
    ;(window as any).__opened = []
    window.open = (url?: string | URL) => {
      ;(window as any).__opened.push(String(url))
      return null
    }
  })
  return () => page.evaluate(() => (window as any).__opened as string[])
}

async function openList(page: Page) {
  await page.goto('/admin/system/users')
  await expect(page.locator('[data-test-id="user-export"]')).toBeVisible({ timeout: 30000 })
}

test.describe('importing and exporting users', () => {
  test.afterAll(async ({ api }) => {
    try {
      const { set } = await api.system('userList', { email: EMAIL })
      for (const u of set || []) await api.system('userDelete', { userID: u.userID })
    } catch {
      // Teardown is best-effort: an e2e- user left behind is noise, not a failure.
    }
  })

  test('each export downloads users.zip with what it names', async ({ page }) => {
    await openList(page)
    const opened = await captureOpens(page)

    for (const index of [0, 1, 2]) {
      await page.locator('[data-test-id="user-export"]').click()
      await page.getByRole('menuitem').nth(index).click()
    }

    const urls = await opened()
    expect(urls).toHaveLength(3)

    const files = []
    for (const url of urls) {
      expect(new URL(url).pathname).toMatch(/\/users\/export\/users\.zip$/)
      const res = await page.request.get(url)
      expect(res.status()).toBe(200)
      // A zip's directory lists its file names uncompressed.
      files.push((await res.body()).toString('latin1'))
    }

    expect(files.map(f => f.includes('corteza::system:user.yaml'))).toEqual([true, true, true])
    expect(files.map(f => f.includes('corteza::system:role.yaml'))).toEqual([false, false, true])
  })

  test('importing a zip creates the user it lists', async ({ page }) => {
    await openList(page)
    await page.locator('[data-test-id="user-import"]').click()

    const dialog = page.getByRole('dialog', { name: 'Import users' })
    await expect(dialog).toBeVisible()
    await expect(dialog).toContainText('left as they are')

    await dialog.locator('input[type="file"]').setInputFiles({
      name: 'users.zip',
      mimeType: 'application/zip',
      buffer: zip({
        'corteza::system:user.yaml': `users:\n    - email: ${EMAIL}\n      name: ${NAME}\n      handle: e2e_import_${STAMP}\n`,
      }),
    })

    await expect(page.getByText('Users imported successfully')).toBeVisible()
    await expect(dialog).toBeHidden()
    await expect(page.getByText(NAME, { exact: true })).toBeVisible()
  })
})
