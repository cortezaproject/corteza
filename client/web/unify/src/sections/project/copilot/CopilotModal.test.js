import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../config/projectRoles'
import { useConsoleStore } from '../stores/console'
import { useCopilotStore } from '../stores/copilot'
import CopilotModal from './CopilotModal.vue'

const Dialog = {
  props: ['visible'],
  template: '<div v-if="visible" v-bind="$attrs"><slot /></div>',
}
const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button v-bind="$attrs" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const passthrough = { template: '<div><slot /></div>' }

const BUILDER = {
  setup: ['read'],
  context: ['read', 'edit', 'request'],
  build: ['read', 'edit', 'request'],
  govern: ['read'],
  manage: ['read'],
  comply: ['read'],
}

const row = role => ({
  role,
  implicit: role === 'organisation-owner',
  userIDs: role === 'builder' ? ['7'] : [],
  capabilities: role === 'builder' ? BUILDER : { setup: ['read'] },
  defaults: role === 'builder' ? BUILDER : { setup: ['read'] },
})

const project = { projectID: '11', rootProjectID: '10', canManageMembers: true }
const tid = id => `[data-test-id="${id}"]`

describe('CopilotModal — flow 1.1', () => {
  let api, toastError, w

  beforeEach(async () => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.projectListRoles = vi.fn().mockResolvedValue({ set: ROLE_KEYS.map(row) })
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
    api.userList = vi.fn().mockResolvedValue({ set: [{ userID: '7', name: 'Kai Tan' }] })
    api.projectUpdateRole = vi.fn().mockResolvedValue({})
    toastError = vi.fn()
    w = mountWithContext(
      CopilotModal,
      {
        systemAPI: api,
        additionalProvides: { $toast: { toastErrorHandler: () => toastError } },
      },
      {
        props: { project },
        global: {
          stubs: { Dialog, Button, IconField: passthrough, InputIcon: true, InputText: true },
          directives: { tooltip: {} },
        },
      },
    )
    await useCopilotStore().open('1.1', '10', { project, consoleStore: useConsoleStore() })
    await flushPromises()
  })

  const title = () => w.find(tid('copilot-title')).text()
  const click = async id => {
    await w.find(tid(id)).trigger('click')
    await flushPromises()
  }

  it('moves both ways along the rail, marking earlier steps done', async () => {
    expect(w.find(tid('copilot')).exists()).toBe(true)
    expect(title()).toContain('steps.duties.title')
    expect(w.find(tid('copilot-back')).exists()).toBe(false)
    await click('copilot-step-3')
    expect(title()).toContain('steps.people.title')
    expect(w.find(tid('copilot-step-1')).attributes('data-state')).toBe('done')
    expect(w.find(tid('copilot-step-4')).attributes('data-state')).toBe('upcoming')
    await click('copilot-step-2')
    expect(title()).toContain('steps.roles.title')
    await click('copilot-continue')
    expect(title()).toContain('steps.people.title')
    await click('copilot-back')
    expect(title()).toContain('steps.roles.title')
    expect(w.find(tid('copilot-step-count')).text()).toContain('stepCount')
  })

  it('opens the Why panel, swaps its depth, and closes it on a step change', async () => {
    expect(w.find(tid('copilot-why-body')).exists()).toBe(false)
    await click('copilot-why')
    expect(w.find(tid('copilot-why-text')).text()).toBe(
      'project.console.copilot.roles.why.duties.plain',
    )
    expect(w.find(tid('copilot-why-extra')).exists()).toBe(true)
    await click('copilot-depth-technical')
    expect(w.find(tid('copilot-why-text')).text()).toBe(
      'project.console.copilot.roles.why.duties.technical',
    )
    expect(w.find(tid('copilot-why-extra')).exists()).toBe(false)
    await click('copilot-continue')
    expect(w.find(tid('copilot-why-body')).exists()).toBe(false)
  })

  it('keeps required duties ticked and drops the DPO from people once unticked', async () => {
    await click('copilot-card-executive')
    expect(w.find(tid('copilot-card-executive')).attributes('data-state')).toBe('on')
    await click('copilot-card-personalData')
    expect(w.find(tid('copilot-card-personalData')).attributes('data-state')).toBe('off')
    await click('copilot-step-3')
    expect(w.find(tid('copilot-role-builder')).exists()).toBe(true)
    expect(w.find(tid('copilot-role-data-protection-officer')).exists()).toBe(false)
    await click('copilot-step-4')
    expect(w.find(tid('copilot-perm-tab-data-protection-officer')).exists()).toBe(false)
  })

  it('applies a stage cell and a section rule as one saved map, then closes', async () => {
    await click('copilot-step-4')
    await click('copilot-perm-tab-builder')
    await click('copilot-cell-build-grant')
    await click('copilot-expand-build')
    await click('copilot-cell-build.dataLayer-edit')
    expect(w.find(tid('copilot-cell-build.dataLayer-read')).attributes('data-state')).toBe('own')
    await click('copilot-step-5')
    expect(w.find(tid('copilot-review-row-may-builder')).exists()).toBe(true)
    await click('copilot-apply')

    expect(api.projectUpdateRole).toHaveBeenCalledTimes(1)
    expect(api.projectUpdateRole).toHaveBeenCalledWith({
      projectID: '10',
      role: 'builder',
      capabilities: {
        ...BUILDER,
        build: ['read', 'edit', 'request', 'grant'],
        'build.dataLayer': ['read', 'request', 'grant'],
      },
    })
    expect(w.find(tid('copilot')).exists()).toBe(false)
    expect(useCopilotStore().bannerFor('10', '1.1').message).toBe(
      'project.console.copilot.roles.result',
    )
  })

  it('jumps back from the review to the step a row was decided on', async () => {
    await click('copilot-step-5')
    await w.findAll(tid('copilot-review-edit-4'))[0].trigger('click')
    await flushPromises()
    expect(title()).toContain('steps.permissions.title')
  })

  it('stays open with the hint and a toast when a call fails', async () => {
    api.projectUpdateRole = vi.fn().mockRejectedValue(new Error('refused'))
    await click('copilot-step-4')
    await click('copilot-perm-tab-builder')
    await click('copilot-cell-build-grant')
    await click('copilot-step-5')
    await click('copilot-apply')
    expect(w.find(tid('copilot')).exists()).toBe(true)
    expect(w.find(tid('copilot-hint')).text()).toContain('applyNone')
    expect(toastError).toHaveBeenCalled()
  })

  it('closes on Do it manually and keeps the draft', async () => {
    await click('copilot-card-personalData')
    await click('copilot-manual')
    expect(w.find(tid('copilot')).exists()).toBe(false)
    expect(useCopilotStore().draftFor('10', '1.1').duties).toEqual([])
  })
})
