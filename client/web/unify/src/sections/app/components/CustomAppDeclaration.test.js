import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputModule: true,
    CInputNamespace: true,
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
  },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const { default: CustomAppDeclaration } = await import('./CustomAppDeclaration.vue')

const MODULES = [
  { moduleID: '11', handle: 'deal', name: 'Deal' },
  { moduleID: '12', handle: 'contact', name: '' },
]

const CInputSelect = { props: ['options'], template: '<div v-bind="$attrs" />' }
const passthrough = { template: '<div><slot /></div>' }

const mountDeclaration = () =>
  mount(CustomAppDeclaration, {
    props: {
      namespace: { namespaceID: '1', slug: 'crm' },
      modelValue: { modules: ['deal', 'contact'], writes: [] },
    },
    global: {
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {
          moduleList: async ({ handle }) => ({ set: MODULES.filter(m => m.handle === handle) }),
          moduleRead: async ({ moduleID }) => MODULES.find(m => m.moduleID === moduleID),
        },
        $SystemAPI: { chatbotList: async () => ({ set: [] }) },
      },
      stubs: {
        CInputSelect,
        CFormGroup: passthrough,
        Button: true,
        CInputGrid: true,
        InputText: true,
      },
    },
  })

describe('CustomAppDeclaration', () => {
  // The modules it may change or delete from read as the module picker reads
  // them: by name, by handle when there is none.
  it('labels the modules it may change and delete by name', async () => {
    const wrapper = mountDeclaration()
    await flushPromises()

    for (const id of ['custom-writes', 'custom-deletes']) {
      const options = wrapper.findComponent(`[data-test-id="${id}"]`).props('options')
      expect(options.map(o => o.label)).toEqual(['Deal', 'contact'])
    }
  })
})
