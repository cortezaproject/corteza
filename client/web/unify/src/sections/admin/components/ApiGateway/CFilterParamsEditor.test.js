import { mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { reactive } from 'vue'
import CFilterParamsEditor from './CFilterParamsEditor.vue'
import { webhookAuthFormParams, webhookAuthSavedParams } from './webhookAuth'

const Select = {
  name: 'CInputSelect',
  props: ['modelValue', 'options', 'optionValue'],
  emits: ['update:modelValue'],
  template: '<div data-select :data-value="JSON.stringify(modelValue)" />',
}

const mountEditor = filter =>
  mountWithContext(
    CFilterParamsEditor,
    { automationAPI: { workflowList: async () => ({ set: [] }) } },
    {
      props: { filter },
      global: {
        stubs: {
          CFormGroup: {
            props: ['label', 'description'],
            template:
              '<div><label>{{ label }}</label><slot /><small v-if="description">{{ description }}</small></div>',
          },
          InputText: {
            props: ['modelValue'],
            template: '<input type="text" :value="modelValue" />',
          },
          CInputSelect: Select,
          Password: {
            props: ['modelValue'],
            template: '<input type="password" data-password :value="modelValue" />',
          },
        },
      },
    },
  )

const wh = 'system.apigw.editor.filters.webhookAuth'

const webhookAuth = (params, storedParams = {}) =>
  reactive({
    ref: 'webhookAuth',
    label: 'Webhook auth',
    kind: 'prefilter',
    params: webhookAuthFormParams({ params, storedParams }),
  })

describe('Redirection status', () => {
  const redirection = value =>
    reactive({
      ref: 'redirection',
      params: [
        { label: 'status', type: 'status', value },
        { label: 'location', type: 'text', value: 'https://example.com' },
      ],
    })

  it('shows a status stored as a string selected', async () => {
    const w = mountEditor(redirection('302'))
    await flushPromises()

    const select = w.findComponent(Select)
    expect(select.props('modelValue')).toBe(302)
    expect(select.props('options').map(o => o.value)).toContain(302)
  })

  it('shows a status stored as a number selected', async () => {
    const w = mountEditor(redirection(307))
    await flushPromises()

    expect(w.findComponent(Select).props('modelValue')).toBe(307)
  })

  it('keeps the picked status', async () => {
    const filter = redirection(undefined)
    const w = mountEditor(filter)
    await flushPromises()

    w.findComponent(Select).vm.$emit('update:modelValue', 301)
    expect(filter.params[0].value).toBe(301)
  })
})

describe('Webhook auth', () => {
  const help = w => w.findAll('small').map(s => s.text())
  const labels = w => w.findAll('label').map(s => s.text())

  it('starts a new filter on HMAC signature with its secret and header', async () => {
    const w = mountEditor(webhookAuth([{ label: 'type', type: 'type' }]))
    await flushPromises()

    expect(w.text()).toContain(`${wh}.description`)
    const select = w.findComponent(Select)
    expect(select.props('modelValue')).toBe('hmac')
    expect(select.props('options').map(o => o.value)).toEqual(['hmac', 'bearer', 'query', 'noop'])
    expect(w.find('[data-password]').exists()).toBe(true)
    expect(w.find('[data-test-id="webhook-auth-header"]').exists()).toBe(true)
    expect(labels(w)).toEqual([`${wh}.method`, `${wh}.secret`, `${wh}.header`])
    expect(help(w)).toEqual([`${wh}.methodHelp`, `${wh}.headerHelp.hmac`])
  })

  it('asks a bearer token for its header and a query secret for its parameter', async () => {
    const filter = webhookAuth([{ label: 'type', type: 'type', value: 'bearer' }])
    const w = mountEditor(filter)
    await flushPromises()

    expect(help(w)).toEqual([`${wh}.methodHelp`, `${wh}.headerHelp.bearer`])

    filter.params[0].value = 'query'
    await flushPromises()
    expect(w.find('[data-test-id="webhook-auth-header"]').exists()).toBe(false)
    expect(w.find('[data-test-id="webhook-auth-param"]').exists()).toBe(true)
    expect(labels(w)).toEqual([`${wh}.method`, `${wh}.secret`, `${wh}.param`])
    expect(help(w)).toEqual([`${wh}.methodHelp`, `${wh}.paramHelp`])
  })

  it('shows nothing more for None', async () => {
    const w = mountEditor(webhookAuth([{ label: 'type', type: 'type', value: 'noop' }]))
    await flushPromises()

    expect(w.find('[data-password]').exists()).toBe(false)
    expect(w.find('[data-test-id="webhook-auth-header"]').exists()).toBe(false)
    expect(w.find('[data-test-id="webhook-auth-param"]').exists()).toBe(false)
  })

  it('reopens a stored one with its values', async () => {
    const stored = {
      type: 'query',
      query: { secret: 's3cret', param: 'token' },
    }
    const w = mountEditor(
      webhookAuth(
        ['type', 'hmac', 'bearer', 'query'].map(label => ({
          label,
          type: label === 'type' ? 'type' : 'object',
          value: stored[label],
        })),
        stored,
      ),
    )
    await flushPromises()

    expect(w.findComponent(Select).props('modelValue')).toBe('query')
    expect(w.find('[data-password]').element.value).toBe('s3cret')
    expect(w.find('[data-test-id="webhook-auth-param"]').element.value).toBe('token')
  })

  it('saves the method and the settings of that method only', () => {
    const filter = webhookAuth([
      { label: 'type', type: 'type', value: 'hmac' },
      { label: 'hmac', type: 'object', value: { secret: 'a', header: 'X-Sig', prefix: 'sha256=' } },
    ])
    filter.params[0].value = 'bearer'
    filter.params.find(p => p.label === 'bearer').value.secret = 'b'
    filter.params.find(p => p.label === 'bearer').value.header = 'Authorization'

    const saved = Object.fromEntries(
      webhookAuthSavedParams(filter.params)
        .filter(p => p.value !== undefined)
        .map(p => [p.label, p.value]),
    )
    expect(saved).toEqual({ type: 'bearer', bearer: { secret: 'b', header: 'Authorization' } })
  })
})
