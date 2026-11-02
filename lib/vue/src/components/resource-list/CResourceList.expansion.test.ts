import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import CResourceList from './CResourceList.vue'

window.matchMedia =
  window.matchMedia ||
  ((() => ({ matches: false, addEventListener() {}, removeEventListener() {} })) as never)

describe('CResourceList expanded row', () => {
  it("keeps the table's own row colours under the pointer", async () => {
    const w = mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items: [{ id: '1', name: 'one' }],
        filter: {},
        sorting: {},
        pagination: { total: 1, limit: 10, page: 1 },
        expandable: true,
      },
      slots: { expansion: '<div data-test-id="panel">details</div>' },
    })

    await w.find('[data-pc-section="rowtogglebutton"]').trigger('click')
    await nextTick()

    const row = w.find('[data-test-id="panel"]').element.closest('tr') as HTMLElement
    expect(row.className).toContain('!bg-[var(--p-datatable-row-background)]')
    expect(row.className).toContain('!text-[var(--p-datatable-row-color)]')
  })
})
