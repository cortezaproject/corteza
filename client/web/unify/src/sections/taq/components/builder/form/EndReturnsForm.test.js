import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import EndReturnsForm from './EndReturnsForm.vue'

// The app registers these globally; here they are their plain elements.
const stubs = {
  InputText: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  },
  Button: { template: '<button v-bind="$attrs"><slot /></button>' },
  CFormGroup: { template: '<div><slot /></div>' },
}

const mountWith = args =>
  mount(EndReturnsForm, {
    props: { arguments: args },
    global: { mocks: { $t: k => k }, stubs },
  })

const lastEmit = w => w.emitted('update:arguments').at(-1)[0]

describe('EndReturnsForm', () => {
  it('adds a returned value under a free name', async () => {
    const w = mountWith([])
    await w.find('[data-test-id="taq-end-returns-add"]').trigger('click')
    expect(lastEmit(w)).toEqual([
      { argumentName: 'returns', target: 'value1', type: 'String', value: '' },
    ])
  })

  it('types a typed-in value as it is returned', async () => {
    const w = mountWith([{ argumentName: 'returns', target: 'found', type: 'String', value: '' }])
    const value = w.findAll('[data-test-id="taq-end-returns-row"] input')[1]
    await value.setValue('true')
    expect(lastEmit(w)[0]).toMatchObject({ target: 'found', type: 'Boolean', value: 'true' })
  })

  it('asks for a reference for the row and binds the pick to it', async () => {
    const w = mountWith([
      { argumentName: 'returns', target: 'found', type: 'String', value: 'true' },
      { argumentName: 'returns', target: 'name', type: 'String', value: '' },
    ])
    const link = w.findAll('[data-test-id="taq-end-returns-row"]')[1].find('button[title]')
    await link.trigger('click')
    expect(w.emitted('toggleReference')[0][0]).toEqual({
      name: 'returns',
      types: ['Any'],
      target: 'name',
    })

    w.vm.onReferenceSelect(
      'returns',
      { scope: 'step_3', source: 'record.name', types: ['String'] },
      'name',
    )
    const [found, name] = lastEmit(w)
    expect(found).toMatchObject({ target: 'found', value: 'true' })
    expect(name).toMatchObject({
      target: 'name',
      scope: 'step_3',
      expr: 'record.name',
      type: 'String',
    })
    expect(name.value).toBeUndefined()
  })

  it('flags a name returned twice', () => {
    const w = mountWith([
      { argumentName: 'returns', target: 'found', type: 'String', value: 'a' },
      { argumentName: 'returns', target: 'found', type: 'String', value: 'b' },
    ])
    expect(w.text()).toContain('builder.endReturns.errors.nameDuplicate')
  })
})
