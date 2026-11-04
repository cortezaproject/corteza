import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { invalidateLabelCatalogue } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import DataTable from 'primevue/datatable'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LabelRegister from './LabelRegister.vue'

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
const mountRegister = editable =>
  mountWithContext(
    LabelRegister,
    { systemAPI: api },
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
  })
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
    expect(w.find('[data-test-id="lbl-delete-onboarding"]').exists()).toBe(true)
    expect(w.find('[data-test-id="lbl-delete-gdpr"]').exists()).toBe(false)
  })

  it('offers no changes outside a draft', async () => {
    const w = mountRegister(false)
    await flushPromises()
    expect(w.find('[data-test-id="lbl-new"]').exists()).toBe(false)
    expect(w.find('[data-test-id^="lbl-delete-"]').exists()).toBe(false)
  })
})
