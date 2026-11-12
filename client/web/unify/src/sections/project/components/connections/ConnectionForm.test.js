import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectionForm from './ConnectionForm.vue'
import { auth } from './fixtures'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

const ButtonStub = {
  props: ['label', 'disabled'],
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}

// A text input bound through v-model, standing in for InputText and Password.
const InputStub = {
  props: ['modelValue', 'id', 'inputId', 'disabled', 'placeholder'],
  emits: ['update:modelValue'],
  template:
    '<input :id="id || inputId" :value="modelValue" :disabled="disabled" :placeholder="placeholder" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const FormGroupStub = {
  props: ['label'],
  template: '<div><label>{{ label }}</label><slot /></div>',
}

const RadioStub = {
  props: ['modelValue', 'value', 'disabled'],
  template: '<input type="radio" :checked="modelValue === value" :disabled="disabled" />',
}

const OAUTH = 'oauth2_authorization_code'

const connection = {
  connectionID: '3',
  service: { authOptions: [{ method: OAUTH, oauthApp: 'google' }, { method: 'service_account' }] },
  derivedParams: [{ name: 'key', scope: 'auth', type: 'secret', required: true }],
}

const passed = { connectivity: { ok: true }, auth: { ok: true } }

describe('ConnectionForm', () => {
  let api
  let toast

  const mountForm = props =>
    mountWithContext(
      ConnectionForm,
      { systemAPI: api, auth, additionalProvides: { $toast: toast } },
      {
        props: {
          connection,
          projectID: '11',
          provider: 'Google',
          suggestedName: 'Gmail',
          canEdit: true,
          ...props,
        },
        global: {
          components: { CInputChoices },
          stubs: {
            Button: ButtonStub,
            InputText: InputStub,
            Password: InputStub,
            RadioButton: RadioStub,
            CFormGroup: FormGroupStub,
          },
        },
      },
    )

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    toast = { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastWarning: vi.fn() }
    api.connectionConfigure = vi.fn(async body => ({
      configurationID: '70',
      name: body.name,
      status: 'draft',
      config: body.config,
    }))
    api.configuredConnectionCheck = vi.fn().mockResolvedValue(passed)
    api.configuredConnectionEnable = vi.fn().mockResolvedValue({})
  })

  it('starts on the suggested name and the provider sign-in, ready to submit', () => {
    const w = mountForm()
    expect(w.find('[data-test-id="cs-name"]').element.value).toBe('Gmail')
    expect(w.vm.oauth).toBe(true)
    expect(w.vm.submitLabel).toBe('project.console.connections.setup.signIn')
    expect(w.vm.dirty).toBe(true)
    expect(w.vm.canSubmit).toBe(true)
  })

  it('starts on the service account key when the provider sign-in is not set up', () => {
    const w = mountForm({ oauthReady: false })
    expect(w.vm.oauth).toBe(false)
    expect(w.vm.submitLabel).toBe('project.console.connections.setup.saveAndConnect')
    expect(w.find(`[data-test-id="cs-method-${OAUTH}"]`).text()).toContain(
      'setup.signInUnavailable',
    )
  })

  it('has nothing to submit for a saved connection until a field changes', async () => {
    const cc = {
      configurationID: '70',
      name: 'Support',
      status: 'active',
      config: { authMethod: 'service_account', params: [{ name: 'key', value: 'k' }] },
    }
    const w = mountForm({ cc })
    expect(w.vm.dirty).toBe(false)
    await w.find('#cs-name').setValue('Support desk')
    expect(w.vm.dirty).toBe(true)
  })

  it('shows a saved key as kept and leaves it out of a save that does not retype it', async () => {
    const cc = {
      configurationID: '70',
      name: 'Support',
      status: 'draft',
      config: { authMethod: 'service_account', params: [{ name: 'key', value: '' }] },
      maskedParams: ['key'],
    }
    api.connectionUpdateConfiguration = vi.fn().mockResolvedValue({ ...cc, name: 'Support desk' })
    const w = mountForm({ cc, oauthReady: false })
    const key = w.find('#cs-param-key')
    expect(key.element.value).toBe('')
    expect(key.attributes('placeholder')).toContain('setup.savedSecret')

    await w.find('#cs-name').setValue('Support desk')
    await w.vm.submit()
    await flushPromises()

    const sent = api.connectionUpdateConfiguration.mock.calls[0][0]
    expect(sent.config.params).toEqual([])
  })

  it('shows no saved-key hint on a key never saved', () => {
    const w = mountForm({ oauthReady: false })
    expect(w.find('#cs-param-key').attributes('placeholder')).toBeUndefined()
  })

  it('saves a key in this project, checks it and enables it once it works', async () => {
    const w = mountForm({ oauthReady: false })
    await w.find('#cs-param-key').setValue('s3cret')
    await w.vm.submit()
    await flushPromises()

    expect(api.connectionConfigure).toHaveBeenCalledWith({
      connectionID: '3',
      name: 'Gmail',
      config: {
        authMethod: 'service_account',
        params: [{ scope: 'auth', name: 'key', value: 's3cret' }],
      },
      labels: {},
      projectID: '11',
    })
    expect(api.configuredConnectionEnable).toHaveBeenCalledWith({ connectionID: '70' })
    expect(w.emitted('ready')).toHaveLength(1)
    expect(toast.toastSuccess).toHaveBeenCalled()

    // Moved onto what it saved, the form has nothing more to submit.
    await w.setProps({ cc: w.emitted('changed')[0][0] })
    expect(w.vm.dirty).toBe(false)
  })

  it('says what the check found wrong and leaves the connection off', async () => {
    api.configuredConnectionCheck = vi.fn().mockResolvedValue({
      connectivity: { ok: true },
      auth: { ok: false, message: 'bad key' },
    })
    const w = mountForm({ oauthReady: false })
    await w.vm.submit()
    await flushPromises()

    expect(w.find('[data-test-id="cs-problems"]').text()).toContain('bad key')
    expect(api.configuredConnectionEnable).not.toHaveBeenCalled()
    expect(w.emitted('ready')).toBeUndefined()
    expect(w.emitted('changed')).toHaveLength(1)

    // The host moves the form onto the connection just saved; what the check
    // found stays.
    await w.setProps({ cc: w.emitted('changed')[0][0] })
    await flushPromises()
    expect(w.find('[data-test-id="cs-problems"]').text()).toContain('bad key')
  })

  it('keeps a saved connection when its check cannot run, and says why', async () => {
    api.configuredConnectionCheck = vi.fn().mockRejectedValue(new Error('timeout'))
    const w = mountForm({ oauthReady: false })
    await w.vm.submit()
    await flushPromises()

    expect(w.find('[data-test-id="cs-problems"]').text()).toContain('timeout')
    expect(toast.toastDanger).not.toHaveBeenCalled()
    expect(w.emitted('changed')).toHaveLength(1)
  })
})
