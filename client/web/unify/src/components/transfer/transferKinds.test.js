import { describe, expect, it } from 'vitest'
import { resourceKind } from '@planetcrust/human-vue'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'
import {
  TRANSFER_KINDS,
  exportSelector,
  inProject,
  itemSelector,
  mayExportNamespace,
  mayExportWorkflow,
  transferKind,
} from './transferKinds'

const t = (k, n) => `${k}#${n}`
const te = () => true

// The kinds the server names in a manifest or a plan, by the code that emits them
// (export_selection.go selection kinds, import_instance.go and the manifest's
// settings count)
const EMITTED = ['namespace', 'module', 'page', 'chart', 'workflow', 'project', 'settings']

const general = yaml.load(
  readFileSync(
    join(
      dirname(fileURLToPath(import.meta.url)),
      '../../../../../../locale/en/human-webapp/general.yaml',
    ),
    'utf8',
  ),
)

describe('transferKind', () => {
  it('draws every kind the server emits with its own glyph and hue', () => {
    for (const kind of EMITTED) {
      const look = transferKind(kind, { t, te })
      expect(resourceKind(look.resource), kind).toBeDefined()
      expect(look.hue).toBe(resourceKind(TRANSFER_KINDS[kind]).hue)
    }
  })

  it('holds only kinds the resource-kinds table knows', () => {
    for (const [kind, type] of Object.entries(TRANSFER_KINDS)) {
      expect(resourceKind(type), kind).toBeDefined()
    }
  })

  it('names every kind it knows, in the singular and the plural', () => {
    for (const kind of Object.keys(TRANSFER_KINDS)) {
      expect(general.transfer.kinds[kind], kind).toMatch(/^[^|]+ \| [^|]+$/)
    }
  })

  it('names a kind through the translation, counted', () => {
    expect(transferKind('module', { t, te }).label).toBe('general.transfer.kinds.module#1')
    expect(transferKind('module', { t, te }, 3).label).toBe('general.transfer.kinds.module#3')
  })

  it('draws a module, a page and a chart in the kind table hues they each have', () => {
    expect(transferKind('module', { t, te })).toMatchObject({
      resource: 'compose:module',
      hue: resourceKind('compose:module').hue,
    })
    expect(transferKind('chart', { t, te }).hue).toBe(resourceKind('compose:chart').hue)
    expect(transferKind('workflow', { t, te }).resource).toBe('automation:workflow')
  })

  it('falls back to a plain chip named by the raw kind', () => {
    expect(transferKind('gizmo', { t, te })).toEqual({ resource: '', hue: '', label: 'gizmo' })
    expect(transferKind('module', { t, te: () => false }).label).toBe('module')
    expect(transferKind('module').label).toBe('module')
  })
})

describe('selectors', () => {
  it('names a namespace or workflow by handle, the rest within their namespace', () => {
    expect(exportSelector('namespace', 'crm')).toBe('namespace:crm')
    expect(exportSelector('workflow', '42')).toBe('workflow:42')
    expect(exportSelector('module', 'lead', 'crm')).toBe('module:crm/lead')
  })

  it('reads a plan row as a selector', () => {
    expect(itemSelector({ kind: 'page', handle: 'crm/leads' })).toBe('page:crm/leads')
  })
})

describe('what may be exported', () => {
  it('reads a project ID as one only when it names a project', () => {
    expect(inProject('42')).toBe(true)
    expect(inProject(42)).toBe(true)
    for (const none of [undefined, null, '', '0', 0]) expect(inProject(none)).toBe(false)
  })

  it('exports a namespace the caller may export, outside a project', () => {
    expect(mayExportNamespace({ canExportNamespace: true, projectID: '0' })).toBe(true)
    expect(mayExportNamespace({ canExportNamespace: true })).toBe(true)
    expect(mayExportNamespace({ canExportNamespace: true, projectID: '42' })).toBe(false)
    expect(mayExportNamespace({ canExportNamespace: false, projectID: '0' })).toBe(false)
    expect(mayExportNamespace(null)).toBe(false)
  })

  it('exports a workflow outside a project', () => {
    expect(mayExportWorkflow({ workflowID: '1', projectID: '0' })).toBe(true)
    expect(mayExportWorkflow({ workflowID: '1', projectID: '42' })).toBe(false)
    expect(mayExportWorkflow(null)).toBe(false)
  })
})

describe('sortTransferItems', () => {
  it('lists a namespace first, then modules, pages, charts and workflows, each by name', async () => {
    const { sortTransferItems } = await import('./transferKinds')
    const sorted = sortTransferItems([
      { kind: 'workflow', name: 'Escalate' },
      { kind: 'chart', name: 'By status' },
      { kind: 'mystery', name: 'Unknown' },
      { kind: 'page', name: 'Detail' },
      { kind: 'module', name: 'Client' },
      { kind: 'module', name: 'Case' },
      { kind: 'namespace', name: 'Case Management' },
    ])
    expect(sorted.map(i => `${i.kind} ${i.name}`)).toEqual([
      'namespace Case Management',
      'module Case',
      'module Client',
      'page Detail',
      'chart By status',
      'workflow Escalate',
      'mystery Unknown',
    ])
  })
})
