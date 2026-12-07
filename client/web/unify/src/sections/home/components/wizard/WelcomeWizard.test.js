import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { computed } from 'vue'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CDialog: {
      name: 'CDialog',
      props: ['visible', 'title', 'size'],
      emits: ['update:visible'],
      template: '<div><slot /><slot name="footer" /></div>',
    },
    CNotice: { name: 'CNotice', props: ['tone'], template: '<div class="notice"><slot /></div>' },
    CInputSelect: { name: 'CInputSelect', props: ['options'], template: '<div />' },
    CInputChoices: {
      name: 'CInputChoices',
      props: ['modelValue', 'options'],
      emits: ['update:modelValue'],
      template:
        '<div><button v-for="o in options" :key="o.value" :data-test-id="o.testId" @click="$emit(\'update:modelValue\', o.value)">{{ o.label }}</button></div>',
    },
  },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) }),
}))

import WelcomeWizard from './WelcomeWizard.vue'
import TeamStep from './TeamStep.vue'
import SignupStep from './SignupStep.vue'

const Button = {
  name: 'Button',
  props: ['label', 'disabled', 'loading'],
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
}
const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

// The AI step as the footer sees it: an action offered while the step is open.
const aiRun = vi.fn(async () => true)
const AiProviderStep = {
  name: 'AiProviderStep',
  props: ['done'],
  setup(props, { expose }) {
    expose({
      action: computed(() => ({
        offered: !props.done,
        ready: true,
        busy: false,
        label: 'ai.continue',
        lastLabel: 'ai.finish',
        run: aiRun,
      })),
    })
  },
  template: '<div class="ai" />',
}

const global = (provide = {}) => ({
  provide: { $SystemAPI: {}, ...provide },
  stubs: {
    Button,
    InputText,
    CFormGroup: { template: '<div><slot /></div>' },
    AiProviderStep,
    EmailStep: { name: 'EmailStep', template: '<div />' },
    ProjectStep: { name: 'ProjectStep', template: '<div />' },
  },
  mocks: { $t: k => k },
})

const byTest = (w, id) => w.find(`[data-test-id="${id}"]`)

