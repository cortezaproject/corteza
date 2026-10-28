import { describe, it, expect, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// The scriptRun step declares its `source` input as `Script`: the form shows
// the first lines with a button to the script editor, the preview the first
// line, and the editor opens clean, applies its draft and runs a dry test.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, v?: Record<string, unknown>) => (v ? `${k} ${JSON.stringify(v)}` : k),
  }),
}))

import { resolveInputComponent } from './registry'
import { resolveViewerComponent } from '../viewers/registry'
import CInputScript from './CInputScript.vue'
import CViewScript from '../viewers/CViewScript.vue'
import ScriptEditorDialog from './ScriptEditorDialog.vue'
import { SCRIPT_TEMPLATE } from './script-source'

const $t = (k: string) => k

// Renders what a slot holds, so the dialog's body and footer can be read
const passthrough = (name: string) =>
  defineComponent({
    name,
    setup:
      (_, { slots }) =>
      () =>
        h('div', [slots.default?.(), slots.footer?.()]),
  })

const DialogStub = defineComponent({
  name: 'Dialog',
  props: { visible: Boolean },
  setup:
    (props, { slots }) =>
    () =>
      props.visible ? h('div', { 'data-dialog': '' }, [slots.default?.(), slots.footer?.()]) : null,
})

// A textarea in place of CodeMirror; the first one is the script, the second
// the test arguments
const CodeEditorStub = defineComponent({
  name: 'CCodeEditor',
  props: { modelValue: String, language: String },
  emits: ['update:modelValue'],
  setup:
    (props, { emit }) =>
    () =>
      h('textarea', {
        'data-language': props.language,
        value: props.modelValue,
        onInput: (e: Event) => emit('update:modelValue', (e.target as HTMLTextAreaElement).value),
      }),
})

const ButtonStub = defineComponent({
  name: 'Button',
  props: { label: String, disabled: Boolean, loading: Boolean },
  emits: ['click'],
  setup:
    (props, { emit, attrs }) =>
    () =>
      h(
        'button',
        {
          'data-test-id': attrs['data-test-id'],
          disabled: props.disabled,
          onClick: () => emit('click'),
        },
        props.label,
      ),
})

const stubs = {
  Dialog: DialogStub,
  Button: ButtonStub,
  CCodeEditor: CodeEditorStub,
  Tabs: passthrough('Tabs'),
  TabList: passthrough('TabList'),
  Tab: passthrough('Tab'),
  TabPanels: passthrough('TabPanels'),
  TabPanel: passthrough('TabPanel'),
  CFormGroup: passthrough('CFormGroup'),
  InputText: true,
  CInputNamespace: true,
  CInputModule: true,
  CInputRecord: true,
}

function mountDialog(props: Record<string, unknown>, api: unknown = {}) {
  return mount(ScriptEditorDialog, {
    props: { visible: true, ...props },
    global: { stubs, provide: { $AutomationAPI: api }, mocks: { $t } },
  })
}

describe('TAQ registries — Script', () => {
  it('edits a Script input with the script input', () => {
    expect(resolveInputComponent('Script')).toBe(CInputScript)
  })

  it('shows a Script value through the script viewer', () => {
    expect(resolveViewerComponent('Script')).toBe(CViewScript)
  })
})

describe('CViewScript', () => {
  it("shows the script's first line", () => {
    const w = mount(CViewScript, {
      props: { modelValue: '\nasync function exec (args, ctx) {\n  return {}\n}' },
      global: { mocks: { $t } },
    })
    expect(w.text()).toBe('async function exec (args, ctx) {')
  })

  it('says there is no script yet', () => {
    const w = mount(CViewScript, { props: { modelValue: '' }, global: { mocks: { $t } } })
    expect(w.text()).toBe('builder.script.preview.empty')
  })
})

describe('CInputScript', () => {
  function mountInput(modelValue: string, provide: Record<string, unknown> = {}) {
    return mount(CInputScript, {
      props: { modelValue },
      global: {
        stubs: { Button: ButtonStub, ScriptEditorDialog: true },
        mocks: { $t: (k: string, v?: unknown) => (v ? `${k} ${JSON.stringify(v)}` : k) },
        provide,
      },
    })
  }

  it('shows the first six lines and how many more there are', () => {
    const source = Array.from({ length: 8 }, (_, i) => `l${i + 1}`).join('\n')
    const w = mountInput(source)
    const lines = w.findAll('[data-test-id="taq-script-input-preview"] span').map(s => s.text())
    expect(lines).toEqual(['l1', 'l2', 'l3', 'l4', 'l5', 'l6'])
    expect(w.text()).toContain('builder.script.input.moreLines {"count":2}')
  })

  it('shows a hint and the button for an empty script', () => {
    const w = mountInput('')
    expect(w.find('[data-test-id="taq-script-input-empty"]').exists()).toBe(true)
    expect(w.find('[data-test-id="taq-script-edit"]').exists()).toBe(true)
  })

  it("hands the editor the step's timeout and the TAQ's project", async () => {
    const w = mountInput('x', {
      'taq-arguments': ref([{ argumentName: 'timeout', value: '9' }]),
      'taq-project': ref({ projectID: '7', namespaceID: '8' }),
    })
    await w.find('[data-test-id="taq-script-edit"]').trigger('click')
    const dialog = w.findComponent({ name: 'ScriptEditorDialog' })
    expect(dialog.props()).toMatchObject({
      visible: true,
      source: 'x',
      timeout: '9',
      projectID: '7',
      namespaceID: '8',
    })
  })

  it('writes what the editor applies as its value', async () => {
    const w = mountInput('old')
    w.findComponent({ name: 'ScriptEditorDialog' }).vm.$emit('apply', 'new')
    expect(w.emitted('update:modelValue')).toEqual([['new']])
  })

  it('never opens the reference panel on a click', async () => {
    const w = mountInput('x')
    await w.find('[data-test-id="taq-script-edit"]').trigger('click')
    expect(w.emitted('click')).toBeUndefined()
  })
})

