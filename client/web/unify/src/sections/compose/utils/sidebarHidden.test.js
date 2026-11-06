import { describe, expect, it } from 'vitest'
import { namespaceHidesSidebar } from './sidebarHidden'

const namespaces = {
  quiet: { meta: { hideSidebar: true } },
  busy: { meta: { hideSidebar: false } },
}
const namespaceOf = slug => namespaces[slug]

describe('namespaceHidesSidebar', () => {
  it("hides it on a namespace's pages and record pages when the namespace says so", () => {
    for (const name of ['pages', 'page', 'page.record']) {
      expect(namespaceHidesSidebar({ name, params: { slug: 'quiet' } }, namespaceOf)).toBe(true)
      expect(namespaceHidesSidebar({ name, params: { slug: 'busy' } }, namespaceOf)).toBe(false)
    }
  })

  it('keeps it on the admin screens, and where the namespace is not known', () => {
    expect(
      namespaceHidesSidebar({ name: 'admin.modules', params: { slug: 'quiet' } }, namespaceOf),
    ).toBe(false)
    expect(namespaceHidesSidebar({ name: 'page', params: { slug: 'gone' } }, namespaceOf)).toBe(
      false,
    )
    expect(namespaceHidesSidebar({ name: 'page', params: {} }, namespaceOf)).toBe(false)
  })
})