describe('WelcomeWizard', () => {
  const steps = [
    { key: 'aiProvider', essential: true, done: false },
    { key: 'project', essential: false, done: true },
    { key: 'team', essential: false, done: false },
  ]

  it("walks Welcome then each permitted step, offering an open step's action and Skip, and Next on a done one", async () => {
    const w = mount(WelcomeWizard, {
      props: { visible: true, steps, instance: {} },
      global: { ...global(), stubs: { ...global().stubs, TeamStep: true, SignupStep: true } },
    })
    const nav = w
      .findAll('[data-test-id^="home-wizard-nav-"]')
      .map(n => n.attributes('data-test-id'))
    expect(nav).toEqual([
      'home-wizard-nav-welcome',
      'home-wizard-nav-aiProvider',
      'home-wizard-nav-project',
      'home-wizard-nav-team',
    ])

    expect(byTest(w, 'home-wizard-next').text()).toBe('home.wizard.start')
    await byTest(w, 'home-wizard-next').trigger('click')
    expect(byTest(w, 'home-wizard-step-aiProvider').exists()).toBe(true)
    expect(byTest(w, 'home-wizard-action').text()).toBe('ai.continue')
    expect(byTest(w, 'home-wizard-skip').text()).toBe('home.wizard.skip')
    expect(byTest(w, 'home-wizard-next').exists()).toBe(false)

    await byTest(w, 'home-wizard-skip').trigger('click')
    expect(byTest(w, 'home-wizard-step-project').exists()).toBe(true)
    expect(byTest(w, 'home-wizard-action').exists()).toBe(false)
    expect(byTest(w, 'home-wizard-next').text()).toBe('home.wizard.next')

    await byTest(w, 'home-wizard-next').trigger('click')
    expect(byTest(w, 'home-wizard-step-team').exists()).toBe(true)
    expect(byTest(w, 'home-wizard-next').exists()).toBe(false)
    await byTest(w, 'home-wizard-finish').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
  })

  it("runs the step's action, reads the instance again, and moves on only when it succeeded", async () => {
    const reload = vi.fn(async () => {})
    const w = mount(WelcomeWizard, {
      props: { visible: true, steps, instance: {}, reload },
      global: { ...global(), stubs: { ...global().stubs, TeamStep: true, SignupStep: true } },
    })
    await byTest(w, 'home-wizard-nav-aiProvider').trigger('click')

    aiRun.mockResolvedValueOnce(false)
    await byTest(w, 'home-wizard-action').trigger('click')
    await flushPromises()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(byTest(w, 'home-wizard-step-aiProvider').exists()).toBe(true)

    aiRun.mockResolvedValueOnce(true)
    await byTest(w, 'home-wizard-action').trigger('click')
    await flushPromises()
    expect(reload).toHaveBeenCalledTimes(2)
    expect(byTest(w, 'home-wizard-step-project').exists()).toBe(true)
  })

  it('names the action for finishing on the last step', async () => {
    const w = mount(WelcomeWizard, {
      props: { visible: true, steps: [{ key: 'aiProvider', done: false }], instance: {} },
      global: global(),
    })
    await byTest(w, 'home-wizard-nav-aiProvider').trigger('click')
    expect(byTest(w, 'home-wizard-action').text()).toBe('ai.finish')
    expect(byTest(w, 'home-wizard-later').exists()).toBe(false)
  })

  it('closes on Finish later', async () => {
    const w = mount(WelcomeWizard, {
      props: { visible: true, steps, instance: {} },
      global: { ...global(), stubs: { ...global().stubs, TeamStep: true, SignupStep: true } },
    })
    await byTest(w, 'home-wizard-nav-aiProvider').trigger('click')

    await byTest(w, 'home-wizard-later').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
  })

  const mountWizard = props =>
    mount(WelcomeWizard, {
      props: { visible: true, instance: {}, ...props },
      global: { ...global(), stubs: { ...global().stubs, TeamStep: true, SignupStep: true } },
    })
  const starters = [{ kind: 'ask' }]
  const allDone = steps.map(s => ({ ...s, done: true }))

  it('ends on the places-to-go page once the last open step is saved', async () => {
    const w = mountWizard({ steps, starters })
    await byTest(w, 'home-wizard-nav-team').trigger('click')
    expect(byTest(w, 'home-wizard-done').exists()).toBe(false)

    await w.setProps({ steps: allDone })
    expect(byTest(w, 'home-wizard-done').exists()).toBe(true)
    expect(w.find('[aria-current="step"]').exists()).toBe(false)
    expect(byTest(w, 'home-wizard-later').exists()).toBe(false)
    expect(byTest(w, 'home-wizard-finish').exists()).toBe(false)

    await byTest(w, 'home-welcome-starter').trigger('click')
    expect(w.emitted('start')).toEqual([[starters[0]]])

    await byTest(w, 'home-wizard-nav-project').trigger('click')
    expect(byTest(w, 'home-wizard-step-project').exists()).toBe(true)
    await byTest(w, 'home-wizard-nav-team').trigger('click')
    await byTest(w, 'home-wizard-finish').trigger('click')
    expect(byTest(w, 'home-wizard-done').exists()).toBe(true)
    await byTest(w, 'home-wizard-close').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
  })

  it('counts the setup steps in the footer, and not on the welcome page', async () => {
    const w = mount(WelcomeWizard, {
      props: { visible: true, instance: {}, steps },
      global: {
        ...global(),
        stubs: { ...global().stubs, TeamStep: true, SignupStep: true },
        mocks: { $t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) },
      },
    })
    expect(byTest(w, 'home-wizard-step-count').exists()).toBe(false)
    await byTest(w, 'home-wizard-nav-project').trigger('click')
    expect(byTest(w, 'home-wizard-step-count').text()).toBe(
      'home.wizard.stepOf:{"step":2,"total":3}',
    )
  })

  it('opens on the step it is given instead of the welcome page', () => {
    const w = mountWizard({ steps, startStep: 'team' })
    expect(byTest(w, 'home-wizard-step-team').exists()).toBe(true)
    expect(byTest(mountWizard({ steps }), 'home-wizard-step-welcome').exists()).toBe(true)
  })

  it('closes on Finish while a step is open, and offers no Finish later on the last page', async () => {
    const w = mountWizard({ steps })
    await byTest(w, 'home-wizard-nav-team').trigger('click')
    expect(byTest(w, 'home-wizard-later').exists()).toBe(false)
    await byTest(w, 'home-wizard-finish').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
    expect(byTest(w, 'home-wizard-done').exists()).toBe(false)
  })
})