describe('ScriptEditorDialog', () => {
  it('starts an empty step from the template, clean', () => {
    const w = mountDialog({ source: '' })
    const [script] = w.findAll('textarea')
    expect(script.element.value).toBe(SCRIPT_TEMPLATE)
    expect(script.attributes('data-language')).toBe('javascript')
    expect(w.find('[data-test-id="taq-script-apply"]').attributes('disabled')).toBeDefined()
  })

  it("opens on the step's source, clean, and applies the edit", async () => {
    const w = mountDialog({ source: 'async function exec () {}' })
    const [script] = w.findAll('textarea')
    expect(script.element.value).toBe('async function exec () {}')
    expect(w.find('[data-test-id="taq-script-apply"]').attributes('disabled')).toBeDefined()

    await script.setValue('async function exec () { return 1 }')
    const apply = w.find('[data-test-id="taq-script-apply"]')
    expect(apply.attributes('disabled')).toBeUndefined()
    await apply.trigger('click')

    expect(w.emitted('apply')).toEqual([['async function exec () { return 1 }']])
    expect(w.emitted('update:visible')).toEqual([[false]])
  })

  it('discards the draft on cancel', async () => {
    const w = mountDialog({ source: 'a' })
    await w.findAll('textarea')[0].setValue('b')
    await w.find('[data-test-id="taq-script-cancel"]').trigger('click')
    expect(w.emitted('apply')).toBeUndefined()
    expect(w.emitted('update:visible')).toEqual([[false]])
  })

  it('tests the draft and shows a completed run with its result and logs', async () => {
    const ngAutomationScriptTest = vi.fn().mockResolvedValue({
      result: { ok: true },
      logs: ['hello from the script'],
      durationMs: 4,
      dryRun: true,
    })
    const w = mountDialog({ source: 'S', timeout: '6', projectID: '5' }, { ngAutomationScriptTest })
    await w.findAll('textarea')[1].setValue('{ "n": 1 }')
    await w.find('[data-test-id="taq-script-test-run"]').trigger('click')
    await flushPromises()

    expect(ngAutomationScriptTest).toHaveBeenCalledWith({
      source: 'S',
      args: { n: 1 },
      records: {},
      timeout: 6,
      projectID: '5',
    })
    expect(w.find('[data-test-id="taq-script-test-status"]').text()).toBe(
      'builder.script.test.status.completed',
    )
    expect(w.find('[data-test-id="taq-script-test-result"]').text()).toContain('"ok": true')
    expect(w.find('[data-test-id="taq-script-test-logs"]').text()).toBe('hello from the script')
  })

  it('shows a script that threw as failed, with its error', async () => {
    const api = { ngAutomationScriptTest: vi.fn().mockResolvedValue({ error: 'boom', logs: [] }) }
    const w = mountDialog({ source: 'S' }, api)
    await w.find('[data-test-id="taq-script-test-run"]').trigger('click')
    await flushPromises()

    expect(w.find('[data-test-id="taq-script-test-status"]').text()).toBe(
      'builder.script.test.status.failed',
    )
    expect(w.find('[data-test-id="taq-script-test-error"]').text()).toBe('boom')
    expect(w.find('[data-test-id="taq-script-test-failure"]').exists()).toBe(false)
  })

  it('shows a refused request as an error notice', async () => {
    const api = { ngAutomationScriptTest: vi.fn().mockRejectedValue(new Error('not allowed')) }
    const w = mountDialog({ source: 'S' }, api)
    await w.find('[data-test-id="taq-script-test-run"]').trigger('click')
    await flushPromises()

    expect(w.find('[data-test-id="taq-script-test-failure"]').text()).toContain('not allowed')
    expect(w.find('[data-test-id="taq-script-test-outcome"]').exists()).toBe(false)
  })

  it('will not test arguments that are not a JSON object', async () => {
    const w = mountDialog({ source: 'S' }, { ngAutomationScriptTest: vi.fn() })
    await w.findAll('textarea')[1].setValue('[1]')
    expect(w.text()).toContain('builder.script.test.args.notAnObject')
    expect(w.find('[data-test-id="taq-script-test-run"]').attributes('disabled')).toBeDefined()
  })
})
