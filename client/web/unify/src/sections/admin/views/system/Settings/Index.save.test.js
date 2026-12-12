import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'

// Admin › Sign-in: the page opens clean, Save writes only the settings that
// changed, and a provider's role rules are always written as an object. The
// password constraints notice follows the server's AUTH_PASSWORD_SECURITY, and
// Signup enabled shows whatever password sign-in is. Auto logout is never
// saved on without a timeout of at least IDLE_MIN_SECONDS.

vi.mock('@planetcrust/human-vue', async importOriginal => {
  const { useDraftGuard } = await importOriginal()
  const slot = name => ({ name, template: '<div><slot /></div>' })
  return {
    useDraftGuard,
    IDLE_MIN_SECONDS: 120,
    components: {
      CEditorSection: slot('CEditorSection'),
      CFieldMessage: slot('CFieldMessage'),
      CEditorSections: { template: '<div><slot name="toolbar" /><slot /></div>' },
      CPageHeader: { template: '<div><slot name="actions" /></div>' },
      CSavedAt: { template: '<span />' },
      CLoadingState: { template: '<div data-testid="loading" />' },
      CNotice: slot('CNotice'),
      CPill: slot('CPill'),
      CResourceTable: slot('CResourceTable'),
    },
  }
})
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import Index from './Index.vue'

const toggle = {
  name: 'CInputToggleCard',
  props: ['modelValue', 'label'],
  emits: ['update:modelValue'],
  template: '<div />',
}

const formGroup = {
  name: 'CFormGroup',
  props: ['label', 'description'],
  template: '<div><slot /></div>',
}

const ROLES = 'auth.external.providers.github.security'

const stored = (security = { permittedRoles: ['1'], prohibitedRoles: [], forcedRoles: ['2'] }) => [
  { name: 'auth.internal.enabled', value: true },
  { name: 'auth.internal.password-reset.enabled', value: false },
  { name: 'auth.mail.from-name', value: 'Support desk' },
  { name: 'auth.multi-factor.email-otp.expires', value: { '@value': 60 } },
  { name: 'auth.external.enabled', value: true },
  { name: 'auth.external.providers.github.enabled', value: true },
  { name: 'auth.external.providers.github.key', value: 'the-key' },
  { name: ROLES, value: security },
]

const enforced = { auth: { internal: { passwordConstraints: { passwordSecurity: true } } } }

async function mountPage(settings = stored(), current = async () => enforced) {
  const api = {
    settingsList: vi.fn(async ({ prefix }) => (prefix === 'auth.' ? settings : [])),
    settingsCurrent: vi.fn(current),
    settingsUpdate: vi.fn(async () => true),
  }
  const toast = { toastSuccess: vi.fn(), toastWarning: vi.fn(), toastErrorHandler: () => vi.fn() }
  const wrapper = mount(Index, {
    global: {
      plugins: [[PrimeVue, { unstyled: true }], ConfirmationService],
      provide: { $SystemAPI: api, $toast: toast },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        RouterLink: true,
        CInputToggleCard: toggle,
        CFormSection: { template: '<div><slot /></div>' },
        CFormGroup: formGroup,
        CDialog: true,
        Divider: true,
        InputGroup: { template: '<div><slot /></div>' },
        InputGroupAddon: true,
        InputNumber: true,
        InputText: true,
        ToggleSwitch: true,
        Button: {
          props: ['disabled', 'label'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
        },
      },
    },
  })
  await flushPromises()
  return { wrapper, api, toast, vm: wrapper.vm }
}

const save = w => w.find('[data-test-id="editor-save"]')
const switchFor = (w, label) => w.findAllComponents(toggle).find(c => c.props('label') === label)

