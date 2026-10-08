import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'
import CFieldStringViewer from './CFieldStringViewer.vue'
import CFieldEmailViewer from './CFieldEmailViewer.vue'
import CFieldSelectViewer from './CFieldSelectViewer.vue'
import CFieldNumberViewer from './CFieldNumberViewer.vue'

// Example: a lowercase formatter on Code stored "ES" as "es". Formatters now
// only change what a viewer shows; the record keeps the stored value.
const mod = new compose.Module({
  namespaceID: '1',
  moduleID: '2',
  fields: [
    { name: 'code', kind: 'String' },
    { name: 'email', kind: 'Email', options: { outputPlain: false } },
    { name: 'level', kind: 'Select', options: { options: [{ value: 'low', text: 'Low' }] } },
    { name: 'score', kind: 'Number', options: { precision: 2 } },
  ],
})

const stored = (formatted: { [k: string]: string[] }) =>
  new compose.Record(mod, {
    recordID: '3',
    values: [
      { name: 'code', value: 'ES' },
      { name: 'email', value: 'Ana@Example.com' },
      { name: 'level', value: 'low' },
      { name: 'score', value: '7' },
    ],
    formatted,
  } as never)

const fieldOf = (name: string) => mod.fields.find(f => f.name === name)

describe('viewers show formatted values', () => {
  it('a text field reads as formatted', () => {
    const w = mount(CFieldStringViewer, {
      props: { field: fieldOf('code'), record: stored({ code: ['es'] }) },
    })
    expect(w.text()).toBe('es')
  })

  it('an email link still goes to the stored address', () => {
    const w = mount(CFieldEmailViewer, {
      props: { field: fieldOf('email'), record: stored({ email: ['ana@example.com'] }) },
    })
    expect(w.find('a').text()).toBe('ana@example.com')
    expect(w.find('a').attributes('href')).toBe('mailto:Ana@Example.com')
  })

  it('a select shows the formatted text in place of the option text', () => {
    const w = mount(CFieldSelectViewer, {
      props: { field: fieldOf('level'), record: stored({ level: ['LOW'] }) },
    })
    expect(w.text()).toBe('LOW')
  })

  it('a number shows the formatted text without its own precision on top', () => {
    const w = mount(CFieldNumberViewer, {
      props: { field: fieldOf('score'), record: stored({ score: ['7 points'] }) },
      global: { stubs: { ProgressBar: true } },
    })
    expect(w.text()).toBe('7 points')
  })

  it('a field without formatters reads as stored', () => {
    const w = mount(CFieldSelectViewer, { props: { field: fieldOf('level'), record: stored({}) } })
    expect(w.text()).toBe('Low')
  })
})
