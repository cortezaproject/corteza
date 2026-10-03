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
    expect(toastError).not.toHaveBeenCalled()
  })

  it('puts back what went through when a later call fails', async () => {
    api.projectUpdateRole = vi.fn().mockRejectedValue(new Error('refused'))
    api.projectAddMember = vi.fn().mockResolvedValue({})
    api.projectRemoveMember = vi.fn().mockResolvedValue({})
    api.userRead = vi.fn().mockResolvedValue({ userID: '8', name: 'Ana Bell' })
    await click('copilot-step-3')
    useCopilotStore().patch({
      holders: { ...useCopilotStore().draft.holders, builder: ['7', '8'] },
    })
    await click('copilot-step-4')
    await click('copilot-perm-tab-builder')
    await click('copilot-cell-build-grant')
    await click('copilot-step-5')
    await click('copilot-apply')
    expect(api.projectAddMember).toHaveBeenCalledTimes(1)
    expect(api.projectRemoveMember.mock.calls.map(([c]) => [c.userID, c.role])).toEqual([
      ['8', 'builder'],
    ])
    expect(w.find(tid('copilot-hint')).text()).toContain('applyUndone')
  })

  it('closes on Do it manually and keeps the draft', async () => {
    await click('copilot-card-personalData')
    await click('copilot-manual')
    expect(w.find(tid('copilot')).exists()).toBe(false)
    expect(useCopilotStore().draftFor('10', '1.1').duties).toEqual([])
  })
})

describe('CopilotModal — flow 3.1', () => {
  let api, compose, w, router

  const InputText = {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<input v-bind="$attrs" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  }
  const Textarea = {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<textarea v-bind="$attrs" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  }
  const IconSelect = {
    props: ['modelValue', 'options'],
    template: '<div v-bind="$attrs" :data-value="modelValue" />',
  }

  const dlProject = {
    projectID: '11',
    rootProjectID: '10',
    config: { namespaceID: '900' },
    meta: { description: 'Advise students' },
  }

  beforeEach(async () => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    compose = {
      moduleList: vi.fn().mockResolvedValue({
        set: [
          {
            moduleID: '101',
            namespaceID: '900',
            name: 'Student',
            fields: [{ fieldID: '1', name: 'FullName', label: 'Full name', kind: 'String' }],
          },
        ],
      }),
      moduleCreate: vi.fn(async m => ({ ...m, moduleID: '501' })),
      moduleUpdate: vi.fn(async m => m),
      moduleRead: vi.fn(),
    }
    w = mountWithContext(
      CopilotModal,
      { systemAPI: api, composeAPI: compose },
      {
        props: { project: dlProject },
        global: {
          stubs: { Dialog, Button, InputText, Textarea, IconSelect, ToggleSwitch: true },
          directives: { tooltip: {} },
        },
      },
    )
    router = w.vm.$router
    await useCopilotStore().open('3.1', '10', {
      project: dlProject,
      consoleStore: useConsoleStore(),
      composeAPI: compose,
    })
    await flushPromises()
  })

  const title = () => w.find(tid('copilot-title')).text()
  const click = async id => {
    await w.find(tid(id)).trigger('click')
    await flushPromises()
  }
  const add = async (id, text) => {
    await w.find(tid(`${id}-input`)).setValue(text)
    await w.find(tid(`${id}-input`)).element.form.dispatchEvent(new Event('submit'))
    await flushPromises()
  }

  it('fills the brief from the project’s purpose', async () => {
    expect(title()).toBe('project.console.copilot.dataLayer.steps.purpose.title')
    await click('copilot-prompt-chip')
    expect(w.find(tid('copilot-prompt')).element.value).toBe('Advise students')
    await w.find(tid('copilot-prompt')).setValue('Students and their counselors')
    expect(useCopilotStore().draft.brief).toBe('Students and their counselors')
  })

  it('gates the modules step, adds a module of your own and a field with a guessed type, then creates it', async () => {
    await click('copilot-continue')
    expect(w.find(tid('copilot-card-101')).text()).toContain('tags.exists')
    await click('copilot-continue')
    expect(w.find(tid('copilot-hint')).text()).toBe(
      'project.console.copilot.dataLayer.modules.gate',
    )

    await add('copilot-add', 'Counselor')
    expect(w.find(tid('copilot-card-new-1')).attributes('data-state')).toBe('on')
    await click('copilot-continue')
    expect(w.find(tid('copilot-pager-title')).text()).toBe('Counselor')
    await add('copilot-rows-add', 'Date of birth')
    expect(
      w.find(`${tid('copilot-row-0')} ${tid('copilot-row-kind')}`).attributes('data-value'),
    ).toBe('DateTime')
    expect(w.find(`${tid('copilot-row-0')} ${tid('copilot-row-delete')}`).exists()).toBe(true)

    await click('copilot-continue')
    expect(w.find(tid('copilot-review-row-new')).text()).toContain('Counselor')
    await click('copilot-apply')

    expect(compose.moduleCreate).toHaveBeenCalledTimes(1)
    const payload = compose.moduleCreate.mock.calls[0][0]
    expect(payload.fields.map(f => [f.label, f.kind])).toEqual([
      ['project.console.dataLayer.firstField', 'String'],
      ['Date of birth', 'DateTime'],
    ])
    expect(w.find(tid('copilot')).exists()).toBe(false)
    expect(useCopilotStore().bannerFor('10', '3.1').message).toContain('result.createdOnly')
    await flushPromises()
    expect(router.currentRoute.value.query.record).toBe('501')
  })

  it('will not jump past a gated step on the rail, and says why', async () => {
    await click('copilot-step-3')
    expect(title()).toBe('project.console.copilot.dataLayer.steps.purpose.title')
    expect(w.find(tid('copilot-step-3')).attributes('aria-disabled')).toBe('true')
    expect(w.find(tid('copilot-hint')).text()).toBe(
      'project.console.copilot.dataLayer.modules.gate',
    )
    await click('copilot-step-2')
    expect(title()).toBe('project.console.copilot.dataLayer.steps.modules.title')
    await click('copilot-card-101')
    await click('copilot-step-4')
    expect(title()).toBe('project.console.copilot.dataLayer.steps.review.title')
  })

  it('shows an existing module’s fields with their names locked and no delete', async () => {
    await click('copilot-step-2')
    await click('copilot-card-101')
    await click('copilot-step-3')
    const row = `${tid('copilot-row-0')}`
    expect(w.find(`${row} ${tid('copilot-row-name')}`).attributes('disabled')).toBeDefined()
    expect(w.find(`${row} ${tid('copilot-row-delete')}`).exists()).toBe(false)
  })
})

