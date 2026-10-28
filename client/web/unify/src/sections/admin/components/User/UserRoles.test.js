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

vi.mock('@planetcrust/human-js', () => ({
  system: {
    Role: class {
      constructor(r) {
        Object.assign(this, r)
      }
    },
  },
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import UserRoles from './UserRoles.vue'

const ROLES = {
  R1: {
    roleID: 'R1',
    name: 'Auditor',
    handle: 'auditor',
    meta: { description: 'Reads the books' },
  },
  R2: { roleID: 'R2', name: 'Plain', handle: 'plain', meta: {} },
}

// The list renders each item through its default slot, the way CFormItemList does.
const CFormItemList = {
  props: ['items'],
  template:
    '<div><div v-for="item in items" :key="item.roleID" class="row"><slot :item="item" /></div></div>',
}

describe('UserRoles', () => {
  it('names each role and describes it the way the picker does, never by its handle', async () => {
    const w = mount(UserRoles, {
      props: { user: {}, initialMembershipIDs: new Set(), membershipIDs: new Set(['R1', 'R2']) },
      global: {
        provide: {
          $SystemAPI: { roleRead: async ({ roleID }) => ROLES[roleID] },
          $toast: { toastErrorHandler: () => () => {} },
        },
        stubs: { CFormItemList },
        mocks: { $t: k => k },
      },
    })
    await flushPromises()

    const rows = w.findAll('.row').map(r => r.text())
    expect(rows[0]).toContain('Auditor')
    expect(rows[0]).toContain('Reads the books')
    expect(rows[1]).toBe('Plain')
    expect(w.text()).not.toContain('auditor')
  })
})
