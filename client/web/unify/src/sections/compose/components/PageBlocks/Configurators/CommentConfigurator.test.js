import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref, nextTick } from 'vue'
import { compose } from '@planetcrust/human-js'

// Every field the comment block maps names a field of its module, and the
// record links (reply, reference) point at one record each.

const FIRST = {
  moduleID: '100001',
  fields: [
    { name: 'Content', kind: 'String' },
    { name: 'parent', kind: 'Record' },
    { name: 'reactions', kind: 'String' },
  ],
  systemFields: () => [],
}
const SECOND = {
  moduleID: '100002',
  fields: [{ name: 'body', kind: 'String' }],
  systemFields: () => [],
}

vi.mock('@planetcrust/human-vue', () => ({
  components: { CInputSelect: { name: 'CInputSelect', template: '<div />' } },
  useModuleStore: () => ({ set: [FIRST, SECOND], getByID: () => undefined }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {}, queryFields: [] }),
}))

import CommentConfigurator from './CommentConfigurator.vue'

const FieldPicker = {
  name: 'CInputModuleField',
  props: {
    modelValue: {},
    module: {},
    kinds: {},
    excludeMulti: { type: Boolean, default: false },
    placeholder: {},
  },
  template: '<div />',
}

const passthrough = { template: '<div><slot /></div>' }

function mountConfigurator(options) {
  const blockDraft = ref(compose.PageBlockMaker({ kind: 'Comment', options }))
  const w = mount(CommentConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P1' } },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CInputModuleField: FieldPicker,
        CInputModule: true,
        CFormGroup: passthrough,
        CFormSection: passthrough,
        CInputExpression: true,
        CExpressionHint: true,
        CInputToggleCard: true,
        CInputSelect: true,
      },
    },
  })
  return { w, blockDraft }
}

const pickerFor = (w, value) =>
  w.findAllComponents(FieldPicker).find(p => p.props('modelValue') === value)

describe('comment configurator', () => {
  it('offers only single-value Record fields as the reply and reference', () => {
    const { w } = mountConfigurator({
      moduleID: '100001',
      contentField: 'Content',
      replyField: 'parent',
      referenceField: 'ref',
    })

    expect(pickerFor(w, 'parent').props('excludeMulti')).toBe(true)
    expect(pickerFor(w, 'ref').props('excludeMulti')).toBe(true)
  })

  it('clears the reply and reactions fields when the module changes', async () => {
    const { blockDraft } = mountConfigurator({
      moduleID: '100001',
      contentField: 'Content',
      replyField: 'parent',
      reactionsField: 'reactions',
    })

    blockDraft.value.options.moduleID = '100002'
    await nextTick()

    expect(blockDraft.value.options.replyField).toBe('')
    expect(blockDraft.value.options.reactionsField).toBe('')
  })
})