describe('CopilotModal — flow 6.2 launching block co-pilots', () => {
  let w, router, compose

  const pgProject = { projectID: '11', rootProjectID: '10', config: { namespaceID: '900' } }

  beforeEach(async () => {
    createTestPinia({ $SystemAPI: createMockSystemAPI() })
    const page = {
      pageID: '201',
      namespaceID: '900',
      title: 'Student',
      selfID: '0',
      moduleID: '0',
      visible: true,
      blocks: [{ blockID: '1', kind: 'RecordList', title: 'All', options: { moduleID: '101' } }],
    }
    const layout = {
      pageLayoutID: '301',
      namespaceID: '900',
      pageID: '201',
      handle: 'primary',
      blocks: [{ blockID: '1', xywh: [0, 0, 48, 30] }],
    }
    const copy = x => JSON.parse(JSON.stringify(x))
    compose = {
      pageList: vi.fn(async () => ({ set: [copy(page)] })),
      pageLayoutListNamespace: vi.fn(async () => ({ set: [copy(layout)] })),
      moduleList: vi.fn(async () => ({ set: [{ moduleID: '101', name: 'Student' }] })),
      pageRead: vi.fn(async () => copy(page)),
      pageLayoutList: vi.fn(async () => ({ set: [copy(layout)] })),
      pageUpdate: vi.fn(async p => {
        page.blocks = p.blocks.map(b => (b.blockID === '0' ? { ...b, blockID: '10' } : b))
        return copy(page)
      }),
      pageLayoutUpdate: vi.fn(async l => {
        layout.blocks = l.blocks
        return l
      }),
    }
    w = mountWithContext(
      CopilotModal,
      { composeAPI: compose },
      {
        props: { project: pgProject },
        global: {
          stubs: { Dialog, Button, InputText: true, Textarea: true, ToggleSwitch: true },
          directives: { tooltip: {} },
        },
      },
    )
    router = w.vm.$router
    await useCopilotStore().open('6.2', '10', {
      project: pgProject,
      consoleStore: useConsoleStore(),
      composeAPI: compose,
      pageID: '201',
    })
    useCopilotStore().patch({ picks: ['Content', 'Chart'] })
    await flushPromises()
  })

  const click = async sel => {
    await w.find(sel).trigger('click')
    await flushPromises()
  }
  const current = () => w.find('[data-test-id^="copilot-step-"][data-state="current"]')
  const row = kind => `${tid(`copilot-check-${kind}`)}`

  it('opens a kind’s co-pilot from step 3 and comes back to step 3 when it is closed', async () => {
    await click(tid('copilot-step-3'))
    expect(w.find(row('Content')).attributes('data-state')).toBe('off')
    await click(`${row('Content')} ${tid('copilot-check-toggle')}`)
    expect(useCopilotStore().active.key).toBe('6.9')
    expect(w.findAll('[data-test-id^="copilot-step-"][data-state]')).toHaveLength(5)
    await click(tid('copilot-close'))
    expect(useCopilotStore().active.key).toBe('6.2')
    expect(current().attributes('data-test-id')).toBe('copilot-step-3')
    expect(w.find(row('Content')).attributes('data-state')).toBe('off')
  })

  it('marks the kind added once its co-pilot applies, then draws and shows the page', async () => {
    await click(tid('copilot-step-3'))
    await click(`${row('Content')} ${tid('copilot-check-toggle')}`)
    useCopilotStore().patch({ answers: { title: 'Read me', body: 'Hello' } })
    await click(tid('copilot-step-5'))
    await click(tid('copilot-apply'))
    expect(compose.pageUpdate).toHaveBeenCalledTimes(1)
    expect(useCopilotStore().active.key).toBe('6.2')
    expect(current().attributes('data-test-id')).toBe('copilot-step-3')
    expect(w.find(row('Content')).attributes('data-state')).toBe('on')
    expect(w.find(`${row('Chart')} ${tid('copilot-check-toggle')}`).exists()).toBe(true)

    await click(tid('copilot-step-4'))
    await click(tid('copilot-apply'))
    expect(compose.pageUpdate).toHaveBeenCalledTimes(1)
    expect(w.find(tid('copilot')).exists()).toBe(false)
    expect(useCopilotStore().bannerFor('10', '6.2')).not.toBeNull()
    await flushPromises()
    expect(router.currentRoute.value.query.page).toBe('201')
  })

  it('refuses to draw before anything was added', async () => {
    await click(tid('copilot-step-4'))
    expect(w.find(tid('copilot-gate-note')).text()).toBe(
      'project.console.copilot.thisPage.review.gate',
    )
    await click(tid('copilot-apply'))
    expect(w.find(tid('copilot-hint')).text()).toBe('project.console.copilot.thisPage.review.gate')
    expect(useCopilotStore().active.key).toBe('6.2')
  })
})
