import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ComponentPicker from './ComponentPicker.vue'
import { auth, rolesWith } from '../connections/fixtures'

const READS = { setup: ['read'], build: ['read'], govern: ['read'] }

describe('ComponentPicker', () => {
  let api

  const mountPicker = (props = {}) =>
    mountWithContext(
      ComponentPicker,
      { systemAPI: api, auth },
      {
        props: {
          modelValue: ['corteza::system:agent/7'],
          nodes: [
            { id: '7', kind: 'agent', name: 'Triage' },
            { id: '8', kind: 'chatbot', name: 'Help desk' },
          ],
          project: { projectID: '11', rootProjectID: '10' },
          ...props,
        },
        global: { stubs: { DependencyMap: true } },
      },
    )

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
  })

  it('lists every kind the roles read', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(READS) })
    const w = mountPicker()
    await flushPromises()

    expect(w.find('[data-test-id="ais-picker-item-agent-7"]').exists()).toBe(true)
    expect(w.find('[data-test-id="ais-picker-group-agent-restricted"]').exists()).toBe(false)
  })

  it('says a kind the roles hide is restricted rather than empty', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({
      set: rolesWith({ ...READS, 'build.agents': [] }),
    })
    const w = mountPicker({ nodes: [{ id: '8', kind: 'chatbot', name: 'Help desk' }] })
    await flushPromises()

    const agents = w.find('[data-test-id="ais-picker-group-agent"]')
    expect(agents.find('[data-test-id="ais-picker-group-agent-restricted"]').exists()).toBe(true)
    expect(agents.text()).not.toContain('0 / 0')
    expect(w.find('[data-test-id="ais-picker-group-chatbot-restricted"]').exists()).toBe(false)
  })

  it('keeps the groups when the roles hide the only kinds there are', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({
      set: rolesWith({ ...READS, 'build.agents': [] }),
    })
    const w = mountPicker({ nodes: [] })
    await flushPromises()

    expect(w.find('[data-test-id="ais-picker-group-agent-restricted"]').exists()).toBe(true)
  })

  it('draws the components on the dependency map, the included ones picked', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(READS) })
    const w = mountPicker({ editable: true })
    await flushPromises()
    await w.find('[data-test-id="ais-picker-mode"]').findAll('button')[1].trigger('click')

    const map = w.findComponent({ name: 'DependencyMap' })
    expect(map.props('nodes').map(n => [n.id, n.tier])).toEqual([
      ['7', 'logic'],
      ['8', 'interfaces'],
    ])
    expect([...map.props('picked')]).toEqual(['7'])
    expect(map.props('shown')).toBe(null)

    map.vm.$emit('pick', '8')
    map.vm.$emit('pick', '7')
    expect(w.emitted('update:modelValue')).toEqual([
      [['corteza::system:agent/7', 'corteza::system:chatbot/8']],
      [[]],
    ])
  })

  it('draws only the included components on the map when showing the selected', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(READS) })
    const w = mountPicker()
    await flushPromises()
    await w.find('[data-test-id="ais-picker-mode"]').findAll('button')[1].trigger('click')
    await w.find('[data-test-id="ais-picker-show"]').findAll('button')[1].trigger('click')

    const map = w.findComponent({ name: 'DependencyMap' })
    expect([...map.props('shown')]).toEqual(['7'])
    map.vm.$emit('pick', '8')
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('shows every kind without a project to read roles of', async () => {
    api.projectListRoles = vi.fn()
    const w = mountPicker({ project: null })
    await flushPromises()

    expect(w.find('[data-test-id="ais-picker-group-agent-restricted"]').exists()).toBe(false)
    expect(api.projectListRoles).not.toHaveBeenCalled()
  })
})
