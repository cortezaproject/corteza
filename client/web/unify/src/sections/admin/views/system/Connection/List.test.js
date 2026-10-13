import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import List from './List.vue'

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const CardStub = { template: '<div><slot name="header" /><slot name="content" /></div>' }

const catalogue = (id, short, extra = {}) => ({
  connectionID: id,
  catalogID: `cat-${id}`,
  handle: short.toLowerCase(),
  source: 'catalog',
  status: 'draft',
  meta: { short, description: `${short} connector`, tags: ['email', 'google'] },
  ...extra,
})

const mountList = api =>
  mountWithContext(
    List,
    { systemAPI: api },
    {
      global: {
        stubs: {
          Button: ButtonStub,
          Card: CardStub,
          ProgressSpinner: true,
          Teleport: true,
          CPermissionsButton: true,
          CRouterLinkButton: true,
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    },
  )

describe('Connection List', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.connectionListCancellable = vi.fn().mockReturnValue({
      response: () =>
        Promise.resolve({
          set: [
            catalogue('1', 'Gmail', { status: 'active', updateAvailable: true }),
            catalogue('2', 'Drive', { status: 'active' }),
            catalogue('3', 'Tasks'),
          ],
          filter: {},
        }),
      cancel: () => {},
    })
  })

  it('gives each catalogue card one action and its install state as a pill', async () => {
    const w = mountList(api)
    await flushPromises()

    const card = id => w.find(`[data-test-id="connection-card-${id}"]`)
    expect(
      card('1')
        .findAll('button')
        .map(b => b.text()),
    ).toEqual(['system.connections.list.setUp'])
    expect(
      card('3')
        .findAll('button')
        .map(b => b.text()),
    ).toEqual(['system.connections.list.install'])
    expect(card('1').find('[data-test-id="connection-state"]').text()).toBe(
      'system.connections.list.updateAvailable',
    )
    expect(card('2').find('[data-test-id="connection-state"]').text()).toBe(
      'system.connections.list.installed',
    )
    expect(card('3').find('[data-test-id="connection-state"]').exists()).toBe(false)
  })

  it('names the provider under the connector and leaves it out of the type chips', async () => {
    const w = mountList(api)
    await flushPromises()

    const card = w.find('[data-test-id="connection-card-3"]')
    expect(card.find('[data-card-part="subtitle"]').text()).toMatch(
      /^(Google|system\.connections\.tags\.google)$/,
    )
    const chips = card.findAllComponents({ name: 'CTypeChip' }).map(c => c.text())
    expect(chips).toHaveLength(1)
    expect(chips[0]).toMatch(/^(Email|system\.connections\.tags\.email)$/)
  })
})