describe('Sign-in settings Save', () => {
  it('opens clean', async () => {
    const { wrapper } = await mountPage()

    expect(save(wrapper).attributes('disabled')).toBeDefined()
  })

  it('writes only the switch that changed, leaving the role rules alone', async () => {
    const { wrapper, api } = await mountPage()

    switchFor(wrapper, 'system.settings.editor.auth.internal.password-reset.enabled').vm.$emit(
      'update:modelValue',
      true,
    )
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    expect(api.settingsUpdate).toHaveBeenCalledTimes(1)
    expect(api.settingsUpdate.mock.calls[0][0].values).toEqual([
      { name: 'auth.internal.password-reset.enabled', value: true },
    ])
  })

  it('writes changed role rules as an object', async () => {
    const { wrapper, api, vm } = await mountPage()

    const github = vm.$.setupState.external.standard.find(p => p.handle === 'github')
    github.security = { ...github.security, prohibitedRoles: ['3'] }
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    expect(api.settingsUpdate.mock.calls[0][0].values).toEqual([
      {
        name: ROLES,
        value: { permittedRoles: ['1'], prohibitedRoles: ['3'], forcedRoles: ['2'] },
      },
    ])
  })

  it('shows role rules a save stored as a string as empty, and stores new ones as an object', async () => {
    const asString = JSON.stringify({ permittedRoles: ['1'], prohibitedRoles: [], forcedRoles: [] })
    const { wrapper, api, vm } = await mountPage(stored(asString))

    const github = vm.$.setupState.external.standard.find(p => p.handle === 'github')
    expect(github.security).toEqual({ permittedRoles: [], prohibitedRoles: [], forcedRoles: [] })

    github.security = { ...github.security, forcedRoles: ['2'] }
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    expect(api.settingsUpdate.mock.calls[0][0].values).toEqual([
      { name: ROLES, value: { permittedRoles: [], prohibitedRoles: [], forcedRoles: ['2'] } },
    ])
  })
})

const IGNORED = 'system.settings.editor.auth.internal.password-constraints.ignored-security'

describe('Password constraints notice', () => {
  it('is absent where the server enforces the constraints', async () => {
    const { wrapper } = await mountPage()

    expect(wrapper.text()).not.toContain(IGNORED)
  })

  it('shows where the server ignores the constraints', async () => {
    const ignored = { auth: { internal: { passwordConstraints: { passwordSecurity: false } } } }
    const { wrapper } = await mountPage(stored(), async () => ignored)

    expect(wrapper.text()).toContain(IGNORED)
  })

  it('is absent when the server setting cannot be read', async () => {
    const { wrapper } = await mountPage(stored(), async () => {
      throw new Error('unreachable')
    })

    expect(wrapper.text()).not.toContain(IGNORED)
  })

  it('is never written back by Save', async () => {
    const ignored = { auth: { internal: { passwordConstraints: { passwordSecurity: false } } } }
    const { wrapper, api } = await mountPage(stored(), async () => ignored)

    switchFor(wrapper, 'system.settings.editor.auth.internal.password-reset.enabled').vm.$emit(
      'update:modelValue',
      true,
    )
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    const names = api.settingsUpdate.mock.calls[0][0].values.map(v => v.name)
    expect(names.some(n => /password-?security/i.test(n))).toBe(false)
  })
})

const SIGNUP = 'system.settings.editor.auth.internal.signup.enabled'
const PASSWORD_RESET = 'system.settings.editor.auth.internal.password-reset.enabled'

describe('Signup enabled switch', () => {
  it('shows while password sign-in is off, with the password switches hidden', async () => {
    const off = stored().map(s => (s.name === 'auth.internal.enabled' ? { ...s, value: false } : s))
    const { wrapper } = await mountPage(off)

    expect(switchFor(wrapper, SIGNUP)).toBeTruthy()
    expect(switchFor(wrapper, PASSWORD_RESET)).toBeUndefined()
  })

  it('shows while password sign-in is on', async () => {
    const { wrapper } = await mountPage()

    expect(switchFor(wrapper, SIGNUP)).toBeTruthy()
    expect(switchFor(wrapper, PASSWORD_RESET)).toBeTruthy()
  })
})

const NO_PASSWORD =
  'system.settings.editor.auth.internal.send-user-invite-email.no-password-sign-in'
const INVITE = 'system.settings.editor.auth.internal.send-user-invite-email.enabled'
const internalOff = () =>
  stored().map(s => (s.name === 'auth.internal.enabled' ? { ...s, value: false } : s))

describe('Invite email notes', () => {
  it('says nothing about password sign-in while it is on', async () => {
    const { wrapper } = await mountPage()

    expect(wrapper.find('[data-testid="invite-no-password-sign-in"]').exists()).toBe(false)
  })

  it('says no invitation is sent while password sign-in is off, and leaves the switch editable', async () => {
    const { wrapper } = await mountPage(internalOff())

    expect(wrapper.find('[data-testid="invite-no-password-sign-in"]').text()).toBe(NO_PASSWORD)
    expect(switchFor(wrapper, INVITE).exists()).toBe(true)
  })

  it('follows the password sign-in switch on the page', async () => {
    const { wrapper } = await mountPage()

    switchFor(wrapper, 'system.settings.editor.auth.internal.enabled').vm.$emit(
      'update:modelValue',
      false,
    )
    await flushPromises()

    expect(wrapper.find('[data-testid="invite-no-password-sign-in"]').exists()).toBe(true)
  })

  it('shows both notes together when outgoing email is not set up either', async () => {
    // mountPage stores no mail server
    const { wrapper } = await mountPage(internalOff())

    expect(wrapper.find('[data-testid="invite-no-email"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="invite-no-password-sign-in"]').exists()).toBe(true)
  })
})

