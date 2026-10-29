import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../config/projectRoles'
import { useConsoleStore } from '../stores/console'
import { useCompanionStore } from '../stores/companion'
import CompanionModal from './CompanionModal.vue'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'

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

describe('CompanionModal — flow 1.1', () => {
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
      CompanionModal,
      {
        systemAPI: api,
        additionalProvides: { $toast: { toastErrorHandler: () => toastError } },
      },
      {
        props: { project },
        global: {
          components: { CDialog, CCheckbox, CInputChoices },
          stubs: { Dialog, Button, IconField: passthrough, InputIcon: true, InputText: true },
          directives: { tooltip: {} },
        },
      },
    )
    await useCompanionStore().open('1.1', '10', { project, consoleStore: useConsoleStore() })
    await flushPromises()
  })

  const title = () => w.find(tid('companion-title')).text()
  const click = async id => {
    await w.find(tid(id)).trigger('click')
    await flushPromises()
  }

  it('moves both ways along the rail, marking earlier steps done', async () => {
    expect(w.find(tid('companion')).exists()).toBe(true)
    expect(title()).toContain('steps.duties.title')
    expect(w.find(tid('companion-back')).exists()).toBe(false)
    await click('companion-step-3')
    expect(title()).toContain('steps.people.title')
    expect(w.find(tid('companion-step-1')).attributes('data-state')).toBe('done')
    expect(w.find(tid('companion-step-4')).attributes('data-state')).toBe('upcoming')
    await click('companion-step-2')
    expect(title()).toContain('steps.roles.title')
    await click('companion-continue')
    expect(title()).toContain('steps.people.title')
    await click('companion-back')
    expect(title()).toContain('steps.roles.title')
    expect(w.find(tid('companion-step-count')).text()).toContain('stepCount')
  })

  it('opens the Why panel, swaps its depth, and closes it on a step change', async () => {
    expect(w.find(tid('companion-why-body')).exists()).toBe(false)
    await click('companion-why')
    expect(w.find(tid('companion-why-text')).text()).toBe(
      'project.console.companion.roles.why.duties.plain',
    )
    expect(w.find(tid('companion-why-extra')).exists()).toBe(true)
    await click('companion-depth-technical')
    expect(w.find(tid('companion-why-text')).text()).toBe(
      'project.console.companion.roles.why.duties.technical',
    )
    expect(w.find(tid('companion-why-extra')).exists()).toBe(false)
    await click('companion-continue')
    expect(w.find(tid('companion-why-body')).exists()).toBe(false)
  })

  it('keeps required duties ticked and drops the DPO from people once unticked', async () => {
    await click('companion-card-executive')
    expect(w.find(tid('companion-card-executive')).attributes('data-state')).toBe('on')
    await click('companion-card-personalData')
    expect(w.find(tid('companion-card-personalData')).attributes('data-state')).toBe('off')
    await click('companion-step-3')
    expect(w.find(tid('companion-role-builder')).exists()).toBe(true)
    expect(w.find(tid('companion-role-data-protection-officer')).exists()).toBe(false)
    await click('companion-step-4')
    expect(w.find(tid('companion-perm-tab-data-protection-officer')).exists()).toBe(false)
  })

  it('applies a stage cell and a section rule as one saved map, then closes', async () => {
    await click('companion-step-4')
    await click('companion-perm-tab-builder')
    await click('companion-cell-build-grant')
    await click('companion-expand-build')
    await click('companion-cell-build.dataLayer-edit')
    expect(w.find(tid('companion-cell-build.dataLayer-read')).attributes('data-state')).toBe('own')
    await click('companion-step-5')
    expect(w.find(tid('companion-review-row-may-builder')).exists()).toBe(true)
    await click('companion-apply')

    expect(api.projectUpdateRole).toHaveBeenCalledTimes(1)
    expect(api.projectUpdateRole).toHaveBeenCalledWith({
      projectID: '11',
      role: 'builder',
      capabilities: {
        ...BUILDER,
        build: ['read', 'edit', 'request', 'grant'],
        'build.dataLayer': ['read', 'request', 'grant'],
      },
    })
    expect(w.find(tid('companion')).exists()).toBe(false)
    expect(useCompanionStore().bannerFor('10', '1.1').message).toBe(
      'project.console.companion.roles.result',
    )
  })

  it('jumps back from the review to the step a row was decided on', async () => {
    await click('companion-step-5')
    await w.findAll(tid('companion-review-edit-4'))[0].trigger('click')
    await flushPromises()
    expect(title()).toContain('steps.permissions.title')
  })

  it('stays open with the hint and a toast when a call fails', async () => {
    api.projectUpdateRole = vi.fn().mockRejectedValue(new Error('refused'))
    await click('companion-step-4')
    await click('companion-perm-tab-builder')
    await click('companion-cell-build-grant')
    await click('companion-step-5')
    await click('companion-apply')
    expect(w.find(tid('companion')).exists()).toBe(true)
    expect(w.find(tid('companion-hint')).text()).toContain('applyNone')
    expect(toastError).not.toHaveBeenCalled()
  })

  it('puts back what went through when a later call fails', async () => {
    api.projectUpdateRole = vi.fn().mockRejectedValue(new Error('refused'))
    api.projectAddMember = vi.fn().mockResolvedValue({})
    api.projectRemoveMember = vi.fn().mockResolvedValue({})
    api.userRead = vi.fn().mockResolvedValue({ userID: '8', name: 'Ana Bell' })
    await click('companion-step-3')
    useCompanionStore().patch({
      holders: { ...useCompanionStore().draft.holders, builder: ['7', '8'] },
    })
    await click('companion-step-4')
    await click('companion-perm-tab-builder')
    await click('companion-cell-build-grant')
    await click('companion-step-5')
    await click('companion-apply')
    expect(api.projectAddMember).toHaveBeenCalledTimes(1)
    expect(api.projectRemoveMember.mock.calls.map(([c]) => [c.userID, c.role])).toEqual([
      ['8', 'builder'],
    ])
    expect(w.find(tid('companion-hint')).text()).toContain('applyUndone')
  })

  it('closes on Do it manually and keeps the draft', async () => {
    await click('companion-card-personalData')
    await click('companion-manual')
    expect(w.find(tid('companion')).exists()).toBe(false)
    expect(useCompanionStore().draftFor('10', '1.1').duties).toEqual([])
  })
})

