import { createTestPinia, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useCompanionStore } from '../stores/companion'
import CompanionLauncher from './CompanionLauncher.vue'

vi.mock('./flows', () => ({ flowByKey: () => ({ available: () => true }) }))

const project = { projectID: '11', rootProjectID: '10' }

describe('CompanionLauncher', () => {
  let companion, w

  beforeEach(async () => {
    localStorage.clear()
    createTestPinia()
    companion = useCompanionStore()
    companion.open = vi.fn().mockResolvedValue()
    w = mountWithContext(CompanionLauncher, {}, { props: { flow: '3.1', project, editable: true } })
    await flushPromises()
  })

  it('does not open its flow by itself, even on an empty section', () => {
    expect(w.find('[data-test-id="companion-open"]').exists()).toBe(true)
    expect(companion.open).not.toHaveBeenCalled()
  })

  it('opens its flow on click', async () => {
    await w.find('[data-test-id="companion-open"]').trigger('click')
    await flushPromises()
    expect(companion.open).toHaveBeenCalledTimes(1)
    expect(companion.open.mock.calls[0][0]).toBe('3.1')
  })
})
