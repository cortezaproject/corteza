import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { apps } = vi.hoisted(() => ({ apps: {} }))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  useApplicationsStore: () => ({
    findByID: async id => apps[id] || Promise.reject(new Error('not found')),
  }),
  components: {
    CLoadingState: { name: 'CLoadingState', template: '<div />' },
    CEmptyState: { name: 'CEmptyState', template: '<div><slot /></div>' },
  },
}))

vi.mock('./PageBlock.vue', () => ({
  default: { name: 'PageBlock', template: '<div><slot /></div>' },
}))

vi.mock('@/sections/app/components/CustomAppFrame.vue', () => ({
  default: { name: 'CustomAppFrame', props: ['source'], template: '<iframe />' },
}))

import CustomBlock from './CustomBlock.vue'

const sourceRead = vi.fn()

function mountBlock(applicationID, { preview = false } = {}) {
  return mount(CustomBlock, {
    props: { block: { options: { applicationID } } },
    global: {
      provide: {
        $SystemAPI: { applicationSourceRead: sourceRead },
        ...(preview ? { blockPreview: true } : {}),
      },
      mocks: { $t: k => k },
    },
  })
}

function app(over = {}) {
  return {
    applicationID: '7',
    name: 'Leads',
    enabled: true,
    canAccessApplication: true,
    unify: { kind: 'custom' },
    ...over,
  }
}

describe('CustomBlock', () => {
  beforeEach(() => {
    sourceRead.mockReset()
    sourceRead.mockResolvedValue({ source: '<p>page</p>', sourceMeta: {} })
    for (const k of Object.keys(apps)) delete apps[k]
  })

  it("runs an enabled application's page", async () => {
    apps['7'] = app()
    const w = mountBlock('7')
    await flushPromises()

    expect(sourceRead).toHaveBeenCalledWith({ applicationID: '7' })
    expect(w.findComponent({ name: 'CustomAppFrame' }).props('source')).toBe('<p>page</p>')
  })

  it.each([
    ['switched off', { enabled: false }],
    ['deleted', { deletedAt: new Date() }],
    [
      'switched off, for someone who may change its page',
      { enabled: false, canManageSourceOnApplication: true },
    ],
  ])('runs nothing for an application that is %s', async (_, over) => {
    apps['7'] = app(over)
    const w = mountBlock('7')
    await flushPromises()

    expect(sourceRead).not.toHaveBeenCalled()
    expect(w.findComponent({ name: 'CustomAppFrame' }).exists()).toBe(false)
    expect(w.get('[data-test-id="custom-block-problem"]').text()).toBe('block.custom.switchedOff')
  })
})

describe('CustomBlock in the builder preview', () => {
  const wrap = w => w.find('[data-test-id="custom-block"]')

  it('shows the app without letting it be reached', () => {
    expect(wrap(mountBlock('7', { preview: true })).classes()).toContain('pointer-events-none')
  })

  it('lets it be used on a page', () => {
    expect(wrap(mountBlock('7')).classes()).not.toContain('pointer-events-none')
  })
})