describe('TeamStep', () => {
  const roles = [
    { roleID: 'SA', handle: 'super-admin', name: 'Super admin', isSystem: true, isBypass: true },
    { roleID: 'AU', handle: 'authenticated', name: 'Authenticated', isSystem: true },
    { roleID: 'OW', handle: 'owner', name: 'Owner', meta: { context: { resourceTypes: ['x'] } } },
    { roleID: 'PJ', handle: 'proj_123_editor', name: 'Project editor' },
    { roleID: 'AR', handle: 'old', name: 'Old', archivedAt: '2026-01-01' },
    { roleID: 'DV', handle: 'developer', name: 'Developer' },
  ]

  function api() {
    return {
      roleList: vi.fn(async () => ({ set: roles })),
      userCreate: vi.fn(async ({ email }) => ({ userID: 'U-' + email, email })),
      roleMemberAdd: vi.fn(async () => ({})),
      userSendInvite: vi.fn(async () => ({})),
    }
  }

  function mountTeam(props, $SystemAPI) {
    return mount(TeamStep, {
      props,
      global: {
        ...global({ $SystemAPI }),
        stubs: {
          ...global().stubs,
          CInputSelect: { name: 'CInputSelect', props: ['options'], template: '<div />' },
        },
      },
    })
  }

  it('offers only roles a person can be given: no system, bypass, context, project or archived ones', async () => {
    const w = mountTeam({ emailReady: true }, api())
    await flushPromises()
    expect(w.findComponent({ name: 'CInputSelect' }).props('options')).toEqual([
      { value: 'DV', label: 'Developer' },
    ])
  })

  it('creates the account, adds the role and sends the invitation when email works', async () => {
    const a = api()
    const w = mountTeam({ emailReady: true }, a)
    await flushPromises()
    await w.findAll('input')[1].setValue('ana@example.com')
    w.vm.$.setupState.people[0].roleID = 'DV'
    expect(w.vm.action.label).toBe('home.wizard.team.inviteContinue')
    expect(await w.vm.action.run()).toBe(true)

    expect(a.userCreate).toHaveBeenCalledWith({
      email: 'ana@example.com',
      name: undefined,
      userGroupID: '0',
    })
    expect(a.roleMemberAdd).toHaveBeenCalledWith({ roleID: 'DV', userID: 'U-ana@example.com' })
    expect(a.userSendInvite).toHaveBeenCalledWith({ userID: 'U-ana@example.com' })
  })

  it('gives each person the role in their row, and a new row starts with the role above', async () => {
    const a = api()
    const w = mountTeam({ emailReady: false }, a)
    await flushPromises()
    const people = w.vm.$.setupState.people
    people[0].roleID = 'DV'
    await w.findAll('input')[1].setValue('ana@example.com')
    await w
      .findAll('button')
      .find(b => b.text() === 'home.wizard.team.add')
      .trigger('click')
    expect(people.at(-1).roleID).toBe('DV')
    people.at(-1).roleID = 'QA'
    people.at(-1).email = 'bo@example.com'
    expect(w.findAllComponents({ name: 'CInputSelect' }).length).toBe(people.length)

    expect(await w.vm.action.run()).toBe(true)
    expect(a.roleMemberAdd.mock.calls).toEqual([
      [{ roleID: 'DV', userID: 'U-ana@example.com' }],
      [{ roleID: 'QA', userID: 'U-bo@example.com' }],
    ])
  })

  it('creates the account without an invitation while email is not set up', async () => {
    const a = api()
    const w = mountTeam({ emailReady: false }, a)
    await flushPromises()
    await w.findAll('input')[1].setValue('bo@example.com')
    expect(w.vm.action.label).toBe('home.wizard.team.createContinue')
    await w.vm.action.run()
    await flushPromises()

    expect(a.userCreate).toHaveBeenCalledTimes(1)
    expect(a.roleMemberAdd).not.toHaveBeenCalled()
    expect(a.userSendInvite).not.toHaveBeenCalled()
    expect(w.text()).toContain('home.wizard.team.created')
  })

  it('offers no action on a done step with nobody listed', async () => {
    const w = mountTeam({ emailReady: true, done: true }, api())
    await flushPromises()
    expect(w.vm.action.offered).toBe(false)
    await w.findAll('input')[1].setValue('cy@example.com')
    expect(w.vm.action.offered).toBe(true)
  })
})

describe('SignupStep', () => {
  it('turns the sign-up form off when only invited people may sign in', async () => {
    const settingsUpdate = vi.fn(async () => ({}))
    const w = mount(SignupStep, {
      props: { open: true },
      global: global({ $SystemAPI: { settingsUpdate } }),
    })
    await byTest(w, 'home-wizard-signup-inviteOnly').trigger('click')
    expect(await w.vm.action.run()).toBe(true)

    expect(settingsUpdate).toHaveBeenCalledWith({
      values: [{ name: 'auth.internal.signup.enabled', value: false }],
    })
  })

  it('records keeping sign-up open for the instance', async () => {
    const settingsUpdate = vi.fn(async () => ({}))
    const w = mount(SignupStep, {
      props: { open: true },
      global: global({ $SystemAPI: { settingsUpdate } }),
    })
    expect(await w.vm.action.run()).toBe(true)

    expect(settingsUpdate).toHaveBeenCalledWith({
      values: [{ name: 'auth.internal.signup.decided', value: true }],
    })
  })

  it('offers saving on a done step only once the choice changes', async () => {
    const w = mount(SignupStep, {
      props: { open: false, done: true },
      global: global({ $SystemAPI: { settingsUpdate: vi.fn() } }),
    })
    expect(w.vm.action.offered).toBe(false)
    await byTest(w, 'home-wizard-signup-anyone').trigger('click')
    expect(w.vm.action.offered).toBe(true)
  })
})
