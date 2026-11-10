import { mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import { describe, expect, it } from 'vitest'
import SubmissionList from './SubmissionList.vue'

const OBLIGATIONS = [
  { key: 'annex4', name: 'Technical documentation', art: 'Art. 11', recipient: 'Kept on file' },
]

const SUBMISSIONS = [
  {
    id: '5',
    obligation: 'annex4',
    status: 'auto',
    coverage: { filled: 2, total: 10 },
    ref: 'DRAFT-0001',
    aiSystemID: '',
    revisionID: '',
    createdAt: '2026-11-01T10:00:00Z',
  },
]

const mountList = view =>
  mountWithContext(
    SubmissionList,
    {},
    {
      props: {
        obligations: OBLIGATIONS,
        submissions: SUBMISSIONS,
        systemName: () => '',
        versionName: () => '',
        view,
      },
      global: { components: { Column, DataTable }, stubs: { RegisterToolbar: true } },
    },
  )

describe('SubmissionList', () => {
  it('shows each submission as a card by default', async () => {
    const w = mountList('cards')
    await flushPromises()

    expect(w.find('[data-test-id="comply-grid"]').exists()).toBe(true)
    expect(w.find('[data-test-id="comply-table"]').exists()).toBe(false)
    expect(w.find('[data-test-id="comply-card-5"]').exists()).toBe(true)
  })

  it('shows each submission as a row in the list, opening it from the row', async () => {
    const w = mountList('list')
    await flushPromises()

    expect(w.find('[data-test-id="comply-grid"]').exists()).toBe(false)
    const row = w.find('[data-test-id="comply-row-5"]')
    expect(row.text()).toContain('Technical documentation')
    expect(row.text()).toContain('Art. 11 · DRAFT-0001')
    expect(w.find('[data-test-id="comply-row-status-5"]').exists()).toBe(true)

    row.element.closest('tr').click()
    expect(w.emitted('open')).toEqual([['5']])
  })
})
