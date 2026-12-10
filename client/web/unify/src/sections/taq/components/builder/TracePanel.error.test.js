import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// A failed step's error box shows the error's text; an error without one says
// the step failed without saying why, never an object turned into text.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import TracePanel from './TracePanel.vue'

const stubs = {
  Tabs: { template: '<div><slot /></div>' },
  TabList: { template: '<div><slot /></div>' },
  Tab: { template: '<div><slot /></div>' },
  TabPanels: { template: '<div><slot /></div>' },
  TabPanel: { template: '<div><slot /></div>' },
  TraceValueTree: { template: '<div />' },
  InputText: { template: '<input />' },
}

function errorBox(frame) {
  const wrapper = mount(TracePanel, {
    props: { frame, stepName: 'Step' },
    global: { stubs, mocks: { $t: k => k } },
  })
  const box = wrapper.find('[data-test-id="taq-step-error"]')
  return box.exists() ? box.text() : null
}

describe('trace panel error', () => {
  it("shows the error's message", () => {
    expect(errorBox({ stepID: '1', error: { message: 'user not found' } })).toBe('user not found')
  })

  it('says the step failed without a message for an error with no text', () => {
    expect(errorBox({ stepID: '1', error: {} })).toBe('builder.trace.noMessage')
    expect(errorBox({ stepID: '1', error: { message: '' } })).toBe('builder.trace.noMessage')
    expect(errorBox({ stepID: '1', error: { meta: { type: 'internal' } } })).toBe(
      'builder.trace.noMessage',
    )
  })

  it('shows no error box for a step that completed', () => {
    expect(errorBox({ stepID: '1', output: {} })).toBeNull()
  })
})
