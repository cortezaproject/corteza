import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'

// Revisions a user asked for keep following the record when the page refreshes,
// preloaded or not, and the changes dialog is titled through the translations.

vi.mock('@planetcrust/human-vue', () => ({
  components: { CFieldViewer: { props: ['field', 'record'], template: '<span />' } },
  useModuleStore: () => ({
    getByID: () =>
      new compose.Module({
        moduleID: '77',
        namespaceID: '1',
        config: { recordRevisions: { enabled: true } },
        fields: [{ name: 'title', label: 'Title', kind: 'String' }],
      }),
  }),
}))

const RecordRevisionsBlock = (await import('./RecordRevisionsBlock.vue')).default

let refetch

function mountBlock(fetch, options = {}) {
  return mount(RecordRevisionsBlock, {
    props: {
      block: { kind: 'RecordRevisions', options, fetch },
      page: { moduleID: '77' },
      namespace: { namespaceID: '1' },
      record: { recordID: '1', revision: 2 },
    },
    global: {
      components: { CDialog },
      provide: {
        $ComposeAPI: {},
        $eventBus: {
          on: (name, fn) => {
            if (name === 'refetch-records') refetch = fn
            return () => {}
          },
        },
      },
      mocks: { $t: (k, p) => (p ? `${k} ${JSON.stringify(p)}` : k) },
      stubs: {
        PageBlock: { template: '<div><slot /></div>' },
        ProgressSpinner: true,
        DataTable: { props: ['value'], template: '<table><slot /></table>' },
        Column: true,
        Dialog: { name: 'Dialog', props: ['header', 'visible'], template: '<div />' },
        Button: true,
      },
    },
  })
}

const revision = {
  revision: 2,
  operation: 'updated',
  timestamp: '2026-01-01T00:00:00Z',
  userID: '5',
  changes: [{ key: 'title', old: ['one'], new: ['two'] }],
}

beforeEach(() => {
  refetch = null
})

describe('RecordRevisionsBlock refresh with preload off', () => {
  it('reloads revisions the user asked for when the records are refetched', async () => {
    const fetch = vi.fn(() => Promise.resolve([revision]))
    const w = mountBlock(fetch, { preload: false })
    await flushPromises()
    expect(fetch).not.toHaveBeenCalled()

    await w.vm.loadRevisions()
    expect(fetch).toHaveBeenCalledTimes(1)

    refetch()
    await flushPromises()
    expect(fetch).toHaveBeenCalledTimes(2)
  })

  it('does not load revisions nobody asked for on a refetch', async () => {
    const fetch = vi.fn(() => Promise.resolve([revision]))
    mountBlock(fetch, { preload: false })
    await flushPromises()

    refetch()
    await flushPromises()
    expect(fetch).not.toHaveBeenCalled()
  })
})

describe('RecordRevisionsBlock changes dialog', () => {
  it('titles the dialog through the translations', async () => {
    const w = mountBlock(
      vi.fn(() => Promise.resolve([revision])),
      { preload: true },
    )
    await flushPromises()

    w.vm.onRowClick({ data: w.vm.revisions[0] })
    await flushPromises()

    expect(w.findComponent({ name: 'Dialog' }).props('header')).toBe(
      'block.recordRevisions.viewer.changes.title {"revision":2}',
    )
  })
})
