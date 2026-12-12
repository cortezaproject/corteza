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
    CPill: { name: 'CPill', props: ['tone'], template: '<span class="pill"><slot /></span>' },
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
    { roleID: 'QA', handle: 'reviewer', name: 'Reviewer' },
  ]

  function api() {
    return {
      roleList: vi.fn(async () => ({ set: roles })),
      userCreate: vi.fn(async ({ email }) => ({ userID: 'U-' + email, email })),
      roleMemberAdd: vi.fn(async () => ({})),
      userSendInvite: vi.fn(async () => ({})),
    }
  }

  const Select = {
    name: 'CInputSelect',
    props: ['options', 'modelValue'],
    emits: ['update:modelValue'],
    template: '<div />',
  }

  async function mountTeam(props, $SystemAPI) {
    const w = mount(TeamStep, {
      props,
      global: { ...global({ $SystemAPI }), stubs: { ...global().stubs, CInputSelect: Select } },
    })
    await flushPromises()
    return w
  }

  const draftRole = (w, roleID) =>
    w
      .findComponent('[data-test-id="home-wizard-team-draft-role"]')
      .vm.$emit('update:modelValue', roleID)

  async function addPerson(w, email, { name = '', roleID, enter = false } = {}) {
    if (roleID !== undefined) await draftRole(w, roleID)
    await byTest(w, 'home-wizard-team-email').setValue(email)
    await byTest(w, 'home-wizard-team-name').setValue(name)
    if (enter) await byTest(w, 'home-wizard-team-email').trigger('keydown', { key: 'Enter' })
    else await byTest(w, 'home-wizard-team-add').trigger('click')
  }

  it('offers only roles a person can be given: no system, bypass, context, project or archived ones, after No role', async () => {
    const w = await mountTeam({ emailReady: true }, api())
    expect(w.findComponent({ name: 'CInputSelect' }).props('options')).toEqual([
      { value: '', label: 'home.wizard.team.noRole' },
      { value: 'DV', label: 'Developer' },
      { value: 'QA', label: 'Reviewer' },
    ])
  })

  it('adds a person from the add line, by Add or Enter, and keeps the role for the next one', async () => {
    const w = await mountTeam({ emailReady: true }, api())
    expect(byTest(w, 'home-wizard-team-add').attributes('disabled')).toBeDefined()
    await addPerson(w, 'ana@example.com', { name: 'Ana Novak', roleID: 'DV' })
    await addPerson(w, 'bo@example.com', { enter: true })

    const rows = w.findAll('[data-test-id="home-wizard-team-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('Ana Novak')
    expect(rows[0].text()).toContain('AN')
    expect(rows[1].text()).toContain('home.wizard.team.noName')
    expect(w.vm.$.setupState.people.map(p => p.roleID)).toEqual(['DV', 'DV'])
    expect(byTest(w, 'home-wizard-team-email').element.value).toBe('')
  })

  it('refuses an email already in the list', async () => {
    const w = await mountTeam({ emailReady: true }, api())
    await addPerson(w, 'ana@example.com')
    await byTest(w, 'home-wizard-team-email').setValue(' ANA@example.com ')
    expect(byTest(w, 'home-wizard-team-duplicate').exists()).toBe(true)
    expect(byTest(w, 'home-wizard-team-add').attributes('disabled')).toBeDefined()
  })

  it('gives each person their own role, and adds an email still on the add line', async () => {
    const a = api()
    const w = await mountTeam({ emailReady: true }, a)
    await addPerson(w, 'ana@example.com', { roleID: 'DV' })
    await w
      .findComponent('[data-test-id="home-wizard-team-role"]')
      .vm.$emit('update:modelValue', 'QA')
    await draftRole(w, '')
    await byTest(w, 'home-wizard-team-email').setValue('cy@example.com')

    expect(w.vm.action.ready).toBe(true)
    expect(await w.vm.action.run()).toBe(true)
    expect(a.userCreate).toHaveBeenCalledWith({
      email: 'ana@example.com',
      name: undefined,
      userGroupID: '0',
    })
    expect(a.userCreate).toHaveBeenCalledTimes(2)
    expect(a.roleMemberAdd.mock.calls).toEqual([[{ roleID: 'QA', userID: 'U-ana@example.com' }]])
    expect(a.userSendInvite).toHaveBeenCalledTimes(2)
  })

  it('creates the account without an invitation while email is not set up', async () => {
    const a = api()
    const w = await mountTeam({ emailReady: false }, a)
    await addPerson(w, 'bo@example.com')
    expect(w.vm.action.label).toBe('home.wizard.team.createContinue')
    await w.vm.action.run()
    await flushPromises()

    expect(a.userCreate).toHaveBeenCalledTimes(1)
    expect(a.userSendInvite).not.toHaveBeenCalled()
    expect(byTest(w, 'home-wizard-team-status').text()).toBe('home.wizard.team.status.created')
  })

  it('creates the account without an invitation while password sign-in is off', async () => {
    const a = api()
    const w = await mountTeam({ emailReady: true, passwordSignIn: false }, a)
    await addPerson(w, 'di@example.com')
    expect(w.vm.action.label).toBe('home.wizard.team.createContinue')
    expect(await w.vm.action.run()).toBe(true)
    await flushPromises()

    expect(a.userCreate).toHaveBeenCalledTimes(1)
    expect(a.userSendInvite).not.toHaveBeenCalled()
    expect(byTest(w, 'home-wizard-team-status').text()).toBe('home.wizard.team.status.created')
  })

  it('sends no second invitation to a person their creation already invited', async () => {
    const a = api()
    a.userCreate = vi.fn(async ({ email }) => ({ userID: 'U-' + email, email, invite: 'sent' }))
    const w = await mountTeam({ emailReady: true }, a)
    await addPerson(w, 'dee@example.com')
    await w.vm.action.run()
    await flushPromises()

    expect(a.userCreate).toHaveBeenCalledTimes(1)
    expect(a.userSendInvite).not.toHaveBeenCalled()
    expect(byTest(w, 'home-wizard-team-status').text()).toBe('home.wizard.team.status.invited')
  })

  it('keeps a failed person with the reason and lets them be removed', async () => {
    const a = api()
    a.userCreate.mockRejectedValueOnce(new Error('email taken'))
    const w = await mountTeam({ emailReady: true }, a)
    await addPerson(w, 'ana@example.com')
    expect(await w.vm.action.run()).toBe(false)
    await flushPromises()

    expect(byTest(w, 'home-wizard-team-status').text()).toBe('home.wizard.team.status.failed')
    expect(w.text()).toContain('email taken')
    await byTest(w, 'home-wizard-team-remove').trigger('click')
    expect(w.findAll('[data-test-id="home-wizard-team-row"]')).toHaveLength(0)
  })

  it('offers no action on a done step with nobody listed', async () => {
    const w = await mountTeam({ emailReady: true, done: true }, api())
    expect(w.vm.action.offered).toBe(false)
    await byTest(w, 'home-wizard-team-email').setValue('cy@example.com')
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
