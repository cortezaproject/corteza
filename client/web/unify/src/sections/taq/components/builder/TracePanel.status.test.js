import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// In a run that failed, only the step whose frame holds the error reads as
// failed; the steps before it completed.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import TracePanel from './TracePanel.vue'

const stubs = {
  Tag: { props: ['value'], template: '<span data-status>{{ value }}</span>' },
  Tabs: { template: '<div><slot /></div>' },
  TabList: { template: '<div><slot /></div>' },
  Tab: { template: '<div><slot /></div>' },
  TabPanels: { template: '<div><slot /></div>' },
  TabPanel: { template: '<div><slot /></div>' },
  TraceValueTree: { template: '<div />' },
  InputText: { template: '<input />' },
  IconField: { template: '<div><slot /></div>' },
  InputIcon: { template: '<i />' },
}

// The builder once handed every step the run's error as well.
function status(frame) {
  const wrapper = mount(TracePanel, {
    props: { frame, stepName: 'Step', executionError: 'runtime: step failed: "3"' },
    global: { stubs, mocks: { $t: k => k } },
  })
  return wrapper.find('[data-status]').text()
}

describe('trace panel status', () => {
  it('reads completed for a step that ran without error', () => {
    expect(status({ stepID: '2', output: {} })).toBe('builder.trace.completed')
  })

  it('reads failed for the step whose frame holds the error', () => {
    expect(status({ stepID: '3', error: { message: 'user not found' } })).toBe(
      'builder.trace.failed',
    )
  })
})