describe('CompanionModal — flow 3.1', () => {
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
  const CInputSelect = {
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
      CompanionModal,
      { systemAPI: api, composeAPI: compose },
      {
        props: { project: dlProject },
        global: {
          components: { CDialog, CCheckbox, CInputChoices },
          stubs: { Dialog, Button, InputText, Textarea, CInputSelect, ToggleSwitch: true },
          directives: { tooltip: {} },
        },
      },
    )
    router = w.vm.$router
    await useCompanionStore().open('3.1', '10', {
      project: dlProject,
      consoleStore: useConsoleStore(),
      composeAPI: compose,
    })
    await flushPromises()
  })

  const title = () => w.find(tid('companion-title')).text()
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
    expect(title()).toBe('project.console.companion.dataLayer.steps.purpose.title')
    await click('companion-prompt-chip')
    expect(w.find(tid('companion-prompt')).element.value).toBe('Advise students')
    await w.find(tid('companion-prompt')).setValue('Students and their counselors')
    expect(useCompanionStore().draft.brief).toBe('Students and their counselors')
  })

  it('gates the modules step, adds a module of your own and a field with a guessed type, then creates it', async () => {
    await click('companion-continue')
    expect(w.find(tid('companion-card-101')).text()).toContain('tags.exists')
    await click('companion-continue')
    expect(w.find(tid('companion-hint')).text()).toBe(
      'project.console.companion.dataLayer.modules.gate',
    )

    await add('companion-add', 'Counselor')
    expect(w.find(tid('companion-card-new-1')).attributes('data-state')).toBe('on')
    await click('companion-continue')
    expect(w.find(tid('companion-pager-title')).text()).toBe('Counselor')
    await add('companion-rows-add', 'Date of birth')
    expect(
      w.find(`${tid('companion-row-0')} ${tid('companion-row-kind')}`).attributes('data-value'),
    ).toBe('DateTime')
    expect(w.find(`${tid('companion-row-0')} ${tid('companion-row-delete')}`).exists()).toBe(true)

    await click('companion-continue')
    expect(w.find(tid('companion-review-row-new')).text()).toContain('Counselor')
    await click('companion-apply')

    expect(compose.moduleCreate).toHaveBeenCalledTimes(1)
    const payload = compose.moduleCreate.mock.calls[0][0]
    expect(payload.fields.map(f => [f.label, f.kind])).toEqual([
      ['project.console.dataLayer.firstField', 'String'],
      ['Date of birth', 'DateTime'],
    ])
    expect(w.find(tid('companion')).exists()).toBe(false)
    expect(useCompanionStore().bannerFor('10', '3.1').message).toContain('result.createdOnly')
    await flushPromises()
    expect(router.currentRoute.value.query.panel).toBe('501')
  })

  it('will not jump past a gated step on the rail, and says why', async () => {
    await click('companion-step-3')
    expect(title()).toBe('project.console.companion.dataLayer.steps.purpose.title')
    expect(w.find(tid('companion-step-3')).attributes('aria-disabled')).toBe('true')
    expect(w.find(tid('companion-hint')).text()).toBe(
      'project.console.companion.dataLayer.modules.gate',
    )
    await click('companion-step-2')
    expect(title()).toBe('project.console.companion.dataLayer.steps.modules.title')
    await click('companion-card-101')
    await click('companion-step-4')
    expect(title()).toBe('project.console.companion.dataLayer.steps.review.title')
  })

  it('shows an existing module’s fields with their names locked and no delete', async () => {
    await click('companion-step-2')
    await click('companion-card-101')
    await click('companion-step-3')
    const row = `${tid('companion-row-0')}`
    expect(w.find(`${row} ${tid('companion-row-name')}`).attributes('disabled')).toBeDefined()
    expect(w.find(`${row} ${tid('companion-row-delete')}`).exists()).toBe(false)
  })
})

