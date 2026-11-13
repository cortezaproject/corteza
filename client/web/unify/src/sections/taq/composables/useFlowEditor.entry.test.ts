import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A TAQ with several triggers runs from one of them: the run names it, and
// the run's inputs are that trigger's alone.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: vi.fn(), currentRoute: { value: { params: { id: '7' } } } }),
}))

const store = {
  functions: [],
  triggers: [
    {
      eventType: 'onManual',
      resourceType: 'compose:record',
      properties: [{ name: 'selected', type: 'String' }],
    },
    {
      eventType: 'afterCreate',
      resourceType: 'compose:record',
      properties: [
        { name: 'namespace', type: 'ComposeNamespace' },
        { name: 'module', type: 'ComposeModule' },
        { name: 'record', type: 'ComposeRecord' },
      ],
    },
  ],
  updateInList: () => {},
  ensureCatalog: vi.fn(async () => {}),
}
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

import { useFlowEditor } from './useFlowEditor'

const constraint = (name: string, type: string, value: string) => ({
  name,
  op: 'eq',
  values: [{ '@type': type, '@value': value }],
})

const taq = (constraints: unknown[]) => ({
  automationID: '7',
  enabled: false,
  meta: { short: 'Two ways in' },
  triggers: [
    {
      triggerID: '1',
      handle: 'trigger_1',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'onManual',
      meta: { short: 'From the list' },
    },
    {
      triggerID: '4',
      handle: 'trigger_4',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'afterCreate',
      meta: { short: 'From the record' },
      constraints,
    },
  ],
  steps: [{ stepID: '2', handle: 'step_2', kind: 'function', ref: 'fnA', arguments: [] }],
  paths: [
    { parentID: '1', childID: '2' },
    { parentID: '4', childID: '2' },
  ],
})

async function loaded(constraints: unknown[] = []) {
  const automationAPI = {
    ngAutomationRead: vi.fn(async () => taq(constraints)),
    ngAutomationExec: vi.fn(async () => ({ executionID: '', entryPoint: 'trigger_4' })),
  }
  let editor!: ReturnType<typeof useFlowEditor>
  mount(
    defineComponent({
      setup() {
        editor = useFlowEditor()
        return () => null
      },
    }),
    { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: {}, $toast: null } } },
  )
  await editor.load('7')
  await flushPromises()
  return { editor, automationAPI }
}

const names = (props: Array<{ name: string }>) => props.map(p => p.name)

describe('useFlowEditor run entry point', () => {
  it('offers every trigger to start from, left to right', async () => {
    const { editor } = await loaded()
    expect(editor.triggerChoices.value).toEqual([
      { handle: 'trigger_1', label: 'From the list' },
      { handle: 'trigger_4', label: 'From the record' },
    ])
  })

  it("asks for the named trigger's inputs alone", async () => {
    const { editor } = await loaded()
    expect(names(editor.getTriggerProperties('trigger_1'))).toEqual(['selected'])
    expect(names(editor.getTriggerProperties('trigger_4'))).toEqual([
      'namespace',
      'module',
      'record',
    ])
    expect(names(editor.getTriggerProperties())).toHaveLength(4)
  })

  it('names the trigger the run starts from', async () => {
    const { editor, automationAPI } = await loaded()
    await editor.exec(undefined, 'trigger_4')
    expect(automationAPI.ngAutomationExec).toHaveBeenCalledWith(
      expect.objectContaining({ automationID: '7', entryPoint: 'trigger_4' }),
    )
  })

  it('prefills a picker from an ID constraint, never from a handle', async () => {
    const byHandle = await loaded([
      constraint('namespace', 'Handle', 'crm'),
      constraint('module', 'Handle', 'lead'),
    ])
    const handleProps = byHandle.editor.getTriggerProperties('trigger_4')
    expect(handleProps.map(p => p.defaultValue ?? null)).toEqual([null, null, null])
    expect(handleProps.find(p => p.name === 'record')).toMatchObject({
      namespaceID: null,
      moduleID: null,
    })

    const byID = await loaded([
      constraint('namespace', 'ID', '101'),
      constraint('module', 'ID', '202'),
    ])
    const idProps = byID.editor.getTriggerProperties('trigger_4')
    expect(idProps.map(p => p.defaultValue ?? null)).toEqual(['101', '202', null])
    expect(idProps.find(p => p.name === 'record')).toMatchObject({
      namespaceID: '101',
      moduleID: '202',
    })
  })

  it("hands the reference panel a record trigger's module only by ID", async () => {
    const recordOf = async (constraints: unknown[]) => {
      const { editor } = await loaded(constraints)
      const id = editor.nodes.value.find(n => n.type !== 'trigger')!.id
      const results = editor.getUpstreamResults(id) as Array<{ properties: any[] }>
      return results.flatMap(r => r.properties).find(p => p.sourceName === 'record')
    }

    expect(
      await recordOf([
        constraint('namespace', 'Handle', 'crm'),
        constraint('module', 'Handle', 'lead'),
      ]),
    ).toMatchObject({ namespaceID: null, moduleID: null })
    expect(
      await recordOf([constraint('namespace', 'ID', '101'), constraint('module', 'ID', '202')]),
    ).toMatchObject({ namespaceID: '101', moduleID: '202' })
  })
})
