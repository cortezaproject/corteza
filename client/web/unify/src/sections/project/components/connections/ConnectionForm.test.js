import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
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
  props: ['modelValue', 'id', 'inputId', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input :id="id || inputId" :value="modelValue" :disabled="disabled" @input="$emit(\'update:modelValue\', $event.target.value)" />',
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

  it('starts on the suggested name and the provider sign-in', () => {
    const w = mountForm()
    expect(w.find('[data-test-id="cs-name"]').element.value).toBe('Gmail')
    expect(w.find('[data-test-id="cs-sign-in"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cs-save"]').exists()).toBe(false)
  })

  it('starts on the service account key when the provider sign-in is not set up', () => {
    const w = mountForm({ oauthReady: false })
    expect(w.find('[data-test-id="cs-sign-in"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cs-save"]').exists()).toBe(true)
    expect(w.find(`[data-test-id="cs-method-${OAUTH}"]`).text()).toContain(
      'setup.signInUnavailable',
    )
  })

  it('saves a key in this project, checks it and enables it once it works', async () => {
    const w = mountForm({ oauthReady: false })
    await w.find('#cs-param-key').setValue('s3cret')
    await w.find('[data-test-id="cs-save"]').trigger('click')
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
  })

  it('says what the check found wrong and leaves the connection off', async () => {
    api.configuredConnectionCheck = vi.fn().mockResolvedValue({
      connectivity: { ok: true },
      auth: { ok: false, message: 'bad key' },
    })
    const w = mountForm({ oauthReady: false })
    await w.find('[data-test-id="cs-save"]').trigger('click')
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
    await w.find('[data-test-id="cs-save"]').trigger('click')
    await flushPromises()

    expect(w.find('[data-test-id="cs-problems"]').text()).toContain('timeout')
    expect(toast.toastDanger).not.toHaveBeenCalled()
    expect(w.emitted('changed')).toHaveLength(1)
  })

  it('offers checking and deleting a saved one, and only checking when it may not be changed', () => {
    const cc = { configurationID: '70', name: 'Support', status: 'active', config: {} }
    let w = mountForm({ cc })
    expect(w.find('[data-test-id="cs-check"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cs-delete"]').exists()).toBe(true)

    w = mountForm({ cc, canEdit: false })
    expect(w.find('[data-test-id="cs-check"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cs-delete"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cs-save"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cs-sign-in"]').exists()).toBe(false)
  })
})