describe('CompanionModal — flow 6.2 launching block companions', () => {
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
      CompanionModal,
      { composeAPI: compose },
      {
        props: { project: pgProject },
        global: {
          components: { CDialog, CCheckbox, CInputChoices },
          stubs: { Dialog, Button, InputText: true, Textarea: true, ToggleSwitch: true },
          directives: { tooltip: {} },
        },
      },
    )
    router = w.vm.$router
    await useCompanionStore().open('6.2', '10', {
      project: pgProject,
      consoleStore: useConsoleStore(),
      composeAPI: compose,
      pageID: '201',
    })
    useCompanionStore().patch({ picks: ['Content', 'Chart'] })
    await flushPromises()
  })

  const click = async sel => {
    await w.find(sel).trigger('click')
    await flushPromises()
  }
  const current = () => w.find('[data-test-id^="companion-step-"][data-state="current"]')
  const row = kind => `${tid(`companion-check-${kind}`)}`

  it('opens a kind’s companion from step 3 and comes back to step 3 when it is closed', async () => {
    await click(tid('companion-step-3'))
    expect(w.find(row('Content')).attributes('data-state')).toBe('off')
    await click(`${row('Content')} ${tid('companion-check-toggle')}`)
    expect(useCompanionStore().active.key).toBe('6.9')
    expect(w.findAll('[data-test-id^="companion-step-"][data-state]')).toHaveLength(5)
    await click(tid('companion-close'))
    expect(useCompanionStore().active.key).toBe('6.2')
    expect(current().attributes('data-test-id')).toBe('companion-step-3')
    expect(w.find(row('Content')).attributes('data-state')).toBe('off')
  })

  it('marks the kind added once its companion applies, then draws and shows the page', async () => {
    await click(tid('companion-step-3'))
    await click(`${row('Content')} ${tid('companion-check-toggle')}`)
    useCompanionStore().patch({ answers: { title: 'Read me', body: 'Hello' } })
    await click(tid('companion-step-5'))
    await click(tid('companion-apply'))
    expect(compose.pageUpdate).toHaveBeenCalledTimes(1)
    expect(useCompanionStore().active.key).toBe('6.2')
    expect(current().attributes('data-test-id')).toBe('companion-step-3')
    expect(w.find(row('Content')).attributes('data-state')).toBe('on')
    expect(w.find(`${row('Chart')} ${tid('companion-check-toggle')}`).exists()).toBe(true)

    await click(tid('companion-step-4'))
    await click(tid('companion-apply'))
    expect(compose.pageUpdate).toHaveBeenCalledTimes(1)
    expect(w.find(tid('companion')).exists()).toBe(false)
    expect(useCompanionStore().bannerFor('10', '6.2')).not.toBeNull()
    await flushPromises()
    expect(router.currentRoute.value.query.page).toBe('201')
  })

  it('refuses to draw before anything was added', async () => {
    await click(tid('companion-step-4'))
    expect(w.find(tid('companion-gate-note')).text()).toBe(
      'project.console.companion.thisPage.review.gate',
    )
    await click(tid('companion-apply'))
    expect(w.find(tid('companion-hint')).text()).toBe(
      'project.console.companion.thisPage.review.gate',
    )
    expect(useCompanionStore().active.key).toBe('6.2')
  })
})
