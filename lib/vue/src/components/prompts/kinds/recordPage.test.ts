import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import definitions from './index'

const handler = definitions.recordPage.handler as (this: any, v: any) => Promise<void>

const vars = (vv: Record<string, [string, unknown]>) =>
  Object.fromEntries(Object.entries(vv).map(([k, [t, val]]) => [k, { '@type': t, '@value': val }]))

function host() {
  return {
    $ComposeAPI: {
      namespaceList: vi.fn(async ({ slug }) => ({
        set: slug === 'crm' ? [{ namespaceID: '11', slug: 'crm' }] : [],
      })),
      moduleList: vi.fn(async ({ handle }) => ({
        set: handle === 'lead' ? [{ moduleID: '22' }] : [],
      })),
      namespaceRead: vi.fn(async () => ({ namespaceID: '11', slug: 'crm' })),
      pageList: vi.fn(async () => ({
        set: [
          { pageID: '30', moduleID: '0' },
          { pageID: '33', moduleID: '22' },
        ],
      })),
    },
    $router: { push: vi.fn(), resolve: vi.fn(() => ({ href: '/x' })) },
    $toast: { toastDanger: vi.fn() },
  }
}

describe('recordPage prompt', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('opens a new record of a module given by handle, carrying its values in history state', async () => {
    const h = host()
    await handler.call(
      h,
      vars({
        namespace: ['Handle', 'crm'],
        module: ['Handle', 'lead'],
        values: ['KV', { title: 'From workflow' }],
      }),
    )
    vi.runAllTimers()

    expect(h.$router.push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { slug: 'crm', pageID: '33', recordID: '0' },
      query: {},
      state: { recordValues: { title: 'From workflow' } },
    })
  })

  it("opens an existing record on its own module's page, in edit mode when asked", async () => {
    const h = host()
    await handler.call(
      h,
      vars({
        namespace: ['ID', '11'],
        module: ['ID', '22'],
        record: ['ID', '44'],
        edit: ['Boolean', true],
        values: ['KV', { title: 'ignored for an existing record' }],
      }),
    )
    vi.runAllTimers()

    expect(h.$router.push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { slug: 'crm', pageID: '33', recordID: '44' },
      query: { edit: '1' },
    })
  })

  it('says so and goes nowhere when the module cannot be resolved', async () => {
    const h = host()
    await handler.call(h, vars({ namespace: ['Handle', 'crm'], module: ['Handle', 'nope'] }))
    vi.runAllTimers()

    expect(h.$router.push).not.toHaveBeenCalled()
    expect(h.$toast.toastDanger).toHaveBeenCalledWith('Module not resolved', 'Prompt error')
  })
})
