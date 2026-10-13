import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CTypeChip: { name: 'CTypeChip', props: ['icon', 'label'], template: '<b>{{ label }}</b>' },
  },
  triggerLabel: t => `full ${t.eventType}`,
  triggerShortLabel: t => t.eventType,
}))

import TriggerChips from './TriggerChips.vue'

const trg = (triggerID, eventType) => ({ triggerID, resourceType: 'compose:record', eventType })

const mountChips = props => mount(TriggerChips, { props, global: { directives: { tooltip: {} } } })

describe('TriggerChips', () => {
  it('shows the first two and counts the rest', () => {
    const w = mountChips({
      triggers: [trg('1', 'onManual'), trg('2', 'afterUpdate'), trg('3', 'onInterval')],
    })
    const chips = w.findAllComponents({ name: 'CTypeChip' })
    expect(chips.map(c => c.props('label'))).toEqual(['onManual', 'afterUpdate'])
    expect(chips.map(c => c.props('icon'))).toEqual(['pi pi-play', 'pi pi-bolt'])
    expect(w.find('[data-test-id="trigger-chips-more"]').text()).toBe('+1')
  })

  it('shows a dash without triggers', () => {
    expect(mountChips({ triggers: [] }).text()).toBe('-')
  })
})
