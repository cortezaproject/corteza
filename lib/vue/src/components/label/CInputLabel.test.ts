import { beforeEach, describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CInputLabel from '../input/CInputLabel.vue'
import CLabelList from './CLabelList.vue'
import CResourceList from '../resource-list/CResourceList.vue'
import { invalidateLabelCatalogue } from '../../composables/useLabelCatalogue'

const catalogue = [
  { labelDefinitionID: '1', key: 'gdpr', name: 'GDPR', color: 'violet', icon: 'pi pi-shield' },
  {
    labelDefinitionID: '2',
    key: 'high-priority',
    name: 'High priority',
    color: 'red',
    icon: 'pi pi-flag',
  },
]

const api = () => ({
  labelDefinitionList: vi.fn(async () => ({ set: catalogue })),
  labelDefinitionCreate: vi.fn(async (d: Record<string, string>) => ({
    labelDefinitionID: '3',
    key: 'onboarding',
    ...d,
  })),
})

let $SystemAPI: ReturnType<typeof api>

const mountInput = async (modelValue: Record<string, unknown>) => {
  const w = mount(CInputLabel, {
    props: { modelValue },
    global: {
      provide: { $SystemAPI },
      stubs: { Popover: { template: '<div><slot /></div>', methods: { toggle() {}, hide() {} } } },
    },
  })
  await flushPromises()
  return w
}

const lastModel = (w: ReturnType<typeof mount>) =>
  (w.emitted('update:modelValue') || []).at(-1)?.[0] as Record<string, unknown>

beforeEach(() => {
  invalidateLabelCatalogue()
  $SystemAPI = api()
})

describe('CInputLabel', () => {
  it('shows only catalogue labels, never a bookkeeping key', async () => {
    const w = await mountInput({ gdpr: '', 'human/connection-revision': '3' })
    const pills = w.findAll('[data-input-label] > [data-label]')
    expect(pills.map(p => p.text())).toEqual(['GDPR'])
    expect(w.text()).not.toContain('human/connection-revision')
  })

  it('adds and removes a label, keeping bookkeeping keys as they were', async () => {
    const w = await mountInput({ gdpr: '', 'human/connection-revision': '3' })

    await w.get('[data-input-label-option="high-priority"]').trigger('click')
    expect(lastModel(w)).toEqual({
      gdpr: '',
      'human/connection-revision': '3',
      'high-priority': '',
    })

    await w.get('[data-label-remove]').trigger('click')
    expect(lastModel(w)).toEqual({ 'human/connection-revision': '3' })
  })

  it('creates a label in place and adds it', async () => {
    const w = await mountInput({})
    await w.get('[data-input-label-search]').setValue('Onboarding')
    await w.get('[data-input-label-create]').trigger('click')
    await w.get('[data-hue-swatch="teal"]').trigger('click')
    await w.get('[data-input-label-save]').trigger('click')
    await flushPromises()

    expect($SystemAPI.labelDefinitionCreate).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'Onboarding', color: 'teal', icon: '' }),
    )
    expect(lastModel(w)).toEqual({ onboarding: '' })
  })

  it('asks for the project and the global labels inside a project', async () => {
    mount(CInputLabel, {
      props: { modelValue: {}, projectID: '42' },
      global: { provide: { $SystemAPI } },
    })
    await flushPromises()
    expect($SystemAPI.labelDefinitionList).toHaveBeenCalledWith(
      expect.objectContaining({ projectID: '42', includeGlobal: true }),
    )
  })
})

describe('CLabelList', () => {
  it('draws the catalogue labels a resource carries, one fetch for many rows', async () => {
    const rows = [{ gdpr: '' }, { 'high-priority': '', installedByProject: '7' }, {}].map(labels =>
      mount(CLabelList, { props: { labels }, global: { provide: { $SystemAPI } } }),
    )
    await flushPromises()
    expect(rows.map(r => r.findAll('[data-label]').map(p => p.text()))).toEqual([
      ['GDPR'],
      ['High priority'],
      [],
    ])
    expect($SystemAPI.labelDefinitionList).toHaveBeenCalledTimes(1)
  })

  it('asks for no catalogue while its rows carry no labels, one project each', async () => {
    const mountRow = (projectID: string, labels = {}) =>
      mount(CLabelList, { props: { labels, projectID }, global: { provide: { $SystemAPI } } })
    const rows = ['11', '12', '13'].map(id => mountRow(id))
    await flushPromises()
    expect($SystemAPI.labelDefinitionList).not.toHaveBeenCalled()

    await rows[1].setProps({ labels: { gdpr: '' } })
    await flushPromises()
    expect($SystemAPI.labelDefinitionList).toHaveBeenCalledTimes(1)
    expect($SystemAPI.labelDefinitionList).toHaveBeenCalledWith(
      expect.objectContaining({ projectID: '12' }),
    )
    expect(rows[1].findAll('[data-label]').map(p => p.text())).toEqual(['GDPR'])
  })
})

describe('CResourceList labels chip', () => {
  window.matchMedia =
    window.matchMedia ||
    ((() => ({ matches: false, addEventListener() {}, removeEventListener() {} })) as never)

  const mountList = (filter: Record<string, unknown>) =>
    mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items: [],
        filter,
        sorting: {},
        pagination: { total: 0, limit: 10, page: 1 },
      },
      global: { provide: { $SystemAPI } },
    })

  it('shows the picked labels as their pills, and clears to none', async () => {
    const w = mountList({ query: '', labels: ['gdpr'] })
    await flushPromises()
    const chip = w.find('[data-test-id="active-filters"] [data-pc-name="chip"]')
    expect(chip.text()).toContain('general.resourceLabels.filter.label')
    expect(chip.findAll('[data-label]').map(l => l.text())).toEqual(['GDPR'])

    await chip.find('[data-pc-section="removeicon"]').trigger('click')
    expect(w.emitted('update:filter')?.[0]).toEqual([{ labels: [] }])
  })

  it('shows no chip while no label is picked', () => {
    const w = mountList({ query: '', labels: [] })
    expect(w.find('[data-test-id="active-filters"]').exists()).toBe(false)
  })
})
