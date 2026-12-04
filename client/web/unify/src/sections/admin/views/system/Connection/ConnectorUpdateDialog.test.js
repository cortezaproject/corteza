import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import ConnectorUpdateDialog from './ConnectorUpdateDialog.vue'

// The dialog's message slot, drawn for one confirmation.
const mountDialog = message =>
  mountWithContext(
    ConnectorUpdateDialog,
    {},
    {
      global: {
        stubs: {
          ConfirmDialog: {
            props: ['group'],
            data: () => ({ message }),
            template: '<div :data-group="group"><slot name="message" :message="message" /></div>',
          },
        },
      },
    },
  )

describe('ConnectorUpdateDialog', () => {
  it('lists what the update adds, changes and removes, in that order', () => {
    const w = mountDialog({
      message: 'Gmail is replaced',
      changes: [
        { change: 'removed', part: 'operations', names: ['Move Event'] },
        { change: 'changed', part: 'address' },
        { change: 'added', part: 'operations', names: ['Find Events', 'Get Event'] },
        { change: 'renamed', part: 'details' },
      ],
    })

    expect(w.attributes('data-group')).toBe('connector-update')
    expect(w.text()).toContain('Gmail is replaced')
    const lines = w.findAll('[data-test-id="connector-update-changes"] li')
    expect(lines.map(l => l.attributes('data-test-id'))).toEqual([
      'connector-update-change-added-operations',
      'connector-update-change-changed-address',
      'connector-update-change-removed-operations',
    ])
    expect(lines[0].text()).toMatch(/Find Events, Get Event$/)
    expect(lines[0].text()).toMatch(/^(Added|system\.connections\.update\.changes\.added)/)
    expect(lines[1].text()).toMatch(/(Service address|address)$/)
  })

  it('shows the plain confirmation when the update lists nothing', () => {
    const w = mountDialog({ message: 'Gmail is replaced', changes: [] })

    expect(w.text()).toContain('Gmail is replaced')
    expect(w.find('[data-test-id="connector-update-changes"]').exists()).toBe(false)
  })
})