const MAIL = 'system.settings.editor.auth.mail'
const groupFor = (w, label) => w.findAllComponents(formGroup).find(c => c.props('label') === label)

describe('Authentication email sender', () => {
  it('says the address falls back to the Admin › Email sender and the name sits beside it', async () => {
    const { wrapper } = await mountPage()

    expect(groupFor(wrapper, `${MAIL}.from-address`).props('description')).toBe(
      `${MAIL}.from-address-description`,
    )
    expect(groupFor(wrapper, `${MAIL}.from-name`).props('description')).toBe(
      `${MAIL}.from-name-description`,
    )
  })
})

const AUTO_LOGOUT = 'system.settings.editor.auth.auto-logout.enabled.label'
const TIMEOUT = 'auth.auto-logout.timeout'
const TIMEOUT_ERROR = '[data-testid="auto-logout-timeout-error"]'
const autoLogout = (enabled, timeout) => [
  ...stored(),
  { name: 'auth.auto-logout.enabled', value: enabled },
  { name: TIMEOUT, value: timeout },
]

describe('Auto logout timeout', () => {
  it('fills in 900 seconds when Enabled is switched on with an empty Timeout', async () => {
    const { wrapper, vm } = await mountPage()

    switchFor(wrapper, AUTO_LOGOUT).vm.$emit('update:modelValue', true)
    await flushPromises()

    expect(vm.$.setupState.settings[TIMEOUT]).toBe(900)
    expect(wrapper.find(TIMEOUT_ERROR).exists()).toBe(false)
  })

  it('keeps a Timeout already there when Enabled is switched on', async () => {
    const { wrapper, vm } = await mountPage(autoLogout(false, 300))

    switchFor(wrapper, AUTO_LOGOUT).vm.$emit('update:modelValue', true)
    await flushPromises()

    expect(vm.$.setupState.settings[TIMEOUT]).toBe(300)
  })

  it.each([
    ['empty', null],
    ['under 120 seconds', 119],
  ])('refuses Save while Enabled is on and the Timeout is %s', async (_, value) => {
    const { wrapper, api, toast, vm } = await mountPage()

    switchFor(wrapper, AUTO_LOGOUT).vm.$emit('update:modelValue', true)
    vm.$.setupState.settings[TIMEOUT] = value
    await flushPromises()

    expect(wrapper.find(TIMEOUT_ERROR).text()).toBe(
      'system.settings.editor.auth.auto-logout.timeout.too-short',
    )
    expect(save(wrapper).attributes('disabled')).toBeUndefined()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).not.toHaveBeenCalled()
    expect(toast.toastWarning).toHaveBeenCalledWith('general.notification.formErrors')
  })

  it('saves at 120 seconds', async () => {
    const { wrapper, api, vm } = await mountPage()

    switchFor(wrapper, AUTO_LOGOUT).vm.$emit('update:modelValue', true)
    vm.$.setupState.settings[TIMEOUT] = 120
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    expect(wrapper.find(TIMEOUT_ERROR).exists()).toBe(false)
    expect(api.settingsUpdate).toHaveBeenCalledTimes(1)
  })

  it('does not check the Timeout while Enabled is off', async () => {
    const { wrapper, api } = await mountPage(autoLogout(false, null))

    switchFor(wrapper, PASSWORD_RESET).vm.$emit('update:modelValue', true)
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()

    expect(wrapper.find(TIMEOUT_ERROR).exists()).toBe(false)
    expect(api.settingsUpdate).toHaveBeenCalledTimes(1)
  })

  it('opens a stored on-with-empty Timeout clean, with the error line and nothing filled in', async () => {
    const { wrapper, vm } = await mountPage(autoLogout(true, null))

    expect(vm.$.setupState.settings[TIMEOUT]).toBe('')
    expect(wrapper.find(TIMEOUT_ERROR).exists()).toBe(true)
    expect(save(wrapper).attributes('disabled')).toBeDefined()
    expect(vm.$.setupState.isDirty()).toBe(false)
  })
})
