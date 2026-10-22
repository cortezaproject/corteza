import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { useOpenNotification } from './useOpenNotification'

const route = {
  params: { slug: 'crm' } as Record<string, string>,
  query: {} as Record<string, string>,
}
const router = {
  push: vi.fn(),
  hasRoute: vi.fn(() => true),
  resolve: vi.fn((loc: unknown) => ({ href: JSON.stringify(loc) })),
}

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k: string) => k }),
}))

const api = {
  namespaceRead: vi.fn(async () => ({ namespaceID: '1', slug: 'crm' })),
  pageList: vi.fn(async () => ({ set: [{ pageID: '900' }] })),
  recordRead: vi.fn(async () => ({ recordID: '3' })),
}
const toast = { toastDanger: vi.fn() }

function opener() {
  let open: ReturnType<typeof useOpenNotification>
  mount(
    defineComponent({
      setup() {
        open = useOpenNotification()
        return () => null
      },
    }),
    { global: { provide: { $ComposeAPI: api, $toast: toast } } },
  )
  return open!
}

const mention = (config: Record<string, unknown>) => ({
  kind: 'record',
  config: { namespaceID: '1', commentID: '77', ...config },
})

beforeEach(() => {
  vi.clearAllMocks()
  route.params = { slug: 'crm' }
  route.query = {}
  router.hasRoute.mockReturnValue(true)
})

describe('useOpenNotification', () => {
  it('opens the named record page at the comment, without looking a page up', async () => {
    await opener()(mention({ moduleID: '2', recordID: '3', pageID: '500' }))

    expect(api.pageList).not.toHaveBeenCalled()
    expect(api.recordRead).toHaveBeenCalledWith({ namespaceID: '1', moduleID: '2', recordID: '3' })
    expect(router.push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { slug: 'crm', pageID: '500', recordID: '3' },
      query: { comment: '77' },
    })
  })

  it('opens a plain page at the comment when there is no record', async () => {
    await opener()(mention({ recordID: '0', pageID: '500' }))

    expect(api.pageList).not.toHaveBeenCalled()
    expect(api.recordRead).not.toHaveBeenCalled()
    expect(router.push).toHaveBeenCalledWith({
      name: 'page',
      params: { slug: 'crm', pageID: '500' },
      query: { comment: '77' },
    })
  })

  it('opens a plain page in place even when asked for a modal', async () => {
    await opener()(mention({ pageID: '500', openMode: 'modal' }))

    expect(router.push).toHaveBeenCalledWith({
      name: 'page',
      params: { slug: 'crm', pageID: '500' },
      query: { comment: '77' },
    })
  })

  it('carries the comment into the record modal', async () => {
    route.query = { tab: 'x' }
    await opener()(mention({ moduleID: '2', recordID: '3', pageID: '500', openMode: 'modal' }))

    expect(router.push).toHaveBeenCalledWith({
      query: { tab: 'x', recordPageID: '500', recordID: '3', comment: '77' },
    })
  })

  it('carries the comment into the record modal of another namespace', async () => {
    route.params = { slug: 'other' }
    await opener()(mention({ moduleID: '2', recordID: '3', pageID: '500', openMode: 'modal' }))

    expect(router.push).toHaveBeenCalledWith({
      name: 'pages',
      params: { slug: 'crm' },
      query: { recordPageID: '500', recordID: '3', comment: '77' },
    })
  })

  it('carries the comment into the URL outside Compose', async () => {
    router.hasRoute.mockReturnValue(false)
    const href = window.location.href
    const assigned: string[] = []
    const loc = window.location
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: {
        get href() {
          return href
        },
        set href(v: string) {
          assigned.push(v)
        },
      },
    })

    try {
      await opener()(mention({ pageID: '500' }))
      await opener()(mention({ moduleID: '2', recordID: '3', pageID: '500', openMode: 'modal' }))
    } finally {
      Object.defineProperty(window, 'location', { configurable: true, value: loc })
    }

    const origin = new URL(href).origin
    expect(assigned).toEqual([
      `${origin}/compose/namespace/crm/pages/500?comment=77`,
      `${origin}/compose/namespace/crm?recordPageID=500&recordID=3&comment=77`,
    ])
  })

  it("opens a linked notification through the router when the link is one of the app's routes", async () => {
    router.resolve.mockReturnValueOnce({ href: '', matched: [{}] } as any)
    const link = `${window.location.origin}/projects/7/manage/incidents?panel=41`

    await opener()({ kind: 'simple', config: { title: 'INC-0001', link } })

    expect(router.resolve).toHaveBeenCalledWith('/projects/7/manage/incidents?panel=41')
    expect(router.push).toHaveBeenCalledWith('/projects/7/manage/incidents?panel=41')
    expect(api.namespaceRead).not.toHaveBeenCalled()
  })

  it('opens a link that is no route of the app as a page', async () => {
    router.resolve.mockReturnValueOnce({ href: '', matched: [] } as any)
    const loc = window.location
    const href = loc.href
    const assigned: string[] = []
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: {
        origin: loc.origin,
        get href() {
          return href
        },
        set href(v: string) {
          assigned.push(v)
        },
      },
    })

    try {
      await opener()({ kind: 'simple', config: { link: '/elsewhere?x=1' } })
    } finally {
      Object.defineProperty(window, 'location', { configurable: true, value: loc })
    }

    expect(router.push).not.toHaveBeenCalled()
    expect(assigned).toEqual([`${loc.origin}/elsewhere?x=1`])
  })

  it('opens nothing for a simple notification without a link', async () => {
    await opener()({ kind: 'simple', config: { title: 'x' } })

    expect(router.push).not.toHaveBeenCalled()
    expect(api.namespaceRead).not.toHaveBeenCalled()
  })

  it('still resolves the module record page when no page is named', async () => {
    await opener()({
      kind: 'record',
      config: { namespaceID: '1', moduleID: '2', recordID: '3', edit: true },
    })

    expect(api.pageList).toHaveBeenCalledWith({ namespaceID: '1', moduleID: '2' })
    expect(router.push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { slug: 'crm', pageID: '900', recordID: '3' },
      query: { edit: '1' },
    })
  })
})
