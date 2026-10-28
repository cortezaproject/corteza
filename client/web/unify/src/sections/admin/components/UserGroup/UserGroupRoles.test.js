import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputRole: { name: 'CInputRole', template: '<div />' },
    CMarkdownLine: {
      name: 'CMarkdownLine',
      props: ['source'],
      template: '<span>{{ source }}</span>',
    },
  },
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import UserGroupRoles from './UserGroupRoles.vue'

// The list renders each item through its default slot, the way CFormItemList does.
const CFormItemList = {
  props: ['items'],
  template:
    '<div><div v-for="item in items" :key="item.roleID" class="row"><slot :item="item" /></div></div>',
}

describe('UserGroupRoles', () => {
  it('describes each role under its name, the way the picker does', async () => {
    const w = mount(UserGroupRoles, {
      props: { userGroupID: 'G1' },
      global: {
        provide: {
          $SystemAPI: {
            roleList: async () => ({
              set: [
                { roleID: 'R1', name: 'Auditor', meta: { description: 'Reads the books' } },
                { roleID: 'R2', name: 'Plain', meta: {} },
              ],
            }),
          },
          $toast: { toastErrorHandler: () => () => {} },
        },
        stubs: { CFormItemList },
        mocks: { $t: k => k },
      },
    })
    await flushPromises()

    const rows = w.findAll('.row').map(r => r.text())
    expect(rows[0]).toContain('Reads the books')
    expect(rows[1]).toBe('Plain')
  })
})
