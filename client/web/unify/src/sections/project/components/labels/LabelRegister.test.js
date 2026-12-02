import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { invalidateLabelCatalogue, PermissionsKey } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import DataTable from 'primevue/datatable'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LabelRegister from './LabelRegister.vue'
import { auth, rolesWith } from '../connections/fixtures'

const Button = {
  props: ['label', 'disabled'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const catalogue = [
  {
    labelDefinitionID: '1',
    key: 'gdpr',
    name: 'GDPR',
    color: 'violet',
    icon: 'pi pi-shield',
    projectID: '0',
  },
  {
    labelDefinitionID: '2',
    key: 'onboarding',
    name: 'Onboarding',
    color: 'teal',
    icon: 'pi pi-users',
    projectID: '11',
  },
]

let api

// The ⋮ of the row with this key, as the keys of the entries it offers.
const menuOf = (w, key) => {
  const m = w
    .findAllComponents({ name: 'CItemMenu' })
    .find(c => c.props('testId') === `lbl-menu-${key}`)
  return m ? m.props('items') : null
}
const keysOf = items => (items || []).map(i => i.key)
const mountRegister = (editable, open = vi.fn()) =>
  mountWithContext(
    LabelRegister,
    { systemAPI: api, auth, additionalProvides: { [PermissionsKey]: { open } } },
    {
      props: { project: { projectID: '11' }, editable },
      global: {
        plugins: [[PrimeVue, { unstyled: true }], ConfirmationService],
        components: { Button, Column, DataTable },
        directives: { tooltip: {} },
        stubs: { CDialog: true },
      },
    },
  )

beforeEach(() => {
  invalidateLabelCatalogue()
  api = createMockSystemAPI({
    labelDefinitionList: vi.fn(async () => ({ set: catalogue })),
    labelDefinitionDelete: vi.fn(async () => ({})),
    projectListRoles: vi.fn(async () => ({ set: rolesWith({ setup: ['read', 'edit'] }) })),
    userList: vi.fn(async () => ({ set: [] })),
  })
  createTestPinia({ $SystemAPI: api, $Auth: auth })
})

describe('LabelRegister', () => {
  it("lists the project's own labels before the global ones, with their scope", async () => {
    const w = mountRegister(true)
    await flushPromises()
    expect(api.labelDefinitionList).toHaveBeenCalledWith(
      expect.objectContaining({ projectID: '11', includeGlobal: true }),
    )
    const rows = w.findAll('[data-test-id^="lbl-row-"]').map(r => r.attributes('data-test-id'))
    expect(rows).toEqual(['lbl-row-onboarding', 'lbl-row-gdpr'])
  })

  it('lets a draft delete only its own labels', async () => {
    const w = mountRegister(true)
    await flushPromises()
    expect(w.find('[data-test-id="lbl-toolbar-actions"] [data-test-id="lbl-new"]').exists()).toBe(
      true,
    )
    expect(keysOf(menuOf(w, 'onboarding'))).toEqual(['delete'])
    expect(menuOf(w, 'gdpr')).toBe(null)
  })

  it('offers no changes on a draft to a member who may not edit Setup', async () => {
    api.projectListRoles = vi.fn(async () => ({ set: rolesWith({ setup: ['read'] }) }))
    const w = mountRegister(true)
    await flushPromises()
    expect(w.find('[data-test-id="lbl-new"]').exists()).toBe(false)
    expect(keysOf(menuOf(w, 'onboarding'))).not.toContain('delete')
  })

  it('offers no changes outside a draft', async () => {
    const w = mountRegister(false)
    await flushPromises()
    expect(w.find('[data-test-id="lbl-new"]').exists()).toBe(false)
    expect(keysOf(menuOf(w, 'onboarding'))).not.toContain('delete')
  })

  it("sets an own label's permissions for whoever may grant", async () => {
    catalogue[1].canGrant = true
    const open = vi.fn()
    const w = mountRegister(false, open)
    await flushPromises()
    const items = menuOf(w, 'onboarding')
    expect(keysOf(items)).toEqual(['permissions'])
    items[0].command()
    expect(open).toHaveBeenCalledWith(
      expect.objectContaining({
        resource: 'corteza::system:label-definition/2',
        title: 'Onboarding',
      }),
    )
    delete catalogue[1].canGrant
  })

  it('offers no Permissions to someone who may not grant', async () => {
    const w = mountRegister(true)
    await flushPromises()
    expect(keysOf(menuOf(w, 'onboarding'))).toEqual(['delete'])
  })
})
