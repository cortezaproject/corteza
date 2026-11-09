import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import { useClientPages } from './useClientPages'

const items = (n: number) => Array.from({ length: n }, (_, i) => i + 1)

describe('useClientPages', () => {
  it('shows the first 20 and counts them all', () => {
    const pages = useClientPages(ref(items(64)))
    expect(pages.rows.value).toEqual(items(20))
    expect(pages.pagination.value).toEqual({
      page: 1,
      limit: 20,
      total: 64,
      prevPage: '',
      nextPage: '2',
    })
    expect(pages.visible.value).toBe(true)
  })

  it('pages forward to a short last page and back to the first', () => {
    const pages = useClientPages(ref(items(64)))
    pages.onPageChange({ page: 2 })
    expect(pages.rows.value[0]).toBe(21)
    pages.onPageChange({ page: 4 })
    expect(pages.rows.value).toEqual([61, 62, 63, 64])
    expect(pages.pagination.value.nextPage).toBe('')
    expect(pages.pagination.value.prevPage).toBe('3')
    pages.onPageChange({ page: 1 })
    expect(pages.rows.value[0]).toBe(1)
  })

  it('is hidden at 20 items or fewer, and shows them all', () => {
    const pages = useClientPages(ref(items(20)))
    expect(pages.visible.value).toBe(false)
    expect(pages.rows.value).toHaveLength(20)
  })

  it('stays visible on a larger page so the size can come back down', () => {
    const pages = useClientPages(ref(items(30)))
    pages.onPageChange({ page: 1, limit: 50 })
    expect(pages.rows.value).toHaveLength(30)
    expect(pages.visible.value).toBe(true)
  })

  it('goes back to page 1 on a new page size', () => {
    const pages = useClientPages(ref(items(120)))
    pages.onPageChange({ page: 3 })
    pages.onPageChange({ page: 1, limit: 50 })
    expect(pages.page.value).toBe(1)
    expect(pages.rows.value).toHaveLength(50)
  })

  it('goes back to page 1 when a search or filter changes', async () => {
    const query = ref('')
    const pages = useClientPages(ref(items(64)), { resetOn: () => query.value })
    pages.onPageChange({ page: 3 })
    query.value = 'x'
    await nextTick()
    expect(pages.page.value).toBe(1)
  })

  it('keeps the page when the list changes without a new search', async () => {
    const list = ref(items(64))
    const pages = useClientPages(list, { resetOn: () => '' })
    pages.onPageChange({ page: 2 })
    list.value = items(63)
    await nextTick()
    expect(pages.page.value).toBe(2)
  })

  it('shows the new last page when the list shrinks under it', async () => {
    const list = ref(items(41))
    const pages = useClientPages(list)
    pages.onPageChange({ page: 3 })
    expect(pages.rows.value).toEqual([41])
    list.value = items(40)
    expect(pages.page.value).toBe(2)
    expect(pages.rows.value[0]).toBe(21)
    await nextTick()
    list.value = items(41)
    expect(pages.page.value).toBe(2)
  })

  it('reads a getter', () => {
    const list = ref(items(25))
    const pages = useClientPages(() => list.value.filter(n => n % 2))
    expect(pages.total.value).toBe(13)
    expect(pages.visible.value).toBe(false)
  })
})
